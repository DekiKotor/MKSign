package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNativeInputRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path, origin string
		code                 int
	}{
		{"GET", "/", "", 200}, {"GET", "/input-redirect", "", 302}, {"GET", "/input-frame", "", 200}, {"GET", "/input-popup", "", 200},
		{"POST", "/input-post", "http://127.0.0.1:1234", 200}, {"POST", "/input-ajax", "http://127.0.0.1:1234", 204},
		{"POST", "/input-event/keyboard", "http://127.0.0.1:1234", 204}, {"POST", "/input-ajax", "https://evil.invalid", 403},
	} {
		r := httptest.NewRequest(tc.method, "http://127.0.0.1:1234"+tc.path, strings.NewReader("not logged"))
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		if !serveNativeInput(w, r) || w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
	if !strings.Contains(nativeInputJS, "e.isTrusted") {
		t.Fatal("native event check missing")
	}
}
