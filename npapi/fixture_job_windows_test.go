package main

import (
	"errors"
	"os/exec"
	"testing"
	"time"
)

func TestWindowsFixtureJobTimeout(t *testing.T) {
	helper := func() *exec.Cmd { return exec.Command("cmd.exe", "/c", "ping -n 15 127.0.0.1 >nul") }
	unrelated := helper()
	if err := unrelated.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unrelated.Process.Kill() }()
	otherDone := make(chan struct{})
	go func() { _ = unrelated.Wait(); close(otherDone) }()
	cmd := helper()
	job, err := startWindowsFixture(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer job.close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	if err := superviseFixture(time.Now(), done, job, 400*time.Millisecond, 100*time.Millisecond); !errors.Is(err, errFixtureTimeout) {
		t.Fatal(err)
	}
	until := time.Now().Add(3 * time.Second)
	for {
		empty, err := job.empty()
		if err != nil {
			t.Fatal(err)
		}
		if empty {
			break
		}
		if time.Now().After(until) {
			t.Fatal("owned job never drained")
		}
		time.Sleep(20 * time.Millisecond)
	}
	select {
	case <-otherDone:
		t.Fatal("unrelated helper exited")
	default:
	}
}
