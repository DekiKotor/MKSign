package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPageAttestation(t *testing.T) {
	var armed atomic.Bool
	var forwarded int
	tunnel := guardedPageTunnel(&armed, func(w http.ResponseWriter, r *http.Request) { forwarded++; w.WriteHeader(204) })
	connect := func(want int) {
		w := httptest.NewRecorder()
		tunnel(w, httptest.NewRequest("CONNECT", "etax-fl.ujp.gov.mk:443", nil))
		if w.Code != want {
			t.Fatal(w.Code)
		}
	}
	attest := func(body, origin string, want int) {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/policy", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		acceptPagePolicy(w, r, "test-key", &armed)
		if w.Code != want {
			t.Fatalf("attestation got %d want %d", w.Code, want)
		}
	}
	connect(403)
	attest("nonce=wrong&chrome=true&plugin=true&proxy=true&navigation=true", "", 403)
	attest("nonce=test-key&chrome=true&proxy=true&navigation=true", "", 422)
	attest("nonce=test-key&chrome=true&plugin=true&navigation=true", "", 422)
	attest("nonce=test-key&chrome=true&plugin=true&proxy=true&navigation=true", "https://etax-fl.ujp.gov.mk", 403)
	connect(403)
	attest("nonce=test-key&chrome=true&plugin=true&proxy=true&navigation=true", "", 204)
	connect(204)
	if forwarded != 1 {
		t.Fatal(forwarded)
	}
}
