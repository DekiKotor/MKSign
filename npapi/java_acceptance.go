package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// The default interactive compatibility client can run under any Windows
// account for private compatibility testing, including elevated accounts.
// This is not a production approval; LIVE_JAVA_APPROVED remains blocked.
func validateJavaAcceptanceLaunch() error {
	return validateJavaAcceptancePlatform()
}

func javaAcceptanceEnvironment(dir string, payload *zip.Reader, base []string, arm, warmupOrigin string, custom ...customJavaSite) ([]string, error) {
	if payload == nil {
		return nil, errors.New("verified payload required")
	}
	// Extract the JRE directly from the verified archive, not from extra files
	// in a mutable cache. Session changes never touch the canonical JRE.
	selected := &zip.Reader{}
	for _, f := range payload.File {
		if strings.HasPrefix(f.Name, "java/") {
			selected.File = append(selected.File, f)
		}
	}
	if len(selected.File) == 0 {
		return nil, errors.New("no private Java payload")
	}
	if err := extract(selected, dir); err != nil {
		return nil, err
	}
	jre := filepath.Join(dir, "java")
	java := filepath.Join(jre, "bin", "java.exe")
	plugin := filepath.Join(jre, "bin", "plugin2", "npjp2.dll")
	if _, err := os.Stat(plugin); os.IsNotExist(err) {
		plugin = filepath.Join(jre, "bin", "npjp2.dll")
	}
	for _, f := range []string{java, plugin} {
		if _, err := os.Stat(f); err != nil {
			return nil, err
		}
	}
	// Mandatory private deployment configuration: UJP-only exception
	// sites. Normal mode never requests the fixture expiration override.
	if err := writeJavaAcceptanceDeploymentWithWarmup(jre, dir, arm, warmupOrigin, custom...); err != nil {
		return nil, err
	}
	if arm == "compatibility" {
		log.Print("JAVA_LEGACY_COMPATIBILITY requested=true private_config_only=true trace=false effective=unverified shared_native_state_possible=true production_approved=false")
	} else if arm != "" {
		log.Printf("JAVA_EXPIRATION_PROBE arm=%s private_config_only=true effective=unverified signing_not_authorized=true shared_native_state_possible=true", arm)
	}
	store, _, err := prepareFixtureTrust(jre, dir)
	if err != nil {
		return nil, err
	} // session directory is cleaned after owned job exit
	env := javaAcceptanceEnv(base, jre, plugin, store)
	env = configureLegacyMiddleware(env, jre, dir)
	cmd := exec.Command(java, "-version")
	cmd.Env = env
	cmd.Dir = filepath.Dir(java)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), `"1.8.0_291"`) {
		return nil, errors.New("private Java 8u291 preflight failed")
	}
	log.Print("JAVA_ACCEPTANCE_PRIVATE_JRE_STAGED native_security_prompts=true exception_sites=session-configured OS_containment=false signer_trust=unverified")
	return env, nil
}

// Set only by an explicit diagnostic command line, never by a website or saved preferences.
var javaExpirationProbe string

func validJavaExpirationProbe(arm string) bool {
	return arm == "control" || arm == "private"
}

// Only a persisted owner choice in trusted settings selects compatibility.
// Explicit diagnostic arms take precedence; full browsing never calls this.
func javaSessionExpirationArm(probe string, optedIn bool) string {
	if probe != "" {
		return probe
	}
	if optedIn {
		return "compatibility"
	}
	return ""
}

func writeJavaAcceptanceDeployment(jre, dir string, custom ...customJavaSite) error {
	return writeJavaAcceptanceDeploymentForProbe(jre, dir, "", custom...)
}

func writeJavaAcceptanceDeploymentForProbe(jre, dir, arm string, custom ...customJavaSite) error {
	return writeJavaAcceptanceDeploymentWithWarmup(jre, dir, arm, "", custom...)
}

func writeJavaAcceptanceDeploymentWithWarmup(jre, dir, arm, warmupOrigin string, custom ...customJavaSite) error {
	if warmupOrigin != "" && !validJavaWarmupOrigin(warmupOrigin) {
		return errors.New("invalid local Java startup origin")
	}
	if arm != "" && arm != "compatibility" && !validJavaExpirationProbe(arm) {
		return errors.New("invalid Java expiration probe arm")
	}
	conf := filepath.Join(jre, "lib", "deployment.config")
	if _, err := os.Lstat(conf); !os.IsNotExist(err) {
		return errors.New("unexpected deployment.config in private Java payload")
	}
	for _, d := range []string{"cache", "logs"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0700); err != nil {
			return err
		}
	}
	sites := filepath.Join(dir, "exception.sites")
	exceptions := "https://etax-fl.ujp.gov.mk\nhttps://e-ujp.ujp.gov.mk\n"
	if warmupOrigin != "" {
		exceptions += warmupOrigin + "\n"
	}
	for _, site := range custom {
		if site.Exception {
			exceptions += site.Origin + "\n"
		}
	}
	if err := os.WriteFile(sites, []byte(exceptions), 0600); err != nil {
		return err
	}
	vals := [][2]string{
		{"deployment.user.security.exception.sites", sites},
		{"deployment.user.cachedir", filepath.Join(dir, "cache")},
		{"deployment.user.logdir", filepath.Join(dir, "logs")},
		// Respect standard Java deployment certificate and revocation checks.
		// The native Java console is useful without writing trace logs.
		{"deployment.console.startup.mode", "SHOW"},
	}
	if validJavaExpirationProbe(arm) {
		// Both arms collect native diagnostics; the only difference between
		// them is the expiration-check request in the staged JRE's config.
		// Do not write shared Java preferences or synthesize a native decision.
		vals = append(vals, [2]string{"deployment.trace", "true"}, [2]string{"deployment.log", "true"})
	}
	if arm == "private" || arm == "compatibility" {
		vals = append(vals, [2]string{fixtureExpirationKey, "false"})
	}
	var b strings.Builder
	for _, v := range vals {
		fmt.Fprintf(&b, "%s=%s\n%s.locked\n", v[0], prop(v[1]), v[0])
	}
	props := filepath.Join(dir, "deployment.properties")
	if err := os.WriteFile(props, []byte(b.String()), 0600); err != nil {
		return err
	}
	body := "deployment.system.config=" + prop(fileURI(props)) + "\ndeployment.system.config.mandatory=true\n"
	return os.WriteFile(conf, []byte(body), 0600)
}
func javaAcceptanceEnv(base []string, jre, plugin, store string) []string {
	env := []string{}
	for _, v := range base {
		k, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(k) {
		case "MOZILLA_DISABLE_PLUGINS", "MOZ_PLUGIN_PATH", "JAVA_HOME", "JRE_HOME", "JAVA_TOOL_OPTIONS", "_JAVA_OPTIONS", "JDK_JAVA_OPTIONS", "MKSIGN_CATALOG_DIR", "MKSIGN_PRIVATE_JAVAW":
			continue
		}
		env = append(env, v)
	}
	env = envSet(env, "JAVA_HOME", jre)
	env = envSet(env, "JRE_HOME", jre)
	env = envSet(env, "MOZ_PLUGIN_PATH", filepath.Dir(plugin))
	env = envSet(env, "PATH", filepath.Join(jre, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	env = envSet(env, "JAVA_TOOL_OPTIONS", `-Djavax.net.ssl.trustStore="`+store+`"`)
	return env
}

// Read-only process observation. Stop the owned job if a child Java runtime or
// plugin module comes from outside the staged private JRE. This is NOT a sandbox.
func monitorJavaAcceptance(parent int, jre string, catalog *institutionalCatalog, stop <-chan struct{}, done chan<- struct{}, ready *atomic.Bool, abort func()) {
	defer close(done)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	seen := map[string]bool{}
	if resolved, e := filepath.EvalSymlinks(jre); e == nil {
		jre = resolved
	}
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		list, err := snapshotJavaAcceptance()
		if err != nil {
			if !seen["snapshot-error"] {
				log.Print("JAVA_ACCEPTANCE_MODULE_SAMPLE_FAILED")
				seen["snapshot-error"] = true
			}
			continue
		}
		owned := map[int]bool{parent: true}
		for i := 0; i < len(list); i++ {
			changed := false
			for _, p := range list {
				if owned[p.ppid] && !owned[p.pid] {
					owned[p.pid] = true
					changed = true
				}
			}
			if !changed {
				break
			}
		}
		bad := false
		report := func(pid int, process, path string) {
			name := strings.ToLower(filepath.Base(path))
			switch name {
			case "idprimepkcs11.dll", "etpkcs11.dll":
				key := fmt.Sprintf("middleware pid=%d path=%s", pid, path)
				if !seen[key] {
					log.Printf("JAVA_ACCEPTANCE_MIDDLEWARE_MODULE %s observed=true provenance_not_verified=true pid=%d path=%q", name, pid, path)
					seen[key] = true
				}
				return
			case "java.exe", "javaw.exe", "jp2launcher.exe", "npjp2.dll", "jvm.dll", "j2pkcs11.dll":
			default:
				return
			}
			private := inside(path, jre)
			key := fmt.Sprintf("pid=%d path=%s private=%v", pid, path, private)
			if !seen[key] {
				log.Printf("JAVA_ACCEPTANCE_RUNTIME %s private=%v pid=%d", name, private, pid)
				if !private {
					log.Printf("JAVA_ACCEPTANCE_CONFLICT pid=%d process=%q module=%q", pid, process, path)
				}
				seen[key] = true
			}
			if !private {
				bad = true
			}
		}
		for _, p := range list {
			if owned[p.pid] {
				report(p.pid, p.path, p.path)
				for _, m := range p.modules {
					report(p.pid, p.path, m)
				}
			}
		}
		if !bad && catalog != nil {
			if err := catalog.observe(list); err != nil {
				log.Printf("JAVA_ACCEPTANCE_ABORT catalog evidence: %v", err)
				abort()
				return
			}
		}
		if !bad && catalog != nil && ready != nil && !ready.Load() {
			if verified, _ := catalog.result(); verified {
				ready.Store(true)
				log.Print("JAVA_STARTUP_PRIVATE_RUNTIME_OBSERVED")
			}
		}
		if bad {
			log.Print("JAVA_ACCEPTANCE_ABORT non-private Java observed")
			abort()
			return
		}
	}
}
