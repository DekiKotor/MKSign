package main

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestJavaAcceptanceWindowsLaunch(t *testing.T) {
	if err := validateJavaAcceptanceLaunch(); err != nil {
		t.Fatal(err)
	}
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatal(err)
	}
	defer token.Close()
	var elevation, n uint32
	if err = syscall.GetTokenInformation(token, syscall.TokenElevation, (*byte)(unsafe.Pointer(&elevation)), 4, &n); err != nil {
		t.Fatal(err)
	}
	want := "JAVA_ACCEPTANCE_NOT_ELEVATED"
	if elevation != 0 {
		want = "JAVA_ACCEPTANCE_ELEVATED_UNISOLATED"
	}
	if got := javaAcceptancePrivilegeEvent(); got != want {
		t.Fatalf("event %q != %q", got, want)
	}
	if err := liveGate("live-java"); err == nil {
		t.Fatal("production approval gate unexpectedly open")
	}
	t.Logf("elevated=%v launch_allowed=true event=%s", elevation != 0, want)
}
