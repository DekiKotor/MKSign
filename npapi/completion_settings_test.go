package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCompletionSettings(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	s, e := newSettingsStore(p)
	if e != nil {
		t.Fatal(e)
	}
	v := s.get()
	v.Language = "en"
	v.Shortcuts = append(v.Shortcuts, completionShortcut{"custom", "Example", "https://example.com/", true, false, false})
	if e = s.save(v); e != nil {
		t.Fatal(e)
	}
	s, e = newSettingsStore(p)
	if e != nil || s.get().Language != "en" || len(s.get().Shortcuts) != 3 {
		t.Fatal(e)
	}
	v.Shortcuts[2].URL = "javascript:alert(1)"
	if s.save(v) == nil {
		t.Fatal("invalid accepted")
	}
	v.Shortcuts[2].URL = "https://user:pass@example.com/"
	if s.save(v) == nil {
		t.Fatal("credentials accepted")
	}
	if _, e = decodeCompletionSettings(strings.NewReader(`{"version":1,"javaEnabled":true}`)); e == nil {
		t.Fatal("unknown property accepted")
	}
}

func TestCompletionSettingsLegacyCompatibility(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	s, err := newSettingsStore(p)
	if err != nil || s.get().LegacyJavaCompatibility {
		t.Fatal("must default off", err)
	}
	v := s.get()
	v.LegacyJavaCompatibility = true
	if err = s.save(v); err != nil {
		t.Fatal(err)
	}
	s, err = newSettingsStore(p)
	if err != nil || !s.get().LegacyJavaCompatibility {
		t.Fatal("choice not saved", err)
	}
	v = s.get()
	v.LegacyJavaCompatibility = false
	if err = s.save(v); err != nil {
		t.Fatal(err)
	}
	s, err = newSettingsStore(p)
	if err != nil || s.get().LegacyJavaCompatibility {
		t.Fatal("choice not cleared", err)
	}
}
