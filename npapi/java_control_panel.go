package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var errJavaControlPanel = errors.New("Java Control Panel requested")
var errJavaControlPanelRestart = errors.New("restart after Java Control Panel")

// Report native state only. Do not create a shared catalog or rewrite a block decision.
func javaInitializationNotice(properties, snapshot []byte) string {
	var entries []struct {
		Name   string
		Exists bool
		Value  json.RawMessage
	}
	if json.Unmarshal(snapshot, &entries) == nil {
		for _, r := range entries {
			var value string
			if r.Exists && r.Name == "deployment.expiration.decision.11.291.2" && json.Unmarshal(r.Value, &value) == nil && strings.EqualFold(value, "block") {
				return "expiration-block"
			}
		}
	}
	for _, line := range strings.Split(string(properties), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && strings.HasPrefix(key, "deployment.javaws.jre.") && strings.HasSuffix(key, ".path") && strings.TrimSpace(value) != "" {
			return ""
		}
	}
	return "catalog-missing"
}

func nativeJavaInitializationNotice(root string) string {
	user := os.Getenv("USERPROFILE")
	if user == "" {
		return ""
	}
	properties, err := os.ReadFile(filepath.Join(user, "AppData", "LocalLow", "Sun", "Java", "Deployment", "deployment.properties"))
	if err != nil && !os.IsNotExist(err) {
		return ""
	}
	snapshot, err := os.ReadFile(filepath.Join(root, "native-java-registry-backup.json"))
	if err != nil {
		return ""
	}
	// PowerShell's UTF-8 BOM is allowed by the existing registry backup validator.
	return javaInitializationNotice(properties, []byte(strings.TrimPrefix(string(snapshot), "\ufeff")))
}

// Run the same canonical bundled javacpl.exe the owner tested. Call only after
// the browser job has drained and the native registry snapshot was restored.
// Keep the launcher lock while the panel is open. Do not write Java security
// settings, synthesize consent, or use the fixture's expiration override.
func openBundledJavaControlPanel(jre string) (bool, error) {
	if _, err := os.Lstat(filepath.Join(jre, "lib", "deployment.config")); !os.IsNotExist(err) {
		return true, errors.New("unexpected deployment.config in canonical runtime")
	}
	ctrl := filepath.Join(jre, "bin", "javacpl.exe")
	info, err := os.Lstat(ctrl)
	if err != nil || !info.Mode().IsRegular() {
		return true, errors.New("bundled Java Control Panel unavailable")
	}
	// This function is reached only after explicit trusted-chrome consent and
	// normal browser shutdown/registry restoration. Match the existing guided
	// fixture's first-launch initialization, without overwriting an existing
	// deployment file or changing native security decisions.
	if user := os.Getenv("USERPROFILE"); user != "" {
		deployment := filepath.Join(user, "AppData", "LocalLow", "Sun", "Java", "Deployment")
		javaw := filepath.Join(jre, "bin", "javaw.exe")
		if _, err := os.Lstat(filepath.Join(deployment, "deployment.properties")); os.IsNotExist(err) {
			if info, err := os.Lstat(javaw); err != nil || !info.Mode().IsRegular() {
				return true, errors.New("bundled javaw unavailable for catalog initialization")
			}
			if err := ensureBootstrapCatalog(deployment, javaw); err != nil {
				return true, fmt.Errorf("initialize missing Java catalog: %w", err)
			}
			log.Print("JAVA_STARTUP_CATALOG_INITIALIZED_IF_ABSENT shared_native_state=true owner_consent=true")
		} else if err != nil {
			return true, err
		}
	}
	cmd := exec.Command(ctrl)
	cmd.Dir = filepath.Dir(ctrl)
	env := []string{}
	for _, entry := range pageProbeEnvironment(os.Environ()) {
		if !strings.HasPrefix(strings.ToUpper(entry), "MOZILLA_DISABLE_PLUGINS=") {
			env = append(env, entry)
		}
	}
	env = envSet(env, "JAVA_HOME", jre)
	env = envSet(env, "JRE_HOME", jre)
	// Match the direct Control Panel launch, without inherited agents or overrides.
	cmd.Env = env
	job, err := startWindowsFixture(cmd)
	if err != nil {
		return true, err
	}
	defer job.close()
	log.Print("JAVA_CONTROL_PANEL_STARTED native_user_action=true shared_deployment_settings=true")
	waitErr := cmd.Wait()
	for {
		empty, err := job.empty()
		if err != nil {
			return false, fmt.Errorf("Control Panel job accounting: %w", err)
		}
		if empty {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	log.Printf("JAVA_CONTROL_PANEL_CLOSED success=%t", waitErr == nil)
	return true, waitErr
}
