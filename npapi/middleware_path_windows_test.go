package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMiddlewareNoConflictLeavesEnvironment(t *testing.T) {
	root := t.TempDir()
	env := []string{"PATH=" + root + `;C:\Windows\System32`, "ProgramFiles=" + root, "OTHER=unchanged"}
	got := configureLegacyMiddleware(env, root, root)
	if !reflect.DeepEqual(got, env) {
		t.Fatalf("unexpected PATH change: %q", got)
	}
}

func TestMiddlewareOtherModuleNames(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gclib.dll"), []byte("not a PE"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := middlewareArchitecture(filepath.Join(dir, "gclib.dll")); got != 0 {
		t.Fatal(got)
	}
	if middlewareDirKey(dir) == "" {
		t.Fatal("missing directory key")
	}
	if middlewareDirKey(`relative\path`) != "" {
		t.Fatal("relative PATH accepted as known vendor directory")
	}
}
