package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomJavaSitesSnapshot(t *testing.T) {
	s := defaultCompletionSettings()
	s.Shortcuts = append(s.Shortcuts, completionShortcut{ID: "math", Label: "Math", URL: "https://www.math.uh.edu/mathonline/JavaTest/JavaTestPage.htm", Enabled: true, UseJava: true}, completionShortcut{ID: "disabled", Label: "Off", URL: "https://off.example.org/", UseJava: true}, completionShortcut{ID: "normal", Label: "Normal", URL: "https://ordinary.example.org/", Enabled: true})
	if e := validateCompletionSettings(s); e != nil {
		t.Fatal(e)
	}
	sites := customJavaSites(s)
	if len(sites) != 1 || sites[0].Origin != "https://www.math.uh.edu" || sites[0].Exception {
		t.Fatal(sites)
	}
	for _, a := range []string{"www.math.uh.edu:443", "etax-fl.ujp.gov.mk:443"} {
		if _, e := customJavaAuthority(a, sites); e != nil {
			t.Fatal(e)
		}
	}
	for _, a := range []string{"www.math.uh.edu:80", "www.math.uh.edu.evil.org:443", "ordinary.example.org:443", "off.example.org:443", "127.0.0.1:443"} {
		if _, e := customJavaAuthority(a, sites); e == nil {
			t.Fatal(a)
		}
	}
	if _, e := generalTarget(s, "default", "math"); e == nil {
		t.Fatal("Java shortcut routed into general mode")
	}
	if _, e := generalTarget(s, "default", "normal"); e != nil {
		t.Fatal(e)
	}
	prefs := generalLockedPrefs("default", "https://ordinary.example.org/", "http://127.0.0.1:1234", "token", s)
	if strings.Contains(prefs, "www.math.uh.edu") {
		t.Fatal("Java site leaked into plugin-off shortcut list")
	}
	for _, v := range []string{"http://www.math.uh.edu/", "https://user@www.math.uh.edu/", "https://www.math.uh.edu:444/", "https://127.0.0.1/", "https://www.math.uh.edu/#foo", "https://etax-fl.ujp.gov.mk/other"} {
		if _, e := customJavaOrigin(v); e == nil {
			t.Fatal(v)
		}
	}
	s.Shortcuts[2].UseJava = false
	s.Shortcuts[2].JavaException = true
	if validateCompletionSettings(s) == nil {
		t.Fatal("implicit exception")
	}
}
func TestCustomJavaDeploymentExplicitException(t *testing.T) {
	dir := t.TempDir()
	jre := filepath.Join(dir, "java")
	if e := os.MkdirAll(filepath.Join(jre, "lib"), 0700); e != nil {
		t.Fatal(e)
	}
	sites := []customJavaSite{{ID: "plain", Origin: "https://plain.example.org"}, {ID: "legacy", Origin: "https://legacy.example.org", Exception: true}}
	if e := writeJavaAcceptanceDeployment(jre, dir, sites...); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "exception.sites"))
	if e != nil || string(b) != "https://etax-fl.ujp.gov.mk\nhttps://e-ujp.ujp.gov.mk\nhttps://legacy.example.org\n" {
		t.Fatal(string(b), e)
	}
}
func TestCustomJavaFullBrowserSelection(t *testing.T) {
	store, e := newSettingsStore(filepath.Join(t.TempDir(), "settings.json"))
	if e != nil {
		t.Fatal(e)
	}
	s := store.get()
	s.EnableFullBrowsing = true
	s.DefaultNavigationScope = "full"
	s.Shortcuts = append(s.Shortcuts, completionShortcut{ID: "math", Label: "Math", URL: "https://www.math.uh.edu/mathonline/JavaTest/JavaTestPage.htm", Enabled: true, UseJava: true}, completionShortcut{ID: "normal", Label: "Normal", URL: "https://ordinary.example.org/", Enabled: true})
	if e = store.save(s); e != nil {
		t.Fatal(e)
	}
	prefs := generalLockedPrefs("full", "about:blank", "http://127.0.0.1:1234", "token", s)
	if !strings.Contains(prefs, "www.math.uh.edu") || !strings.Contains(prefs, `lockPref("plugin.state.java",0)`) {
		t.Fatal("full mode should display Java shortcut but keep plugin off")
	}
	if e = store.selectJavaShortcut("normal"); e == nil || store.get().DefaultNavigationScope != "full" {
		t.Fatal("unapproved selection")
	}
	if e = store.selectJavaShortcut("math"); e != nil {
		t.Fatal(e)
	}
	got := store.get()
	if got.DefaultNavigationScope != "default" || got.DefaultProfileID != "math" || got.LastProfileID != "math" || got.StartupMode != "browser" {
		t.Fatal(got)
	}
}
