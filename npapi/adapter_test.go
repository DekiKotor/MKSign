package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestAdapterStaging(t *testing.T) {
	p := t.TempDir()
	if e := installAdapter(p); e != nil {
		t.Fatal(e)
	}
	if e := installAdapter(p); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(p, "extensions", "ujp-compat@mksign.local.xpi")
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil || len(z.File) != 2 {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, []byte("wrong"), 0600); e != nil {
		t.Fatal(e)
	}
	if installAdapter(p) == nil {
		t.Fatal("overwrote unexpected adapter")
	}
}
