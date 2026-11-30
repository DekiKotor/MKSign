package main

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGeneralScopeRequiresOptIn(t *testing.T) {
	s := defaultCompletionSettings()
	if _, e := generalTarget(s, "full", ""); e == nil {
		t.Fatal("full allowed by default")
	}
	if _, e := generalTarget(s, "default", "ujp-etax"); e == nil {
		t.Fatal("institution should stay in original browser")
	}
	s.Shortcuts = append(s.Shortcuts, completionShortcut{"test", "Example", "http://example.org/", true, false, false})
	if u, e := generalTarget(s, "default", "test"); e != nil || u != "http://example.org/" {
		t.Fatal(u, e)
	}
	s.EnableFullBrowsing = true
	if _, e := generalTarget(s, "full", ""); e != nil {
		t.Fatal(e)
	}
	p := generalLockedPrefs("full", "about:blank", "http://127.0.0.1:1234", "independent-key", s)
	for _, wanted := range []string{`lockPref("plugin.state.java",0)`, `lockPref("network.proxy.type",0)`, `generalScope`, `independent-key`} {
		if !strings.Contains(p, wanted) {
			t.Fatal(wanted)
		}
	}
}

// Existing attested browser is reused without staging or spawning another job.
type focusTestJob struct{ count int }

func (j *focusTestJob) graceful()            {}
func (j *focusTestJob) force() error         { return nil }
func (j *focusTestJob) empty() (bool, error) { return true, nil }
func (j *focusTestJob) close()               {}
func (j *focusTestJob) focus() bool          { j.count++; return true }
func TestGeneralRepeatFocus(t *testing.T) {
	s := defaultCompletionSettings()
	s.EnableFullBrowsing = true
	ready := make(chan struct{})
	close(ready)
	job := &focusTestJob{}
	run := &generalRun{scope: "full", target: "about:blank", ready: ready, done: make(chan struct{}), job: job}
	m := &generalBrowser{current: run}
	if _, e := m.start(context.Background(), s, "full", "", "application"); e != nil || job.count != 1 {
		t.Fatalf("focus=%d err=%v", job.count, e)
	}
	if m.current != run {
		t.Fatal("run replaced")
	}
	s.EnableFullBrowsing = false
	if _, e := m.start(context.Background(), s, "full", "", "application"); e == nil {
		t.Fatal("disabled full allowed")
	}
}
func TestGeneralWindowTokenScope(t *testing.T) {
	ready := make(chan struct{})
	close(ready)
	job := &focusTestJob{}
	b := &completionBridge{host: "127.0.0.1:1234", key: "institution-key", institutionJob: job, general: &generalBrowser{host: "127.0.0.1:1234", current: &generalRun{token: "general-key", ready: ready}}}
	post := func(path, key, action string) *httptest.ResponseRecorder {
		form := url.Values{"nonce": {key}, "action": {action}}
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234"+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		if path == "/general/window" {
			b.generalWindow(w, r)
		} else {
			b.handle(w, r)
		}
		return w
	}
	if w := post("/general/window", "wrong", "settings"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := post("/general/window", "general-key", "settings"); w.Code != 200 || job.count != 1 {
		t.Fatal(w.Code, job.count)
	}
	if w := post("/native/window-command", "general-key", ""); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := post("/native/window-command", "institution-key", ""); w.Code != 200 || w.Body.String() != "settings" {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := post("/native/window-command", "institution-key", ""); w.Body.String() != "" {
		t.Fatal("command replay")
	}
	if w := post("/general/window", "general-key", "runtime"); w.Code != 400 {
		t.Fatal(w.Code)
	}
}

func TestGeneralNavigationEventValidation(t *testing.T) {
	ready := make(chan struct{})
	close(ready)
	m := &generalBrowser{host: "127.0.0.1:1234", current: &generalRun{token: "key", ready: ready}}
	post := func(key, event, code string) int {
		form := url.Values{"nonce": {key}, "event": {event}, "code": {code}}
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/general/event", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		m.navigationEvent(w, r)
		return w.Code
	}
	if post("wrong", "http-status", "200") != 403 || post("key", "http-status", "200") != 204 || post("key", "http-status", "999") != 400 || post("key", "https://private.example/", "200") != 400 || post("key", "document-error", "2147500037") != 204 {
		t.Fatal("navigation event validation failed")
	}
}

// A fake native job tests the transition ordering without a Windows desktop.
// Native HWND ownership and actual foreground behavior still need owner testing.
type switchTestJob struct {
	focusTestJob
	name               string
	hidden, allowFocus bool
	trace              *[]string
}

func (j *switchTestJob) focus() bool {
	*j.trace = append(*j.trace, j.name+":focus")
	return !j.hidden && j.allowFocus
}
func (j *switchTestJob) conceal() {
	*j.trace = append(*j.trace, j.name+":hide")
	j.hidden = true
}
func (j *switchTestJob) reveal() bool {
	*j.trace = append(*j.trace, j.name+":reveal")
	old := j.hidden
	j.hidden = false
	return old
}
func TestGeneralSingleVisibleWindow(t *testing.T) {
	var trace []string
	institution := &switchTestJob{name: "institution", allowFocus: true, trace: &trace}
	general := &switchTestJob{name: "general", allowFocus: true, trace: &trace}
	ready := make(chan struct{})
	close(ready)
	run := &generalRun{token: "general-key", scope: "full", target: "about:blank", ready: ready, done: make(chan struct{}), job: general}
	m := &generalBrowser{host: "127.0.0.1:1234", current: run}
	b := &completionBridge{host: m.host, key: "institution-key", institutionJob: institution, general: m}
	m.onShow = b.showGeneral
	m.onExit = b.generalExited
	post := func(action string) int {
		form := url.Values{"nonce": {"general-key"}, "action": {action}}
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/general/window", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		b.generalWindow(w, r)
		return w.Code
	}
	if _, err := m.show(run); err != nil || !institution.hidden || general.hidden {
		t.Fatalf("enter: %v, %v", err, trace)
	}
	if got := strings.Join(trace, ","); got != "general:reveal,general:focus,institution:hide" {
		t.Fatal(got)
	}
	trace = nil
	if code := post("return"); code != 200 || institution.hidden || !general.hidden {
		t.Fatalf("return: %d, %v", code, trace)
	}
	if got := strings.Join(trace, ","); got != "institution:reveal,institution:focus,general:hide" {
		t.Fatal(got)
	}
	if _, err := m.show(run); err != nil || !institution.hidden || general.hidden {
		t.Fatalf("reenter: %v, %v", err, trace)
	}
	if code := post("settings"); code != 200 || institution.hidden || !general.hidden || !b.pendingSettings {
		t.Fatalf("settings: %d, %v", code, trace)
	}
	general.allowFocus = false
	if _, err := m.show(run); err != nil || institution.hidden || general.hidden {
		t.Fatalf("focus failure must leave both visible: %v, %v", err, trace)
	}
	general.allowFocus = true
	if _, err := m.show(run); err != nil || !institution.hidden {
		t.Fatalf("reenter: %v, %v", err, trace)
	}
	m.finished(run, "")
	if institution.hidden || m.current != nil {
		t.Fatalf("general exit failed to restore: %v", trace)
	}
}
