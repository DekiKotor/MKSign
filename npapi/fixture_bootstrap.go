package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const bootstrapPayload = "f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37"
const bootstrapVersion = "guided-javacpl-v1"

func bootstrapMarker(root string) string {
	return filepath.Join(root, "java-bootstrap-"+bootstrapVersion+".pass")
}

// A prior fixture pass is only a UI hint, not signing approval or a security gate.
func localJavaFixtureRecorded(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "fixture-p12.pass"))
	return err == nil && string(b) == bootstrapPayload+"\n" && bootstrapAccepted(root, bootstrapPayload)
}
func bootstrapStamp(hash string) string { return bootstrapVersion + "\n" + hash + "\n" }
func bootstrapAccepted(root, hash string) bool {
	b, err := os.ReadFile(bootstrapMarker(root))
	return err == nil && string(b) == bootstrapStamp(hash)
}
func recordBootstrap(root, hash string) error {
	f, err := os.CreateTemp(root, ".bootstrap-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = io.WriteString(f, bootstrapStamp(hash))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(f.Name(), bootstrapMarker(root))
}
func ensureBootstrapCatalog(dir, javaw string) error {
	p := filepath.Join(dir, "deployment.properties")
	if _, err := os.Stat(p); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "deployment.javaws.jre.0.registered=false\ndeployment.javaws.jre.0.platform=1.8\ndeployment.javaws.jre.0.osname=Windows\ndeployment.javaws.jre.0.product=1.8.0_291\ndeployment.javaws.jre.0.osarch=x86\ndeployment.javaws.jre.0.enabled=true\ndeployment.javaws.jre.0.args=\ndeployment.javaws.jre.0.location=%s\ndeployment.javaws.jre.0.path=%s\n", prop("http://java.sun.com/products/autodl/j2se"), prop(javaw))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(p)
	}
	return errors.Join(err, closeErr)
}

func guidedBootstrap(jre string, env []string, guiConfirmed bool) (clean bool, err error) {
	if err = bootstrapAuthorization(os.Stdin, os.Stderr, 2*time.Minute, guiConfirmed); err != nil {
		return true, err
	}
	user := os.Getenv("USERPROFILE")
	if user == "" {
		return true, errors.New("USERPROFILE unavailable")
	}
	ctrl := filepath.Join(jre, "bin", "javacpl.exe")
	javaw := filepath.Join(jre, "bin", "javaw.exe")
	for _, p := range []string{ctrl, javaw} {
		if _, err = os.Stat(p); err != nil {
			return true, err
		}
	}
	if err = ensureBootstrapCatalog(filepath.Join(user, "AppData", "LocalLow", "Sun", "Java", "Deployment"), javaw); err != nil {
		return true, err
	}
	fmt.Fprintln(os.Stderr, "JAVA_BOOTSTRAP_CONTROL_PANEL: close the bundled Control Panel normally within three minutes.")
	cmd := exec.Command(ctrl)
	cmd.Dir = filepath.Dir(ctrl)
	cmd.Env = env
	job, err := startWindowsFixture(cmd)
	if err != nil {
		return true, err
	}
	defer job.close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	err = superviseFixture(time.Now(), done, job, 3*time.Minute, 2*time.Second)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, errFixtureTimeout) {
		err = fmt.Errorf("JAVA_BOOTSTRAP_TIMEOUT: %w", err)
	}
	until := time.Now().Add(5 * time.Second)
	for {
		empty, qerr := job.empty()
		if qerr != nil {
			return false, errors.Join(err, qerr)
		}
		if empty {
			return true, err
		}
		if !time.Now().Before(until) {
			return false, errors.Join(err, errors.New("Control Panel cleanup unconfirmed"))
		}
		time.Sleep(50 * time.Millisecond)
	}
}
