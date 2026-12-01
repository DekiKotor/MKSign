package main

import (
	"archive/zip"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestDiagnosticPrivacy(t *testing.T) {
	d := t.TempDir()
	h := &diagnosticHistory{}
	w := h.start()
	w.Write([]byte("2026/11/28 13:00:00 PAGE_HTTP_STATUS password=SECRET\nRAW_COOKIE SECRET\nSESSION_END id=SECRET\n"))
	v := defaultCompletionSettings()
	v.Shortcuts[0].Label = "SECRET"
	v.Shortcuts[0].URL = "https://example.org/?token=SECRET"
	p, e := captureReport(h.snapshot(), d, reportSnapshot{Settings: v, JavaHealth: "not-run"})
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, _ := io.ReadAll(r)
		r.Close()
		if strings.Contains(string(b), "SECRET") {
			t.Fatalf("secret leaked in %s", f.Name)
		}
	}
}
func TestDiagnosticAuthentication(t *testing.T) {
	for _, x := range []struct {
		origin, key string
		ok          bool
	}{{"", "good", true}, {"https://example.com", "good", false}, {"", "bad", false}} {
		v := url.Values{"nonce": {x.key}}
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/native/report", strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", x.origin)
		if authenticatedNative(httptest.NewRecorder(), r, "127.0.0.1:1234", "good") != x.ok {
			t.Fatal(x)
		}
	}
}
