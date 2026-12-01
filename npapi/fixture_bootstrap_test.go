package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBootstrapCatalogAndMarker(t *testing.T) {
	dir := t.TempDir()
	javaw := filepath.Join(dir, "with space", "bin", "javaw.exe")
	if e := ensureBootstrapCatalog(dir, javaw); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "deployment.properties")
	b, e := os.ReadFile(p)
	if e != nil || bytes.Count(b, []byte("\n")) != 9 || !bytes.Contains(b, []byte("deployment.javaws.jre.0.path="+prop(javaw))) || bytes.Contains(b, []byte("expiration")) {
		t.Fatalf("%s %v", b, e)
	}
	if e = ensureBootstrapCatalog(dir, "wrong"); e != nil {
		t.Fatal(e)
	}
	b2, _ := os.ReadFile(p)
	if !bytes.Equal(b, b2) {
		t.Fatal("catalog overwritten")
	}
	if bootstrapAccepted(dir, bootstrapPayload) {
		t.Fatal("accepted before fixture")
	}
	if e = recordBootstrap(dir, bootstrapPayload); e != nil {
		t.Fatal(e)
	}
	if !bootstrapAccepted(dir, bootstrapPayload) || bootstrapAccepted(dir, "wrong") {
		t.Fatal("identity not scoped")
	}
	if e = recordBootstrap(dir, bootstrapPayload); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(bootstrapMarker(dir), []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	if bootstrapAccepted(dir, bootstrapPayload) {
		t.Fatal("stale marker accepted")
	}
}
func TestBootstrapOrdering(t *testing.T) {
	b, e := os.ReadFile("main.go")
	if e != nil {
		t.Fatal(e)
	}
	s := string(b)
	last := -1
	for _, line := range []string{"lf, e := os.OpenFile", "if e = verify(z, cache)", "cleanup, e := privateDeployment", "if boot {\n\t\tif e = preflight()", "guidedBootstrap(jre, env, guiConfirmed)", "job, e = startWindowsFixture(cmd)", "if !ping || !bridge || !pluginOK || !jvmOK", "recordBootstrap(root, hash)", "log.Print(\"FIXTURE_PASS\")"} {
		i := strings.Index(s, line)
		if i <= last {
			t.Fatalf("out of order: %q", line)
		}
		last = i
	}
}

func TestLocalJavaFixtureRecorded(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "fixture-p12.pass")
	if localJavaFixtureRecorded(dir) {
		t.Fatal("fresh account marked initialized")
	}
	if err := recordBootstrap(dir, bootstrapPayload); err != nil {
		t.Fatal(err)
	}
	if localJavaFixtureRecorded(dir) {
		t.Fatal("bootstrap without fixture accepted")
	}
	if err := os.WriteFile(marker, []byte("wrong\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if localJavaFixtureRecorded(dir) {
		t.Fatal("wrong payload accepted")
	}
	if err := os.WriteFile(marker, []byte(bootstrapPayload+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if !localJavaFixtureRecorded(dir) {
		t.Fatal("verified marker not recognized")
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if localJavaFixtureRecorded(dir) {
		t.Fatal("missing pass marker accepted")
	}
}
