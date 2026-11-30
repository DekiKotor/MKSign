package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

var fixtureJobName string
var openFixtureJob = k32.NewProc("OpenJobObjectW")
var createSessionMutex = k32.NewProc("CreateMutexW")
var waitSessionMutex = k32.NewProc("WaitForSingleObject")
var releaseSessionMutex = k32.NewProc("ReleaseMutex")

func lockDesktopSession(root string) (func(), error) {
	sum := sha256.Sum256([]byte(strings.ToLower(root)))
	fixtureJobName = fmt.Sprintf("Global\\MKSign-job-%x", sum)
	name, _ := syscall.UTF16PtrFromString(fmt.Sprintf("Global\\MKSign-session-%x", sum))
	h, _, e := createSessionMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return nil, e
	}
	acquired, _, e := waitSessionMutex.Call(h, 0)
	if acquired != 0 && acquired != 0x80 {
		syscall.CloseHandle(syscall.Handle(h))
		return nil, fmt.Errorf("session is active or locking failed: %v", e)
	}
	return func() { releaseSessionMutex.Call(h); syscall.CloseHandle(syscall.Handle(h)) }, nil
}
func previousJobIdle() (bool, error) {
	name, _ := syscall.UTF16PtrFromString(fixtureJobName)
	h, _, e := openFixtureJob.Call(4, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		if errors.Is(e, syscall.Errno(2)) {
			return true, nil
		}
		return false, e
	}
	j := &windowsFixtureJob{h: h}
	defer j.close()
	return j.empty()
}
