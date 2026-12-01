package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestShellInstall(t *testing.T) {
	p := t.TempDir()
	if e := installShell(p); e != nil {
		t.Fatal(e)
	}
	f := filepath.Join(p, "extensions", "app-shell@mksign.local.xpi")
	b, e := os.ReadFile(f)
	if e != nil {
		t.Fatal(e)
	}
	want, e := assets.ReadFile("assets/app-shell.xpi")
	if e != nil || !bytes.Equal(b, want) {
		t.Fatal("wrong XPI")
	}
	if e := installShell(p); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(f, []byte("unexpected"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := installShell(p); e == nil {
		t.Fatal("overwrote unexpected file")
	}
}

func TestShellCSS(t *testing.T) {
	p := t.TempDir()
	if e := installShell(p); e != nil {
		t.Fatal(e)
	}
	f := filepath.Join(p, "chrome", "userChrome.css")
	b, e := os.ReadFile(f)
	if e != nil {
		t.Fatal(e)
	}
	want, e := assets.ReadFile("assets/app-shell.css")
	if e != nil || !bytes.Equal(b, want) {
		t.Fatal("wrong CSS")
	}
	if e = os.WriteFile(f, []byte("unexpected"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = installShell(p); e == nil {
		t.Fatal("overwrote existing chrome stylesheet")
	}
}

func TestGeneralShellUpgradeRefusesUnknown(t *testing.T) {
	p := t.TempDir()
	if e := installShell(p); e != nil {
		t.Fatal(e)
	}
	if e := upgradeGeneralShell(p); e != nil {
		t.Fatal(e)
	}
	f := filepath.Join(p, "extensions", "app-shell@mksign.local.xpi")
	if e := os.WriteFile(f, []byte("unknown"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := upgradeGeneralShell(p); e == nil {
		t.Fatal("accepted unknown XPI")
	}
	v, e := os.ReadFile(f)
	if e != nil || string(v) != "unknown" {
		t.Fatal("modified unknown XPI")
	}
}

func TestFixtureShellProfile(t *testing.T) {
	session := t.TempDir()
	legacy := filepath.Join(session, "profile-native-v06-completion")
	old := filepath.Join(legacy, "extensions", "app-shell@mksign.local.xpi")
	if err := os.MkdirAll(filepath.Dir(old), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("old diagnostic shell"), 0600); err != nil {
		t.Fatal(err)
	}
	profile, err := fixtureShellProfile(session)
	if err != nil {
		t.Fatal(err)
	}
	if profile == legacy || filepath.Dir(profile) != session {
		t.Fatalf("unsafe profile: %s", profile)
	}
	if err := installShell(profile); err != nil {
		t.Fatal(err)
	}
	again, err := fixtureShellProfile(session)
	if err != nil || again != profile {
		t.Fatalf("profile not stable: %s %v", again, err)
	}
	if err := installShell(again); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(old); err != nil || string(b) != "old diagnostic shell" {
		t.Fatal("legacy profile modified")
	}
	current := filepath.Join(profile, "extensions", "app-shell@mksign.local.xpi")
	if err := os.WriteFile(current, []byte("unknown"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := installShell(profile); err == nil {
		t.Fatal("overwrote unknown current shell")
	}
}
