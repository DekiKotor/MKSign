package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func snapshot() ([]proc, error) {
	dirs, e := os.ReadDir("/proc")
	if e != nil {
		return nil, e
	}
	out := []proc{}
	for _, d := range dirs {
		pid, e := strconv.Atoi(d.Name())
		if e != nil {
			continue
		}
		root := filepath.Join("/proc", d.Name())
		b, e := os.ReadFile(filepath.Join(root, "stat"))
		if e != nil {
			continue
		}
		s := string(b)
		i := strings.LastIndex(s, ") ")
		if i < 0 {
			continue
		}
		a := strings.Fields(s[i+2:])
		if len(a) < 22 || a[0] == "Z" {
			continue
		}
		pp, _ := strconv.Atoi(a[1])
		rss, e := strconv.ParseInt(a[21], 10, 64)
		if e != nil {
			rss = -1
		} else {
			rss *= int64(os.Getpagesize())
		}
		path, _ := os.Readlink(filepath.Join(root, "exe"))
		p := proc{pid: pid, ppid: pp, rss: rss, path: path}
		if strings.Contains(path, "MKSign-NPAPI-P1") {
			m, _ := os.ReadFile(filepath.Join(root, "maps"))
			for _, l := range strings.Split(string(m), "\n") {
				i := strings.Index(l, "/")
				if i >= 0 {
					v := l[i:]
					if strings.HasSuffix(v, "libnpjp2.so") || strings.HasSuffix(v, "libjvm.so") {
						p.modules = append(p.modules, v)
					}
				}
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func snapshotJavaAcceptance() ([]proc, error) { return snapshot() }
