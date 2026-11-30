package main

import (
	"errors"
	"os/exec"
)

func startWindowsFixture(cmd *exec.Cmd) (fixtureJob, error) { return nil, cmd.Start() }

func startWindowsNamedJob(cmd *exec.Cmd, name string) (fixtureJob, error) {
	return nil, errors.New("general browser requires Windows")
}
