package main

import (
	"errors"
	"time"
)

var errFixtureTimeout = errors.New("FIXTURE_TIMEOUT: browser fixture deadline exceeded")

type fixtureJob interface {
	graceful()
	force() error
	empty() (bool, error)
	close()
}

// Run independently of process sampling. Reserve the last two seconds for WM_CLOSE.
func superviseFixture(start time.Time, done <-chan error, job fixtureJob, limit, grace time.Duration) error {
	soft := time.NewTimer(time.Until(start.Add(limit - grace)))
	defer soft.Stop()
	poll := time.NewTicker(50 * time.Millisecond)
	defer poll.Stop()
	var exitErr error
	waited := false
loop:
	for {
		if !time.Now().Before(start.Add(limit - grace)) {
			break
		}
		if waited {
			if empty, err := job.empty(); err == nil && empty {
				return exitErr
			}
		}
		select {
		case exitErr = <-done:
			waited = true
			done = nil
		case <-poll.C:
		case <-soft.C:
			break loop
		}
	}
	job.graceful()
	hard := time.NewTimer(time.Until(start.Add(limit)))
	defer hard.Stop()
	<-hard.C
	if err := job.force(); err != nil {
		return errors.Join(errFixtureTimeout, err)
	}
	return errFixtureTimeout
}
