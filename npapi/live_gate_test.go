package main

import (
	"strings"
	"testing"
)

func TestLiveCapabilityFailsClosed(t *testing.T) {
	for mode, want := range map[string]string{"live-java": capabilityLiveJava} {
		if err := run(mode, false, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatal(mode, err)
		}
	}
	if !strings.Contains(restrictedPrefs(49173, false), `user_pref("plugin.state.java", 0)`) {
		t.Fatal("Java enabled in desktop preferences")
	}
}
