package main

import (
	"errors"
	"testing"
)

type cleanupJob struct {
	fixtureJob
	drained bool
	err     error
}

func (j cleanupJob) empty() (bool, error) { return j.drained, j.err }

func TestFixtureCleanupOwnership(t *testing.T) {
	for _, c := range []struct {
		job     fixtureJob
		sampled int
		pass    bool
	}{
		{cleanupJob{drained: true}, 1, true},
		{cleanupJob{}, 0, false},
		{cleanupJob{err: errors.New("query failed")}, 0, false},
		{nil, 1, false},
		{nil, 0, true},
	} {
		if (confirmFixtureCleanup(c.job, c.sampled) == nil) != c.pass {
			t.Fatalf("unexpected cleanup result for %+v", c)
		}
	}
}
