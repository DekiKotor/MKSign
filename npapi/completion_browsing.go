package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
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

// General web content never enters the Java-enabled process. The second
// browser uses the same verified browser payload but no JRE, a different
// profile, locked plugin-off preferences and a separately owned OS job.
// This is process/profile separation, not OS sandboxing of a legacy browser.
type generalBrowser struct {
	mu                       sync.Mutex
	closed                   bool
	standalone               bool
	exitErr                  error
	current                  *generalRun
	source, work, root, host string
	onShow                   func(*generalRun) (string, error)
	onExit                   func()
}
type generalRun struct {
	token, scope, target string
	ready, done          chan struct{}
	once                 sync.Once
	job                  fixtureJob
	events               atomic.Uint32
}

func canonicalInstitution(url string) bool {
	return url == "https://etax-fl.ujp.gov.mk/" || url == "https://e-ujp.ujp.gov.mk/ureg/login.seam"
}
func generalTarget(s completionSettings, scope, id string) (string, error) {
	switch scope {
	case "full":
		if !s.EnableFullBrowsing {
			return "", errors.New("Full browsing is disabled")
		}
		return "about:blank", nil
	case "default":
		for _, p := range s.Shortcuts {
			if p.ID == id && p.Enabled && !p.UseJava && !canonicalInstitution(p.URL) {
				return p.URL, nil
			}
		}
	}
	return "", errors.New("Unknown or disabled general shortcut")
}
func generalLockedPrefs(scope, target, origin, token string, s completionSettings) string {
	var shortcuts []completionShortcut
	for _, p := range s.Shortcuts {
		if p.Enabled && ((!p.UseJava && !canonicalInstitution(p.URL)) || scope == "full") {
			shortcuts = append(shortcuts, p)
		}
	}
	if shortcuts == nil {
		shortcuts = []completionShortcut{}
	}
	list, _ := json.Marshal(shortcuts)
	prefs := "\nlockPref(\"plugin.state.java\",0);\nlockPref(\"network.proxy.type\",0);\nlockPref(\"network.protocol-handler.external-default\",false);\nlockPref(\"browser.shell.checkDefaultBrowser\",false);\nlockPref(\"extensions.autoDisableScopes\",14);\nlockPref(\"extensions.enabledScopes\",5);\n"
	for k, v := range map[string]string{"general": "true", "generalScope": scope, "generalTarget": target, "generalSites": string(list), "generalOrigin": origin, "generalToken": token, "generalMode": s.StartupMode, "generalLanguage": s.Language} {
		prefs += fmt.Sprintf("lockPref(%q,%s);\n", "extensions.mksign.native."+k, strconv.Quote(v))
	}
	return prefs
}
func (m *generalBrowser) start(ctx context.Context, s completionSettings, scope, id, mode string) (string, error) {
	target, e := generalTarget(s, scope, id)
	if e != nil {
		return "", e
	}
	if scope == "full" {
		s.StartupMode = "browser" // The newly opened general window exposes native navigation immediately.
	} else if mode == "application" || mode == "browser" {
		s.StartupMode = mode
	}
	var secret [24]byte
	if _, e = rand.Read(secret[:]); e != nil {
		return "", e
	}
	run := &generalRun{token: hex.EncodeToString(secret[:]), scope: scope, target: target, ready: make(chan struct{}), done: make(chan struct{})}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return "", errors.New("General browser is shutting down")
	}
	if current := m.current; current != nil {
		if current.scope != scope || (scope == "default" && current.target != target) {
			m.mu.Unlock()
			return "", errors.New("Close the existing general browser window before switching navigation scope or shortcut")
		}
		m.mu.Unlock()
		select {
		case <-current.ready:
			return m.show(current)
		case <-current.done:
			return "", errors.New("General browser closed; click again to reopen")
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(20 * time.Second):
			return "", errors.New("General browser is still starting")
		}
	}
	m.current = run
	m.mu.Unlock()
	// A single owner handles removal and completion, whether staging fails or the
	// process exits. No global named fixture job is reused by this second process.
	work, e := os.MkdirTemp(m.work, "general-")
	if e != nil {
		m.finished(run, "")
		return "", e
	}
	started := false
	defer func() {
		if !started {
			m.finished(run, work)
		}
	}()
	exe, e := stagePageBrowserMode(work, m.source, false)
	if e != nil {
		return "", e
	}
	config := filepath.Join(filepath.Dir(exe), "mksign-page.cfg")
	f, e := os.OpenFile(config, os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	_, e = f.WriteString(generalLockedPrefs(scope, target, "http://"+m.host, run.token, s))
	e = errors.Join(e, f.Close())
	if e != nil {
		return "", e
	}
	profile := filepath.Join(work, "profile")
	if scope == "full" { // Keep ordinary bookmarks, history and browser state separate from institutions.
		profile = filepath.Join(m.root, "general-full-profile-v1")
	}
	if scope == "full" {
		if e = upgradeGeneralShell(profile); e != nil {
			return "", e
		}
	}
	if e = installShell(profile); e != nil {
		return "", e
	}
	cmd := exec.Command(exe, "-no-remote", "-profile", profile, "about:blank")
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = pageProbeEnvironment(os.Environ())
	cmd.Stdout = &pageBrowserDiagnostics{}
	cmd.Stderr = cmd.Stdout
	m.mu.Lock()
	if m.closed || ctx.Err() != nil {
		m.mu.Unlock()
		return "", errors.New("General browser request cancelled")
	}
	if m.standalone {
		run.job, e = startWindowsFixture(cmd)
	} else {
		run.job, e = startWindowsNamedJob(cmd, "")
	}
	if e != nil {
		m.mu.Unlock()
		return "", e
	}
	started = true
	m.mu.Unlock()
	log.Print("GENERAL_BROWSER_STARTED scope=" + scope)
	go func() {
		e := cmd.Wait()
		log.Printf("GENERAL_BROWSER_EXIT success=%v", e == nil)
		m.mu.Lock()
		m.exitErr = e
		m.mu.Unlock()
		m.finished(run, work)
	}()
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()
	select {
	case <-run.ready:
		log.Print("GENERAL_BROWSER_PLUGIN_DISABLED_VERIFIED")
		if m.standalone {
			return "Full browsing ready", nil
		}
		return m.show(run)
	case <-run.done:
		return "", errors.New("General browser exited before plugin-off attestation")
	case <-ctx.Done():
		m.terminate(run)
		return "", ctx.Err()
	case <-timer.C:
		m.terminate(run)
		return "", errors.New("General browser plugin-off attestation timed out")
	}
}
func (m *generalBrowser) finished(run *generalRun, work string) {
	m.mu.Lock()
	if run.job != nil {
		run.job.close()
		run.job = nil
	}
	m.mu.Unlock()
	if work != "" {
		_ = os.RemoveAll(work)
	}
	m.mu.Lock()
	if m.current == run {
		m.current = nil
	}
	close(run.done)
	m.mu.Unlock()
	if m.onExit != nil {
		m.onExit()
	}
}
func (m *generalBrowser) terminate(run *generalRun) {
	m.mu.Lock()
	if run.job != nil {
		_ = run.job.force()
	}
	m.mu.Unlock()
}
func (m *generalBrowser) attest(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	run := m.current
	m.mu.Unlock()
	if run == nil {
		http.Error(w, "denied", 403)
		return
	}
	if !authenticatedNative(w, r, m.host, run.token) {
		return
	}
	if r.PostForm.Get("scope") != run.scope || r.PostForm.Get("plugins") != "disabled" || r.PostForm.Get("policy") != "ready" {
		http.Error(w, "incomplete evidence", 403)
		return
	}
	run.once.Do(func() { close(run.ready) })
	w.WriteHeader(204)
}
func (m *generalBrowser) close() {
	m.mu.Lock()
	m.closed = true
	run := m.current
	if run != nil && run.job != nil {
		run.job.graceful()
	}
	m.mu.Unlock()
	if run == nil {
		return
	}
	select {
	case <-run.done:
		return
	case <-time.After(5 * time.Second):
		m.terminate(run)
	}
	<-run.done // staging also observes closed before starting a child
}
func (m *generalBrowser) activeFull() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current != nil && m.current.scope == "full"
}

// Focus only the window owned by this run. Windows may refuse foreground activation;
// the browser taskbar button is flashed in that case.
func (m *generalBrowser) show(run *generalRun) (string, error) {
	if m.onShow != nil {
		return m.onShow(run)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.showLocked(run)
}

func (m *generalBrowser) showLocked(run *generalRun) (string, error) {
	if m.current != run || run.job == nil {
		return "", errors.New("General browser closed; click again to reopen")
	}
	if activateBrowserJob(run.job) {
		log.Print("GENERAL_BROWSER_FOCUSED")
		return "General browser active", nil
	}
	log.Print("GENERAL_BROWSER_FOCUS_REQUESTED")
	label := "Websites"
	if run.scope == "full" {
		label = "Full Browsing"
	}
	return "General browser is open; select its MKSign " + label + " window on the taskbar.", nil
}

func focusBrowserJob(job fixtureJob) bool {
	if f, ok := job.(interface{ focus() bool }); ok {
		return f.focus()
	}
	return false
}

func (m *generalBrowser) authenticate(w http.ResponseWriter, r *http.Request) bool {
	m.mu.Lock()
	run := m.current
	m.mu.Unlock()
	if run == nil {
		http.Error(w, "denied", 403)
		return false
	}
	if !authenticatedNative(w, r, m.host, run.token) {
		return false
	}
	select {
	case <-run.ready:
		return true
	default:
		http.Error(w, "general browser not ready", 403)
		return false
	}
}

// Only fixed navigation outcomes are accepted. No URL, search term, request
// content, or page title is logged or included in diagnostic exports.
func (m *generalBrowser) navigationEvent(w http.ResponseWriter, r *http.Request) {
	if !m.authenticate(w, r) {
		return
	}
	m.mu.Lock()
	run := m.current
	m.mu.Unlock()
	if run == nil {
		http.Error(w, "denied", 403)
		return
	}
	if run.events.Add(1) > 256 {
		w.WriteHeader(204)
		return
	}
	event := r.PostForm.Get("event")
	switch event {
	case "document-stop", "document-error", "http-status":
	default:
		http.Error(w, "invalid event", 400)
		return
	}
	code, err := strconv.ParseUint(r.PostForm.Get("code"), 10, 32)
	if err != nil {
		http.Error(w, "invalid code", 400)
		return
	}
	if event == "http-status" && (code < 100 || code > 599) {
		http.Error(w, "invalid HTTP status", 400)
		return
	}
	log.Printf("GENERAL_BROWSER_%s code=%d hex=0x%08x", strings.ToUpper(strings.ReplaceAll(event, "-", "_")), code, code)
	w.WriteHeader(204)
}
