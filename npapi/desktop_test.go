package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopLocalBoundary(t *testing.T) {
	action := ""
	handler := desktopHandler("127.0.0.1:45678", "abc", true, "", "Java 8u291 x86", func(a string) { action = a })
	for _, tc := range []struct {
		method, url, body, origin string
		code                      int
		snippet                   string
	}{
		{"GET", "http://127.0.0.1:45678/?lang=mk", "", "", 200, "Институција"},
		{"GET", "http://127.0.0.1:45678/?lang=en", "", "", 200, "not tested in this application session"},
		{"GET", "http://etax-fl.ujp.gov.mk/", "", "", 403, ""},
		{"CONNECT", "etax-fl.ujp.gov.mk:443", "", "", 403, ""},
		{"POST", "http://127.0.0.1:45678/action", "nonce=abc&action=fixture", "https://etax-fl.ujp.gov.mk", 403, ""},
		{"POST", "http://127.0.0.1:45678/action", "nonce=wrong&action=fixture", "", 403, ""},
		{"POST", "http://127.0.0.1:45678/action", "nonce=abc&action=fixture", "", 200, ""},
	} {
		r := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.snippet) {
			t.Fatalf("%s: %d %s", tc.url, w.Code, w.Body.String())
		}
	}
	if action != "fixture" {
		t.Fatal(action)
	}
}
func TestRecoveryOwnership(t *testing.T) {
	root := t.TempDir()
	lock := filepath.Join(root, "run.lock")
	conf := filepath.Join(root, "payload", "java", "lib", "deployment.config")
	if e := os.MkdirAll(filepath.Dir(conf), 0700); e != nil {
		t.Fatal(e)
	}
	write := func(p, s string) {
		if e := os.WriteFile(p, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(lock, ownedLock)
	body := "deployment.system.config=" + prop(fileURI(filepath.Join(root, "fixture", "deployment.properties"))) + "\ndeployment.system.config.mandatory=true\n"
	write(conf, body)
	idle := func() (bool, error) { return true, nil }
	if recoverSession(root, idle) == nil {
		t.Fatal("unowned config accepted")
	}
	if _, e := os.Stat(conf); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(conf); e != nil {
		t.Fatal(e)
	}
	if _, e := publishDeployment(conf, body); e != nil {
		t.Fatal(e)
	}
	if recoverSession(root, func() (bool, error) { return false, nil }) == nil {
		t.Fatal("active job recovered")
	}
	if e := recoverSession(root, idle); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{lock, conf, conf + ".mksign-owner"} {
		if _, e := os.Stat(p); !os.IsNotExist(e) {
			t.Fatal(p, e)
		}
	}
	write(lock, "1234\n")
	if recoverSession(root, idle) == nil {
		t.Fatal("legacy PID lock accepted")
	}
}
