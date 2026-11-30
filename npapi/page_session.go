package main

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var errPageStartupTimeout = errors.New("PAGE_STARTUP_TIMEOUT: no complete authenticated policy report")

func waitLivePage(ready <-chan struct{}, exited <-chan error, startup time.Duration, onReady, onTimeout func()) error {
	timer := time.NewTimer(startup)
	defer timer.Stop()
	select {
	case err := <-exited:
		return err
	case <-ready:
	case <-timer.C:
		select {
		case <-ready:
		default:
			onTimeout()
			return errPageStartupTimeout
		}
	}
	timer.Stop()
	onReady()
	return <-exited
}

// Capture a bounded prefix; report only fixed diagnostic classes, never raw text.
type pageBrowserDiagnostics struct {
	mu    sync.Mutex
	text  []byte
	total int
}

func (d *pageBrowserDiagnostics) Write(b []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.total += len(b)
	if n := 4096 - len(d.text); n > 0 {
		if n > len(b) {
			n = len(b)
		}
		d.text = append(d.text, b[:n]...)
	}
	return len(b), nil
}
func (d *pageBrowserDiagnostics) summary() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := strings.ToLower(string(d.text))
	var labels []string
	for _, w := range []string{"fatal", "crash", "access violation", "profile", "autoconfig", "error"} {
		if strings.Contains(s, w) {
			labels = append(labels, w)
		}
	}
	return strings.Join(labels, ",")
}
func (d *pageBrowserDiagnostics) size() int { d.mu.Lock(); defer d.mu.Unlock(); return d.total }
