package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var livePageWorkspaceName = regexp.MustCompile(`^live-page-[0-9]+$`)

// Only remove the private, launcher-created session trees. Reject links and
// other special objects rather than following them outside the cache.
func removeLivePageWorkspace(root, dir string) error {
	if filepath.Dir(dir) != filepath.Clean(root) || !livePageWorkspaceName.MatchString(filepath.Base(dir)) {
		return errors.New("not a live-page workspace")
	}
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("unexpected live-page workspace type")
	}
	for _, name := range []string{"native-java-registry-backup.json", "payload/java/lib/deployment.config", "payload/java/lib/deployment.config.mksign-owner"} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			return errors.New("pending Java recovery; live-page workspace retained")
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return errors.New("unexpected special file in live-page workspace")
		}
		return nil
	}); err != nil {
		return err
	}
	// Java and antivirus file handles can be released just after job drain.
	for attempt := 0; attempt < 3; attempt++ {
		err = os.RemoveAll(dir)
		if err == nil {
			return nil
		}
		if attempt < 2 {
			time.Sleep(200 * time.Millisecond)
		}
	}
	return err
}

// Caller holds the desktop mutex and has completed native registry recovery.
// No attempt is made to delete an active or unconfirmed previous session.
func clearAbandonedLivePages(root string, idle func() (bool, error)) (int, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0, err
	}
	var dirs []string
	for _, entry := range entries {
		if livePageWorkspaceName.MatchString(entry.Name()) {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}
	if len(dirs) == 0 {
		return 0, nil
	}
	if idle == nil {
		return 0, errors.New("previous job state unavailable")
	}
	ok, err := idle()
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, errors.New("previous job active; live-page workspaces retained")
	}
	count := 0
	var cleanupErr error
	for _, dir := range dirs {
		if err := removeLivePageWorkspace(root, dir); err != nil {
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("%s: %w", filepath.Base(dir), err))
		} else {
			count++
		}
	}
	return count, cleanupErr
}
