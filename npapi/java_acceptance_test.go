package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJavaAcceptancePolicySeparation(t *testing.T) {
	for _, mode := range []bool{false, true} {
		p, e := pageProxyPolicyMode(49173, mode)
		if e != nil {
			t.Fatal(e)
		}
		state := `lockPref("plugin.state.java", 0)`
		if mode {
			state = `lockPref("plugin.state.java", 2)`
		}
		if !strings.Contains(p, state) || !strings.Contains(p, `lockPref("plugin.scan.plid.all", false)`) {
			t.Fatal(p)
		}
		src := filepath.Join(t.TempDir(), "palemoon.exe")
		if e = os.WriteFile(src, []byte("browser-fixture"), 0600); e != nil {
			t.Fatal(e)
		}
		dst, e := stagePageBrowserMode(t.TempDir(), src, mode)
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(filepath.Dir(dst), "mksign-page.cfg"))
		if e != nil {
			t.Fatal(e)
		}
		expected := `lockPref("plugin.disable", true)`
		if mode {
			expected = `lockPref("plugin.disable", false)`
		}
		if !strings.Contains(string(b), expected) || !strings.Contains(string(b), `lockPref("plugin.default.state", 0)`) {
			t.Fatal(string(b))
		}
	}
	if liveGate("live-java") == nil {
		t.Fatal("production live Java gate changed")
	}
}
func TestJavaAcceptanceEnvironmentAndDeployment(t *testing.T) {
	dir := t.TempDir()
	jre := filepath.Join(dir, "java")
	if e := os.MkdirAll(filepath.Join(jre, "lib"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := writeJavaAcceptanceDeployment(jre, dir); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "deployment.properties"))
	if e != nil {
		t.Fatal(e)
	}
	for _, key := range []string{"deployment.expiration.check.enabled", "deployment.security.level", "deployment.security.validation", "deployment.security.revocation", "deployment.security.browser.keystore.use", "java.security.properties"} {
		if strings.Contains(string(b), key) {
			t.Fatalf("unexpected security override: %s", key)
		}
	}
	if b, e := os.ReadFile(filepath.Join(dir, "exception.sites")); e != nil || string(b) != "https://etax-fl.ujp.gov.mk\nhttps://e-ujp.ujp.gov.mk\n" {
		t.Fatal("expected exactly two UJP exception sites", e)
	}
	if e := writeJavaAcceptanceDeployment(jre, dir); e == nil {
		t.Fatal("overwrote config")
	}
	env := javaAcceptanceEnv([]string{"MOZILLA_DISABLE_PLUGINS=1", "_JAVA_OPTIONS=bad", "JAVA_TOOL_OPTIONS=bad", "JDK_JAVA_OPTIONS=bad", "MOZ_PLUGIN_PATH=bad", "JAVA_HOME=bad", "keep=ok"}, jre, filepath.Join(jre, "bin", "plugin2", "npjp2.dll"), filepath.Join(dir, "cacerts"))
	s := strings.Join(env, "\n")
	for _, v := range []string{"MOZILLA_DISABLE_PLUGINS=", "_JAVA_OPTIONS=", "JDK_JAVA_OPTIONS=", "JAVA_TOOL_OPTIONS=bad", "MOZ_PLUGIN_PATH=bad", "JAVA_HOME=bad"} {
		if strings.Contains(s, v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"keep=ok", "JAVA_HOME=" + jre, "MOZ_PLUGIN_PATH=" + filepath.Join(jre, "bin", "plugin2"), "JAVA_TOOL_OPTIONS=-Djavax.net.ssl.trustStore="} {
		if !strings.Contains(s, v) {
			t.Fatal(v)
		}
	}
}

func TestFixtureExactPrivateVersion(t *testing.T) {
	for _, object := range []bool{false, true} {
		ordinary := fixtureAppletMarkup(object, false)
		pinned := fixtureAppletMarkup(object, true)
		param := `<param name="java_version" value="1.8.0_291">`
		if strings.Contains(ordinary, "java_version") || strings.Count(pinned, param) != 1 || strings.Replace(pinned, param, "", 1) != ordinary {
			t.Fatalf("unexpected fixture version markup: %s", pinned)
		}
	}
}
