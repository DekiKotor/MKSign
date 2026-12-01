package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func makeZip(t *testing.T, names []string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range names {
		w, e := z.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		w.Write([]byte("data"))
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestNames(t *testing.T) {
	for _, n := range []string{"browser/../a", "/browser/a", "java/C:x", "java//a", "java/a.", "java/a\\b", "other/a"} {
		if safeName(n) {
			t.Fatal(n)
		}
	}
	if !safeName("java/bin/java") {
		t.Fatal("valid name rejected")
	}
}
func TestPayloadAndCache(t *testing.T) {
	b := makeZip(t, []string{"browser/a", "java/b"})
	var all bytes.Buffer
	all.WriteString("stub")
	all.Write(b)
	all.WriteString(magic)
	binary.Write(&all, binary.LittleEndian, uint64(len(b)))
	h := sha256.Sum256(b)
	all.Write(h[:])
	p := filepath.Join(t.TempDir(), "package")
	os.WriteFile(p, all.Bytes(), 0600)
	f, z, _, size, e := payload(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, e = validate(z, size); e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	if e = extract(z, root); e != nil {
		t.Fatal(e)
	}
	if e = verify(z, root); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(root, "java", "b"), []byte("evil"), 0600)
	if verify(z, root) == nil {
		t.Fatal("tamper accepted")
	}
}
func TestBudgetAndCollision(t *testing.T) {
	b := makeZip(t, []string{"browser/a", "browser/A"})
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = validate(z, 0); e == nil {
		t.Fatal("collision accepted")
	}
	if _, e = validate(z, limit); e == nil {
		t.Fatal("budget accepted")
	}
}
func TestFixture(t *testing.T) {
	for _, p := range []string{"applet", "object"} {
		r := httptest.NewRequest("GET", fixtureOrigin+"/"+p, nil)
		w := httptest.NewRecorder()
		fixtureHandler(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "<"+p) {
			t.Fatal(p, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "http://evil/", nil)
	w := httptest.NewRecorder()
	fixtureHandler(w, r)
	if w.Code != 400 {
		t.Fatal("wrong host accepted")
	}
}
func TestFixtureExactVersionAcrossNavigation(t *testing.T) {
	old := fixturePrivateVersion
	defer func() { fixturePrivateVersion = old }()
	for _, pin := range []bool{false, true} {
		fixturePrivateVersion = pin
		for _, path := range []string{"/", "/applet", "/object"} {
			r := httptest.NewRequest("GET", fixtureOrigin+path, nil)
			w := httptest.NewRecorder()
			fixtureHandler(w, r)
			if w.Code != 200 || strings.Contains(w.Body.String(), `<param name="java_version" value="1.8.0_291">`) != pin {
				t.Fatalf("pin=%t path=%s code=%d: incorrect version markup", pin, path, w.Code)
			}
		}
	}
}

func TestFixtureCloseNotice(t *testing.T) {
	for _, path := range []string{"/applet", "/object"} {
		w := httptest.NewRecorder()
		fixtureHandlerWithVersion(w, httptest.NewRequest("GET", fixtureOrigin+path, nil), true)
		body := w.Body.String()
		for _, want := range []string{"close this window to return to normal MKSign operation", "затворете го овој прозорец", `<param name="java_version" value="1.8.0_291">`} {
			if !strings.Contains(body, want) {
				t.Fatalf("missing %q in %s", want, path)
			}
		}
	}
}

func TestFixtureReportedVersion(t *testing.T) {
	results.Lock()
	results.privateVersion, results.otherVersion = false, false
	results.Unlock()
	defer func() { results.Lock(); results.privateVersion, results.otherVersion = false, false; results.Unlock() }()
	for _, value := range []string{"JAVA_ENV:version=1.8.0_291; arch=x86; home=restricted by Java sandbox", "JAVA_ENV:version=1.8.0_513; arch=x86; home=restricted by Java sandbox"} {
		w := httptest.NewRecorder()
		fixtureHandler(w, httptest.NewRequest("POST", fixtureOrigin+"/result", strings.NewReader(value)))
		if w.Code != 204 {
			t.Fatal(w.Code)
		}
	}
	if !results.privateVersion || !results.otherVersion {
		t.Fatal("both runtime reports must remain visible")
	}
}

func TestDeployment(t *testing.T) {
	j := t.TempDir()
	os.Mkdir(filepath.Join(j, "lib"), 0700)
	s := t.TempDir()
	cleanup, e := privateDeployment(j, s, true, false)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(filepath.Join(s, "exception.sites"))
	if string(b) != fixtureOrigin+"\n" {
		t.Fatal(string(b))
	}
	if _, e = privateDeployment(j, s, true, false); e == nil {
		t.Fatal("overwrite accepted")
	}
	cleanup()
	if _, e = os.Stat(filepath.Join(j, "lib", "deployment.config")); !os.IsNotExist(e) {
		t.Fatal("not cleaned")
	}
}
func TestMeasure(t *testing.T) {
	root := filepath.Join(t.TempDir(), "payload")
	ps := []proc{{pid: 1, rss: 20}, {pid: 2, ppid: 1, rss: 30, path: filepath.Join(root, "browser", "palemoon")}, {pid: 3, ppid: 2, rss: 40, path: filepath.Join(root, "java", "bin", "java")}, {pid: 4, ppid: 0, rss: 100}}
	rss, n, unknown, _ := measure(ps, 1, root, map[int]bool{})
	if rss != 90 || n != 2 || unknown {
		t.Fatal(rss, n, unknown)
	}
}

func TestDirectCallGate(t *testing.T) {
	results.Lock()
	results.ping, results.bridge = false, false
	results.Unlock()
	defer func() { results.Lock(); results.ping, results.bridge = false, false; results.Unlock() }()
	send := func(body string) {
		r := httptest.NewRequest("POST", fixtureOrigin+"/result", strings.NewReader(body))
		w := httptest.NewRecorder()
		fixtureHandler(w, r)
		if w.Code != 204 {
			t.Fatal(w.Code)
		}
	}
	send("JAVA_CALL:BRIDGE_UNAVAILABLE")
	send("LIVECONNECT:ROUNDTRIP_PASS")
	if results.ping || !results.bridge {
		t.Fatal("roundtrip must not replace direct call")
	}
	send("JAVA_CALL:JAVA_OK")
	send("JAVA_ENV:UNAVAILABLE:TypeError")
	if !results.ping || !results.bridge {
		t.Fatal("optional environment must not invalidate direct call")
	}
}

func TestModuleEvidenceOutside(t *testing.T) {
	root := filepath.Join(t.TempDir(), "payload")
	insideModule := filepath.Join(root, "java", "bin", "jvm.dll")
	outsideModule := filepath.Join(filepath.Dir(root), "other", "jvm.dll")
	_, _, _, ev := measure([]proc{{pid: 1, rss: 1}, {pid: 2, ppid: 1, rss: 2, path: filepath.Join(root, "browser", "palemoon"), modules: []string{insideModule, outsideModule}}}, 1, root, map[int]bool{})
	s := strings.Join(ev, "\n")
	for _, v := range []string{"jvm.dll private=true", "jvm.dll private=false", "MODULE_PATH pid=2 private=false"} {
		if !strings.Contains(s, v) {
			t.Fatal(s)
		}
	}
}

func TestPortalDeploymentDiagnostics(t *testing.T) {
	for _, diag := range []bool{false, true} {
		j := t.TempDir()
		if e := os.Mkdir(filepath.Join(j, "lib"), 0700); e != nil {
			t.Fatal(e)
		}
		s := t.TempDir()
		cleanup, e := privateDeployment(j, s, false, diag)
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(s, "deployment.properties"))
		if e != nil {
			t.Fatal(e)
		}
		text := string(b)
		for _, p := range []string{"deployment.security.browser.keystore.use=true\n", "deployment.security.browser.keystore.use.locked\n", "deployment.trace=" + map[bool]string{true: "true", false: "false"}[diag] + "\n", "deployment.log=" + map[bool]string{true: "true", false: "false"}[diag] + "\n"} {
			if !strings.Contains(text, p) {
				t.Fatal(p)
			}
		}
		if strings.Contains(text, "deployment.console.startup.mode=SHOW\n") != diag {
			t.Fatal("console mode")
		}
		if strings.Contains(text, "deployment.trace.level=all\n") != diag || strings.Contains(text, "deployment.javapi.lifecycle.exception=true\n") != diag {
			t.Fatal("diagnostic properties")
		}
		if strings.Contains(text, "deployment.expiration.check.enabled") {
			t.Fatal("security change")
		}
		cleanup()
	}
}

func TestFixtureExpirationDeployment(t *testing.T) {
	for _, fixture := range []bool{true, false} {
		j, s := t.TempDir(), t.TempDir()
		if err := os.Mkdir(filepath.Join(j, "lib"), 0700); err != nil {
			t.Fatal(err)
		}
		cleanup, err := privateDeployment(j, s, fixture, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
		read := func(p string) string {
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		want := map[string]string{
			"deployment.user.security.exception.sites": filepath.Join(s, "exception.sites"),
			"deployment.user.cachedir":                 filepath.Join(s, "cache"),
			"deployment.user.logdir":                   filepath.Join(s, "logs"),
			"deployment.trace":                         "false", "deployment.log": "false",
		}
		if fixture {
			want["deployment.trace"], want["deployment.log"] = "true", "true"
			if runtime.GOOS == "windows" {
				want[fixtureExpirationKey] = "false"
			}
		} else {
			want["deployment.security.browser.keystore.use"] = "true"
		}
		p := filepath.Join(s, "deployment.properties")
		got := strings.Split(strings.TrimSuffix(read(p), "\n"), "\n")
		if len(got) != len(want)*2 {
			t.Fatalf("unexpected security, duplicate, or deployment properties: %q", got)
		}
		for k, v := range want {
			for _, line := range []string{k + "=" + prop(v), k + ".locked"} {
				n := 0
				for _, actual := range got {
					if actual == line {
						n++
					}
				}
				if n != 1 {
					t.Fatalf("expected exactly one %q, got %d", line, n)
				}
			}
		}
		if got := read(filepath.Join(j, "lib", "deployment.config")); got != "deployment.system.config="+prop(fileURI(p))+"\ndeployment.system.config.mandatory=true\n" {
			t.Fatal(got)
		}
	}
}

func TestDeploymentStagedBeforeBrowser(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	stage := strings.Index(s, "cleanup, e := privateDeployment(")
	launch := strings.Index(s, "job, e = startWindowsFixture(cmd)")
	if stage < 0 || launch <= stage {
		t.Fatal("private deployment must be staged before browser start")
	}
}
