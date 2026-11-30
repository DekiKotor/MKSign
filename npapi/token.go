package main

import (
	"debug/pe"
	"fmt"
	"os"
)

func dllStatus(path string) string {
	f, e := pe.Open(path)
	if os.IsNotExist(e) {
		return path + " — absent"
	}
	if e != nil {
		return path + " — unreadable or invalid PE"
	}
	defer f.Close()
	if f.FileHeader.Characteristics&0x2000 == 0 {
		return path + " — not a DLL"
	}
	if f.Machine == pe.IMAGE_FILE_MACHINE_I386 {
		imports, err := f.ImportedLibraries()
		if err == nil && len(imports) > 0 {
			if len(imports) > 12 {
				imports = imports[:12]
			}
			for i, n := range imports {
				imports[i] = fmt.Sprintf("%q", n)
			}
			return fmt.Sprintf("%s — x86 architecture matches bundled JVM; imports=%v; dependency resolution and applet access unverified", path, imports)
		}
		return path + " — x86 architecture matches bundled JVM; dependencies and applet access unverified"
	}
	return fmt.Sprintf("%s — architecture 0x%04x; incompatible with x86 JVM", path, f.Machine)
}
