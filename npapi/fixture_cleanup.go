package main

import (
	"errors"
	"fmt"
)

func confirmFixtureCleanup(job fixtureJob, sampled int) error {
	if job != nil {
		empty, err := job.empty()
		if err != nil {
			return fmt.Errorf("owned fixture job cleanup unconfirmed: %w", err)
		}
		if !empty {
			return errors.New("owned fixture job still active")
		}
		return nil
	}
	if sampled != 0 {
		return errors.New("browser/Java process cleanup unconfirmed")
	}
	return nil
}
