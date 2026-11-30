package main

import (
	"errors"
	"testing"
	"time"
)

func TestLiveSessionOutlivesStartup(t *testing.T) {
	ready := make(chan struct{})
	close(ready)
	browser := make(chan error, 1)
	entered := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- waitLivePage(ready, browser, 10*time.Millisecond, func() { close(entered) }, func() { panic("startup watchdog armed after readiness") })
	}()
	<-entered
	select {
	case err := <-done:
		t.Fatalf("session stopped after readiness: %v", err)
	case <-time.After(30 * time.Millisecond):
	}
	browser <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestLiveSessionPropagatesFailure(t *testing.T) {
	ready := make(chan struct{})
	close(ready)
	browser := make(chan error, 1)
	failure := errors.New("browser status 1")
	browser <- failure
	if err := waitLivePage(ready, browser, time.Second, func() {}, func() {}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	called := false
	if err := waitLivePage(make(chan struct{}), browser, time.Millisecond, func() {}, func() { called = true }); !errors.Is(err, errPageStartupTimeout) || !called {
		t.Fatal(err, called)
	}
}
