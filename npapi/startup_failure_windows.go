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
	showNativeMessage("MKSign — Session error", "MKSign could not complete the session safely.\n\n"+detail+"\n\nRecord this error before closing the dialog. If MKSign can reopen, use Troubleshooting to save a new diagnostic report.\nNo automatic restart was attempted.", 0x10)
}

func showFixtureResult(err error) {
	if err == nil {
		showNativeMessage("MKSign — Initialize Java", "Local Java and LiveConnect initialization test passed.\n\nMKSign will reopen. You can now try your institution. Document signing has not been tested.", 0x40)
		return
	}
	detail := []rune(strings.ReplaceAll(err.Error(), "\x00", "?"))
	if len(detail) > 700 {
		detail = append(detail[:700], '…')
	}
	showNativeMessage("MKSign — Java initialization failed", "The local Java initialization test did not pass.\n\n"+string(detail)+"\n\nMKSign will attempt to reopen. Use Troubleshooting to save a diagnostic report before closing MKSign. Java initialization is not verified.", 0x10)
}

func showNativeMessage(caption, message string, kind uintptr) {
	body := utf16.Encode([]rune(message))
	body = append(body, 0)
	title, _ := syscall.UTF16PtrFromString(caption)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(&body[0])), uintptr(unsafe.Pointer(title)), kind|0x10000)
}
