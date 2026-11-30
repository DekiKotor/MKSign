package main

import (
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// Report an error even when Explorer's transient console would disappear.
// No automatic relaunch or registry operation is performed here.
func showStartupFailure(err error) {
	detail := strings.ReplaceAll(err.Error(), "\x00", "?")
	text := []rune(detail)
	if len(text) > 700 {
		detail = string(text[:700]) + "…"
	}
	body := utf16.Encode([]rune("MKSign could not complete the session safely.\n\n" + detail + "\n\nIf the problem persists, see the local MKSign session logs.\nNo automatic restart was attempted."))
	body = append(body, 0)
	title, _ := syscall.UTF16PtrFromString("MKSign — Session error")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(&body[0])), uintptr(unsafe.Pointer(title)), 0x10|0x10000)
}
