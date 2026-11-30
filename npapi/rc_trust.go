package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const rcRootHash = "7bb647a62aeeac88bf257aa522d01ffea395e0ab45c73f93f65654ec38f25a06"
const rcIssuerHash = "7a1a24285e25e94df27ce8b344b1bb6b32f0254ff0d7b5ab6e856ae90cfde55c"

func verifiedCA(asset, want string) ([]byte, error) {
	b, e := assets.ReadFile(asset)
	if e != nil {
		return nil, e
	}
	p, _ := pem.Decode(b)
	if p == nil || p.Type != "CERTIFICATE" {
		return nil, errors.New("invalid certificate asset")
	}
	h := sha256.Sum256(p.Bytes)
	if hex.EncodeToString(h[:]) != want {
		return nil, errors.New("certificate fingerprint mismatch")
	}
	return p.Bytes, nil
}
func prepareFixtureTrust(jre, session string) (string, func(), error) {
	root, e := verifiedCA("trust/sectigo-r46.pem", rcRootHash)
	if e != nil {
		return "", nil, e
	}
	dir, e := os.MkdirTemp(session, "trust-r46-v1-")
	if e != nil {
		return "", nil, e
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	out := filepath.Join(dir, "cacerts")
	original, e := os.ReadFile(filepath.Join(jre, "lib", "security", "cacerts"))
	if e == nil {
		e = os.WriteFile(out, original, 0600)
	}
	cert := filepath.Join(dir, "r46.der")
	if e == nil {
		e = os.WriteFile(cert, root, 0600)
	}
	if e == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, filepath.Join(jre, "bin", "keytool.exe"), "-importcert", "-noprompt", "-alias", "mksign-r46-v1", "-file", cert, "-keystore", out, "-storepass", "changeit")
		cmd.Env = pageProbeEnvironment(os.Environ())
		e = cmd.Run()
	}
	if e != nil {
		cleanup()
		return "", nil, e
	}
	return out, cleanup, nil
}
func nssIssuerPref() (string, error) {
	b, e := verifiedCA("rc/ev-r36.pem", rcIssuerHash)
	return base64.StdEncoding.EncodeToString(b), e
}
