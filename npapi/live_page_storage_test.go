package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLivePageStorageRecovery(t *testing.T) {
	root := t.TempDir()
	put := func(name string) {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"live-page-123/browser/data", "live-page-456/java/data", "payload/java/bin/java.exe", "general-full-profile-v1/data", "fixture-p12.pass", "live-page-user/data", "native-java-registry-backup.json"} {
		put(name)
	}
	idle := func() (bool, error) { return true, nil }
	if n, err := clearAbandonedLivePages(root, idle); n != 0 || err == nil {
		t.Fatal(n, err)
	}
	if err := os.Remove(filepath.Join(root, "native-java-registry-backup.json")); err != nil {
		t.Fatal(err)
	}
	if n, err := clearAbandonedLivePages(root, func() (bool, error) { return false, nil }); n != 0 || err == nil {
		t.Fatal(n, err)
	}
	if n, err := clearAbandonedLivePages(root, idle); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	for _, name := range []string{"live-page-123", "live-page-456"} {
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatal(name, err)
		}
	}
	for _, name := range []string{"payload/java/bin/java.exe", "general-full-profile-v1/data", "fixture-p12.pass", "live-page-user/data"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatal(name, err)
		}
	}
	if n, err := clearAbandonedLivePages(root, idle); n != 0 || err != nil {
		t.Fatal(n, err)
	}
}
func TestLivePageStorageLink(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	file := filepath.Join(outside, "keep")
	if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "live-page-789")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	if err := removeLivePageWorkspace(root, dir); err == nil {
		t.Fatal("accepted link")
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}
	if err := removeLivePageWorkspace(root, outside); err == nil {
		t.Fatal("accepted unrelated directory")
	}
}
