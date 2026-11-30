package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJavaExpirationProbeConfiguration(t *testing.T) {
	for _, arm := range []string{"", "control", "private", "compatibility", "invalid"} {
		t.Run(arm, func(t *testing.T) {
			dir := t.TempDir()
			jre := filepath.Join(dir, "java")
			if err := os.MkdirAll(filepath.Join(jre, "lib"), 0700); err != nil {
				t.Fatal(err)
			}
			err := writeJavaAcceptanceDeploymentForProbe(jre, dir, arm)
			if arm == "invalid" {
				if err == nil {
					t.Fatal("invalid arm accepted")
				}
				if _, e := os.Stat(filepath.Join(dir, "deployment.properties")); !os.IsNotExist(e) {
					t.Fatal("invalid arm changed state")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "deployment.properties"))
			if err != nil {
				t.Fatal(err)
			}
			s := string(raw)
			expiration := fixtureExpirationKey + "=false\n" + fixtureExpirationKey + ".locked\n"
			if strings.Contains(s, fixtureExpirationKey) != (arm == "private" || arm == "compatibility") || ((arm == "private" || arm == "compatibility") && !strings.Contains(s, expiration)) {
				t.Fatal("wrong expiration policy", s)
			}
			for _, k := range []string{"deployment.trace", "deployment.log"} {
				if strings.Contains(s, k+"=true\n"+k+".locked\n") != validJavaExpirationProbe(arm) {
					t.Fatal("wrong diagnostic policy", k, s)
				}
			}
			for _, k := range []string{"deployment.security.level", "deployment.security.validation", "deployment.security.revocation", "deployment.security.browser.keystore.use", "deployment.expiration.decision", "java.security.properties"} {
				if strings.Contains(s, k) {
					t.Fatal("unexpected override", k)
				}
			}
			sites, err := os.ReadFile(filepath.Join(dir, "exception.sites"))
			if err != nil || string(sites) != "https://etax-fl.ujp.gov.mk\nhttps://e-ujp.ujp.gov.mk\n" {
				t.Fatal("exception sites changed", err)
			}
		})
	}
}

func TestJavaExpirationSessionChoice(t *testing.T) {
	for _, c := range []struct {
		probe   string
		consent bool
		want    string
	}{
		{"", false, ""}, {"", true, "compatibility"}, {"control", true, "control"}, {"private", false, "private"},
	} {
		if got := javaSessionExpirationArm(c.probe, c.consent); got != c.want {
			t.Fatalf("got %q want %q", got, c.want)
		}
	}
}
