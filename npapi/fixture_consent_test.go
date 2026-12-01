package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func TestBootstrapConsent(t *testing.T) {
	for _, s := range []string{"INITIALIZE\n", "no\n", ""} {
		var out bytes.Buffer
		e := bootstrapConsent(strings.NewReader(s), &out, time.Second)
		if (e == nil) != (s == "INITIALIZE\n") || !strings.Contains(out.String(), "persist per-user") {
			t.Fatalf("%q: %v", s, e)
		}
	}
	r, w := io.Pipe()
	defer w.Close()
	defer r.Close()
	if e := bootstrapConsent(r, io.Discard, time.Millisecond); e == nil {
		t.Fatal("no timeout")
	}
}
func TestBootstrapAuthorization(t *testing.T) {
	var out bytes.Buffer
	// A nil input would fail if the GUI path attempted to read the console.
	if err := bootstrapAuthorization(nil, &out, time.Second, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "JAVA_BOOTSTRAP_GUI_CONFIRMED") {
		t.Fatal("missing GUI authorization evidence")
	}
	if err := bootstrapAuthorization(strings.NewReader("no\n"), io.Discard, time.Second, false); err == nil {
		t.Fatal("unconfirmed direct invocation accepted")
	}
	if err := bootstrapAuthorization(strings.NewReader("INITIALIZE\n"), io.Discard, time.Second, false); err != nil {
		t.Fatal(err)
	}
}
