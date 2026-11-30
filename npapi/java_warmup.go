package main

import (
	_ "embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
)

// The startup fixture is the existing signed, synthetic applet. It is served
// only by the current session's loopback listener, never from a portal.
//
//go:embed assets/java-warmup.js
var javaWarmupScript []byte

const javaWarmupPath = "/java-startup/"

func validJavaWarmupOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return false
	}
	host, port, err := net.SplitHostPort(u.Host)
	n, numberErr := strconv.Atoi(port)
	return err == nil && numberErr == nil && host == "127.0.0.1" && n > 0 && n <= 65535 && strconv.Itoa(n) == port
}

func serveJavaWarmup(w http.ResponseWriter, r *http.Request, host string, enabled bool, armed *atomic.Bool, fixtureAssets fs.FS) bool {
	if !strings.HasPrefix(r.URL.Path, javaWarmupPath) {
		return false
	}
	if !enabled || !armed.Load() || r.Host != host || r.URL.RawQuery != "" || r.URL.ForceQuery || r.URL.RawPath != "" || (r.Method != "GET" && r.Method != "HEAD") || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) {
		http.Error(w, "Java startup denied", 403)
		return true
	}
	if ref := r.Referer(); ref != "" && ref != "http://"+host+"/" && ref != "http://"+host+javaWarmupPath {
		http.Error(w, "Java startup denied", 403)
		return true
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; object-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	switch r.URL.Path {
	case javaWarmupPath:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><meta charset="utf-8"><title>MKSign - Initializing Java</title></head><body><h2>MKSign - Initializing Java / Иницијализација на Java</h2><p>Preparing the bundled Java runtime. No token, PIN or document is used. Respond to native Java security prompts only if you recognize the local MKSign test applet.</p><p>Се подготвува Java. Не се користат токен, ПИН или документ.</p><p id="startup-status" data-state="waiting">Waiting for Java / Се чека Java...</p><applet id="fixture" code="FixtureApplet.class" archive="/java-startup/fixture.jar" width="420" height="90" MAYSCRIPT><param name="scriptable" value="true"><param name="java_version" value="1.8.0_291"></applet><script src="/java-startup/start.js"></script></body></html>`)
	case javaWarmupPath + "start.js":
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write(javaWarmupScript)
	case javaWarmupPath + "fixture.jar":
		b, err := fs.ReadFile(fixtureAssets, "assets/fixture.jar")
		if err != nil {
			http.Error(w, "Startup fixture unavailable", 500)
			return true
		}
		w.Header().Set("Content-Type", "application/java-archive")
		_, _ = w.Write(b)
	default:
		http.NotFound(w, r)
	}
	return true
}
