package main

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPolicyReportAuthenticationAndRedaction(t *testing.T) {
	for _, tc := range []struct {
		key, origin, detail, count string
		code                       int
	}{
		{"key", "", "outside-policy scheme=javascript host=- port=- category=6 class=principal-present", "1", 204},
		{"key", "null", "native-click scheme=https host=etax-fl.ujp.gov.mk port=443 category=unknown class=principal-present", "1", 204},
		{"wrong", "", "outside-policy scheme=https host=example.org port=443 category=6 class=principal-present", "1", 403},
		{"key", "https://etax-fl.ujp.gov.mk", "outside-policy scheme=https host=example.org port=443 category=6 class=principal-present", "1", 403},
		{"key", "", "outside-policy scheme=https host=example.org/private?password=value port=443 category=6 class=principal-present", "1", 400},
		{"key", "", "http-response scheme=https host=example.org port=443 category=6 class=principal-present", "1000001", 400},
	} {
		form := url.Values{"nonce": {tc.key}, "detail": {tc.detail}, "count": {tc.count}}
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/policy-report", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		acceptPolicyReport(w, r, "key")
		if w.Code != tc.code {
			t.Fatalf("got %d want %d", w.Code, tc.code)
		}
	}
}
