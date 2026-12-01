package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

var errDesktopDiagnostic = errors.New("desktop requested fixture")

const desktopVersion = "P1.8 Desktop v0.4"

// In this build the institution profiles are display-only; none has a navigation target.
const desktopPage = `<!doctype html><html lang="{{.Lang}}"><meta charset="utf-8"><title>MKSign</title>
<style>body{font:17px Segoe UI,sans-serif;background:#f1f5f9;color:#172b46;margin:28px}main{max-width:740px;background:white;padding:26px;border-radius:10px}button,select{font:inherit;margin:8px 8px 8px 0;padding:6px}small{color:#43576b}</style>
<main><h1>MKSign</h1><p><small>P1.8 Desktop v0.4</small></p>
<nav><a href="/?lang=mk">Македонски</a> · <a href="/?lang=en">English</a></nav>
<button id="switch-mode">{{.Browser}}</button><section id="application">
<h2>{{.Institution}}</h2><select id="institution-picker" aria-label="{{.Institution}}">{{range .Profiles}}<option value="{{.ID}}"{{if eq .ID $.Selected}} selected{{end}}>{{.URL}}</option>{{end}}</select>
<p id="selected-url">{{.SelectedURL}}</p><button id="open-institution">{{.Open}}</button><output id="open-result"></output>
<p>{{.Blocked}}</p><h2>{{.Settings}}</h2><p>{{.Runtime}}: {{.Java}}</p><p>{{.Marker}}</p><p>{{.Health}}</p><p>{{.Token}}</p>
<h2>{{.Diagnostics}}</h2><p>{{.Explain}}</p>
<form method="post" action="/action"><input type="hidden" name="nonce" value="{{.Nonce}}"><button name="action" value="fixture">{{.Run}}</button><button name="action" value="exit">{{.Exit}}</button></form><button id="token-diagnostics">{{.TokenCheck}}</button><pre id="token-result" style="white-space:pre-wrap"></pre></section>
<section id="institution-browser" hidden><p>{{.Local}}: <code>{{.Origin}}</code></p>
<button id="institution-back">{{.Back}}</button><button id="institution-forward">{{.Forward}}</button><button id="institution-reload">{{.Reload}}</button><button id="institution-close">{{.Close}}</button>
<iframe id="institution-session" title="{{.Browser}}" sandbox="allow-same-origin allow-forms" style="width:100%;height:300px"></iframe></section>
<input id="institution-nonce" type="hidden" value="{{.Nonce}}"></main><script src="/institution.js"></script>`

type desktopView struct{ Institution, Blocked, Settings, Runtime, Java, Marker, Health, Token, Diagnostics, Explain, Nonce, Run, Exit string }

func dashboardView(mk, ready bool, health, java, nonce string) desktopView {
	v := desktopView{"Institution", "Live institution navigation is disabled in this development build.", "Settings", "Bundled runtime", java, "Guided initialization has not been recorded.", "Runtime health: not tested in this application session.", "Token providers: pending / unverified.", "Diagnostics", "The localhost test may ask for explicit consent in the launcher console before opening the bundled Java Control Panel.", nonce, "Run localhost compatibility test", "Exit MKSign"}
	if ready {
		v.Marker = "Guided initialization was previously recorded; this is not a runtime health check."
	}
	if health == "pass" {
		v.Health = "Runtime health: localhost fixture passed in this session."
	}
	if health == "fail" {
		v.Health = "Runtime health: localhost fixture failed; use Troubleshooting to save a report."
	}
	if mk {
		v.Institution = "Институција"
		v.Blocked = "Пристапот до институциите е оневозможен во оваа развојна верзија."
		v.Settings = "Поставки"
		v.Runtime = "Вградена Java"
		v.Marker = "Воденото поставување не е евидентирано."
		if ready {
			v.Marker = "Претходното поставување е евидентирано; ова не е проверка на Java."
		}
		v.Health = "Состојба: нема проверка во оваа сесија."
		if health == "pass" {
			v.Health = "Локалниот тест е успешен."
		}
		if health == "fail" {
			v.Health = "Локалниот тест не успеа; зачувајте извештај преку дијагностиката."
		}
		v.Token = "Токени: поддршката не е проверена."
		v.Diagnostics = "Дијагностика"
		v.Explain = "Локалниот тест може да побара ваша согласност во конзолата пред да ја отвори контролната табла на Java."
		v.Run = "Стартувај локален тест"
		v.Exit = "Затвори MKSign"
	}
	return v
}

type institutionDesktopView struct {
	desktopView
	Profiles                                                                                            []institution
	Lang, Selected, SelectedURL, Origin, Open, Browser, Back, Forward, Reload, Close, TokenCheck, Local string
}

func desktopHandler(host, nonce string, ready bool, health, java string, decide func(string)) http.HandlerFunc {
	profiles, _ := desktopInstitutions("")
	return institutionDesktopHandler(host, nonce, ready, health, java, "", profiles, decide, tokenDiagnostics)
}
func institutionDesktopHandler(host, nonce string, ready bool, health, java, root string, profiles []institution, decide func(string), probe func() []string) http.HandlerFunc {
	page := template.Must(template.New("desktop").Parse(desktopPage))
	local := template.Must(template.New("local").Parse(`<!doctype html><meta charset="utf-8"><title>Local institution fixture</title><h1>Local institution fixture — no live portal</h1><p>Selected profile: {{.URL}}</p><form method="get" action="/institution/fixture"><input type="hidden" name="id" value="{{.ID}}"><label>Session note (synthetic text only) <input name="note" autocomplete="off"></label><button>Navigate locally</button></form><p>{{.Note}}</p>`))
	js, _ := assets.ReadFile("assets/institution.js")
	index := map[string]institution{}
	for _, i := range profiles {
		index[i.ID] = i
	}
	var diagnostics sync.Mutex
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || (r.URL.IsAbs() && (r.URL.Host != host || r.URL.Scheme != "http")) || r.Method == "CONNECT" {
			http.Error(w, "Local MKSign only", 403)
			return
		}
		csp := "default-src 'none'; style-src 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-src 'self'; form-action 'self'; frame-ancestors 'none'"
		if r.URL.Path == "/institution/fixture" {
			csp = "default-src 'none'; form-action 'self'; frame-ancestors 'self'"
		}
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == "POST" {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
				http.Error(w, "Invalid origin", 403)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1024)
			if r.ParseForm() != nil || r.PostForm.Get("nonce") != nonce {
				http.Error(w, "Invalid request", 403)
				return
			}
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/":
			mk := r.URL.Query().Get("lang") == "mk"
			v := institutionDesktopView{desktopView: dashboardView(mk, ready, health, java, nonce), Profiles: profiles, Lang: "en", Origin: "http://" + host, Open: "Open local preview", Browser: "Browser", Back: "Back", Forward: "Forward", Reload: "Reload", Close: "Close institution session", TokenCheck: "Check installed middleware and readers", Local: "Local fixture origin"}
			if mk {
				v.Lang = "mk"
				v.Open = "Отвори локален преглед"
				v.Browser = "Прелистувач"
				v.Back = "Назад"
				v.Forward = "Напред"
				v.Reload = "Освежи"
				v.Close = "Затвори ја сесијата"
				v.TokenCheck = "Провери читачи и софтвер за токени"
				v.Local = "Локална адреса"
			}
			id := profiles[0].ID
			if root != "" {
				if b, e := os.ReadFile(filepath.Join(root, "selected-institution.txt")); e == nil && index[strings.TrimSpace(string(b))].ID != "" {
					id = strings.TrimSpace(string(b))
				}
			}
			v.Selected, v.SelectedURL = id, index[id].URL
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = page.Execute(w, v)
		case r.Method == "GET" && r.URL.Path == "/institution.js":
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write(js)
		case r.Method == "GET" && r.URL.Path == "/institution/fixture":
			i, ok := index[r.URL.Query().Get("id")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = local.Execute(w, struct {
				institution
				Note string
			}{i, r.URL.Query().Get("note")})
		case r.Method == "POST" && r.URL.Path == "/institution/open":
			id := r.PostForm.Get("id")
			if index[id].ID == "" {
				http.Error(w, "Unapproved profile", 403)
				return
			}
			if e := saveSelection(root, id); e != nil {
				http.Error(w, "Selection could not be saved", 500)
				return
			}
			w.WriteHeader(204)
		case r.Method == "POST" && r.URL.Path == "/diagnostics/token":
			diagnostics.Lock()
			defer diagnostics.Unlock()
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintln(w, strings.Join(probe(), "\n"))
		case r.Method == "POST" && r.URL.Path == "/action":
			action := r.PostForm.Get("action")
			if action != "fixture" && action != "exit" {
				http.NotFound(w, r)
				return
			}
			fmt.Fprintln(w, "MKSign is closing this window. See the launcher console.")
			decide(action)
		default:
			http.NotFound(w, r)
		}
	}
}
func restrictedPrefs(port int, java bool) string {
	// The local server is also a rejecting HTTP proxy. No connection is forwarded.
	return fmt.Sprintf(`user_pref("network.proxy.type", 1);
user_pref("network.proxy.http", "127.0.0.1");
user_pref("network.proxy.http_port", %d);
user_pref("network.proxy.ssl", "127.0.0.1");
user_pref("network.proxy.ssl_port", %d);
user_pref("network.proxy.ftp", "127.0.0.1");
user_pref("network.proxy.ftp_port", %d);
user_pref("network.proxy.no_proxies_on", "");
user_pref("network.proxy.allow_hijacking_localhost", true);
user_pref("network.prefetch-next", false);
user_pref("network.dns.disablePrefetch", true);
user_pref("browser.sessionstore.resume_from_crash", false);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("plugin.scan.plid.all", false);
user_pref("plugin.state.java", %d);
`, port, port, port, map[bool]int{true: 2, false: 0}[java])
}
func nativePrefs(origin, key, status, logPath string, profiles []institution, fixture bool) string {
	type shortcut struct {
		ID      string `json:"id"`
		URL     string `json:"url"`
		Label   string `json:"label"`
		Enabled bool   `json:"enabled"`
	}
	var list []shortcut
	for _, p := range profiles {
		list = append(list, shortcut{p.ID, p.URL, p.URL, true})
	}
	b, _ := json.Marshal(list)
	prefs := "user_pref(\"extensions.autoDisableScopes\",14);\nuser_pref(\"extensions.enabledScopes\",5);\n"
	for k, v := range map[string]string{"origin": origin, "nonce": key, "profiles": string(b), "status": status, "log": logPath, "fixture": strconv.FormatBool(fixture)} {
		prefs += fmt.Sprintf("user_pref(\"extensions.mksign.native.%s\",%s);\n", k, strconv.Quote(v))
	}
	return prefs
}
func nativeHandler(host, nonce string, run func(), probe func() []string) http.HandlerFunc {
	var once sync.Once
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.Method == "CONNECT" || (r.URL.IsAbs() && (r.URL.Host != host || r.URL.Scheme != "http")) {
			http.Error(w, "Restricted local browser", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>MKSign — local test page</title><h1>Local test page / Локална тест-страница</h1><p>Live websites are gated. This is the native content area.</p><label>Session continuity test <input autocomplete="off"></label>`)
			return
		}
		if r.Method != "POST" || (r.URL.Path != "/native/fixture" && r.URL.Path != "/native/middleware") {
			http.NotFound(w, r)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "null" && o != "http://"+host {
			http.Error(w, "Origin refused", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if r.ParseForm() != nil || r.PostForm.Get("nonce") != nonce {
			http.Error(w, "Unauthorized local action", 403)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.URL.Path == "/native/middleware" {
			fmt.Fprintln(w, strings.Join(probe(), "\n"))
			return
		}
		fmt.Fprintln(w, "Starting localhost fixture.")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		once.Do(run)
	}
}

func runDesktop(root, browser, java, health string, ready bool) (clean bool, err error) {
	out, e := exec.Command(java, "-version").CombinedOutput()
	if e != nil {
		return true, fmt.Errorf("bundled Java preflight: %w", e)
	}
	first := strings.SplitN(string(out), "\n", 2)[0]
	if !strings.Contains(first, "1.8.0_291") {
		return true, errors.New("unexpected Java version")
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return true, e
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	profiles, e := desktopInstitutions(root)
	if e != nil {
		return true, e
	}
	profile := filepath.Join(root, "desktop-v05")
	if e = installShell(profile); e != nil {
		return true, e
	}
	nonce := make([]byte, 24)
	if _, e = rand.Read(nonce); e != nil {
		return true, e
	}
	selected := make(chan string, 1)
	host := l.Addr().String()
	key := hex.EncodeToString(nonce)
	status := strings.TrimSpace(first) + " x86; payload integrity verified."
	if ready {
		status += " Initialization marker present; not proof of current health."
	}
	switch health {
	case "pass":
		status += " Local Java and LiveConnect fixture passed."
	case "fail":
		status += " Local fixture failed; save a troubleshooting report."
	default:
		status += " Java fixture not run in this session."
	}
	prefs := restrictedPrefs(port, false) + nativePrefs("http://"+host, key, status, filepath.Join(root, "run.log"), profiles, false)
	if e = os.WriteFile(filepath.Join(profile, "user.js"), []byte(prefs), 0600); e != nil {
		return true, e
	}
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: nativeHandler(host, key, func() { selected <- "fixture" }, tokenDiagnostics)}
	defer srv.Close()
	go srv.Serve(l)
	cmd := exec.Command(browser, "-no-remote", "-profile", profile, "http://"+host+"/")
	cmd.Env = envSet(os.Environ(), "MOZ_PLUGIN_PATH", "")
	cmd.Dir = filepath.Dir(browser)
	job, e := startWindowsFixture(cmd)
	if e != nil {
		return true, e
	}
	defer job.close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case e = <-done:
		if ok, q := job.empty(); q != nil || !ok {
			return false, errors.New("desktop process cleanup unconfirmed")
		}
		return true, e
	case a := <-selected:
		closeErr := superviseFixture(time.Now(), done, job, 4*time.Second, 4*time.Second)
		if closeErr != nil && !errors.Is(closeErr, errFixtureTimeout) {
			return false, closeErr
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			empty, q := job.empty()
			if q != nil || time.Now().After(deadline) {
				return false, errors.New("desktop job cleanup unconfirmed")
			}
			if empty {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if a == "fixture" {
			return true, errDesktopDiagnostic
		}
		return true, nil
	}
}
