package main

import (
	"errors"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneralRestartSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := newSettingsStore(path)
	if err != nil {
		t.Fatal(err)
	}
	m := &generalBrowser{host: "127.0.0.1:1234", closed: true}
	b := &completionBridge{host: m.host, key: "institution-key", settings: s, general: m, busy: make(chan struct{}, 1)}
	post := func(key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://"+b.host+"/native/general", strings.NewReader(url.Values{"nonce": {key}, "scope": {"full"}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		b.handle(w, r)
		return w
	}
	if w := post("institution-key"); w.Code != 409 {
		t.Fatal("opt-in bypass", w.Code)
	}
	v := s.get()
	v.EnableFullBrowsing = true
	if err = s.save(v); err != nil {
		t.Fatal(err)
	}
	if w := post("wrong-key"); w.Code != 403 {
		t.Fatal("wrong key", w.Code)
	}
	if w := post("institution-key"); w.Code != 200 || !strings.Contains(w.Body.String(), "next launch") {
		t.Fatal(w.Code, w.Body.String())
	}
	if m.current != nil {
		t.Fatal("full browser spawned inside institutional session")
	}
	reopened, err := newSettingsStore(path)
	if err != nil || reopened.get().DefaultNavigationScope != "full" {
		t.Fatal("scope not persisted", err)
	}
	ready := make(chan struct{})
	close(ready)
	m.current = &generalRun{token: "general-key", scope: "full", ready: ready}
	returnPost := func(key, action string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://"+m.host+"/general/window", strings.NewReader(url.Values{"nonce": {key}, "action": {action}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		standaloneWindow(m, reopened, w, r)
		return w
	}
	if w := returnPost("institution-key", "return"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := returnPost("general-key", "runtime"); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if reopened.get().DefaultNavigationScope != "full" {
		t.Fatal("invalid requests changed mode")
	}
	if w := returnPost("general-key", "return"); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	again, err := newSettingsStore(path)
	if err != nil || again.get().DefaultNavigationScope != "default" || !again.get().EnableFullBrowsing {
		t.Fatal("return not persisted or opt-in lost", err)
	}
}

func TestGeneralFailureFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := newSettingsStore(path)
	if err != nil {
		t.Fatal(err)
	}
	v := store.get()
	v.EnableFullBrowsing = true
	v.DefaultNavigationScope = "full"
	if err = store.save(v); err != nil {
		t.Fatal(err)
	}
	cause := errors.New("test failure")
	if err := fullBrowsingFailure(store, cause, func() (bool, error) { return false, nil }); !errors.Is(err, cause) || store.get().DefaultNavigationScope != "full" {
		t.Fatal("active job fallback")
	}
	if err := fullBrowsingFailure(store, cause, func() (bool, error) { return false, errors.New("query failed") }); !errors.Is(err, cause) || store.get().DefaultNavigationScope != "full" {
		t.Fatal("unknown job fallback")
	}
	if err := fullBrowsingFailure(store, cause, func() (bool, error) { return true, nil }); !errors.Is(err, cause) || !strings.Contains(err.Error(), "next launch") {
		t.Fatal(err)
	}
	again, err := newSettingsStore(path)
	if err != nil || again.get().DefaultNavigationScope != "default" || !again.get().EnableFullBrowsing {
		t.Fatal("fallback not saved", err)
	}
}
