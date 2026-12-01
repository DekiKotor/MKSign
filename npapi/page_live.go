package main

import (
	"archive/zip"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func pageProxyPolicy(port int) (string, error) {
	return pageProxyPolicyMode(port, false)
}
func pageProxyPolicyMode(port int, javaAcceptance bool) (string, error) {
	if port < 1 || port > 65535 {
		return "", errors.New("invalid proxy port")
	}
	return strings.ReplaceAll(restrictedPrefs(port, javaAcceptance), "user_pref(", "lockPref(") + `lockPref("network.proxy.share_proxy_settings", false);
lockPref("network.proxy.socks", "");
lockPref("network.proxy.autoconfig_url", "");
lockPref("dom.disable_open_during_load", true);
lockPref("browser.link.open_newwindow", 2);
lockPref("network.protocol-handler.external-default", false);
lockPref("network.protocol-handler.expose-all", false);
lockPref("network.protocol-handler.expose.http", true);
lockPref("network.protocol-handler.expose.https", true);
lockPref("network.protocol-handler.expose.javascript", true);
lockPref("network.protocol-handler.expose.about", true);
lockPref("network.protocol-handler.external.http", false);
lockPref("network.protocol-handler.external.https", false);
lockPref("network.protocol-handler.external.javascript", false);
lockPref("network.protocol-handler.external.about", false);
`, nil
}

type PageStartupEvidence struct {
	ChromeInitialized, PluginPolicyVerified, ProxyPolicyVerified, NavigationPolicyVerified, TrustedAttestation bool
}

func (e PageStartupEvidence) Ready() bool {
	return e.ChromeInitialized && e.PluginPolicyVerified && e.ProxyPolicyVerified && e.NavigationPolicyVerified && e.TrustedAttestation
}
func acceptPagePolicy(w http.ResponseWriter, r *http.Request, key string, armed *atomic.Bool) {
	log.Print("PAGE_ATTESTATION_RECEIVED")
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if r.ParseForm() != nil {
		log.Print("PAGE_ATTESTATION_REJECTED malformed")
		http.Error(w, "malformed", 400)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("nonce")), []byte(key)) != 1 || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "null" {
		log.Print("PAGE_ATTESTATION_REJECTED authentication/origin")
		http.Error(w, "policy refused", 403)
		return
	}
	e := PageStartupEvidence{r.PostForm.Get("chrome") == "true", r.PostForm.Get("plugin") == "true", r.PostForm.Get("proxy") == "true", r.PostForm.Get("navigation") == "true", true}
	log.Printf("PAGE_CHROME_INITIALIZED=%v PAGE_PLUGIN_POLICY_CHECK=%v PAGE_PROXY_POLICY_CHECK=%v PAGE_NAVIGATION_POLICY_CHECK=%v", e.ChromeInitialized, e.PluginPolicyVerified, e.ProxyPolicyVerified, e.NavigationPolicyVerified)
	if !e.Ready() {
		http.Error(w, "incomplete policy evidence", 422)
		return
	}
	log.Print("PAGE_ATTESTATION_ACCEPTED")
	log.Print("LIVE_PAGE_POLICY_LOCKED=true")
	armed.Store(true)
	log.Print("PAGE_TUNNEL_ENABLED")
	w.WriteHeader(204)
}
func guardedPageTunnel(armed *atomic.Bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !armed.Load() {
			http.Error(w, "policy not verified", 403)
			return
		}
		next(w, r)
	}
}

var browserExitDiagnostic = "disabled"

func runLivePage(root, browser, jre, variant string) (clean bool, err error) {
	return runLivePageMode(root, browser, jre, variant, false, nil)
}
func runLivePageMode(root, browser, jre, variant string, javaAcceptance bool, payload *zip.Reader) (clean bool, err error) {
	return runLivePageModeWithHealth(root, browser, jre, variant, javaAcceptance, payload, "")
}
func runLivePageModeWithHealth(root, browser, jre, variant string, javaAcceptance bool, payload *zip.Reader, health string) (clean bool, err error) {
	if javaAcceptance && variant != "" {
		return true, errors.New("Java acceptance cannot use diagnostic variants")
	}
	if _, e := os.Lstat(filepath.Join(jre, "lib", "deployment.config")); !os.IsNotExist(e) {
		return true, errors.New("live page refuses preexisting deployment.config")
	}
	profiles, e := desktopInstitutions("")
	if e != nil {
		return true, e
	}
	dir, e := os.MkdirTemp(root, "live-page-")
	if e != nil {
		return true, e
	}
	clean = true
	defer func() {
		if clean {
			if removeErr := removeLivePageWorkspace(root, dir); removeErr != nil {
				log.Printf("PAGE_SESSION_STORAGE_CLEANUP_FAILED %v", removeErr)
			}
		}
	}()
	canonicalBrowser := browser
	browser, e = stagePageBrowserMode(dir, browser, javaAcceptance)
	if e != nil {
		return true, e
	}
	profile := filepath.Join(dir, "profile")
	if e = installShell(profile); e != nil {
		return true, e
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return true, e
	}
	defer l.Close()
	host := l.Addr().String()
	port := l.Addr().(*net.TCPAddr).Port
	policy, e := pageProxyPolicyMode(port, javaAcceptance)
	if variant == "A" || variant == "B" {
		policy = ""
	}
	if e != nil {
		return true, e
	}
	cfg := filepath.Join(filepath.Dir(browser), "mksign-page.cfg")
	f, e := os.OpenFile(cfg, os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return true, e
	}
	// Existing plugin locks remain authoritative; avoid redefining them.
	for _, line := range strings.Split(policy, "\n") {
		if !strings.HasPrefix(line, `lockPref("plugin.scan.plid.all"`) {
			if _, e = f.WriteString(line + "\n"); e != nil {
				f.Close()
				return true, e
			}
		}
	}
	// Bind the diagnostic selector to launcher-owned AutoConfig. A live
	// profile locks it empty, so profile preferences cannot opt into R1.
	selector := variant
	if variant == "input" {
		selector = ""
	}
	if _, e = fmt.Fprintf(f, "lockPref(\"extensions.mksign.native.exitprobe\", %q);\n", selector); e != nil {
		f.Close()
		return true, e
	}
	if _, e = fmt.Fprintf(f, "lockPref(\"extensions.mksign.native.inputfixture\", \"%t\");\n", variant == "input"); e != nil {
		f.Close()
		return true, e
	}
	if _, e = fmt.Fprintf(f, "lockPref(\"extensions.mksign.native.javaacceptance\", %q);\n", strconv.FormatBool(javaAcceptance)); e != nil {
		f.Close()
		return true, e
	}
	if e = f.Close(); e != nil {
		return true, e
	}
	log.Print("PAGE_AUTOCONFIG_STAGED")
	var nonce [24]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return true, e
	}
	key := hex.EncodeToString(nonce[:])
	status := "Page-only development mode; Java disabled."
	if javaAcceptance {
		status = "Legacy Java acceptance only; signer trust and OS containment not established."
	}
	var bridge *completionBridge
	custom := []customJavaSite{}
	if variant == "" {
		store, err := newSettingsStore(filepath.Join(filepath.Dir(diagnosticLogDir()), "settings-v1.json"))
		if err != nil {
			return true, fmt.Errorf("load settings: %w", err)
		}
		if health == "" {
			health = "not-run"
		}
		bridge = &completionBridge{general: &generalBrowser{source: canonicalBrowser, work: dir, root: root, host: host}, host: host, key: key, root: root, jre: jre, health: health, payload: payload, settings: store, runtimeVerified: payload != nil, connectivity: map[string]string{}, fixtureRequested: make(chan struct{}, 1), busy: make(chan struct{}, 1)}
		if javaAcceptance {
			custom = customJavaSites(store.get())
			bridge.controlPanelRequested = make(chan struct{}, 1)
		}
		bridge.general.onShow = bridge.showGeneral
		bridge.general.onExit = bridge.generalExited
	}
	customJSON, e := json.Marshal(custom)
	if e != nil {
		return true, e
	}
	cfgFile, e := os.OpenFile(cfg, os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return true, e
	}
	_, e = fmt.Fprintf(cfgFile, "lockPref(\"extensions.mksign.native.customJavaSites\",%q);\n", string(customJSON))
	if e = errors.Join(e, cfgFile.Close()); e != nil {
		return true, e
	}
	prefs := nativePrefs("http://"+host, key, status, filepath.Join(root, "run.log"), profiles, false) + `user_pref("extensions.mksign.native.livepage","true");`
	if bridge != nil {
		value, _ := json.Marshal(bridge.settings.get())
		prefs += fmt.Sprintf("\nuser_pref(\"extensions.mksign.native.completion\",%q);\n", string(value))
		prefs += fmt.Sprintf("user_pref(\"extensions.mksign.native.health\",%q);\n", health)
	}
	if variant == "" || variant == "input" {
		issuer, err := nssIssuerPref()
		if err != nil {
			return true, err
		}
		prefs += fmt.Sprintf("\nuser_pref(\"extensions.mksign.native.issuer\",%q);\n", issuer)
	}
	if variant != "" && variant != "input" {
		prefs += fmt.Sprintf("\nuser_pref(\"extensions.mksign.native.exitprobe\",%q);\n", variant)
		if variant == "A" || variant == "B" {
			prefs += restrictedPrefs(port, false)
		}
	}
	if e = os.WriteFile(filepath.Join(profile, "user.js"), []byte(prefs), 0600); e != nil {
		return true, e
	}
	var armed atomic.Bool
	ready := make(chan struct{})
	var signal sync.Once
	var reportCount atomic.Uint32
	tunnel := guardedPageTunnel(&armed, func(w http.ResponseWriter, r *http.Request) { pageTunnelForSites(w, r, custom) })
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "CONNECT" {
			if variant != "" {
				http.Error(w, "diagnostic external traffic denied", 403)
				return
			}
			tunnel(w, r)
			return
		}
		if r.Host != host || (r.URL.IsAbs() && (r.URL.Host != host || r.URL.Scheme != "http")) {
			http.Error(w, "local control only", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		if variant == "input" && serveNativeInput(w, r) {
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if javaAcceptance {
				fmt.Fprint(w, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>MKSign - Institutions</title>
</head>
<body>
<h2>MKSign</h2>
<p><strong>Development build &mdash; RC20-dev3</strong></p>

<h3>First use / Прва употреба</h3>
<p><strong>Before using a Java website for the first time on this Windows account, click Initialize Java in the MKSign toolbar.</strong>
The current session closes and the local Java and LiveConnect test opens. Confirm the action, close the bundled Java Control Panel normally if it opens, respond to recognized native Java prompts, and let the test finish. No console input is needed. MKSign then reopens. Normally this is needed only once; repeat manually if Java stops working. If you already initialized Java, you may skip this step.</p>
<p><strong>Пред првата употреба на Java веб-страница на оваа Windows сметка, кликнете Иницијализирај Java во лентата на MKSign.</strong>
Потврдете ја постапката, затворете го Java Control Panel без промени ако се отвори и почекајте да заврши локалниот тест. Не е потребен внес во конзолата. MKSign повторно се отвора. Обично ова е потребно само еднаш; повторете рачно ако Java не работи. Ако веќе ја иницијализиравте Java, прескокнете го овој чекор.</p>
<p>Choose an institution from the MKSign toolbar.
For ordinary websites, enable Full Browsing in Settings
and use the separate Full Browsing window.</p>

<hr>

<h3>About MKSign</h3>
<p>MKSign is an independent desktop application designed
to provide compatibility with institutional electronic
signing services and hardware-based digital certificates
without requiring a separate system-wide legacy Java
or browser installation.</p>

<p>UJP document signing has been successfully tested
with KIBSTrust certificates on Windows 10 and Windows 11
using the RC18 baseline.</p>

<h3>Development build &mdash; provided as is</h3>
<p>This software is under development and is provided
as is, without warranty of any kind. It is not an
official institutional application and has not been
approved for production use.</p>

<hr>

<p><small>Legacy Java compatibility; signing security
is unverified. The institutional signer is expired;
OS network isolation is not established.
Native Java warnings remain enabled.</small></p>

</body>
</html>`)
			} else {
				fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>MKSign page-only</title><p>PAGE-ONLY — JAVA DISABLED. Choose a UJP shortcut. Do not sign in.</p>`)
			}
			return
		}
		if variant != "" && r.Method == "POST" && r.URL.Path == "/lifecycle" {
			r.Body = http.MaxBytesReader(w, r.Body, 512)
			if r.ParseForm() != nil || subtle.ConstantTimeCompare([]byte(r.PostForm.Get("nonce")), []byte(key)) != 1 {
				http.Error(w, "denied", 403)
				return
			}
			event := r.PostForm.Get("event")
			switch event {
			case "initialized", "quit-application-requested", "quit-application-granted", "quit-application", "profile-before-change", "domwindowclosed", "secondary-window-close", "chrome-exception", "policy-verified", "policy-callback-exception", "policy-denied-resource", "java-disabled", "java-check-failed":
				log.Printf("PAGE_EXIT_DIAG variant=%s event=%s", variant, event)
				if event == "initialized" && variant != "R3" {
					signal.Do(func() { close(ready) })
				}
			default:
				http.Error(w, "invalid event", 400)
				return
			}
			w.WriteHeader(204)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/navigation" {
			r.Body = http.MaxBytesReader(w, r.Body, 512)
			if r.ParseForm() != nil || subtle.ConstantTimeCompare([]byte(r.PostForm.Get("nonce")), []byte(key)) != 1 {
				http.Error(w, "denied", 403)
				return
			}
			id := r.PostForm.Get("id")
			known := id == "ujp-etax" || id == "ujp-eservices"
			for _, site := range custom {
				if site.ID == id {
					known = true
					break
				}
			}
			if !known {
				http.Error(w, "invalid institution", 400)
				return
			}
			switch r.PostForm.Get("event") {
			case "clicked":
				log.Printf("PAGE_SHORTCUT_CLICKED institution=%s", id)
			case "requested":
				log.Printf("PAGE_NAVIGATION_REQUESTED institution=%s", id)
			case "dispatched":
				log.Printf("PAGE_NAVIGATION_DISPATCHED institution=%s", id)
			case "document-start", "document-location", "document-stop", "document-error", "http-status", "tls-error":
				code, err := strconv.ParseUint(r.PostForm.Get("code"), 10, 32)
				if err != nil {
					http.Error(w, "invalid event code", 400)
					return
				}
				event := strings.ToUpper(strings.ReplaceAll(r.PostForm.Get("event"), "-", "_"))
				log.Printf("PAGE_%s institution=%s code=%d hex=0x%08x", event, id, code, code)
			case "not-ready", "denied", "failed":
				log.Printf("PAGE_NAVIGATION_FAILED institution=%s reason=%s", id, r.PostForm.Get("event"))
			default:
				http.Error(w, "invalid event", 400)
				return
			}
			w.WriteHeader(204)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/policy-report" {
			if !armed.Load() || reportCount.Add(1) > 128 {
				http.Error(w, "denied", 403)
				return
			}
			acceptPolicyReport(w, r, key)
			return
		}
		if bridge != nil && r.URL.Path == "/general/event" {
			if !armed.Load() {
				http.Error(w, "policy not verified", 403)
				return
			}
			bridge.general.navigationEvent(w, r)
			return
		}
		if bridge != nil && r.URL.Path == "/general/window" {
			if !armed.Load() {
				http.Error(w, "policy not verified", 403)
				return
			}
			bridge.generalWindow(w, r)
			return
		}
		if bridge != nil && r.URL.Path == "/general/attest" {
			bridge.general.attest(w, r)
			return
		}
		if bridge != nil && strings.HasPrefix(r.URL.Path, "/native/") {
			if !armed.Load() {
				http.Error(w, "policy not verified", 403)
				return
			}
			bridge.handle(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/policy" {
			if javaAcceptance && r.Header.Get("X-MKSign-Policy-Mode") != "java-acceptance" {
				http.Error(w, "incorrect acceptance mode", 403)
				return
			}
			if !javaAcceptance && r.Header.Get("X-MKSign-Policy-Mode") == "java-acceptance" {
				http.Error(w, "incorrect page mode", 403)
				return
			}
			acceptPagePolicy(w, r, key, &armed)
			if armed.Load() && javaAcceptance {
				log.Print("JAVA_ACCEPTANCE_BROWSER_POLICY_LOCKED=true LIVE_JAVA_APPROVED=false")
			}
			if armed.Load() {
				signal.Do(func() { close(ready) })
			}
			return
		}
		http.NotFound(w, r)
	})}
	defer func() { armed.Store(false); _ = srv.Close(); log.Print("PAGE_TUNNEL_CLOSED") }()
	go srv.Serve(l)
	cmd := exec.Command(browser, "-no-remote", "-profile", profile, "http://"+host+"/")
	cmd.Dir = filepath.Dir(browser)
	for _, v := range pageProbeEnvironment(os.Environ()) {
		k, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(k) {
		case "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "FTP_PROXY":
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	var catalog *institutionalCatalog
	if javaAcceptance {
		optedIn := bridge != nil && bridge.settings.get().LegacyJavaCompatibility
		arm := javaSessionExpirationArm(javaExpirationProbe, optedIn)
		cmd.Env, e = javaAcceptanceEnvironment(dir, payload, cmd.Env, arm, custom...)
		if e != nil {
			return true, e
		}
		cmd.Env, catalog, e = prepareInstitutionalCatalog(cmd.Env, dir)
		if e != nil {
			return true, e
		}
		log.Printf("CATALOG_AGENT_ENV_CONFIGURED launcher_pid=%d evidence=%q", os.Getpid(), filepath.Join(catalog.session, "catalog-events.txt"))
		restore, registryErr := stageNativeJavaRegistry(root)
		if registryErr != nil {
			return true, registryErr
		}
		defer func() {
			if !clean {
				log.Print("JAVA_NATIVE_REGISTRY_RESTORE_DEFERRED owned_job_unconfirmed")
				return
			}
			reportNativeExpirationState(dir)
			if restoreErr := restore(); restoreErr != nil {
				clean = false
				err = errors.Join(err, restoreErr)
				log.Printf("JAVA_NATIVE_REGISTRY_RESTORE_FAILED %v", restoreErr)
			} else {
				log.Print("JAVA_NATIVE_REGISTRY_RESTORED")
			}
		}()
		log.Print("JAVA_NATIVE_REGISTRY_PREPARED snapshot_only=true native_decisions_preserved=true")
		f, openErr := os.OpenFile(cfg, os.O_APPEND|os.O_WRONLY, 0600)
		if openErr != nil {
			return true, openErr
		}
		_, writeErr := fmt.Fprintf(f, "lockPref(\"extensions.mksign.native.javaInitialized\",%q);\n", strconv.FormatBool(localJavaFixtureRecorded(root)))
		if writeErr = errors.Join(writeErr, f.Close()); writeErr != nil {
			return true, writeErr
		}
		if notice := nativeJavaInitializationNotice(root); notice != "" {
			log.Printf("JAVA_INITIALIZATION_NOTICE reason=%s", notice)
			f, openErr := os.OpenFile(cfg, os.O_APPEND|os.O_WRONLY, 0600)
			if openErr != nil {
				return true, openErr
			}
			_, writeErr := fmt.Fprintf(f, "lockPref(\"extensions.mksign.native.javaInitNotice\",%q);\n", notice)
			if writeErr = errors.Join(writeErr, f.Close()); writeErr != nil {
				return true, writeErr
			}
		}

	}
	diagnostics := &pageBrowserDiagnostics{}
	cmd.Stdout, cmd.Stderr = diagnostics, diagnostics
	job, e := startWindowsFixture(cmd)
	if e != nil {
		return true, e
	}
	if bridge != nil {
		bridge.mu.Lock()
		bridge.institutionJob = job
		bridge.mu.Unlock()
		defer bridge.general.close()
	}
	reason := "browser-exit"
	defer func() {
		if bridge != nil {
			bridge.mu.Lock()
			bridge.institutionJob = nil
			job.close()
			bridge.mu.Unlock()
		} else {
			job.close()
		}
		log.Printf("PAGE_JOB_CLOSE_REASON=%s", reason)
	}()
	var javaConflict atomic.Bool
	finishMonitor := func() {}
	if javaAcceptance {
		stop := make(chan struct{})
		stopped := make(chan struct{})
		catalog.browserPID = cmd.Process.Pid
		go monitorJavaAcceptance(cmd.Process.Pid, filepath.Join(dir, "java"), catalog, stop, stopped, func() { javaConflict.Store(true); _ = job.force() })
		var once sync.Once
		finishMonitor = func() {
			once.Do(func() {
				close(stop)
				<-stopped
				if _, statErr := os.Stat(filepath.Join(catalog.session, "catalog-events.txt")); statErr == nil || len(catalog.plugins) > 0 {
					reportCatalogAgent(catalog.session, catalog.plugins)
				}
			})
		}
		defer finishMonitor()
	}
	log.Printf("PAGE_BROWSER_STARTED pid=%d variant=%s", cmd.Process.Pid, variant)
	exited := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		log.Printf("PAGE_BROWSER_EXIT result=%v PAGE_BROWSER_EXIT_CODE=%d", err, cmd.ProcessState.ExitCode())
		exited <- err
	}()
	sessionDone := make(chan struct{})
	var diagnosticExit atomic.Bool
	var controlPanelExit atomic.Bool
	var watcherDone = make(chan struct{})
	controlWatcherDone := make(chan struct{})
	if bridge != nil {
		go func() {
			defer close(watcherDone)
			watchFixtureRequest(bridge.fixtureRequested, sessionDone, job, diagnosticExit.Store)
		}()
	} else {
		close(watcherDone)
	}
	if bridge != nil && bridge.controlPanelRequested != nil {
		go func() {
			defer close(controlWatcherDone)
			watchFixtureRequest(bridge.controlPanelRequested, sessionDone, job, controlPanelExit.Store)
		}()
	} else {
		close(controlWatcherDone)
	}
	e = waitLivePage(ready, exited, 30*time.Second, func() {
		log.Print("PAGE_SESSION_READY")
		log.Print("PAGE_SESSION_WAITING: awaiting browser exit")
		if variant != "" && variant != "input" {
			go func() {
				select {
				case <-sessionDone:
				case <-time.After(20 * time.Second):
					log.Print("PAGE_EXIT_DIAG launcher_normal_close_after_20s")
					job.graceful()
					select {
					case <-sessionDone:
					case <-time.After(5 * time.Second):
						log.Print("PAGE_EXIT_DIAG launcher_forced_cleanup")
						_ = job.force()
					}
				}
			}()
		}
	}, func() {
		job.graceful()
		select {
		case <-exited:
		case <-time.After(2 * time.Second):
			_ = job.force()
		}
	})
	close(sessionDone)
	<-watcherDone
	<-controlWatcherDone
	if errors.Is(e, errPageStartupTimeout) {
		reason = "startup-timeout"
	} else if !armed.Load() {
		reason = "browser-exit-before-attestation"
	} else if e != nil {
		reason = "browser-nonzero-exit"
	} else {
		reason = "browser-closed"
	}
	log.Printf("PAGE_SESSION_CANCEL_REASON=%s", reason)
	log.Printf("PAGE_BROWSER_DIAGNOSTICS bytes=%d bounded_summary=%q", diagnostics.size(), diagnostics.summary())
	for _, d := range []string{"minidumps", "crashes"} {
		if entries, err := os.ReadDir(filepath.Join(profile, d)); err == nil {
			log.Printf("PAGE_PRIVATE_CRASH_DIR name=%s entries=%d", d, len(entries))
		}
	}
	until := time.Now().Add(5 * time.Second)
drain:
	for {
		idle, q := job.empty()
		if q == nil && idle {
			break
		}
		if q != nil || time.Now().After(until) {
			_ = job.force()
			for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
				if empty, checkErr := job.empty(); checkErr == nil && empty {
					log.Print("PAGE_SESSION_CLEANUP forced_job_drained=true")
					break drain
				}
			}
			log.Print("PAGE_SESSION_CLEANUP owned_job_drained=false")
			return false, errors.Join(e, errors.New("live page job cleanup unconfirmed"))
		}
		time.Sleep(50 * time.Millisecond)
	}
	log.Print("PAGE_SESSION_CLEANUP owned_job_drained=true")
	finishMonitor()
	if javaAcceptance {
		verified, catalogErr := catalog.result()
		if javaConflict.Load() || catalogErr != nil {
			e = errors.Join(e, catalogErr, errors.New("MKSign Java runtime or catalog evidence rejected; see local session log"))
		} else if verified {
			log.Print("JAVA_ACCEPTANCE_CATALOG_SELECTION_OBSERVED private_child=true signing_unverified=true")
		} else {
			log.Print("JAVA_ACCEPTANCE_CATALOG_NOT_VERIFIED no_private_child_observed=true")
		}
	}
	if !armed.Load() && (variant == "" || variant == "R3" || variant == "input") {
		return true, errors.Join(e, errors.New("PAGE_STARTUP_INCOMPLETE: CONNECT never armed; check authenticated policy stages and browser console"))
	}
	log.Printf("PAGE_SESSION_COMPLETE success=%v", e == nil)
	if e == nil && controlPanelExit.Load() {
		return true, errJavaControlPanel
	}
	if e == nil && diagnosticExit.Load() {
		return true, errDesktopDiagnostic
	}
	return true, e
}
