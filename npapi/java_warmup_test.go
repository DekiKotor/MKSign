package main

import (
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
)

func TestJavaWarmupOrigin(t *testing.T) {
	for _, good := range []string{"http://127.0.0.1:1", "http://127.0.0.1:49173", "http://127.0.0.1:65535"} {
		if !validJavaWarmupOrigin(good) {
			t.Fatal(good)
		}
	}
	for _, bad := range []string{"http://localhost:49173", "https://127.0.0.1:49173", "http://127.0.0.1", "http://127.0.0.1:0", "http://127.0.0.1:65536", "http://127.0.0.1:49173/", "http://127.0.0.1:49173?", "http://127.0.0.1:49173#x", "http://user@127.0.0.1:49173", "http://127.0.0.2:49173", "http://example.org:49173"} {
		if validJavaWarmupOrigin(bad) {
			t.Fatal(bad)
		}
	}
}
func TestJavaWarmupRoutes(t *testing.T) {
	const host = "127.0.0.1:1234"
	var armed atomic.Bool
	synthetic := fstest.MapFS{"assets/fixture.jar": {Data: []byte("synthetic test bytes; not a JAR")}}
	request := func(method, path, origin, referer, requestHost string, enabled bool, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://"+host+path, nil)
		r.Host = requestHost
		r.Header.Set("Origin", origin)
		r.Header.Set("Referer", referer)
		w := httptest.NewRecorder()
		if !serveJavaWarmup(w, r, host, enabled, &armed, synthetic) || w.Code != want {
			t.Fatalf("%s %s: status=%d want=%d", method, path, w.Code, want)
		}
		return w
	}
	request("GET", javaWarmupPath, "", "", host, true, 403)
	armed.Store(true)
	request("GET", javaWarmupPath, "", "", host, false, 403)
	w := request("GET", javaWarmupPath, "", "", host, true, 200)
	if !strings.Contains(w.Body.String(), `name="java_version" value="1.8.0_291"`) || !strings.Contains(w.Body.String(), `archive="/java-startup/fixture.jar"`) || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("missing startup markup or policy")
	}
	w = request("GET", javaWarmupPath+"fixture.jar", "", "http://"+host+javaWarmupPath, host, true, 200)
	if w.Body.String() != "synthetic test bytes; not a JAR" || w.Header().Get("Content-Type") != "application/java-archive" {
		t.Fatal("unexpected fixture content")
	}
	request("GET", javaWarmupPath+"start.js", "http://"+host, "", host, true, 200)
	request("POST", javaWarmupPath, "", "", host, true, 403)
	request("GET", javaWarmupPath, "https://example.org", "", host, true, 403)
	request("GET", javaWarmupPath, "", "https://example.org/", host, true, 403)
	request("GET", javaWarmupPath, "", "", "other.invalid", true, 403)
	request("GET", javaWarmupPath+"fixture.jar?x=1", "", "", host, true, 403)
	request("GET", javaWarmupPath+"other.jar", "", "", host, true, 404)
	w = httptest.NewRecorder()
	if serveJavaWarmup(w, httptest.NewRequest("GET", "http://"+host+"/native/settings", nil), host, true, &armed, synthetic) {
		t.Fatal("intercepted other route")
	}
}
