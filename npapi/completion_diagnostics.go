package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var diagnosticEvent = regexp.MustCompile(`^(?:\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} )?([A-Z][A-Z0-9_]{2,80})(?:[ =]|$)`)
var reportEvents = map[string]bool{
	"PAGE_SESSION_STORAGE_RECOVERED": true, "PAGE_SESSION_STORAGE_CLEANUP_FAILED": true, "FIXTURE_STORAGE_BENCHMARK_WARNING": true, "FIXTURE_RESOURCE_GATE_FAILED": true, "FIXTURE_RUNTIME_GATE_FAILED": true, "CATALOG_AGENT_FAILURE": true, "FIXTURE_STORAGE_CLEANED": true, "FIXTURE_STORAGE_CLEANUP_FAILED": true, "JAVA_INITIALIZATION_GUI_CONFIRMED": true, "GUI_FIXTURE_PRIVATE_CATALOG_VERIFIED": true, "JAVA_ACCEPTANCE_CONFLICT": true, "JAVA_ACCEPTANCE_ABORT": true, "JAVA_ACCEPTANCE_ELEVATED_UNISOLATED": true, "JAVA_ACCEPTANCE_NOT_ELEVATED": true, "JAVA_ACCEPTANCE_PRIVILEGE_UNKNOWN": true, "SESSION_START": true, "SESSION_END": true, "SESSION_FAILED": true, "LOG_ROLLED": true, "PACKAGE": true, "PAGE_AUTOCONFIG_STAGED": true, "PAGE_ATTESTATION_ACCEPTED": true, "PAGE_ATTESTATION_REJECTED": true, "PAGE_TUNNEL_ENABLED": true, "PAGE_TUNNEL_CLOSED": true, "PAGE_BROWSER_STARTED": true, "PAGE_BROWSER_EXIT": true, "PAGE_SESSION_COMPLETE": true, "PAGE_SESSION_READY": true, "PAGE_SESSION_CANCEL_REASON": true, "PAGE_SESSION_CLEANUP": true, "PAGE_BROWSER_DIAGNOSTICS": true, "PAGE_PRIVATE_CRASH_DIR": true, "PAGE_CONNECT_DENIED": true, "PAGE_CONNECT_REQUEST": true, "PAGE_CONNECT_ESTABLISHED": true, "PAGE_CONNECT_SUMMARY": true, "PAGE_TLS_ERROR": true, "PAGE_DOCUMENT_ERROR": true, "PAGE_HTTP_STATUS": true, "PAGE_NAVIGATION_FAILED": true, "JAVA_NATIVE_REGISTRY_PREPARED": true, "JAVA_NATIVE_REGISTRY_RESTORED": true, "JAVA_NATIVE_REGISTRY_RESTORE_FAILED": true, "JAVA_ACCEPTANCE_PRIVATE_JRE_STAGED": true, "JAVA_ACCEPTANCE_BROWSER_POLICY_LOCKED": true, "JAVA_PREFLIGHT": true, "PROCESS_EVIDENCE": true, "FIXTURE_GATE": true, "FIXTURE_PASS": true, "FIXTURE_TIMEOUT_CLEANUP": true, "BROWSER_EXIT": true, "DIAGNOSTIC_RUNTIME_PASS": true, "DIAGNOSTIC_RUNTIME_FAIL": true, "DIAGNOSTIC_JAVA_START_PASS": true, "DIAGNOSTIC_JAVA_START_FAIL": true, "DIAGNOSTIC_EXPORT": true, "GENERAL_BROWSER_STARTED": true, "GENERAL_BROWSER_FOCUSED": true, "GENERAL_BROWSER_DOCUMENT_STOP": true, "GENERAL_BROWSER_DOCUMENT_ERROR": true, "GENERAL_BROWSER_HTTP_STATUS": true, "GENERAL_BROWSER_FOCUS_REQUESTED": true, "GENERAL_BROWSER_EXIT": true, "GENERAL_BROWSER_PLUGIN_DISABLED_VERIFIED": true, "FULL_BROWSING_ONLY_START": true, "FULL_BROWSING_ONLY_END": true, "FULL_BROWSING_FALLBACK_SELECTED": true, "RUN_FAILURE": true, "JAVA_NATIVE_REGISTRY_RECOVERY_OK": true, "JAVA_NATIVE_REGISTRY_RECOVERY_FAILED": true,
}

// Export only fixed event identifiers, never arbitrary log messages, paths,
// hosts, URL components, console text, credentials, or browser profiles.
func safeEventLog(r io.Reader) (string, bool) {
	sc := bufio.NewScanner(io.LimitReader(r, sessionLogLimit))
	sc.Buffer(make([]byte, 4096), 1<<20)
	var b strings.Builder
	ended := false
	for sc.Scan() {
		m := diagnosticEvent.FindStringSubmatch(sc.Text())
		if len(m) == 2 && reportEvents[m[1]] {
			if b.Len() < 256<<10 {
				b.WriteString(m[1] + "\n")
			}
			if m[1] == "SESSION_END" {
				ended = true
			}
		}
	}
	return b.String(), ended
}

type reportSnapshot struct {
	Settings          completionSettings
	JavaHealth        string
	RuntimeVerified   bool
	MiddlewareChecked bool
	Connectivity      map[string]string
}

func captureReport(sessions []diagnosticSession, outDir string, s reportSnapshot) (string, error) {
	if e := os.MkdirAll(outDir, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(outDir, "MKSign-Diagnostic-"+time.Now().UTC().Format("20060102T150405Z")+"-*.zip")
	if e != nil {
		return "", e
	}
	path := f.Name()
	ok := false
	defer func() {
		if !ok {
			f.Close()
			os.Remove(path)
		}
	}()
	z := zip.NewWriter(f)
	put := func(name string, v any) error {
		w, e := z.Create(name)
		if e != nil {
			return e
		}
		if t, yes := v.(string); yes {
			_, e = io.WriteString(w, t)
			return e
		}
		return json.NewEncoder(w).Encode(v)
	}
	var interrupted int
	var exported int
	for i := len(sessions) - 1; i >= 0 && exported < 10; i-- {
		x := sessions[i]
		if !x.ended && exported > 0 {
			interrupted++
		}
		exported++
		if e = put(fmt.Sprintf("logs/session-%02d.txt", exported), x.text); e != nil {
			return "", e
		}
	}
	// Never serialize user-defined shortcut names or URLs into reports.
	settings := map[string]any{"version": s.Settings.Version, "language": s.Settings.Language, "startup_mode": s.Settings.StartupMode, "remember_site": s.Settings.RememberSite, "shortcut_count": len(s.Settings.Shortcuts), "full_browsing_enabled": s.Settings.EnableFullBrowsing, "default_navigation_scope": s.Settings.DefaultNavigationScope}
	summary := fmt.Sprintf("MKSign local diagnostic report\nJava fixture: %s\nRuntime verified: %t\nMiddleware checked: %t\nPrior sessions without end marker: %d\nRaw logs, URLs, profiles and personal data excluded.\nSigning unverified.\n", s.JavaHealth, s.RuntimeVerified, s.MiddlewareChecked, interrupted)
	for _, item := range []struct {
		name string
		v    any
	}{{"report.json", map[string]any{"schema": 1, "created_utc": time.Now().UTC(), "raw_logs_included": false}}, {"summary.txt", summary}, {"system-info.json", map[string]string{"os": runtime.GOOS, "launcher_arch": runtime.GOARCH, "go": runtime.Version()}}, {"runtime-info.json", map[string]any{"verified": s.RuntimeVerified, "expected_browser": "Pale Moon 35.0.3 x86", "expected_java": "8u291 x86"}}, {"sanitized-settings.json", settings}, {"java-diagnostics.json", map[string]string{"fixture": s.JavaHealth, "signing": "unverified"}}, {"middleware-info.json", map[string]bool{"checked": s.MiddlewareChecked}}, {"connectivity.json", s.Connectivity}, {"crash-info.json", map[string]any{"prior_sessions_without_end_marker": interrupted, "windows_events_collected": false}}} {
		if e = put(item.name, item.v); e != nil {
			return "", e
		}
	}
	if e = errors.Join(z.Close(), f.Close()); e != nil {
		return "", e
	}
	ok = true
	return path, nil
}
func authenticatedNative(w http.ResponseWriter, r *http.Request, host, key string) bool {
	if r.Method != "POST" || r.Host != host || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "null" {
		http.Error(w, "denied", 403)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	if r.ParseForm() != nil || subtle.ConstantTimeCompare([]byte(r.PostForm.Get("nonce")), []byte(key)) != 1 {
		http.Error(w, "denied", 403)
		return false
	}
	return true
}
func javaStartup(java string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, java, "-version")
	cmd.Env = pageProbeEnvironment(os.Environ())
	out, e := cmd.CombinedOutput()
	if e != nil || !strings.Contains(string(out), `1.8.0_291`) {
		return "Bundled Java startup failed", errors.New("Java startup or version mismatch")
	}
	return "Bundled Java 8u291 started successfully; applet and LiveConnect not tested", nil
}
func checkPortalConnectivity() map[string]string {
	out := map[string]string{}
	client := &http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	for _, p := range defaultCompletionSettings().Shortcuts {
		r, e := client.Head(p.URL)
		if e != nil {
			out[p.ID] = "connection or TLS validation failed"
			continue
		}
		r.Body.Close()
		out[p.ID] = fmt.Sprintf("HTTP %d (system TLS trust)", r.StatusCode)
	}
	return out
}
func diagnosticLogDir() string {
	home, _ := os.UserConfigDir()
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		home = os.Getenv("LOCALAPPDATA")
	}
	return filepath.Join(home, "MKSign", "Logs")
}
func logDiagnostic(name string, err error) {
	if err == nil {
		log.Print(name + "_PASS")
	} else {
		log.Print(name + "_FAIL")
	}
}
