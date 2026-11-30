package main

import (
	"errors"
	"testing"
	"time"
)

type fakeFixtureJob struct {
	closed   chan struct{}
	killed   bool
	drained  bool
	forceErr error
}

func (j *fakeFixtureJob) graceful()            { close(j.closed) }
func (j *fakeFixtureJob) force() error         { j.killed = true; return j.forceErr }
func (j *fakeFixtureJob) empty() (bool, error) { return j.drained, nil }
func (j *fakeFixtureJob) close()               {}

func TestFixtureDeadline(t *testing.T) {
	for _, early := range []bool{false, true} {
		j := &fakeFixtureJob{closed: make(chan struct{}), drained: early}
		done := make(chan error, 1)
		if early {
			done <- nil
		}
		err := superviseFixture(time.Now(), done, j, 100*time.Millisecond, 70*time.Millisecond)
		if early {
			if err != nil || j.killed {
				t.Fatalf("normal exit: %v", err)
			}
		} else {
			if !errors.Is(err, errFixtureTimeout) || !j.killed {
				t.Fatalf("timeout: %v", err)
			}
			select {
			case <-j.closed:
			default:
				t.Fatal("no graceful request")
			}
		}
	}
}
func TestFixtureDeadlineWithSurvivingChild(t *testing.T) {
	j := &fakeFixtureJob{closed: make(chan struct{}), forceErr: errors.New("test force failure")}
	done := make(chan error, 1)
	done <- nil
	err := superviseFixture(time.Now(), done, j, 100*time.Millisecond, 50*time.Millisecond)
	if !j.killed || !errors.Is(err, j.forceErr) || !errors.Is(err, errFixtureTimeout) {
		t.Fatal(err)
	}
}
