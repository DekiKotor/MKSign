package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogAgentEvidence(t *testing.T) {
	d := t.TempDir()
	pids := map[int]bool{1: true}
	if verifyCatalogAgent(d, pids) == nil {
		t.Fatal("absent agent accepted")
	}
	for _, c := range []struct {
		lines string
		ok    bool
	}{
		{"1 START\n1 TRANSFORM\n2 SELECT x\n", false},
		{"1 START\n1 TRANSFORM\n1 SELECT x\n", false},
		{"2 START\n2 TRANSFORM\n2 FILTER_ENTER\n2 SELECT x\n", false},
		{"1 START\n1 TRANSFORM\n1 FILTER_ENTER\n1 SELECT x\n", true},
		{"1 START\n1 TRANSFORM\n1 FILTER_ENTER\n1 SELECT x\n2 REJECT invalid\n", false},
	} {
		if err := os.WriteFile(filepath.Join(d, "catalog-events.txt"), []byte(c.lines), 0600); err != nil {
			t.Fatal(err)
		}
		if (verifyCatalogAgent(d, pids) == nil) != c.ok {
			t.Fatalf("unexpected evidence result: %q", c.lines)
		}
	}
}
func TestCatalogAgentFreshSession(t *testing.T) {
	d := t.TempDir()
	a, e := newCatalogAgentSession(d)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(a, "catalog-events.txt"), []byte("1 START\n1 TRANSFORM\n1 FILTER_ENTER\n1 SELECT x\n"), 0600); e != nil {
		t.Fatal(e)
	}
	b, e := newCatalogAgentSession(d)
	if e != nil {
		t.Fatal(e)
	}
	if a == b || verifyCatalogAgent(b, map[int]bool{1: true}) == nil {
		t.Fatal("stale evidence accepted")
	}
}
func TestCatalogAgentProcessIdentity(t *testing.T) {
	d := t.TempDir()
	b := filepath.Join(d, "browser")
	j := filepath.Join(d, "java")
	plugin := filepath.Join(j, "bin", "plugin2", "npjp2.dll")
	jvm := filepath.Join(j, "bin", "client", "jvm.dll")
	list := []proc{
		{pid: 1, path: filepath.Join(b, "palemoon.exe")},
		{pid: 2, ppid: 1, path: filepath.Join(b, "plugin-container.exe"), modules: []string{plugin, jvm}},
		{pid: 3, ppid: 2, path: filepath.Join(j, "bin", "jp2launcher.exe"), modules: []string{jvm}},
		{pid: 4, ppid: 99, path: filepath.Join(b, "plugin-container.exe"), modules: []string{plugin, jvm}},
		{pid: 5, ppid: 2, path: filepath.Join(j, "bin", "jp2launcher.exe"), modules: []string{filepath.Join(d, "external", "jvm.dll")}},
	}
	plugins, children := map[int]bool{}, map[int]bool{}
	observeCatalogProcesses(list, 1, b, j, plugins, children)
	if len(plugins) != 1 || !plugins[2] || len(children) != 1 || !children[3] {
		t.Fatalf("unexpected observations: %v %v", plugins, children)
	}
}
