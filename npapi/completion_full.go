package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

// Full mode owns a single plugin-disabled browser job. No institutional browser,
// Java deployment environment, registry staging, tunnel, or native Java bridge
// is constructed. Selection is persisted; the owner closes and reopens MKSign.
func runFullBrowsing(root, browser string, store *settingsStore) (bool, error) {
	s := store.get()
	if _, err := generalTarget(s, "full", ""); err != nil {
		return true, err
	}
	work, err := os.MkdirTemp(root, "full-browsing-")
	if err != nil {
		return true, err
	}
	defer os.RemoveAll(work)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return true, err
	}
	defer l.Close()
	done := make(chan struct{})
	m := &generalBrowser{source: browser, root: root, work: work, host: l.Addr().String(), standalone: true, onExit: func() { close(done) }}
	mux := http.NewServeMux()
	mux.HandleFunc("/general/attest", m.attest)
	mux.HandleFunc("/general/event", m.navigationEvent)
	mux.HandleFunc("/general/window", func(w http.ResponseWriter, r *http.Request) { standaloneWindow(m, store, w, r) })
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	go srv.Serve(l)
	defer srv.Close()
	defer m.close()
	log.Print("FULL_BROWSING_ONLY_START java=disabled")
	if _, err = m.start(context.Background(), s, "full", "", "browser"); err != nil {
		return true, err
	}
	<-done
	m.mu.Lock()
	err = m.exitErr
	m.mu.Unlock()
	log.Printf("FULL_BROWSING_ONLY_END success=%v", err == nil)
	if err != nil {
		return true, errors.New("full browsing browser exited unsuccessfully")
	}
	return true, nil
}

// No institutional token or diagnostics exist in this process. This authenticated
// endpoint only selects the default mode for the next launch, never starts Java.
func standaloneWindow(m *generalBrowser, store *settingsStore, w http.ResponseWriter, r *http.Request) {
	if !m.authenticate(w, r) {
		return
	}
	action := r.PostForm.Get("action")
	if action == "java-site" {
		if err := store.selectJavaShortcut(r.PostForm.Get("id")); err != nil {
			http.Error(w, "Java shortcut not selected", 400)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if store.get().Language == "mk" {
			fmt.Fprint(w, "Затворете го MKSign и повторно стартувајте го за избраната Java страница.")
		} else {
			fmt.Fprint(w, "Java website selected. Close MKSign normally and reopen it to use bundled Java.")
		}
		return
	}
	if action != "return" && action != "settings" {
		http.Error(w, "invalid action", 400)
		return
	}
	if err := store.selectScope("default"); err != nil {
		http.Error(w, "Mode not saved", 500)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if store.get().Language == "mk" {
		fmt.Fprint(w, "Затворете го MKSign нормално и повторно стартувајте го. Поставките се достапни во институционалниот режим.")
		return
	}
	fmt.Fprint(w, "Institutional mode selected. Close MKSign normally and reopen it. MKSign Settings are available there.")
}

// Do not immediately start a second browser or silently enable Java. A clean
// full-browser failure may select institutions for the next manual launch.
func fullBrowsingFailure(store *settingsStore, failure error, idle func() (bool, error)) error {
	ok, err := idle()
	if err != nil {
		return errors.Join(failure, fmt.Errorf("could not verify browser cleanup: %w", err))
	}
	if !ok {
		return errors.Join(failure, errors.New("browser job still active; startup scope retained"))
	}
	if err := store.selectScope("default"); err != nil {
		return errors.Join(failure, fmt.Errorf("could not save institutional startup fallback: %w", err))
	}
	log.Print("FULL_BROWSING_FALLBACK_SELECTED")
	return fmt.Errorf("full browsing failed; institutional mode selected for the next launch: %w", failure)
}
