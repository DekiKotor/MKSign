package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstitutionProfileAndSession(t *testing.T) {
	root := t.TempDir()
	p, e := desktopInstitutions(root)
	if e != nil || len(p) != 2 {
		t.Fatal(p, e)
	}
	if _, e = readInstitution([]byte(`{"id":"redirect","schema_version":1,"entry_url":"https://example.org/x","ui_origins":["https://example.com"]}`)); e == nil {
		t.Fatal("wrong origin accepted")
	}
	h := institutionDesktopHandler("127.0.0.1:12345", "nonce", false, "", "Java", root, p, func(string) {}, func() []string { return []string{"certificate unverified"} })
	test := func(method, path, body string, status int, token string) {
		r := httptest.NewRequest(method, "http://127.0.0.1:12345"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != status || !strings.Contains(w.Body.String(), token) {
			t.Fatalf("%s %d %s", path, w.Code, w.Body.String())
		}
	}
	test("GET", "/", "", 200, p[0].URL)
	test("POST", "/institution/open", "nonce=nonce&id=unknown", 403, "Unapproved")
	test("POST", "/institution/open", "nonce=nonce&id="+p[1].ID, 204, "")
	test("GET", "/", "", 200, `value="`+p[1].ID+`" selected`)
	test("GET", "/institution/fixture?id="+p[1].ID+"&note=retained", "", 200, "retained")
	test("GET", "/institution/redirect", "", 404, "")
	test("POST", "/diagnostics/token", "nonce=nonce", 200, "certificate unverified")
	if got, _ := os.ReadFile(filepath.Join(root, "selected-institution.txt")); strings.TrimSpace(string(got)) != p[1].ID {
		t.Fatal(string(got))
	}
}
func TestNativePEArchitecture(t *testing.T) {
	if !strings.Contains(dllStatus(filepath.Join(t.TempDir(), "missing.dll")), "absent") {
		t.Fatal("missing not reported")
	}
	f := filepath.Join(t.TempDir(), "fixture.dll")
	b := make([]byte, 96)
	copy(b, []byte("\x4c\x01"))
	b[19] = 0x20
	if e := os.WriteFile(f, b, 0600); e != nil {
		t.Fatal(e)
	}
	if v := dllStatus(f); !strings.Contains(v, "x86 architecture matches") {
		t.Fatal(v)
	}
	b[0], b[1] = 0x64, 0x86
	if e := os.WriteFile(f, b, 0600); e != nil {
		t.Fatal(e)
	}
	if v := dllStatus(f); !strings.Contains(v, "incompatible with x86 JVM") {
		t.Fatal(v)
	}
}
