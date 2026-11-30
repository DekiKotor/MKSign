package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func stageShellFile(path, asset string) error {
	b, err := assets.ReadFile(asset)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil {
		if !bytes.Equal(old, b) {
			return fmt.Errorf("unexpected shell file %s; refusing overwrite", path)
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	n, err := f.Write(b)
	ce := f.Close()
	if err != nil || ce != nil || n != len(b) {
		os.Remove(path)
		return fmt.Errorf("shell write failed: %s", path)
	}
	return nil
}
func installShell(profile string) error {
	if err := stageShellFile(filepath.Join(profile, "extensions", "app-shell@mksign.local.xpi"), "assets/app-shell.xpi"); err != nil {
		return err
	}
	if err := stageShellFile(filepath.Join(profile, "chrome", "userChrome.css"), "assets/app-shell.css"); err != nil {
		return err
	}
	log.Print("APP_SHELL_STAGED version=1.0.0-rc19")
	return nil
}

// The persistent general profile may contain the previous shipped shell.
// Upgrade only that exact artifact; never overwrite an unknown extension.
func upgradeGeneralShell(profile string) error {
	path := filepath.Join(profile, "extensions", "app-shell@mksign.local.xpi")
	old, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	next, err := assets.ReadFile("assets/app-shell.xpi")
	if err != nil {
		return err
	}
	if bytes.Equal(old, next) {
		return nil
	}
	switch fmt.Sprintf("%x", sha256.Sum256(old)) {
	case "a4288c523756e583bfcbb8df8d6e2525cf3e4fbe907f046d7fd2a7dc205e9a25", "98e6ad699faf42238c62cbf44319f1c08443c86214287640e4cd5a79ab685f4b", "b0ec11e60333de539beb6a3c1dc388b909546cd279af999d63e3a349c21274d3", "e94ab328272a5659f8a7d03e6070f366ee29b87143868771825aec153657857b", "462cf25401314592ff4852e7cfb023083eb467c5838f5526605b6f732ad280d8":
	default:
		return fmt.Errorf("unknown general browser shell; refusing overwrite")
	}
	temp, err := os.CreateTemp(filepath.Dir(path), "shell-upgrade-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err = temp.Write(next); err != nil {
		temp.Close()
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
