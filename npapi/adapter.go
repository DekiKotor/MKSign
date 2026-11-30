package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Install the immutable bundled add-on only in our portal-specific private profile.
func installAdapter(profile string) error {
	b, err := assets.ReadFile("assets/ujp-compat.xpi")
	if err != nil {
		return err
	}
	dir := filepath.Join(profile, "extensions")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "ujp-compat@mksign.local.xpi")
	if old, e := os.ReadFile(path); e == nil {
		if !bytes.Equal(old, b) {
			return fmt.Errorf("unexpected existing MKSign adapter; refusing to overwrite")
		}
	} else if os.IsNotExist(e) {
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		n, e := f.Write(b)
		ce := f.Close()
		if e != nil || ce != nil || n != len(b) {
			os.Remove(path)
			return fmt.Errorf("adapter write failed")
		}
	} else {
		return e
	}
	log.Print("UJP_ADAPTER_STAGED version=1.3 scope=private-profile")
	return nil
}
