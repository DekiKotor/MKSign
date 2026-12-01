package main

import (
	"errors"
	"fmt"
	"strings"
)

// Only a confirmed local Windows fixture uses the existing private catalog
// selection agent by default. No policy changes for institutional startup.
type localFixturePolicy struct{ pin, catalog, gui bool }

func selectFixturePolicy(windows, fixture, confirmed, pin, catalog bool) localFixturePolicy {
	if !fixture {
		return localFixturePolicy{}
	}
	gui := windows && confirmed
	return localFixturePolicy{pin: pin || gui, catalog: windows && (catalog || gui), gui: gui}
}

// The package/cache size is a development benchmark, not Java compatibility evidence.
// Keep the strict storage gate for explicit CLI fixture acceptance.
func fixtureResourceError(missing bool, peak, disk, limit int64, gui bool) error {
	var err error
	if missing {
		err = errors.Join(err, errors.New("fixture resource evidence incomplete"))
	}
	if peak > limit {
		err = errors.Join(err, fmt.Errorf("fixture memory budget exceeded: %d bytes (limit %d)", peak, limit))
	}
	if !gui && disk > limit {
		err = errors.Join(err, fmt.Errorf("fixture storage budget exceeded: %d bytes (limit %d); close MKSign and review old local diagnostic caches", disk, limit))
	}
	return err
}

func fixtureRuntimeError(observed map[string]bool) error {
	for event, seen := range observed {
		if seen && strings.HasSuffix(event, "private=false") {
			return errors.New("non-private Java evidence: bundled runtime verification failed")
		}
	}
	return nil
}
