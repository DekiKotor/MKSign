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
