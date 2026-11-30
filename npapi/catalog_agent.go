package main

import (
	_ "embed"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed assets/catalog-agent.jar
var catalogAgent []byte

var fixturePrivateCatalogAgent bool

func setupCatalogAgent(env []string, jre, session string) ([]string, error) {
	jar := filepath.Join(session, "catalog-agent.jar")
	if err := os.WriteFile(jar, catalogAgent, 0600); err != nil {
		return nil, err
	}
	opts := ""
	for _, v := range env {
		if strings.HasPrefix(strings.ToUpper(v), "JAVA_TOOL_OPTIONS=") {
			opts = v[len("JAVA_TOOL_OPTIONS="):]
		}
	}
	env = envSet(env, "JAVA_TOOL_OPTIONS", opts+` "-javaagent:`+jar+`"`)
	env = envSet(env, "MKSIGN_CATALOG_DIR", session)
	return envSet(env, "MKSIGN_PRIVATE_JAVAW", filepath.Join(jre, "bin", "javaw.exe")), nil
}

func newCatalogAgentSession(session string) (string, error) {
	return os.MkdirTemp(session, "catalog-agent-")
}

func verifyCatalogAgent(session string, pluginPIDs map[int]bool) error {
	f, err := os.Open(filepath.Join(session, "catalog-events.txt"))
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return err
	}
	if len(b) > 1<<20 {
		return errors.New("catalog agent evidence exceeds limit")
	}
	state := map[int]int{}
	for _, line := range strings.Split(string(b), "\n") {
		a := strings.SplitN(line, " ", 3)
		if len(a) < 2 {
			continue
		}
		pid, err := strconv.Atoi(a[0])
		if err != nil || pid <= 0 {
			continue
		}
		switch a[1] {
		case "REJECT":
			return errors.New("catalog agent rejected selection")
		case "START":
			state[pid] = 1
		case "TRANSFORM":
			if state[pid] == 1 {
				state[pid] = 2
			}
		case "FILTER_ENTER":
			if state[pid] >= 2 {
				state[pid] = 3
			}
		case "SELECT":
			if state[pid] == 3 && len(a) == 3 && a[2] != "" {
				state[pid] = 4
			}
		}
	}
	for pid, s := range state {
		if s == 4 && pluginPIDs[pid] {
			return nil
		}
	}
	return errors.New("catalog agent did not observe premain, transformation and selection in the observed private plugin-container JVM")
}

// Report before session cleanup, even when the applet compatibility gate fails.
func reportCatalogAgent(session string, pluginPIDs map[int]bool) {
	path := filepath.Join(session, "catalog-events.txt")
	f, err := os.Open(path)
	if err != nil {
		log.Printf("CATALOG_AGENT_FAILURE evidence=%q error=%v", path, err)
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 32<<10))
	if err != nil {
		log.Printf("CATALOG_AGENT_FAILURE reading evidence: %v", err)
		return
	}
	labels := map[string]string{"START": "PREMAIN", "TRANSFORM": "TRANSFORM", "FILTER_ENTER": "FILTER_ENTER", "CANDIDATE": "CANDIDATE", "SELECT": "SELECTED", "REJECT": "FAILURE", "STACK": "FAILURE"}
	for _, line := range strings.Split(string(b), "\n") {
		a := strings.SplitN(line, " ", 3)
		if len(a) < 2 || labels[a[1]] == "" {
			continue
		}
		if _, err := strconv.ParseUint(a[0], 10, 32); err != nil {
			continue
		}
		detail := ""
		if len(a) == 3 {
			detail = a[2]
			if len(detail) > 512 {
				detail = detail[:512]
			}
		}
		log.Printf("CATALOG_AGENT_%s pid=%s detail=%q", labels[a[1]], a[0], detail)
	}
	if err := verifyCatalogAgent(session, pluginPIDs); err != nil {
		log.Printf("CATALOG_AGENT_FAILURE %v", err)
	}
}

// Observations are scoped to the browser's current descendant tree, not merely
// processes whose executable path happens to be inside the cache.
func observeCatalogProcesses(list []proc, browserPID int, browserRoot, jre string, pluginPIDs, childPIDs map[int]bool) {
	owned := map[int]bool{browserPID: true}
	for i := 0; i < len(list); i++ {
		changed := false
		for _, p := range list {
			if owned[p.ppid] && !owned[p.pid] {
				owned[p.pid] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for _, p := range list {
		if !owned[p.pid] {
			continue
		}
		plugin, jvm := false, false
		for _, m := range p.modules {
			if !inside(m, jre) {
				continue
			}
			switch strings.ToLower(filepath.Base(m)) {
			case "npjp2.dll":
				plugin = true
			case "jvm.dll":
				jvm = true
			}
		}
		switch strings.ToLower(filepath.Base(p.path)) {
		case "plugin-container.exe":
			if inside(p.path, browserRoot) && plugin && jvm {
				pluginPIDs[p.pid] = true
			}
		case "jp2launcher.exe":
			if inside(p.path, jre) && jvm {
				childPIDs[p.pid] = true
			}
		}
	}
}
