package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var k32 = syscall.NewLazyDLL("kernel32.dll")
var psapi = syscall.NewLazyDLL("psapi.dll")
var queryImage = k32.NewProc("QueryFullProcessImageNameW")
var getMemory = psapi.NewProc("GetProcessMemoryInfo")
var enumModules = psapi.NewProc("EnumProcessModules")
var moduleName = psapi.NewProc("GetModuleFileNameExW")

type memCounters struct {
	cb, pageFaults                                                                                                   uint32
	peakWorkingSet, workingSet, quotaPeakPaged, quotaPaged, quotaPeakNonPaged, quotaNonPaged, pagefile, peakPagefile uintptr
}

// Normalize actual filesystem paths (including 8.3 aliases), not string guesses.
// An unresolved path remains raw and can still fail the private-module gate.
func canonicalWindowsPath(path string) string {
	if path == "" {
		return path
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

func snapshot() ([]proc, error)               { return snapshotMode(false) }
func snapshotJavaAcceptance() ([]proc, error) { return snapshotMode(true) }
func snapshotMode(middleware bool) ([]proc, error) {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return nil, e
	}
	defer syscall.CloseHandle(h)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if e = syscall.Process32First(h, &entry); e != nil {
		return nil, e
	}
	out := []proc{}
	for {
		p := proc{pid: int(entry.ProcessID), ppid: int(entry.ParentProcessID), rss: -1}
		ph, e := syscall.OpenProcess(0x1000|0x0010|0x0400, false, entry.ProcessID)
		if e == nil {
			buf := make([]uint16, 32768)
			n := uint32(len(buf))
			r, _, _ := queryImage.Call(uintptr(ph), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
			if r != 0 {
				p.path = syscall.UTF16ToString(buf[:n])
				name := strings.ToLower(filepath.Base(p.path))
				if name == "palemoon.exe" || name == "plugin-container.exe" || name == "java.exe" || name == "javaw.exe" || name == "jp2launcher.exe" || strings.Contains(strings.ToLower(p.path), "mksign-npapi-p1") {
					p.path = canonicalWindowsPath(p.path)
				}
			}
			var m memCounters
			m.cb = uint32(unsafe.Sizeof(m))
			r, _, _ = getMemory.Call(uintptr(ph), uintptr(unsafe.Pointer(&m)), uintptr(m.cb))
			if r != 0 {
				p.rss = int64(m.workingSet)
			}
			if strings.Contains(strings.ToLower(p.path), "mksign-npapi-p1") {
				mods := make([]uintptr, 2048)
				var need uint32
				r, _, _ = enumModules.Call(uintptr(ph), uintptr(unsafe.Pointer(&mods[0])), uintptr(len(mods))*unsafe.Sizeof(mods[0]), uintptr(unsafe.Pointer(&need)))
				if r != 0 {
					count := int(uintptr(need) / unsafe.Sizeof(mods[0]))
					if count > len(mods) {
						count = len(mods)
					}
					for _, m := range mods[:count] {
						r, _, _ = moduleName.Call(uintptr(ph), m, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
						if r != 0 {
							v := syscall.UTF16ToString(buf[:int(r)])
							low := strings.ToLower(v)
							if strings.HasSuffix(low, "npjp2.dll") || strings.HasSuffix(low, "jvm.dll") || (middleware && (strings.HasSuffix(low, "j2pkcs11.dll") || strings.HasSuffix(low, "idprimepkcs11.dll") || strings.HasSuffix(low, "etpkcs11.dll"))) {
								p.moduleRaw = append(p.moduleRaw, v)
								p.modules = append(p.modules, canonicalWindowsPath(v))
							}
						}
					}
				}
			}
			syscall.CloseHandle(ph)
		}
		out = append(out, p)
		if syscall.Process32Next(h, &entry) != nil {
			break
		}
	}
	return out, nil
}
