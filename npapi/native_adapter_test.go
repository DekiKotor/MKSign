package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNativeTopLevelAndTrustedActions(t *testing.T) {
	calls, probes := 0, 0
	h := nativeHandler("127.0.0.1:1234", "private-key", func() { calls++ }, func() []string { probes++; return []string{"unverified"} })
	check := func(method, url, body, origin string, code int) string {
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != code {
			t.Fatalf("%s: %d", url, w.Code)
		}
		return w.Body.String()
	}
	root := "http://127.0.0.1:1234"
	html := check("GET", root+"/", "", "", 200)
	if strings.Contains(html, "iframe") || strings.Contains(html, "private-key") || !strings.Contains(html, "Session continuity") {
		t.Fatal(html)
	}
	check("GET", "https://etax-fl.ujp.gov.mk/", "", "", 403)
	check("GET", root+"/institution/redirect", "", "", 404)
	check("POST", root+"/native/fixture", "nonce=private-key", "https://etax-fl.ujp.gov.mk", 403)
	check("POST", root+"/native/fixture", "nonce=wrong", "", 403)
	for i := 0; i < 2; i++ {
		check("POST", root+"/native/fixture", "nonce=private-key", "", 200)
	}
	if s := check("POST", root+"/native/middleware", "nonce=private-key", "", 200); !strings.Contains(s, "unverified") {
		t.Fatal(s)
	}
	if calls != 1 || probes != 1 {
		t.Fatal(calls, probes)
	}
}
