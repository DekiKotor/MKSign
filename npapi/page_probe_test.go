package main

import (
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPageProbeEnvironment(t *testing.T) {
	env := strings.Join(pageProbeEnvironment([]string{"Moz_Plugin_Path=bad", "JAVA_HOME=bad", "_JAVA_OPTIONS=bad", "MOZILLA_DISABLE_PLUGINS=0", "SystemRoot=ok"}), " ")
	if env != "SystemRoot=ok MOZILLA_DISABLE_PLUGINS=1" {
		t.Fatal(env)
	}
}
func TestPageTunnelPolicy(t *testing.T) {
	for _, s := range []string{"etax-fl.ujp.gov.mk:443", "e-ujp.ujp.gov.mk:443"} {
		if _, e := pageTunnelHost(s); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"etax-fl.ujp.gov.mk:80", "etax-fl.ujp.gov.mk.:443", "etax-fl.ujp.gov.mk:443/", "x@etax-fl.ujp.gov.mk:443", "146.255.79.236:443", "localhost:443", "etax.ujp.gov.mk:443"} {
		if _, e := pageTunnelHost(s); e == nil {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"127.0.0.1", "169.254.1.1", "10.0.0.1", "100.64.1.1", "192.0.2.1", "198.18.1.1", "::1", "::ffff:127.0.0.1", "240.0.0.1"} {
		if publicPortalIP(netip.MustParseAddr(s)) {
			t.Fatal(s)
		}
	}
	if !publicPortalIP(netip.MustParseAddr("146.255.79.236")) {
		t.Fatal("public address refused")
	}
	for _, r := range []*httptest.ResponseRecorder{httptest.NewRecorder()} {
		pageTunnel(r, httptest.NewRequest("GET", "https://etax-fl.ujp.gov.mk/", nil))
		if r.Code != 403 {
			t.Fatal(r.Code)
		}
	}
}

func TestNegativePluginEvidence(t *testing.T) {
	good := NegativePluginEvidence{Complete: true, PreferencesLocked: true, NormalBrowserExit: true}
	if !good.Passed() {
		t.Fatal("complete negative report rejected")
	}
	for _, edit := range []func(*NegativePluginEvidence){
		func(e *NegativePluginEvidence) { e.Complete = false },
		func(e *NegativePluginEvidence) { e.JavaCallSucceeded = true },
		func(e *NegativePluginEvidence) { e.JavaPluginObserved = true },
		func(e *NegativePluginEvidence) { e.PreferencesLocked = false },
		func(e *NegativePluginEvidence) { e.NormalBrowserExit = false },
		func(e *NegativePluginEvidence) { e.RemainingChildren = 1 },
	} {
		bad := good
		edit(&bad)
		if bad.Passed() {
			t.Fatal("incomplete or unsafe evidence accepted")
		}
	}
}

func TestPageProxyLocks(t *testing.T) {
	for _, p := range []int{0, -1, 65536} {
		if _, e := pageProxyPolicy(p); e == nil {
			t.Fatal(p)
		}
	}
	cfg, e := pageProxyPolicy(18999)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{`lockPref("network.proxy.type", 1)`, `lockPref("network.proxy.ssl_port", 18999)`, `lockPref("network.proxy.no_proxies_on", "")`, `lockPref("plugin.state.java", 0)`, `lockPref("network.protocol-handler.expose-all", false)`, `lockPref("network.protocol-handler.expose.http", true)`, `lockPref("network.protocol-handler.expose.https", true)`, `lockPref("network.protocol-handler.expose.javascript", true)`, `lockPref("network.protocol-handler.external.javascript", false)`} {
		if !strings.Contains(cfg, v) {
			t.Fatal(v)
		}
	}
}
