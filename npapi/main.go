package main

import (
	"archive/zip"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

//go:embed assets/page.html assets/fixture.js assets/fixture.jar assets/ujp-compat.xpi assets/app-shell.xpi assets/app-shell.css assets/ujp-etax.json assets/ujp-eservices.json assets/institution.js trust/sectigo-r46.pem rc/ev-r36.pem
var assets embed.FS

const limit int64 = 1000000000
const magic = "MKNPAPI1"
const footerSize = 48
const fixtureOrigin = "http://127.0.0.1:49173"

var results = struct {
	sync.Mutex
	ping, bridge                 bool
	privateVersion, otherVersion bool
}{}
var portals = map[string]string{"etax": "https://etax-fl.ujp.gov.mk/", "eujp": "https://e-ujp.ujp.gov.mk/"}

func payload(path string) (*os.File, *zip.Reader, string, int64, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, nil, "", 0, e
	}
	fail := func(e error) (*os.File, *zip.Reader, string, int64, error) { f.Close(); return nil, nil, "", 0, e }
	st, e := f.Stat()
	if e != nil {
		return fail(e)
	}
	if st.Size() < footerSize {
		return fail(errors.New("missing payload"))
	}
	foot := make([]byte, footerSize)
	if _, e = f.ReadAt(foot, st.Size()-footerSize); e != nil {
		return fail(e)
	}
	if string(foot[:8]) != magic {
		return fail(errors.New("missing MKSign payload; use supplied builder"))
	}
	n := int64(binary.LittleEndian.Uint64(foot[8:16]))
	if n <= 0 || n > st.Size()-footerSize {
		return fail(errors.New("invalid payload size"))
	}
	off := st.Size() - footerSize - n
	h := sha256.New()
	if _, e = io.Copy(h, io.NewSectionReader(f, off, n)); e != nil {
		return fail(e)
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), hex.EncodeToString(foot[16:])) {
		return fail(errors.New("payload checksum mismatch"))
	}
	z, e := zip.NewReader(io.NewSectionReader(f, off, n), n)
	if e != nil {
		return fail(e)
	}
	return f, z, hex.EncodeToString(foot[16:]), st.Size(), nil
}
func safeName(name string) bool {
	if name == "" || strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "/") {
		return false
	}
	for _, p := range strings.Split(name, "/") {
		if p == "" || p == "." || p == ".." || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") {
			return false
		}
	}
	return strings.HasPrefix(name, "browser/") || strings.HasPrefix(name, "java/")
}
func validate(z *zip.Reader, packageBytes int64) (int64, error) {
	if packageBytes < 0 || packageBytes > limit-100000000 {
		return 0, errors.New("package exceeds budget")
	}
	total := packageBytes
	seen := map[string]bool{}
	for _, f := range z.File {
		key := strings.ToLower(f.Name)
		if !safeName(f.Name) || seen[key] || !f.Mode().IsRegular() {
			return 0, fmt.Errorf("invalid archive entry %q", f.Name)
		}
		seen[key] = true
		if f.UncompressedSize64 > uint64(limit-total) {
			return 0, errors.New("storage limit exceeded")
		}
		total += int64(f.UncompressedSize64)
	}
	if total > limit-100000000 {
		return 0, errors.New("less than 100 MB space budget remains for profile and cache")
	}
	return total, nil
}
func extract(z *zip.Reader, root string) error {
	for _, f := range z.File {
		p := filepath.Join(root, filepath.FromSlash(f.Name))
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		w, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|f.Mode().Perm())
		if e != nil {
			r.Close()
			return e
		}
		n, e := io.Copy(w, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		r.Close()
		ce := w.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		if n != int64(f.UncompressedSize64) {
			return fmt.Errorf("size mismatch %s", f.Name)
		}
	}
	return nil
}
func verify(z *zip.Reader, root string) error {
	for _, f := range z.File {
		p := filepath.Join(root, filepath.FromSlash(f.Name))
		s, e := os.Lstat(p)
		if e != nil {
			return e
		}
		if !s.Mode().IsRegular() || s.Size() != int64(f.UncompressedSize64) {
			return fmt.Errorf("invalid cached file %s", f.Name)
		}
		a, e := os.Open(p)
		if e != nil {
			return e
		}
		h := sha256.New()
		_, e = io.Copy(h, a)
		a.Close()
		if e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		q := sha256.New()
		_, e = io.Copy(q, r)
		r.Close()
		if e != nil {
			return e
		}
		if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), hex.EncodeToString(q.Sum(nil))) {
			return fmt.Errorf("cached file altered %s", f.Name)
		}
	}
	return nil
}
func prop(s string) string {
	var b strings.Builder
	for _, c := range utf16.Encode([]rune(s)) {
		switch c {
		case '\\':
			b.WriteString(`\\`)
		case ' ':
			b.WriteString(`\ `)
		default:
			if c < 32 || c > 126 {
				fmt.Fprintf(&b, `\u%04X`, c)
			} else {
				b.WriteByte(byte(c))
			}
		}
	}
	return b.String()
}
func fileURI(p string) string {
	p = filepath.ToSlash(p)
	if runtime.GOOS == "windows" {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

const fixtureExpirationKey = "deployment.expiration.check.enabled"

func fixtureExpirationDiagnostic(fixture bool) bool {
	return fixture && runtime.GOOS == "windows"
}

func privateDeployment(jre, session string, fixture, diagnostics bool) (func(), error) {
	conf := filepath.Join(jre, "lib", "deployment.config")
	if _, e := os.Lstat(conf); !os.IsNotExist(e) {
		return nil, errors.New("existing private deployment.config; refusing to overwrite")
	}
	for _, d := range []string{"cache", "logs"} {
		if e := os.MkdirAll(filepath.Join(session, d), 0700); e != nil {
			return nil, e
		}
	}
	sites := "https://etax-fl.ujp.gov.mk/\nhttps://etax.ujp.gov.mk/\nhttps://e-ujp.ujp.gov.mk/\n"
	if fixture {
		sites = fixtureOrigin + "\n"
	}
	exc := filepath.Join(session, "exception.sites")
	if e := os.WriteFile(exc, []byte(sites), 0600); e != nil {
		return nil, e
	}
	p := filepath.Join(session, "deployment.properties")
	vals := map[string]string{"deployment.user.security.exception.sites": exc, "deployment.user.cachedir": filepath.Join(session, "cache"), "deployment.user.logdir": filepath.Join(session, "logs"), "deployment.trace": fmt.Sprint(fixture || diagnostics), "deployment.log": fmt.Sprint(fixture || diagnostics)}
	if fixtureExpirationDiagnostic(fixture) {
		vals[fixtureExpirationKey] = "false"
	}
	if !fixture {
		// Match the known-working UJP installation. This does not grant applet permissions.
		vals["deployment.security.browser.keystore.use"] = "true"
	}
	if diagnostics {
		vals["deployment.console.startup.mode"] = "SHOW"
		vals["deployment.trace.level"] = "all"
		vals["deployment.javapi.lifecycle.exception"] = "true"
	}
	keys := []string{}
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n%s.locked\n", k, prop(vals[k]), k)
	}
	if e := os.WriteFile(p, []byte(b.String()), 0600); e != nil {
		return nil, e
	}
	body := "deployment.system.config=" + prop(fileURI(p)) + "\ndeployment.system.config.mandatory=true\n"
	return publishDeployment(conf, body)
}

// The comparison fixture requests an exact JRE version without altering the
// institutional applet, global Java catalog, or signature checks.
var fixturePrivateVersion bool

func fixtureAppletMarkup(object, pin bool) string {
	version := ""
	if pin {
		version = `<param name="java_version" value="1.8.0_291">`
	}
	if object {
		return `<object id="fixture" type="application/x-java-applet" width="420" height="90"><param name="code" value="FixtureApplet.class"><param name="archive" value="/fixture.jar"><param name="mayscript" value="true"><param name="scriptable" value="true">` + version + `</object>`
	}
	return `<applet id="fixture" code="FixtureApplet.class" archive="/fixture.jar" width="420" height="90" MAYSCRIPT><param name="scriptable" value="true">` + version + `</applet>`
}

func fixtureHandler(w http.ResponseWriter, r *http.Request) {
	fixtureHandlerWithVersion(w, r, fixturePrivateVersion)
}

func fixtureHandlerWithVersion(w http.ResponseWriter, r *http.Request, exactVersion bool) {
	if r.Host != "127.0.0.1:49173" {
		http.Error(w, "invalid host", 400)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	switch r.URL.Path {
	case "/", "/applet", "/object":
		if r.Method != "GET" {
			http.Error(w, "method", 405)
			return
		}
		b, _ := assets.ReadFile("assets/page.html")
		pin := exactVersion || r.URL.Query().Get("private-version") == "1"
		log.Printf("FIXTURE_MARKUP route=%s exact_private_version=%t", r.URL.Path, pin)
		markup := fixtureAppletMarkup(r.URL.Path == "/object", pin)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, strings.ReplaceAll(string(b), "PLUGIN_MARKUP", markup))
	case "/fixture.js", "/fixture.jar":
		if r.Method != "GET" {
			http.Error(w, "method", 405)
			return
		}
		b, _ := assets.ReadFile("assets" + r.URL.Path)
		if r.URL.Path == "/fixture.js" {
			w.Header().Set("Content-Type", "application/javascript")
		} else {
			w.Header().Set("Content-Type", "application/java-archive")
		}
		w.Write(b)
	case "/result":
		if r.Method != "POST" || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != fixtureOrigin {
			http.Error(w, "method/origin", 403)
			return
		}
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
		if e != nil {
			http.Error(w, "too large", 413)
			return
		}
		log.Printf("FIXTURE %q", b)
		results.Lock()
		if string(b) == "JAVA_CALL:JAVA_OK" {
			results.ping = true
		}
		if string(b) == "LIVECONNECT:ROUNDTRIP_PASS" {
			results.bridge = true
		}
		if strings.HasPrefix(string(b), "JAVA_ENV:version=") {
			if strings.HasPrefix(string(b), "JAVA_ENV:version=1.8.0_291; arch=x86;") {
				results.privateVersion = true
			} else {
				results.otherVersion = true
			}
		}
		results.Unlock()
		w.WriteHeader(204)
	default:
		http.NotFound(w, r)
	}
}
func envSet(env []string, key, value string) []string {
	out := []string{}
	for _, v := range env {
		k, _, _ := strings.Cut(v, "=")
		if !strings.EqualFold(k, key) {
			out = append(out, v)
		}
	}
	return append(out, key+"="+value)
}

const (
	capabilityLocalFixture = "LOCAL_FIXTURE"
	capabilityLivePage     = "LIVE_PAGE_ONLY"
	capabilityLiveJava     = "LIVE_JAVA_APPROVED"
)

func liveGate(mode string) error {
	switch mode {
	case "live-java":
		return errors.New(capabilityLiveJava + ": blocked: applet authenticity, plugin trust configuration, native deployment isolation and OS network containment are not verified")
	}
	return nil
}
func run(mode string, diagnostics bool, health string) error {
	return runWithFixtureAuthorization(mode, diagnostics, health, false)
}

func runWithFixtureAuthorization(mode string, diagnostics bool, health string, guiConfirmed bool) (runErr error) {
	if err := liveGate(mode); err != nil {
		return err
	}
	desktop := mode == "desktop"
	timeoutTest := mode == "fixture-timeout"
	fixture := mode == "fixture" || timeoutTest
	if timeoutTest {
		mode = "fixture"
	}
	fixturePolicy := selectFixturePolicy(runtime.GOOS == "windows", fixture && !timeoutTest, guiConfirmed, fixturePrivateVersion, fixturePrivateCatalogAgent)
	if diagnostics {
		return errors.New("live institution diagnostics are disabled")
	}
	pageProbe := mode == "live-page-probe"
	javaAcceptance := mode == "java-acceptance"
	if javaAcceptance {
		if err := validateJavaAcceptanceLaunch(); err != nil {
			return err
		}
	}
	livePage := mode == "live-page" || mode == "native-input" || javaAcceptance
	variant := ""
	if mode == "native-input" {
		variant = "input"
	}
	if browserExitDiagnostic == "enabled" {
		switch mode {
		case "exit-probe-R1", "exit-probe-R2", "exit-probe-R3":
			variant = mode[11:]
		default:
			return errors.New("diagnostic requires exit-probe-R1, D2 or D3")
		}
		livePage = true
	}
	if !fixture && !desktop && !pageProbe && !livePage {
		return errors.New("live institution navigation is disabled")
	}
	if (desktop || timeoutTest || pageProbe || livePage) && runtime.GOOS != "windows" {
		return errors.New("desktop and timeout test require Windows")
	}
	var target string
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	f, z, hash, pkg, e := payload(exe)
	if e != nil {
		return e
	}
	defer f.Close()
	baseBytes, e := validate(z, pkg)
	if e != nil {
		return e
	}
	home, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		home = os.Getenv("LOCALAPPDATA")
	}
	root := filepath.Join(home, "MKSign-NPAPI-P1", hash)
	if e = os.MkdirAll(root, 0700); e != nil {
		return e
	}
	if runtime.GOOS == "windows" {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		unlock, err := lockDesktopSession(root)
		if err != nil {
			return err
		}
		defer unlock()
		if err = recoverSession(root, previousJobIdle); err != nil {
			return err
		}
	}
	lf, e := os.OpenFile(filepath.Join(root, "run.lock"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return fmt.Errorf("active or interrupted session; do not remove lock until all MKSign browser/Java processes have exited: %w", e)
	}
	if _, e = lf.WriteString(ownedLock); e != nil {
		lf.Close()
		return e
	}
	if e = lf.Close(); e != nil {
		return e
	}
	release := true
	defer func() {
		if release {
			os.Remove(filepath.Join(root, "run.lock"))
		}
	}()
	logFile, e := openBoundedLog(filepath.Join(root, "run.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, sessionLogLimit)
	if e != nil {
		return e
	}
	defer func() {
		if err := logFile.Close(); err != nil {
			runErr = errors.Join(runErr, err)
		}
		if release {
			if err := os.Remove(filepath.Join(root, "run.log")); err != nil && !os.IsNotExist(err) {
				runErr = errors.Join(runErr, fmt.Errorf("temporary session log cleanup: %w", err))
			}
		}
	}()
	sessionID := time.Now().UTC().Format("20060102T150405.000000000Z")
	sessionLog := activeDiagnosticHistory.start()
	previousLogOutput := log.Writer()
	defer log.SetOutput(previousLogOutput)
	log.SetOutput(io.MultiWriter(logFile, sessionLog, os.Stderr))
	log.Printf("SESSION_START id=%s mode=%s", sessionID, mode)
	if javaAcceptance {
		log.Print(javaAcceptancePrivilegeEvent())
	}
	defer func() {
		if runErr != nil && !errors.Is(runErr, errDesktopDiagnostic) && !errors.Is(runErr, errJavaControlPanelRestart) {
			log.Print("SESSION_FAILED")
			log.Printf("RUN_FAILURE %q", runErr.Error())
		}
		log.Printf("SESSION_END id=%s", sessionID)
	}()
	if runtime.GOOS == "windows" {
		pending := filepath.Join(root, "native-java-registry-backup.json")
		if _, err := os.Lstat(pending); err == nil {
			if err = recoverNativeJavaRegistry(root, previousJobIdle); err != nil {
				log.Print("JAVA_NATIVE_REGISTRY_RECOVERY_FAILED")
				release = false
				return err
			}
			log.Print("JAVA_NATIVE_REGISTRY_RECOVERY_OK")
		} else if !os.IsNotExist(err) {
			release = false
			return err
		}
	}
	if runtime.GOOS == "windows" {
		// Retry abandoned live-page storage only after session/registry recovery.
		// Storage cleanup warnings must not prevent ordinary application startup.
		removed, err := clearAbandonedLivePages(root, previousJobIdle)
		if removed > 0 {
			log.Printf("PAGE_SESSION_STORAGE_RECOVERED count=%d", removed)
		}
		if err != nil {
			log.Printf("PAGE_SESSION_STORAGE_CLEANUP_FAILED %v", err)
		}
	}
	var fixtureIdle func() (bool, error)
	if runtime.GOOS == "windows" {
		fixtureIdle = previousJobIdle
	}
	// Recover first, then discard old diagnostic profiles/traces. Keep runtime,
	// settings, saved reports and the initialization stamps outside this path.
	if err := clearFixtureWorkspace(root, fixtureIdle); err != nil {
		release = false
		return err
	}
	if fixture {
		log.Print("CAPABILITY " + capabilityLocalFixture)
		defer func() {
			if !release {
				return
			}
			if err := clearFixtureWorkspace(root, fixtureIdle); err != nil {
				release = false
				runErr = errors.Join(runErr, fmt.Errorf("temporary fixture cleanup: %w", err))
				log.Print("FIXTURE_STORAGE_CLEANUP_FAILED")
			} else {
				log.Print("FIXTURE_STORAGE_CLEANED")
			}
		}()
	}
	log.Printf("PACKAGE %s base_bytes=%d mode=%s launcher=MKSign-legacy-compatibility", hash, baseBytes, mode)
	if fixture {
		_ = os.Remove(filepath.Join(root, "fixture-p12.pass"))
	}
	cache := filepath.Join(root, "payload")
	if _, e = os.Stat(cache); os.IsNotExist(e) {
		tmp, e := os.MkdirTemp(root, "extract-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(tmp)
		if e = extract(z, tmp); e != nil {
			return e
		}
		if e = os.Rename(tmp, cache); e != nil {
			return e
		}
	} else if e != nil {
		return e
	}
	if e = verify(z, cache); e != nil {
		return e
	}
	browser := filepath.Join(cache, "browser", "palemoon")
	jre := filepath.Join(cache, "java")
	java := filepath.Join(jre, "bin", "java")
	plugin := filepath.Join(jre, "lib", "amd64", "libnpjp2.so")
	if runtime.GOOS == "windows" {
		browser += ".exe"
		java += ".exe"
		plugin = filepath.Join(jre, "bin", "plugin2", "npjp2.dll")
		if _, e = os.Stat(plugin); os.IsNotExist(e) {
			plugin = filepath.Join(jre, "bin", "npjp2.dll")
		}
	}
	for _, p := range []string{browser, java, plugin} {
		if _, e = os.Stat(p); e != nil {
			return e
		}
	}
	if javaAcceptance {
		store, err := newSettingsStore(filepath.Join(filepath.Dir(diagnosticLogDir()), "settings-v1.json"))
		if err != nil {
			return fmt.Errorf("load settings: %w", err)
		}
		if store.get().DefaultNavigationScope == "full" {
			if hash != bootstrapPayload {
				return errors.New("unexpected full browsing payload")
			}
			clean, err := runFullBrowsing(root, browser, store)
			release = clean
			if err != nil && clean {
				return fullBrowsingFailure(store, err, previousJobIdle)
			}
			return err
		}
	}
	if livePage {
		if hash != bootstrapPayload {
			return errors.New("unexpected live page payload")
		}
		clean, err := runLivePageModeWithHealth(root, browser, jre, variant, javaAcceptance, z, health)
		release = clean
		if clean && err == errJavaControlPanel {
			// runLivePageModeWithHealth has returned; deferred registry restoration is complete.
			if e = verify(z, cache); e != nil {
				return e
			}
			clean, e = openBundledJavaControlPanel(jre)
			release = clean
			if e != nil {
				return e
			}
			return errJavaControlPanelRestart
		}
		return err
	}
	if pageProbe {
		if hash != bootstrapPayload {
			return errors.New("unexpected page probe payload")
		}
		clean, err := runPagePluginProbe(root, browser, jre)
		release = clean
		return err
	}
	if desktop {
		if hash != bootstrapPayload {
			return errors.New("unexpected desktop payload")
		}
		clean, err := runDesktop(root, browser, java, health, bootstrapAccepted(root, hash))
		release = clean
		return err
	}
	boot := fixtureExpirationDiagnostic(fixture)
	if boot && hash != bootstrapPayload {
		return errors.New("unexpected payload for Windows bootstrap diagnostic")
	}
	preflight := func() error {
		out, err := exec.Command(java, "-version").CombinedOutput()
		log.Printf("JAVA_PREFLIGHT %q", out)
		return err
	}
	if !boot {
		if e = preflight(); e != nil {
			return e
		}
	}
	log.Print("PLUGIN_PATH ", plugin)
	session := filepath.Join(root, mode)
	if e = os.MkdirAll(session, 0700); e != nil {
		return e
	}
	cleanup, e := privateDeployment(jre, session, fixture, diagnostics)
	if e != nil {
		return e
	}
	if fixtureExpirationDiagnostic(fixture) {
		log.Printf("FIXTURE_DEPLOYMENT java=%q config=%q properties=%q log_dir=%q %s=false locked=true effective=unverified",
			java, filepath.Join(jre, "lib", "deployment.config"), filepath.Join(session, "deployment.properties"), filepath.Join(session, "logs"), fixtureExpirationKey)
	}
	defer func() {
		if release {
			cleanup()
		}
	}()
	if !fixture {
		log.Print("UJP_BROWSER_KEYSTORE enabled=true scope=private-java")
	}
	if diagnostics {
		log.Printf("JAVA_DIAGNOSTICS enabled=true local_logs=%q; review/redact before sharing", filepath.Join(session, "logs"))
	}
	profile := filepath.Join(session, "profile")
	if e = os.MkdirAll(profile, 0700); e != nil {
		return e
	}
	prefs := `user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("browser.cache.disk.capacity", 32768);
user_pref("browser.cache.disk.smart_size.enabled", false);
user_pref("plugin.scan.plid.all", false);
user_pref("browser.sessionstore.resume_from_crash", false);
`
	if !fixture {
		if e = installAdapter(profile); e != nil {
			return e
		}
		prefs += `user_pref("extensions.autoDisableScopes", 14);
user_pref("extensions.enabledScopes", 5);
`
	}
	if runtime.GOOS == "windows" && fixture {
		prefs += restrictedPrefs(49173, true)
		if !timeoutTest {
			profiles, err := desktopInstitutions(root)
			if err != nil {
				return err
			}
			profile, err = fixtureShellProfile(session)
			if err != nil {
				return err
			}
			if err = installShell(profile); err != nil {
				return err
			}
			prefs += nativePrefs(fixtureOrigin, "", "Java fixture in progress; final gate not yet evaluated.", filepath.Join(root, "run.log"), profiles, true)
		}
	}
	if e = os.WriteFile(filepath.Join(profile, "user.js"), []byte(prefs), 0600); e != nil {
		return e
	}
	if fixture {
		l, e := net.Listen("tcp", "127.0.0.1:49173")
		if e != nil {
			return e
		}
		s := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != "127.0.0.1:49173" || (r.URL.IsAbs() && (r.URL.Scheme != "http" || r.URL.Host != r.Host)) {
				http.Error(w, "Local fixture only", 403)
				return
			}
			if timeoutTest {
				if r.Method == "GET" && r.URL.Path == "/applet" {
					fmt.Fprintln(w, "MKSign diagnostic: leave this window open for the 90-second deadline.")
					return
				}
				http.NotFound(w, r)
				return
			}
			fixtureHandlerWithVersion(w, r, fixturePolicy.pin)
		}), ReadHeaderTimeout: 5 * time.Second}
		defer s.Close()
		go s.Serve(l)
		target = fixtureOrigin + "/applet"
		if fixturePolicy.pin && !timeoutTest {
			target += "?private-version=1"
			log.Print("FIXTURE_EXACT_PRIVATE_VERSION_REQUEST 1.8.0_291")
		}
	}
	env := os.Environ()
	for k, v := range map[string]string{"JAVA_HOME": jre, "JRE_HOME": jre, "MOZ_PLUGIN_PATH": filepath.Dir(plugin), "PATH": filepath.Join(jre, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")} {
		env = envSet(env, k, v)
	}
	if boot {
		if e = preflight(); e != nil {
			return e
		}
		if guiConfirmed {
			log.Print("JAVA_INITIALIZATION_GUI_CONFIRMED")
		}
		if !bootstrapAccepted(root, hash) {
			clean, err := guidedBootstrap(jre, env, guiConfirmed)
			if err != nil {
				release = clean
				return err
			}
		} else {
			log.Print("JAVA_BOOTSTRAP already recorded; running full fixture gate")
		}
	}
	cmd := exec.Command(browser, "-no-remote", "-profile", profile, target)
	if fixture && !timeoutTest && runtime.GOOS == "windows" {
		store, remove, err := prepareFixtureTrust(jre, session)
		if err != nil {
			return fmt.Errorf("fixture private trust preparation: %w", err)
		}
		defer func() {
			if release {
				remove()
			}
		}()
		// Process-local JSSE only; no AIA, no deployment signer policy changes.
		env = envSet(env, "JAVA_TOOL_OPTIONS", `-Djavax.net.ssl.trustStore="`+store+`"`)
		log.Print("FIXTURE_TRUST_PREPARED r46-v1; plugin effectiveness not verified")
	}
	var catalogSession string
	catalogPluginPIDs, catalogChildPIDs := map[int]bool{}, map[int]bool{}
	if fixturePolicy.catalog {
		catalogSession, e = newCatalogAgentSession(session)
		if e != nil {
			return e
		}
		defer reportCatalogAgent(catalogSession, catalogPluginPIDs)
		env, e = setupCatalogAgent(env, jre, catalogSession)
		if e != nil {
			return e
		}
		log.Printf("CATALOG_AGENT_ENV_CONFIGURED launcher_pid=%d evidence=%q", os.Getpid(), filepath.Join(catalogSession, "catalog-events.txt"))
	}
	cmd.Env = env
	cmd.Dir = filepath.Dir(browser)
	if fixture {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	var job fixtureJob
	started := time.Now()
	if fixture && runtime.GOOS == "windows" {
		job, e = startWindowsFixture(cmd)
	} else {
		e = cmd.Start()
	}
	if e != nil {
		return e
	}
	if job != nil {
		defer job.close()
	}
	log.Printf("BROWSER_PID %d LAUNCHER_PID %d", cmd.Process.Pid, os.Getpid())
	done := make(chan error, 1)
	if job != nil {
		exited := make(chan error, 1)
		go func() { exited <- cmd.Wait() }()
		go func() { done <- superviseFixture(started, exited, job, 90*time.Second, 2*time.Second) }()
	} else {
		go func() { done <- cmd.Wait() }()
	}
	peak := int64(0)
	peakDisk := baseBytes
	samples := 0
	missing := false
	diskMissing := false
	seen := map[int]bool{}
	observed := map[string]bool{}
	evidenceRoot := cache
	if resolved, err := filepath.EvalSymlinks(cache); err == nil {
		evidenceRoot = resolved
	}
	sample := func() int {
		list, err := snapshot()
		if err != nil {
			missing = true
			return -1
		}
		if catalogSession != "" {
			observeCatalogProcesses(list, cmd.Process.Pid, filepath.Dir(browser), jre, catalogPluginPIDs, catalogChildPIDs)
		}
		rss, active, unknown, modules := measure(list, os.Getpid(), evidenceRoot, seen)
		if unknown {
			missing = true
		}
		if rss > peak {
			peak = rss
		}
		for _, m := range modules {
			if !observed[m] {
				log.Print("PROCESS_EVIDENCE ", m)
				observed[m] = true
			}
		}
		d, err := treeSize(root)
		if err != nil {
			diskMissing = true
		} else if d+pkg > peakDisk {
			peakDisk = d + pkg
		}
		samples++
		return active
	}
	sample()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	waiting := true
	for waiting {
		select {
		case e = <-done:
			waiting = false
		case <-ticker.C:
			sample()
		}
	}
	log.Printf("BROWSER_EXIT %v", e)
	if errors.Is(e, errFixtureTimeout) {
		// Only the OS job defines ownership for termination, not names or PIDs
		// inferred by the resource monitor.
		until := time.Now().Add(5 * time.Second)
		for {
			empty, err := job.empty()
			if err == nil && empty {
				log.Print("FIXTURE_TIMEOUT_CLEANUP owned_children=0")
				return e
			}
			if err != nil || !time.Now().Before(until) {
				release = false
				return errors.Join(e, fmt.Errorf("owned fixture cleanup unconfirmed: %v", err))
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	for i := 0; i < 15; i++ {
		if sample() == 0 {
			break
		}
		time.Sleep(time.Second)
	}
	remaining := sample()
	log.Printf("RESOURCE samples=%d peak_tree_rss_bytes=%d peak_package_plus_data_bytes=%d incomplete=%v remaining_children=%d", samples, peak, peakDisk, missing || diskMissing, remaining)
	if fixtureExpirationDiagnostic(fixture) {
		dir := filepath.Join(session, "logs")
		count := 0
		err := filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
			if err == nil && entry.Type().IsRegular() {
				count++
			}
			return err
		})
		log.Printf("FIXTURE_JAVA_LOGS dir=%q file_count=%d count_complete=%v error=%v", dir, count, err == nil, err)
	}
	if err := confirmFixtureCleanup(job, remaining); err != nil {
		release = false
		return err
	}
	if job != nil {
		log.Printf("FIXTURE_JOB_DRAINED sampler_remaining=%d", remaining)
	}
	if fixturePolicy.gui && (diskMissing || peakDisk > limit) {
		log.Printf("FIXTURE_STORAGE_BENCHMARK_WARNING peak_package_plus_data_bytes=%d benchmark_bytes=%d incomplete=%v", peakDisk, limit, diskMissing)
	}
	resourceErr := fixtureResourceError(missing || (!fixturePolicy.gui && diskMissing), peak, peakDisk, limit, fixturePolicy.gui)
	runtimeErr := fixtureRuntimeError(observed)
	if resourceErr != nil {
		log.Print("FIXTURE_RESOURCE_GATE_FAILED")
	}
	if runtimeErr != nil {
		log.Print("FIXTURE_RUNTIME_GATE_FAILED")
	}
	if err := errors.Join(resourceErr, runtimeErr); err != nil {
		return err
	}
	if e != nil {
		return e
	}
	if timeoutTest {
		return errors.New("timeout test closed before deadline; no fixture pass")
	}
	if fixture {
		results.Lock()
		ping, bridge := results.ping, results.bridge
		privateVersion, otherVersion := results.privateVersion, results.otherVersion
		results.Unlock()
		pluginOK := observed["npjp2.dll private=true"] || observed["libnpjp2.so private=true"]
		jvmOK := observed["jvm.dll private=true"] || observed["libjvm.so private=true"]
		log.Printf("FIXTURE_GATE java_call=%v liveconnect=%v private_plugin=%v private_jvm=%v", ping, bridge, pluginOK, jvmOK)
		if !ping || !bridge || !pluginOK || !jvmOK {
			return errors.New("fixture compatibility gate failed")
		}
		if fixturePolicy.gui && (!privateVersion || otherVersion) {
			return errors.New("GUI fixture did not verify exact Java 8u291 x86 applet version")
		}
		if fixturePolicy.catalog {
			if e = verifyCatalogAgent(catalogSession, catalogPluginPIDs); e != nil {
				return e
			}
			if len(catalogChildPIDs) == 0 {
				return errors.New("catalog agent: private child JVM not observed")
			}
			if !fixturePolicy.gui {
				log.Print("CATALOG_AGENT_FIXTURE_PASS (experimental; ordinary fixture marker not written)")
				return nil
			}
			log.Print("GUI_FIXTURE_PRIVATE_CATALOG_VERIFIED")
		}
		if e = os.WriteFile(filepath.Join(root, "fixture-p12.pass"), []byte(hash+"\n"), 0600); e != nil {
			return e
		}
		if boot {
			if e = recordBootstrap(root, hash); e != nil {
				_ = os.Remove(filepath.Join(root, "fixture-p12.pass"))
				return e
			}
		}
		log.Print("FIXTURE_PASS")
	}
	return nil
}
func main() {
	mode := flag.String("mode", "java-acceptance", "desktop, fixture, fixture-timeout, live-page-probe, live-page, java-acceptance (private compatibility testing; elevation is logged); live-java is gated")
	diagnostics := flag.Bool("diagnostics", false, "reserved; live diagnostics disabled")
	noErrorDialog := flag.Bool("no-error-dialog", false, "disable native failure dialog for scripted diagnostics")
	flag.BoolVar(&fixturePrivateVersion, "fixture-private-version", false, "request exact Java 8u291 in the local fixture only")
	flag.BoolVar(&fixturePrivateCatalogAgent, "fixture-private-catalog-agent", false, "instrument catalog selection in the localhost Windows fixture only")
	flag.StringVar(&javaExpirationProbe, "java-expiration-probe", "", "explicit non-production Java expiration comparison: control or private (no signing)")
	flag.Parse()
	if javaExpirationProbe != "" && (*mode != "java-acceptance" || runtime.GOOS != "windows" || !validJavaExpirationProbe(javaExpirationProbe)) {
		fmt.Fprintln(os.Stderr, "expiration probe requires Windows -mode=java-acceptance and control or private")
		os.Exit(2)
	}
	if fixturePrivateCatalogAgent && (*mode != "fixture" || runtime.GOOS != "windows") {
		fmt.Fprintln(os.Stderr, "catalog agent requires Windows -mode=fixture")
		os.Exit(2)
	}
	if fixturePrivateVersion && *mode != "fixture" {
		fmt.Fprintln(os.Stderr, "-fixture-private-version requires -mode=fixture")
		os.Exit(2)
	}
	e := run(*mode, *diagnostics, "")
	for e == errDesktopDiagnostic || e == errJavaControlPanelRestart {
		if e == errJavaControlPanelRestart {
			e = run(*mode, false, "")
			continue
		}
		results.Lock()
		results.ping, results.bridge = false, false
		results.privateVersion, results.otherVersion = false, false
		results.Unlock()
		// Only the successful, authenticated institutional GUI diagnostic transition
		// carries its existing confirmation into this one fixture invocation.
		guiConfirmed := *mode == "java-acceptance"
		f := runWithFixtureAuthorization("fixture", false, "", guiConfirmed)
		health := "pass"
		if f != nil {
			fmt.Fprintln(os.Stderr, "RUN_FAILURE", f)
			health = "fail"
		}
		if !*noErrorDialog {
			showFixtureResult(f)
		}
		e = run(*mode, false, health)
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, "RUN_FAILURE", e)
		if *mode == "java-acceptance" && !*noErrorDialog {
			showStartupFailure(e)
		}
		os.Exit(1)
	}
}
