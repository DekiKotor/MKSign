package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

func bootstrapConsent(in io.Reader, out io.Writer, timeout time.Duration) error {
	fmt.Fprintln(out, "First-launch Java diagnostic: the bundled Java Control Panel may persist per-user deployment state, including the expiration-check preference, beyond MKSign. It does not install Java. Close it without changing settings. Type INITIALIZE within two minutes to consent; anything else cancels.")
	ch := make(chan string, 1)
	go func() { s, _ := bufio.NewReader(in).ReadString('\n'); ch <- strings.TrimSpace(s) }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case answer := <-ch:
		if answer != "INITIALIZE" {
			return errors.New("JAVA_BOOTSTRAP_CANCELLED: consent not given")
		}
		return nil
	case <-timer.C:
		return errors.New("JAVA_BOOTSTRAP_CANCELLED: consent deadline exceeded")
	}
}

// The institutional GUI has already obtained explicit consent for this action.
// Direct fixture launches keep the existing console confirmation.
func bootstrapAuthorization(in io.Reader, out io.Writer, timeout time.Duration, guiConfirmed bool) error {
	if guiConfirmed {
		fmt.Fprintln(out, "JAVA_BOOTSTRAP_GUI_CONFIRMED: proceeding without console input; close the bundled Control Panel normally.")
		return nil
	}
	return bootstrapConsent(in, out, timeout)
}
