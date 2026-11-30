package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const probePrefs = `user_pref("plugin.disable", true);
user_pref("plugin.scan.plid.all", false);
user_pref("plugin.default.state", 0);
`

type NegativePluginEvidence struct {
	Complete, PreferencesLocked, JavaEnabled, JavaMIMEAvailable, JavaCallSucceeded, LiveConnectSucceeded bool
	JavaPluginObserved, JVMObserved, JavaLauncherObserved, DeploymentConfigMade, NormalBrowserExit       bool
	RemainingChildren                                                                                    int
}

func (e NegativePluginEvidence) Passed() bool {
	return e.Complete && e.PreferencesLocked && !e.JavaEnabled && !e.JavaMIMEAvailable && !e.JavaCallSucceeded &&
		!e.LiveConnectSucceeded && !e.JavaPluginObserved && !e.JVMObserved && !e.JavaLauncherObserved &&
		!e.DeploymentConfigMade && e.NormalBrowserExit && e.RemainingChildren == 0
}
func stagePageBrowser(work, browser string) (string, error) {
	return stagePageBrowserMode(work, browser, false)
}

func stagePageBrowserMode(work, browser string, javaAcceptance bool) (string, error) {
	src := filepath.Dir(browser)
	dst := filepath.Join(work, "browser")
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return errors.New("nonregular page browser asset")
		}
		if strings.EqualFold(d.Name(), "npjp2.dll") || strings.EqualFold(d.Name(), "jvm.dll") {
			return errors.New("Java DLL in browser tree")
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		return errors.Join(err, out.Close())
	})
	if err != nil {
		return "", err
	}
	config := filepath.Join(dst, "defaults", "pref")
	if err = os.MkdirAll(config, 0700); err != nil {
		return "", err
	}
	if err = os.WriteFile(filepath.Join(config, "mksign-page-policy.js"), []byte("pref(\"general.config.filename\", \"mksign-page.cfg\");\npref(\"general.config.obscure_value\", 0);\n"), 0600); err != nil {
		return "", err
	}
	cfg := "// MKSign browser policy\n" + strings.ReplaceAll(probePrefs, "user_pref(", "lockPref(")
	if javaAcceptance {
		cfg = strings.Replace(cfg, `lockPref("plugin.disable", true)`, `lockPref("plugin.disable", false)`, 1)
	}
	if err = os.WriteFile(filepath.Join(dst, "mksign-page.cfg"), []byte(cfg), 0600); err != nil {
		return "", err
	}
	return filepath.Join(dst, filepath.Base(browser)), nil
}

func pageProbeEnvironment(env []string) []string {
	out := make([]string, 0, len(env))
	for _, v := range env {
		key, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(key) {
		case "MOZ_PLUGIN_PATH", "JAVA_HOME", "JRE_HOME", "JAVA_TOOL_OPTIONS", "_JAVA_OPTIONS", "JDK_JAVA_OPTIONS", "MKSIGN_CATALOG_DIR", "MKSIGN_PRIVATE_JAVAW":
			continue
		}
		out = append(out, v)
	}
	return envSet(out, "MOZILLA_DISABLE_PLUGINS", "1")
}

func runPagePluginProbe(root, browser, jre string) (bool, error) {
	conf := filepath.Join(jre, "lib", "deployment.config")
	if _, e := os.Lstat(conf); !os.IsNotExist(e) {
		return true, errors.New("page probe refuses an existing or unreadable deployment.config")
	}
	work, e := os.MkdirTemp(root, "page-probe-")
	if e != nil {
		return true, e
	}
	clean := true
	defer func() {
		if clean {
			_ = os.RemoveAll(work)
		}
	}()
	browser, e = stagePageBrowser(work, browser)
	if e != nil {
		return true, e
	}
	profile := filepath.Join(work, "profile")
	if e = installShell(profile); e != nil {
		return true, e
	}
	var nonce [24]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return true, e
	}
	key := hex.EncodeToString(nonce[:])
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return true, e
	}
	defer l.Close()
	host := l.Addr().String()
	port := l.Addr().(*net.TCPAddr).Port
	if e = os.WriteFile(filepath.Join(profile, "user.js"), []byte(restrictedPrefs(port, false)+probePrefs+nativePrefs("http://"+host, key, "Local negative probe", "", nil, false)+`user_pref("extensions.mksign.native.pageprobe", "true");`), 0600); e != nil {
		return true, e
	}
	const expected = "java_enabled=false;java_mime_available=false;java_call=false;liveconnect=false"
	var mu sync.Mutex
	observed := ""
	locked := false
	policySeen := false
	closeRequested := false
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.Method == "CONNECT" || (r.URL.IsAbs() && (r.URL.Host != host || r.URL.Scheme != "http")) {
			http.Error(w, "loopback only", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == "GET" {
			switch r.URL.Path {
			case "/":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>MKSign page-only plugin probe</title><h1>Page-only plugin probe</h1><applet id="fixture" code="FixtureApplet.class" archive="/fixture.jar" width="420" height="90" MAYSCRIPT><param name="scriptable" value="true"></applet><pre id="result">Waiting for native plugin attempt…</pre><script src="/probe.js"></script>`)
			case "/fixture.jar":
				b, _ := assets.ReadFile("assets/fixture.jar")
				w.Header().Set("Content-Type", "application/java-archive")
				w.Write(b)
			case "/probe.js":
				w.Header().Set("Content-Type", "application/javascript")
				fmt.Fprint(w, pageProbeJS)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if r.Method == "POST" && r.URL.Path == "/policy" {
			r.Body = http.MaxBytesReader(w, r.Body, 256)
			if r.ParseForm() != nil || r.PostForm.Get("nonce") != key {
				http.Error(w, "Invalid policy evidence", 403)
				return
			}
			mu.Lock()
			ok := r.PostForm.Get("locked") == "true"
			locked = ok && (!policySeen || locked)
			policySeen = true
			mu.Unlock()
			w.WriteHeader(204)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/result" || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "Invalid probe result", 403)
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256))
		if err != nil {
			http.Error(w, "Invalid probe result", 400)
			return
		}
		mu.Lock()
		// A single contradictory report permanently fails the run.
		if observed == "" || string(b) != expected {
			observed = string(b)
		}
		mu.Unlock()
		w.WriteHeader(204)
	})}
	defer srv.Close()
	go srv.Serve(l)
	cmd := exec.Command(browser, "-no-remote", "-profile", profile, "http://"+host+"/")
	cmd.Dir = filepath.Dir(browser)
	cmd.Env = pageProbeEnvironment(os.Environ())
	job, e := startWindowsFixture(cmd)
	if e != nil {
		return true, e
	}
	defer job.close()
	exited := make(chan error, 1)
	done := make(chan error, 1)
	started := time.Now()
	go func() { exited <- cmd.Wait() }()
	go func() { done <- superviseFixture(started, exited, job, 90*time.Second, 2*time.Second) }()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	seen := map[int]bool{}
	plugin, jvm, launcher, missing := false, false, false, false
	samples := 0
	for {
		select {
		case e = <-done:
			idle, err := job.empty()
			if err != nil || !idle {
				clean = false
				return false, errors.New("page probe process cleanup unconfirmed")
			}
			mu.Lock()
			report := observed
			mu.Unlock()
			_, confErr := os.Lstat(conf)
			configAbsent := os.IsNotExist(confErr)
			fmt.Fprintf(os.Stderr, "LIVE_PAGE_PLUGIN_GATE %s java_plugin_loaded=%v jvm_loaded=%v jp2launcher_started=%v fixture_deployment_config=%v samples=%d sampling_failed=%v\n", report, plugin, jvm, launcher, !configAbsent, samples, missing)
			mu.Lock()
			ev := NegativePluginEvidence{Complete: report != "" && samples > 0 && !missing && policySeen, PreferencesLocked: locked,
				JavaEnabled: strings.Contains(report, "java_enabled=true"), JavaMIMEAvailable: strings.Contains(report, "java_mime_available=true"),
				JavaCallSucceeded: strings.Contains(report, "java_call=true"), LiveConnectSucceeded: strings.Contains(report, "liveconnect=true"),
				JavaPluginObserved: plugin, JVMObserved: jvm, JavaLauncherObserved: launcher, DeploymentConfigMade: !configAbsent, NormalBrowserExit: e == nil && closeRequested}
			mu.Unlock()
			fmt.Fprintf(os.Stderr, "PAGE_PROBE_COMPLETE=%v PLUGIN_POLICY_LOCKED=%v BROWSER_EXIT_NORMAL=%v REMAINING_CHILDREN=0\n", ev.Passed() && report == expected, ev.PreferencesLocked, ev.NormalBrowserExit)
			if e != nil {
				return true, e
			}
			if !ev.Passed() || report != expected {
				return true, errors.New("negative plugin gate failed or incomplete")
			}
			return true, nil
		case <-ticker.C:
			procs, err := snapshot()
			if err != nil {
				missing = true
				continue
			}
			_, count, unknown, ev := measure(procs, os.Getpid(), filepath.Dir(browser), seen)
			if count > 0 {
				samples++
				missing = missing || unknown
			}
			for _, m := range ev {
				m = strings.ToLower(m)
				plugin = plugin || strings.Contains(m, "npjp2.dll")
				jvm = jvm || strings.Contains(m, "jvm.dll")
				launcher = launcher || strings.Contains(m, "jp2launcher.exe")
			}
			mu.Lock()
			ready := policySeen && observed != "" && samples >= 10
			mu.Unlock()
			if ready && !closeRequested {
				closeRequested = true
				job.graceful()
			}

		}
	}
}

var pageProbeJS = string(bytes.TrimSpace([]byte(`
(function(){
 var p=document.getElementById('fixture'), usable=false, call=false, bridge=false;
 for(var i=0;i<navigator.mimeTypes.length;i++){
  var m=navigator.mimeTypes[i];
  if(/^application\/x-java/i.test(m.type)&&m.enabledPlugin)usable=true;
 }
 try{call=String(p.ping('MKSign-fixture-v1'))==='JAVA_OK';}catch(e){}
 try{bridge=String(p.roundtrip('MKSign-fixture-v1'))==='ROUNDTRIP_PASS';}catch(e){}
 var out='java_enabled='+navigator.javaEnabled()+';java_mime_available='+usable+';java_call='+call+';liveconnect='+bridge;
 document.getElementById('result').textContent=out+' — close this window after recording the evidence';
 var x=new XMLHttpRequest();x.open('POST','/result');x.send(out);
}());
`)))
