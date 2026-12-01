package main

import (
	"errors"
	"strings"
	"testing"
)

func TestFixturePolicyExplicitOnly(t *testing.T) {
	for _, c := range []struct {
		windows, fixture, confirmed, pin, catalog bool
		want                                      localFixturePolicy
	}{
		{true, false, true, true, true, localFixturePolicy{}},
		{true, true, false, false, false, localFixturePolicy{}},
		{true, true, true, false, false, localFixturePolicy{true, true, true}},
		{true, true, false, true, true, localFixturePolicy{true, true, false}},
		{false, true, true, false, false, localFixturePolicy{}},
	} {
		if got := selectFixturePolicy(c.windows, c.fixture, c.confirmed, c.pin, c.catalog); got != c.want {
			t.Fatalf("got %+v want %+v", got, c.want)
		}
	}
}

func TestFixtureResourceAndRuntimeFailures(t *testing.T) {
	const limit = int64(1000000000)
	if e := fixtureResourceError(false, 400097280, limit, limit, false); e != nil {
		t.Fatal(e)
	}
	e := errors.Join(fixtureResourceError(false, 400097280, 1633364460, limit, false), fixtureRuntimeError(map[string]bool{"jvm.dll private=true": true, "jvm.dll private=false": true}))
	if e == nil || !strings.Contains(e.Error(), "storage budget exceeded") || !strings.Contains(e.Error(), "non-private Java evidence") {
		t.Fatal(e)
	}
	if fixtureResourceError(true, 0, 0, limit, false) == nil || fixtureResourceError(false, limit+1, 0, limit, false) == nil {
		t.Fatal("resource failure accepted")
	}
	if fixtureRuntimeError(map[string]bool{"jvm.dll private=true": true}) != nil {
		t.Fatal("private runtime rejected")
	}
}

func TestFixtureResourceGUIStorageAdvisory(t *testing.T) {
	const limit int64 = 1000000000
	const cache int64 = 1892317605
	const rss int64 = 419385344
	if err := fixtureResourceError(false, rss, cache, limit, true); err != nil {
		t.Fatalf("working GUI initialization rejected by historical cache size: %v", err)
	}
	if err := fixtureResourceError(false, rss, cache, limit, false); err == nil {
		t.Fatal("strict CLI storage benchmark unexpectedly removed")
	}
	if err := fixtureResourceError(true, rss, cache, limit, true); err == nil {
		t.Fatal("incomplete process evidence unexpectedly accepted")
	}
	if err := fixtureResourceError(false, limit+1, cache, limit, true); err == nil {
		t.Fatal("memory gate unexpectedly removed")
	}
	if err := fixtureRuntimeError(map[string]bool{"jvm.dll private=false": true}); err == nil {
		t.Fatal("external JVM unexpectedly accepted")
	}
}
