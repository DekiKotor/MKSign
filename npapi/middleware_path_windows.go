package main

import (
	"context"
	"crypto/sha256"
	"debug/pe"
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed assets/MKSignTokenProbe.class
var middlewareProbeClass []byte

func middlewareFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func middlewareArchitecture(path string) uint16 {
	f, err := pe.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	if f.Characteristics&0x2000 == 0 {
		return 0
	}
	return f.Machine
}

func middlewareHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Use the Windows trust provider, without changing execution policy or trust
// settings. Only known vendor paths are submitted by the resolver. The hash
// binds the signature check to the file the separate Java probe will open.
func verifyMiddleware(path string, env []string) (string, middlewareProbeResult) {
	digest, err := middlewareHash(path)
	if err != nil {
		return "", middlewareUnknown
	}
	root := middlewareEnvValue(env, "SystemRoot")
	if !filepath.IsAbs(root) {
		return "", middlewareUnknown
	}
	ps := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	const check = `$ErrorActionPreference='Stop'; $s=Get-AuthenticodeSignature -LiteralPath $env:MKSIGN_VERIFY_DLL; if($s.Status -eq 'Valid' -and $s.SignerCertificate -and $s.SignerCertificate.GetNameInfo([System.Security.Cryptography.X509Certificates.X509NameType]::SimpleName,$false) -in @('Thales DIS CPL USA, Inc.','Gemalto Inc.','Gemalto NV','SafeNet, Inc.','SafeNet Inc.')) { [Console]::WriteLine('MKSIGN_VENDOR_VALID') } elseif($s.Status -in @('NotSigned','HashMismatch','NotTrusted') -or $s.Status -eq 'Valid') { [Console]::WriteLine('MKSIGN_VENDOR_REJECTED') } else { exit 2 }`
	cmd := exec.CommandContext(ctx, ps, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", check)
	cmd.Dir = filepath.Dir(ps)
	cmd.Env = envSet(env, "MKSIGN_VERIFY_DLL", path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.WaitDelay = 2 * time.Second
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", middlewareUnknown
	}
	if strings.TrimSpace(string(output)) == "MKSIGN_VENDOR_REJECTED" {
		return "", middlewareUntrusted
	}
	if strings.TrimSpace(string(output)) != "MKSIGN_VENDOR_VALID" {
		return "", middlewareUnknown
	}
	after, err := middlewareHash(path)
	if err != nil || digest != after {
		return "", middlewareUnknown
	}
	return digest, middlewareVerified
}

func probeLegacyMiddleware(path, jre, probeDir string, env []string) middlewareProbeResult {
	arch := middlewareArchitecture(path)
	if arch == pe.IMAGE_FILE_MACHINE_AMD64 {
		return middlewareWrongArchitecture
	}
	if arch != pe.IMAGE_FILE_MACHINE_I386 {
		return middlewareUnknown
	}
	digest, verification := verifyMiddleware(path, env)
	if verification != middlewareVerified {
		return verification
	}
	java := filepath.Join(jre, "bin", "java.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, java, "-cp", probeDir, "MKSignTokenProbe", path, digest)
	cmd.Dir = filepath.Dir(java)
	// No inherited Java agent or options in the standalone probe. Native vendor
	// code runs only after architecture and Authenticode checks, without a PIN.
	cmd.Env = pageProbeEnvironment(env)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return middlewareUnknown
	}
	result := parseMiddlewareProbe(string(out), err == nil)
	log.Printf("MKSIGN_MIDDLEWARE_PROBE path=%q sha256=%s result=%s", path, digest, result)
	return result
}

func middlewareDirKey(dir string) string {
	dir = filepath.Clean(strings.TrimSpace(strings.Trim(dir, `"`)))
	if !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) {
		return ""
	}
	if canonical, err := filepath.EvalSymlinks(dir); err == nil {
		dir = canonical
	}
	return strings.ToLower(filepath.Clean(dir))
}

// Reproduce the owner-proven UJP PATH workaround, only for known Classic
// Client directories and only after an IDPrime token is actually detected.
// This does not intercept the applet's own C:\gemalto search or copy behavior.
// No machine PATH, vendor files, applet bytes or installed Java are changed.
func configureLegacyMiddleware(env []string, jre, session string) []string {
	path := middlewareEnvValue(env, "PATH")
	entries := strings.Split(path, ";")
	classicDirs := map[string]bool{}
	var roots []string
	for _, name := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
		if root := middlewareEnvValue(env, name); filepath.IsAbs(root) {
			roots = append(roots, root)
			classicDirs[middlewareDirKey(filepath.Join(root, `Gemalto\Classic Client\BIN`))] = true
		}
	}
	// Fast no-op on clean development machines or other provider installations.
	var conflicts []string
	for _, dir := range entries {
		if key := middlewareDirKey(dir); key != "" && classicDirs[key] && middlewareFile(filepath.Join(key, "gclib.dll")) {
			conflicts = append(conflicts, key)
		}
	}
	if len(conflicts) == 0 {
		return env
	}
	// The signed UJP applet explicitly prefers its C:\gemalto fallback (unless
	// an earlier System32 hit terminates the lookup). Probe that actual file if
	// present, not a newer library which the applet may never use.
	candidates := []string{`C:\gemalto\IDPrimePKCS11.dll`}
	for _, root := range roots {
		candidates = append(candidates, filepath.Join(root, `Gemalto\IDGo 800 PKCS#11\IDPrimePKCS11.dll`))
	}
	for _, root := range roots {
		candidates = append(candidates, filepath.Join(root, `SafeNet\Authentication\SAC\x32\IDPrimePKCS11.dll`))
	}
	var candidate string
	for _, p := range candidates {
		if middlewareFile(p) {
			candidate = p
			break
		}
	}
	if candidate == "" {
		log.Print("MKSIGN_MIDDLEWARE_PATH_UNCHANGED reason=no-idprime-library")
		return env
	}
	probeDir, err := os.MkdirTemp(session, "middleware-probe-")
	if err != nil {
		log.Print("MKSIGN_MIDDLEWARE_PATH_UNCHANGED reason=probe-stage")
		return env
	}
	defer os.RemoveAll(probeDir)
	if err = os.WriteFile(filepath.Join(probeDir, "MKSignTokenProbe.class"), middlewareProbeClass, 0600); err != nil {
		return env
	}
	idPrime := probeLegacyMiddleware(candidate, jre, probeDir, env)
	if idPrime != middlewarePresent {
		log.Printf("MKSIGN_MIDDLEWARE_PATH_UNCHANGED reason=idprime-%s", idPrime)
		return env
	}
	removed := map[string]bool{}
	checked := map[string]bool{}
	for _, dir := range conflicts {
		if checked[dir] {
			continue
		}
		checked[dir] = true
		otherModule := false
		for _, name := range ujpModuleNames {
			if name != "gclib" && middlewareFile(filepath.Join(dir, name+".dll")) {
				otherModule = true
				break
			}
		}
		if otherModule {
			log.Printf("MKSIGN_MIDDLEWARE_CLASSIC_RETAINED path=%q reason=other-module", dir)
			continue
		}
		result := probeLegacyMiddleware(filepath.Join(dir, "gclib.dll"), jre, probeDir, env)
		if suppressClassic(idPrime, result, otherModule) {
			removed[dir] = true
			log.Printf("MKSIGN_MIDDLEWARE_CLASSIC_EXCLUDED path=%q reason=%s", dir, result)
		} else {
			log.Printf("MKSIGN_MIDDLEWARE_CLASSIC_RETAINED path=%q reason=%s", dir, result)
		}
	}
	if len(removed) == 0 {
		return env
	}
	kept := []string{}
	// If the applet's own fallback does not exist, make the verified candidate
	// directory visible as in the manual test. It may still choose/copy another
	// file; that is observed separately rather than asserted as verified.
	if !strings.EqualFold(candidate, candidates[0]) {
		kept = append(kept, filepath.Dir(candidate))
	}
	for _, dir := range entries {
		if !removed[middlewareDirKey(dir)] {
			kept = append(kept, dir)
		}
	}
	log.Printf("MKSIGN_MIDDLEWARE_PATH_CONFIGURED removed=%d idprime_probe=token-present applet_selection_unverified=true", len(removed))
	return envSet(env, "PATH", strings.Join(kept, ";"))
}
