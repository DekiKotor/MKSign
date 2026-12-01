package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiagnosticLifetimeWorkspace(t *testing.T) {
	root := t.TempDir()
	put := func(p string) {
		t.Helper()
		path := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("fixture/logs/trace.log")
	put("fixture/profile/data")
	put("payload/java/bin/java.exe")
	put("fixture-p12.pass")
	put("java-bootstrap-guided-javacpl-v1.pass")
	put("native-java-registry-backup.json")
	idle := func() (bool, error) { return true, nil }
	if clearFixtureWorkspace(root, idle) == nil {
		t.Fatal("deleted pending registry recovery")
	}
	if err := os.Remove(filepath.Join(root, "native-java-registry-backup.json")); err != nil {
		t.Fatal(err)
	}
	put("payload/java/lib/deployment.config.mksign-owner")
	if clearFixtureWorkspace(root, idle) == nil {
		t.Fatal("deleted pending deployment recovery")
	}
	if err := os.Remove(filepath.Join(root, "payload/java/lib/deployment.config.mksign-owner")); err != nil {
		t.Fatal(err)
	}
	if clearFixtureWorkspace(root, func() (bool, error) { return false, nil }) == nil {
		t.Fatal("deleted active workspace")
	}
	if _, err := os.Stat(filepath.Join(root, "fixture/logs/trace.log")); err != nil {
		t.Fatal(err)
	}
	if err := clearFixtureWorkspace(root, idle); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "fixture")); !os.IsNotExist(err) {
		t.Fatal("fixture retained", err)
	}
	for _, p := range []string{"payload/java/bin/java.exe", "fixture-p12.pass", "java-bootstrap-guided-javacpl-v1.pass"} {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Fatal(err)
		}
	}
}
func TestDiagnosticLifetimeHistory(t *testing.T) {
	h := &diagnosticHistory{}
	for i := 0; i < 12; i++ {
		w := h.start()
		w.Write([]byte("SESSION_START id=SECRET\nPAGE_HTTP_STATUS host=SECRET\nSESSION_END id=SECRET\n"))
	}
	s := h.snapshot()
	if len(s) != 10 {
		t.Fatal(len(s))
	}
	for _, x := range s {
		if !x.ended || strings.Contains(x.text, "SECRET") || !strings.Contains(x.text, "PAGE_HTTP_STATUS") {
			t.Fatal(x)
		}
	}
}

func TestDiagnosticLifetimeLateWriter(t *testing.T) {
	h := &diagnosticHistory{}
	old := h.start()
	for i := 0; i < 12; i++ {
		h.start()
	}
	old.Write([]byte("RUN_FAILURE old\n"))
	for _, x := range h.snapshot() {
		if strings.Contains(x.text, "RUN_FAILURE") {
			t.Fatal("evicted session polluted another session")
		}
	}
}
