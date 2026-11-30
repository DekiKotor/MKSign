package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstitutionalCatalogIntegration(t *testing.T) {
	work := t.TempDir()
	env, c, err := prepareInstitutionalCatalog(javaAcceptanceEnv([]string{"JAVA_TOOL_OPTIONS=bad", "MKSIGN_CATALOG_DIR=bad", "MKSIGN_PRIVATE_JAVAW=bad"}, filepath.Join(work, "java"), filepath.Join(work, "java", "bin", "plugin2", "npjp2.dll"), filepath.Join(work, "trust store")), work)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(env, "\n")
	for _, want := range []string{`JAVA_TOOL_OPTIONS=-Djavax.net.ssl.trustStore="`, `"-javaagent:` + filepath.Join(c.session, "catalog-agent.jar") + `"`, "MKSIGN_PRIVATE_JAVAW=" + filepath.Join(c.jre, "bin", "javaw.exe"), "MKSIGN_CATALOG_DIR=" + c.session} {
		if !strings.Contains(joined, want) {
			t.Fatal("missing environment", want, joined)
		}
	}
	if strings.Contains(joined, "=bad") {
		t.Fatal(joined)
	}
	plain := strings.Join(pageProbeEnvironment(env), "\n")
	for _, bad := range []string{"JAVA_TOOL_OPTIONS=", "MKSIGN_CATALOG_DIR=", "MKSIGN_PRIVATE_JAVAW="} {
		if strings.Contains(plain, bad) {
			t.Fatal(plain)
		}
	}
	if b, e := os.ReadFile(filepath.Join(c.session, "catalog-agent.jar")); e != nil || string(b) != string(catalogAgent) {
		t.Fatal("staged agent mismatch", e)
	}
	if ok, e := c.result(); ok || e != nil {
		t.Fatalf("unused agent reported acceptance: %v %v", ok, e)
	}
}

func TestInstitutionalCatalogEvidence(t *testing.T) {
	work := t.TempDir()
	_, c, err := prepareInstitutionalCatalog(nil, work)
	if err != nil {
		t.Fatal(err)
	}
	c.browserPID = 1
	exe := filepath.Join(c.jre, "bin", "javaw.exe")
	if err = os.MkdirAll(filepath.Dir(exe), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(exe, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(work, "external-javaw.exe")
	if err = os.WriteFile(external, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(c.session, "catalog-events.txt")
	plugin := proc{pid: 2, ppid: 1, path: filepath.Join(c.browserRoot, "plugin-container.exe"), modules: []string{filepath.Join(c.jre, "bin", "plugin2", "npjp2.dll"), filepath.Join(c.jre, "bin", "client", "jvm.dll")}}
	child := proc{pid: 3, ppid: 2, path: filepath.Join(c.jre, "bin", "jp2launcher.exe"), modules: []string{filepath.Join(c.jre, "bin", "client", "jvm.dll")}}
	for _, tc := range []struct {
		name, lines string
		ok          bool
	}{
		{"missing", "", false},
		{"wrong pid", fmt.Sprintf("3 START\n3 TRANSFORM\n3 FILTER_ENTER\n3 SELECT %s\n", exe), false},
		{"external", fmt.Sprintf("2 START\n2 TRANSFORM\n2 FILTER_ENTER\n2 SELECT %s\n", external), false},
		{"partial", fmt.Sprintf("2 START\n2 TRANSFORM\n2 FILTER_ENTER\n2 SELECT %s", exe), false},
		{"rejection", fmt.Sprintf("2 START\n2 TRANSFORM\n2 FILTER_ENTER\n2 SELECT %s\n3 REJECT invalid\n", exe), false},
		{"private", fmt.Sprintf("2 START\n2 TRANSFORM\n2 FILTER_ENTER\n2 SELECT %s\n", exe), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.plugins = map[int]bool{}
			c.children = map[int]int{}
			if e := os.WriteFile(path, []byte(tc.lines), 0600); e != nil {
				t.Fatal(e)
			}
			e := c.observe([]proc{plugin, child})
			if (e == nil) != tc.ok {
				t.Fatalf("unexpected observation: %v", e)
			}
			if tc.ok {
				if ok, e := c.result(); !ok || e != nil {
					t.Fatalf("unexpected result: %v %v", ok, e)
				}
			}
		})
	}
}
