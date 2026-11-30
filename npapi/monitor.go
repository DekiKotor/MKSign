package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type proc struct {
	pid, ppid int
	rss       int64
	path      string
	modules   []string
	moduleRaw []string
}

func inside(path, root string) bool {
	if path == "" {
		return false
	}
	rel, e := filepath.Rel(root, path)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
func measure(list []proc, parent int, root string, seen map[int]bool) (int64, int, bool, []string) {
	owned := map[int]bool{parent: true}
	for _, p := range list {
		if inside(p.path, root) {
			owned[p.pid] = true
		}
	}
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
	var rss int64
	active := 0
	unknown := false
	ev := []string{}
	for _, p := range list {
		if !owned[p.pid] {
			continue
		}
		seen[p.pid] = true
		if p.rss < 0 {
			unknown = true
		} else {
			rss += p.rss
		}
		if p.pid == parent {
			continue
		}
		active++
		if inside(p.path, root) {
			ev = append(ev, filepath.Base(p.path)+" private=true")
		} else {
			name := strings.ToLower(filepath.Base(p.path))
			if name == "java" || name == "java.exe" || name == "javaw.exe" || strings.HasPrefix(name, "jp2launcher") {
				ev = append(ev, name+" private=false")
			}
		}
		for i, m := range p.modules {
			raw := m
			if i < len(p.moduleRaw) {
				raw = p.moduleRaw[i]
			}
			ev = append(ev, fmt.Sprintf("MODULE_PATH pid=%d private=%v raw=%q resolved=%q", p.pid, inside(m, root), raw, m))
			if inside(m, root) {
				ev = append(ev, strings.ToLower(filepath.Base(m))+" private=true")
			} else {
				ev = append(ev, strings.ToLower(filepath.Base(m))+" private=false")
			}
		}
	}
	return rss, active, unknown, ev
}
func treeSize(root string) (int64, error) {
	var total int64
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			s, e := d.Info()
			if e != nil {
				return e
			}
			total += s.Size()
		}
		return nil
	})
	return total, e
}
