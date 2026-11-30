package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

const sessionLogLimit int64 = 10 << 20
const totalLogLimit int64 = 100 << 20

// A single rolling file per session. Reserve a full session's capacity at
// startup; keep the newest records when a running session reaches its cap.
type boundedLog struct {
	mu          sync.Mutex
	f           *os.File
	size, limit int64
}

func (b *boundedLog) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	original := len(p)
	if b.size+int64(len(p)) > b.limit {
		if err := b.f.Truncate(0); err != nil {
			return 0, err
		}
		if _, err := b.f.Seek(0, 0); err != nil {
			return 0, err
		}
		b.size = 0
		marker := []byte("LOG_ROLLED previous records discarded at session limit\n")
		if int64(len(marker)) < b.limit {
			n, err := b.f.Write(marker)
			b.size = int64(n)
			if err != nil {
				return 0, err
			}
		}
	}
	if int64(len(p)) > b.limit-b.size {
		p = p[len(p)-int(b.limit-b.size):]
	}
	n, err := b.f.Write(p)
	b.size += int64(n)
	if err != nil {
		return n, err
	}
	return original, nil
}
func (b *boundedLog) Close() error { b.mu.Lock(); defer b.mu.Unlock(); return b.f.Close() }
func openBoundedLog(path string, flags int, limit int64) (*boundedLog, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("invalid log limit")
	}
	f, err := os.OpenFile(path, flags, 0600)
	if err != nil {
		return nil, err
	}
	return &boundedLog{f: f, limit: limit}, nil
}
func openSessionLog(dir, id string) (*boundedLog, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := openBoundedLog(filepath.Join(dir, id+".log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, sessionLogLimit)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		f.Close()
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() > entries[j].Name() })
	bytes := sessionLogLimit
	count := 1
	for _, entry := range entries {
		if entry.Name() == id+".log" || filepath.Ext(entry.Name()) != ".log" || !entry.Type().IsRegular() {
			continue
		}
		info, e := entry.Info()
		if e != nil {
			f.Close()
			return nil, e
		}
		if count >= 10 || bytes+info.Size() > totalLogLimit {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				f.Close()
				return nil, fmt.Errorf("rotate session logs: %w", err)
			}
			continue
		}
		count++
		bytes += info.Size()
	}
	return f, nil
}
