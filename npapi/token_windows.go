package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var winscard = syscall.NewLazyDLL("winscard.dll")

type readerState struct {
	reader                 *uint16
	user                   uintptr
	current, event, atrLen uint32
	atr                    [36]byte
}

func tokenDiagnostics() []string {
	out := []string{"Certificate accessibility: unverified. Signing: unverified. No PIN or DLL loading attempted."}
	var ctx uintptr
	result, _, _ := winscard.NewProc("SCardEstablishContext").Call(0, 0, 0, uintptr(unsafe.Pointer(&ctx)))
	if uint32(result) != 0 {
		out = append(out, fmt.Sprintf("Smart-card subsystem unavailable (0x%08x)", uint32(result)))
	} else {
		defer winscard.NewProc("SCardReleaseContext").Call(ctx)
		out = append(out, "Smart-card subsystem available")
		var n uint32
		list := winscard.NewProc("SCardListReadersW")
		result, _, _ = list.Call(ctx, 0, 0, uintptr(unsafe.Pointer(&n)))
		if uint32(result) == 0x8010002e || uint32(result) == 0 && n <= 1 {
			out = append(out, "No smart-card reader detected")
		} else if uint32(result) != 0 || n > 65536 {
			out = append(out, fmt.Sprintf("Reader state unavailable (0x%08x)", uint32(result)))
		} else {
			names := make([]uint16, n)
			result, _, _ = list.Call(ctx, 0, uintptr(unsafe.Pointer(&names[0])), uintptr(unsafe.Pointer(&n)))
			if uint32(result) == 0 {
				states := []readerState{}
				for p := 0; p < len(names) && names[p] != 0; {
					states = append(states, readerState{reader: &names[p]})
					for p < len(names) && names[p] != 0 {
						p++
					}
					p++
				}
				if len(states) > 0 {
					out = append(out, fmt.Sprintf("Smart-card readers: %d", len(states)))
					result, _, _ = winscard.NewProc("SCardGetStatusChangeW").Call(ctx, 0, uintptr(unsafe.Pointer(&states[0])), uintptr(len(states)))
					if uint32(result) != 0 {
						out = append(out, "Token presence unavailable")
					} else {
						present := false
						unknown := false
						for _, s := range states {
							if s.event&0x20 != 0 {
								present = true
							}
							if s.event&(0x4|0x8) != 0 {
								unknown = true
							}
						}
						if present {
							out = append(out, "Reader reports card/token present; Java applet compatibility unverified")
						} else if unknown {
							out = append(out, "Token presence unavailable for some readers")
						} else {
							out = append(out, "No card/token detected")
						}
					}
				}
			} else {
				out = append(out, "Reader inventory changed; retry diagnostics")
			}
		}
	}
	pf := os.Getenv("ProgramFiles(x86)")
	if pf == "" {
		pf = os.Getenv("ProgramFiles")
	}
	if pf != "" {
		for _, rel := range []string{`Gemalto\IDGo 800 PKCS#11\IDPrimePKCS11.dll`, `SafeNet\Authentication\SAC\x32\eTPKCS11.dll`} {
			out = append(out, dllStatus(filepath.Join(pf, rel)))
		}
	}
	return append(out, dllStatus(filepath.Join(os.Getenv("SystemDrive")+string(os.PathSeparator), "gemalto", "IDPrimePKCS11.dll")))
}
