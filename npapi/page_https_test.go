package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestPageRelayTLS(t *testing.T) {
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("complete TLS response")) }))
	defer origin.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "CONNECT" || r.Host != origin.Listener.Addr().String() {
			http.Error(w, "denied", 403)
			return
		}
		c, e := net.DialTimeout("tcp", r.Host, time.Second)
		if e != nil {
			http.Error(w, "dial failed", 502)
			return
		}
		servePageRelay(w, c, "test-only")
	}))
	defer proxy.Close()
	p, _ := url.Parse(proxy.URL)
	client := origin.Client()
	transport := client.Transport.(*http.Transport)
	transport.Proxy = http.ProxyURL(p)
	defer transport.CloseIdleConnections()
	client.Timeout = 5 * time.Second
	r, e := client.Get(origin.URL)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	b, e := io.ReadAll(r.Body)
	if e != nil || string(b) != "complete TLS response" || r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
		t.Fatal(string(b), e)
	}
}

func TestWindowsPortalThroughRelay(t *testing.T) {
	if os.Getenv("MKSIGN_VERIFY_PORTALS") != "1" {
		t.Skip("explicit Windows public HTTPS check only")
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	srv := &http.Server{Handler: http.HandlerFunc(pageTunnel), ReadHeaderTimeout: 5 * time.Second}
	defer srv.Close()
	go srv.Serve(listener)
	for _, target := range []string{"https://etax-fl.ujp.gov.mk/", "https://e-ujp.ujp.gov.mk/ureg/login.seam"} {
		for _, proxy := range []string{"", "http://" + listener.Addr().String()} {
			args := []string{"--proxy", proxy, "--max-time", "15", "-sS", "-o", "NUL", "-w", "%{http_code} ssl=%{ssl_verify_result}", target}
			out, e := exec.Command("curl.exe", args...).CombinedOutput()
			if e != nil || !strings.Contains(string(out), "200 ssl=0") {
				t.Errorf("%s proxy=%t %s %v", target, proxy != "", out, e)
			} else {
				t.Logf("%s proxy=%t %s", target, proxy != "", out)
			}
		}
	}
}
