package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Caller holds the session lock (and on Windows the desktop mutex). Never
// remove fixture data while a recovery record or owned Java job needs it.
func clearFixtureWorkspace(root string, idle func() (bool, error)) error {
	dir := filepath.Join(root, "fixture")
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("unexpected fixture directory type; left unchanged")
	}
	for _, name := range []string{"native-java-registry-backup.json", "payload/java/lib/deployment.config", "payload/java/lib/deployment.config.mksign-owner"} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			return fmt.Errorf("pending Java recovery (%s); fixture left unchanged", name)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if idle != nil {
		ok, err := idle()
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("owned Java/browser job active; fixture left unchanged")
		}
	}
	return os.RemoveAll(dir)
}

// Retain only allowlisted diagnostic event identifiers, in memory, across
// the launcher transitions (main window -> fixture -> main window).
// Never retain raw browser/Java console output here.
type diagnosticSession struct {
	text  string
	ended bool
}
type diagnosticHistory struct {
	mu       sync.Mutex
	sessions []*diagnosticSession
}
type diagnosticWriter struct {
	h       *diagnosticHistory
	session *diagnosticSession
}

var activeDiagnosticHistory diagnosticHistory

func (h *diagnosticHistory) start() *diagnosticWriter {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.sessions) >= 10 {
		h.sessions = append([]*diagnosticSession(nil), h.sessions[len(h.sessions)-9:]...)
	}
	session := &diagnosticSession{}
	h.sessions = append(h.sessions, session)
	return &diagnosticWriter{h, session}
}
func (w *diagnosticWriter) Write(p []byte) (int, error) {
	text, ended := safeEventLog(bytes.NewReader(p))
	w.h.mu.Lock()
	defer w.h.mu.Unlock()
	s := w.session
	if len(s.text)+len(text) <= 256<<10 {
		s.text += text
	}
	s.ended = s.ended || ended
	return len(p), nil
}
func (h *diagnosticHistory) snapshot() []diagnosticSession {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]diagnosticSession, len(h.sessions))
	for i, s := range h.sessions {
		out[i] = *s
	}
	return out
}
