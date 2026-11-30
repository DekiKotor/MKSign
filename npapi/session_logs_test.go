package main

import (
	"fmt"
	"os"
	"testing"
)

func TestSessionLogRotation(t *testing.T) {
	d := t.TempDir()
	for i := 0; i < 12; i++ {
		f, e := openSessionLog(d, fmt.Sprintf("%02d", i))
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	entries, e := os.ReadDir(d)
	if e != nil || len(entries) != 10 || entries[0].Name() != "02.log" {
		t.Fatalf("unexpected retention: %v %v", entries, e)
	}
}

func TestActiveLogBound(t *testing.T) {
	p := t.TempDir() + "/active.log"
	f, e := openBoundedLog(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 128)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 10; i++ {
		if _, e = f.Write(make([]byte, 90)); e != nil {
			t.Fatal(e)
		}
		info, e := os.Stat(p)
		if e != nil || info.Size() > 128 {
			t.Fatalf("size %v %v", info, e)
		}
	}
	if n, e := f.Write(make([]byte, 512)); e != nil || n != 512 {
		t.Fatalf("oversized write %d %v", n, e)
	}
	f.Close()
	info, e := os.Stat(p)
	if e != nil || info.Size() > 128 {
		t.Fatal(info, e)
	}
}
