package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type completionBridge struct {
	host, key, root, jre, health       string
	payload                            *zip.Reader
	settings                           *settingsStore
	general                            *generalBrowser
	mu                                 sync.Mutex
	runtimeVerified, middlewareChecked bool
	connectivity                       map[string]string
	fixtureRequested                   chan struct{}
	controlPanelRequested              chan struct{}
	busy                               chan struct{}
	institutionJob                     fixtureJob
	pendingSettings                    bool
}

func (b *completionBridge) handle(w http.ResponseWriter, r *http.Request) {
	if !authenticatedNative(w, r, b.host, b.key) {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	switch r.URL.Path {
	case "/native/window-command":
		b.mu.Lock()
		pending := b.pendingSettings
		b.pendingSettings = false
		b.mu.Unlock()
		if pending {
			fmt.Fprint(w, "settings")
		}
		return
	case "/native/settings":
		if r.PostForm.Get("settings") != "" {
			v, e := decodeCompletionSettings(strings.NewReader(r.PostForm.Get("settings")))
			if e == nil && b.general != nil && b.general.activeFull() && !v.EnableFullBrowsing {
				http.Error(w, "Close the full browsing window before disabling full browsing; settings unchanged", 409)
				return
			}
			if e != nil || b.settings.save(v) != nil {
				http.Error(w, "Settings not saved: invalid or write failed", 400)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(b.settings.get())
		return
	}
	select {
	case b.busy <- struct{}{}:
		defer func() { <-b.busy }()
	default:
		http.Error(w, "Diagnostic already running", 409)
		return
	}
	var text string
	var err error
	switch r.URL.Path {
	case "/native/general":
		if b.general == nil {
			err = errors.New("General browser unavailable")
			break
		}
		if r.PostForm.Get("scope") == "full" {
			err = b.settings.selectScope("full")
			text = "Full browsing selected for next launch. Close MKSign normally and reopen it."
		} else {
			text, err = b.general.start(r.Context(), b.settings.get(), r.PostForm.Get("scope"), r.PostForm.Get("id"), r.PostForm.Get("mode"))
		}
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
	case "/native/runtime":
		if b.payload == nil {
			err = errors.New("verified payload unavailable")
			break
		}
		err = verify(b.payload, filepath.Join(b.root, "payload"))
		b.mu.Lock()
		b.runtimeVerified = err == nil
		b.mu.Unlock()
		logDiagnostic("DIAGNOSTIC_RUNTIME", err)
		text = "Bundled payload integrity verified against package"
	case "/native/java-control-panel":
		if b.controlPanelRequested == nil {
			err = errors.New("Control Panel unavailable in this session")
			break
		}
		fmt.Fprintln(w, "Opening bundled Java Control Panel after normal browser closure. MKSign will restart when the panel closes.")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		select {
		case b.controlPanelRequested <- struct{}{}:
		default:
		}
		return
	case "/native/java-start":
		text, err = javaStartup(filepath.Join(b.jre, "bin", "java.exe"))
		logDiagnostic("DIAGNOSTIC_JAVA_START", err)
	case "/native/middleware":
		text = strings.Join(tokenDiagnostics(), "\n")
		b.mu.Lock()
		b.middlewareChecked = true
		b.mu.Unlock()
	case "/native/connectivity":
		result := checkPortalConnectivity()
		b.mu.Lock()
		b.connectivity = result
		b.mu.Unlock()
		text = "eTax: " + result["ujp-etax"] + "\ne-UJP: " + result["ujp-eservices"]
	case "/native/report":
		b.mu.Lock()
		snapshot := reportSnapshot{b.settings.get(), b.health, b.runtimeVerified, b.middlewareChecked, b.connectivity}
		b.mu.Unlock()
		text, err = captureReport(activeDiagnosticHistory.snapshot(), filepath.Join(filepath.Dir(diagnosticLogDir()), "Diagnostics"), snapshot)
		if err == nil {
			logDiagnostic("DIAGNOSTIC_EXPORT", nil)
		}
	case "/native/fixture":
		if b.fixtureRequested == nil {
			err = errors.New("Fixture unavailable in this session")
			break
		}
		text = "Close the current session to run the local Java fixture. Signing is not tested."
		fmt.Fprintln(w, text)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		select {
		case b.fixtureRequested <- struct{}{}:
		default:
		}
		return
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Diagnostic failed; see local log", 500)
		return
	}
	fmt.Fprintln(w, text)
}

// Request only graceful closure. A cancelled close must not force a browser
// shutdown or leave a pending diagnostic for a later ordinary exit.
func watchFixtureRequest(request <-chan struct{}, done <-chan struct{}, job fixtureJob, mark func(bool)) {
	for {
		select {
		case <-done:
			return
		case <-request:
			mark(true)
			job.graceful()
			timer := time.NewTimer(15 * time.Second)
			select {
			case <-done:
				timer.Stop()
				return
			case <-timer.C:
				mark(false)
			}
		}
	}
}

// A general-window token only grants a request to bring the institutional
// window forward or open its trusted Settings dialog. It never authorizes a
// diagnostic, settings mutation, or institutional navigation.
func (b *completionBridge) generalWindow(w http.ResponseWriter, r *http.Request) {
	if !b.general.authenticate(w, r) {
		return
	}
	action := r.PostForm.Get("action")
	if action != "settings" && action != "return" {
		http.Error(w, "invalid window action", 400)
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if action == "settings" {
		b.pendingSettings = true
	}
	b.general.mu.Lock()
	defer b.general.mu.Unlock()
	if activateBrowserJob(b.institutionJob) {
		if run := b.general.current; run != nil {
			concealBrowserJob(run.job)
		}
		fmt.Fprint(w, "Institutional window active")
	} else {
		fmt.Fprint(w, "Select the MKSign institutional window on the taskbar.")
	}
}

// Both transition directions take the bridge lock before the general lock.
// Reveal and focus the destination before concealing the source: Windows can
// reject foreground activation, and in that case neither window is hidden.
func (b *completionBridge) showGeneral(run *generalRun) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.general.mu.Lock()
	defer b.general.mu.Unlock()
	text, err := b.general.showLocked(run)
	if err == nil && text == "General browser active" {
		concealBrowserJob(b.institutionJob)
	}
	return text, err
}

// Last general window closed (or the process failed). Restore the institutional
// windows hidden by us, even if foreground activation is disallowed.
func (b *completionBridge) generalExited() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.general.mu.Lock()
	defer b.general.mu.Unlock()
	if b.general.current == nil && revealBrowserJob(b.institutionJob) {
		focusBrowserJob(b.institutionJob)
	}
}

func revealBrowserJob(job fixtureJob) bool {
	if v, ok := job.(interface{ reveal() bool }); ok {
		return v.reveal()
	}
	return false
}
func concealBrowserJob(job fixtureJob) {
	if v, ok := job.(interface{ conceal() }); ok {
		v.conceal()
	}
}
func activateBrowserJob(job fixtureJob) bool {
	revealBrowserJob(job)
	return focusBrowserJob(job)
}
