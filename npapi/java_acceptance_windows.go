package main

import (
	"syscall"
	"unsafe"
)

// Private compatibility candidate only: do not gate startup on account or
// process elevation. This intentionally does not provide privilege isolation.
func validateJavaAcceptancePlatform() error { return nil }

// Best-effort telemetry must never become a startup prerequisite.
func javaAcceptancePrivilegeEvent() string {
	t, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return "JAVA_ACCEPTANCE_PRIVILEGE_UNKNOWN"
	}
	defer t.Close()
	var elevated, n uint32
	if err = syscall.GetTokenInformation(t, syscall.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), 4, &n); err != nil {
		return "JAVA_ACCEPTANCE_PRIVILEGE_UNKNOWN"
	}
	if elevated != 0 {
		return "JAVA_ACCEPTANCE_ELEVATED_UNISOLATED"
	}
	return "JAVA_ACCEPTANCE_NOT_ELEVATED"
}
