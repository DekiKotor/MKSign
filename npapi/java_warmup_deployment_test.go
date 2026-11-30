package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJavaWarmupDeployment(t *testing.T) {
	dir := t.TempDir()
	jre := filepath.Join(dir, "java")
	if err := os.MkdirAll(filepath.Join(jre, "lib"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := writeJavaAcceptanceDeploymentWithWarmup(jre, dir, "", "https://external.invalid"); err == nil {
		t.Fatal("external warmup origin accepted")
	}
	if err := writeJavaAcceptanceDeploymentWithWarmup(jre, dir, "", "http://127.0.0.1:1234"); err != nil {
		t.Fatal(err)
	}
	sites, err := os.ReadFile(filepath.Join(dir, "exception.sites"))
	if err != nil || string(sites) != "https://etax-fl.ujp.gov.mk\nhttps://e-ujp.ujp.gov.mk\nhttp://127.0.0.1:1234\n" {
		t.Fatalf("unexpected exception sites: %q %v", sites, err)
	}
	props, err := os.ReadFile(filepath.Join(dir, "deployment.properties"))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{fixtureExpirationKey, "deployment.security.level", "deployment.security.validation", "deployment.security.revocation", "java.security.properties"} {
		if strings.Contains(string(props), forbidden) {
			t.Fatal("security setting changed:", forbidden)
		}
	}
}
