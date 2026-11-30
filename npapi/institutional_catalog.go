package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The validated fixture agent is reused unchanged. These checks are observation,
// not an OS containment boundary or proof that no transient module ever loaded.
type institutionalCatalog struct {
	session, browserRoot, jre string
	browserPID                int
	plugins                   map[int]bool
	children                  map[int]int
}

func prepareInstitutionalCatalog(env []string, work string) ([]string, *institutionalCatalog, error) {
	session, err := newCatalogAgentSession(work)
	if err != nil {
		return nil, nil, err
	}
	c := &institutionalCatalog{session: session, browserRoot: filepath.Join(work, "browser"), jre: filepath.Join(work, "java"), plugins: map[int]bool{}, children: map[int]int{}}
	env, err = setupCatalogAgent(env, c.jre, session)
	if err != nil {
		return nil, nil, err
	}
	return env, c, nil
}

// Read only complete lines while the JVM can still append. A selected path must
// refer to the actual staged executable, not merely share its version or name.
func (c *institutionalCatalog) selections() (map[int]bool, error) {
	out := map[int]bool{}
	f, err := os.Open(filepath.Join(c.session, "catalog-events.txt"))
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > 1<<20 {
		return nil, errors.New("catalog evidence exceeds limit")
	}
	state := map[int]int{}
	lines := strings.Split(string(b), "\n")
	for _, line := range lines[:len(lines)-1] {
		a := strings.SplitN(line, " ", 3)
		if len(a) < 2 {
			continue
		}
		pid, e := strconv.Atoi(a[0])
		if e != nil || pid <= 0 {
			continue
		}
		switch a[1] {
		case "REJECT":
			return nil, fmt.Errorf("catalog agent rejected selection (pid %d)", pid)
		case "START":
			state[pid] = 1
			delete(out, pid)
		case "TRANSFORM":
			if state[pid] == 1 {
				state[pid] = 2
			}
		case "FILTER_ENTER":
			if state[pid] >= 2 {
				state[pid] = 3
			}
		case "SELECT":
			if state[pid] != 3 || len(a) != 3 {
				continue
			}
			expected, e1 := os.Stat(filepath.Join(c.jre, "bin", "javaw.exe"))
			actual, e2 := os.Stat(a[2])
			if !filepath.IsAbs(a[2]) || e1 != nil || e2 != nil || !os.SameFile(expected, actual) {
				return nil, fmt.Errorf("catalog selected non-private or unverifiable executable (pid %d)", pid)
			}
			state[pid] = 4
			out[pid] = true
		}
	}
	return out, nil
}

func (c *institutionalCatalog) observe(list []proc) error {
	currentChildren := map[int]bool{}
	observeCatalogProcesses(list, c.browserPID, c.browserRoot, c.jre, c.plugins, currentChildren)
	selected, err := c.selections()
	if err != nil {
		return err
	}
	// SELECT is emitted before launch. Do not accept a selection from the
	// child itself or an unrelated JVM. Parent module evidence may arrive
	// on a later sample and is required at final verification.
	for _, p := range list {
		if currentChildren[p.pid] {
			if !selected[p.ppid] {
				return fmt.Errorf("private child pid %d lacks correlated plugin selection", p.pid)
			}
			c.children[p.pid] = p.ppid
		}
	}
	return nil
}

func (c *institutionalCatalog) result() (bool, error) {
	selected, err := c.selections()
	if err != nil {
		return false, err
	}
	if len(c.children) == 0 {
		return false, nil
	}
	for child, parent := range c.children {
		if !c.plugins[parent] || !selected[parent] {
			return false, fmt.Errorf("private child pid %d lacks observed plugin parent selection", child)
		}
	}
	return true, nil
}
