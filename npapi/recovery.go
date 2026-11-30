package main

import (
	"errors"
	"os"
	"path/filepath"
)

const ownedLock = "MKSign P1.7 job-owned fixture/desktop v1\n"

func recoverSession(root string, jobIdle func() (bool, error)) error {
	lock := filepath.Join(root, "run.lock")
	conf := filepath.Join(root, "payload", "java", "lib", "deployment.config")
	b, e := os.ReadFile(lock)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if string(b) != ownedLock {
		return errors.New("unrecognized session lock; left unchanged")
	}
	idle, e := jobIdle()
	if e != nil {
		return e
	}
	if !idle {
		return errors.New("MKSign-owned job is still active; retry after it exits")
	}
	if s, e := os.Lstat(conf); e == nil {
		if !s.Mode().IsRegular() || !sameConfig(conf, conf+".mksign-owner") {
			return errors.New("unexpected deployment.config type; left unchanged")
		}
		want := "deployment.system.config=" + prop(fileURI(filepath.Join(root, "fixture", "deployment.properties"))) + "\ndeployment.system.config.mandatory=true\n"
		actual, e := os.ReadFile(conf)
		if e != nil {
			return e
		}
		if string(actual) != want {
			return errors.New("unexpected deployment.config content; left unchanged")
		}
		if e = os.Remove(conf); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	if info, err := os.Lstat(conf + ".mksign-owner"); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("unexpected owner file type")
		}
		if err = os.Remove(conf + ".mksign-owner"); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Remove(lock)
}

func publishDeployment(conf, body string) (func(), error) {
	owner := conf + ".mksign-owner"
	f, e := os.OpenFile(owner, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	_, w := f.WriteString(body)
	c := f.Close()
	if w != nil || c != nil {
		_ = os.Remove(owner)
		return nil, errors.Join(w, c)
	}
	if e = os.Link(owner, conf); e != nil {
		_ = os.Remove(owner)
		return nil, e
	}
	return func() {
		if sameConfig(conf, owner) {
			if os.Remove(conf) != nil {
				return
			}
		}
		_ = os.Remove(owner)
	}, nil
}
func sameConfig(a, b string) bool {
	x, e := os.Lstat(a)
	y, f := os.Lstat(b)
	return e == nil && f == nil && x.Mode().IsRegular() && y.Mode().IsRegular() && os.SameFile(x, y)
}
