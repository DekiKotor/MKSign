package main

import (
	"encoding/binary"
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

type windowsFixtureJob struct {
	h      uintptr
	hidden []uintptr // only browser windows hidden by an MKSign mode switch
}

var createFixtureJob = k32.NewProc("CreateJobObjectW")
var assignFixtureJob = k32.NewProc("AssignProcessToJobObject")
var terminateFixtureJob = k32.NewProc("TerminateJobObject")
var queryFixtureJob = k32.NewProc("QueryInformationJobObject")
var setFixtureJob = k32.NewProc("SetInformationJobObject")
var isInFixtureJob = k32.NewProc("IsProcessInJob")
var ntResumeFixture = syscall.NewLazyDLL("ntdll.dll").NewProc("NtResumeProcess")
var user32Fixture = syscall.NewLazyDLL("user32.dll")
var enumFixtureWindows = user32Fixture.NewProc("EnumWindows")
var fixtureWindowPID = user32Fixture.NewProc("GetWindowThreadProcessId")
var postFixtureMessage = user32Fixture.NewProc("PostMessageW")

type fixtureAccounting struct {
	times                             [4]int64
	faults, total, active, terminated uint32
}

func startWindowsFixture(cmd *exec.Cmd) (fixtureJob, error) {
	return startWindowsNamedJob(cmd, fixtureJobName)
}
func startWindowsNamedJob(cmd *exec.Cmd, jobName string) (fixtureJob, error) {
	var name *uint16
	if jobName != "" {
		name, _ = syscall.UTF16PtrFromString(jobName)
	}
	h, _, err := createFixtureJob.Call(0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return nil, err
	}
	job := &windowsFixtureJob{h: h}
	if err == syscall.Errno(183) {
		job.close()
		return nil, fmt.Errorf("owned process job still exists")
	}
	size := 112
	if unsafe.Sizeof(uintptr(0)) == 8 {
		size = 144
	}
	limits := make([]byte, size)
	binary.LittleEndian.PutUint32(limits[16:], 0x2000)
	if ok, _, err := setFixtureJob.Call(h, 9, uintptr(unsafe.Pointer(&limits[0])), uintptr(size)); ok == 0 {
		job.close()
		return nil, err
	}
	// Suspend before first instruction so no plugin/JVM can escape job assignment.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x4}
	if err := cmd.Start(); err != nil {
		job.close()
		return nil, err
	}
	abort := func(err error) (fixtureJob, error) {
		_ = cmd.Process.Kill()
		job.close()
		_ = cmd.Wait()
		return nil, err
	}
	ph, err := syscall.OpenProcess(0x0001|0x0100|0x0800, false, uint32(cmd.Process.Pid))
	if err != nil {
		return abort(err)
	}
	defer syscall.CloseHandle(ph)
	if ok, _, err := assignFixtureJob.Call(h, uintptr(ph)); ok == 0 {
		return abort(fmt.Errorf("assign fixture job: %w", err))
	}
	if status, _, _ := ntResumeFixture.Call(uintptr(ph)); int32(status) < 0 {
		return abort(fmt.Errorf("resume fixture: NTSTATUS %#x", status))
	}
	return job, nil
}
func (j *windowsFixtureJob) close() { _ = syscall.CloseHandle(syscall.Handle(j.h)) }
func (j *windowsFixtureJob) force() error {
	if ok, _, err := terminateFixtureJob.Call(j.h, 1); ok == 0 {
		return err
	}
	return nil
}
func (j *windowsFixtureJob) empty() (bool, error) {
	var a fixtureAccounting
	if ok, _, err := queryFixtureJob.Call(j.h, 1, uintptr(unsafe.Pointer(&a)), unsafe.Sizeof(a), 0); ok == 0 {
		return false, err
	}
	return a.active == 0, nil
}
func fixtureCloseWindow(w, index uintptr) uintptr {
	// EnumWindows runs synchronously on the caller thread; index is the job handle.
	var pid uint32
	fixtureWindowPID.Call(w, uintptr(unsafe.Pointer(&pid)))
	ph, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return 1
	}
	defer syscall.CloseHandle(ph)
	var member int32
	if ok, _, _ := isInFixtureJob.Call(uintptr(ph), index, uintptr(unsafe.Pointer(&member))); ok != 0 && member != 0 {
		postFixtureMessage.Call(w, 0x0010, 0, 0)
	}
	return 1
}

var fixtureCloseCallback = syscall.NewCallback(fixtureCloseWindow)

func (j *windowsFixtureJob) graceful() {
	// Hold a separate handle for the asynchronous window enumeration.
	self := syscall.Handle(^uintptr(0))
	var copy syscall.Handle
	if err := syscall.DuplicateHandle(self, syscall.Handle(j.h), self, &copy, 0, false, 2); err != nil {
		return
	}
	go func() {
		defer syscall.CloseHandle(copy)
		enumFixtureWindows.Call(fixtureCloseCallback, uintptr(copy))
	}()
}

var fixtureVisible = user32Fixture.NewProc("IsWindowVisible")
var fixtureClass = user32Fixture.NewProc("GetClassNameW")
var fixtureIconic = user32Fixture.NewProc("IsIconic")
var fixtureShow = user32Fixture.NewProc("ShowWindowAsync")
var fixtureForeground = user32Fixture.NewProc("SetForegroundWindow")
var fixtureFlash = user32Fixture.NewProc("FlashWindow")

type fixtureFocusRequest struct {
	job     uintptr
	focused bool
	found   bool
}

func fixtureFocusWindow(w, index uintptr) uintptr {
	req := (*fixtureFocusRequest)(unsafe.Pointer(index))
	visible, _, _ := fixtureVisible.Call(w)
	if visible == 0 {
		return 1
	}
	var class [128]uint16
	fixtureClass.Call(w, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if syscall.UTF16ToString(class[:]) != "MozillaWindowClass" {
		return 1
	}
	var pid uint32
	fixtureWindowPID.Call(w, uintptr(unsafe.Pointer(&pid)))
	ph, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return 1
	}
	defer syscall.CloseHandle(ph)
	var member int32
	ok, _, _ := isInFixtureJob.Call(uintptr(ph), req.job, uintptr(unsafe.Pointer(&member)))
	if ok == 0 || member == 0 {
		return 1
	}
	req.found = true
	if iconic, _, _ := fixtureIconic.Call(w); iconic != 0 {
		fixtureShow.Call(w, 9)
	}
	if ok, _, _ := fixtureForeground.Call(w); ok != 0 {
		req.focused = true
	} else {
		fixtureFlash.Call(w, 1)
	}
	return 0
}

var fixtureFocusCallback = syscall.NewCallback(fixtureFocusWindow)

func (j *windowsFixtureJob) focus() bool {
	req := fixtureFocusRequest{job: j.h}
	enumFixtureWindows.Call(fixtureFocusCallback, uintptr(unsafe.Pointer(&req)))
	return req.focused
}

// Window handles are checked against the owned job each time, including when
// restoring, so unrelated processes cannot be affected by handle reuse.
func ownedBrowserWindow(w, job uintptr) bool {
	var class [128]uint16
	fixtureClass.Call(w, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if syscall.UTF16ToString(class[:]) != "MozillaWindowClass" {
		return false
	}
	var pid uint32
	fixtureWindowPID.Call(w, uintptr(unsafe.Pointer(&pid)))
	ph, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(ph)
	var member int32
	ok, _, _ := isInFixtureJob.Call(uintptr(ph), job, uintptr(unsafe.Pointer(&member)))
	return ok != 0 && member != 0
}

type fixtureConcealRequest struct{ job *windowsFixtureJob }

func fixtureConcealWindow(w, index uintptr) uintptr {
	req := (*fixtureConcealRequest)(unsafe.Pointer(index))
	j := req.job
	if visible, _, _ := fixtureVisible.Call(w); visible == 0 || !ownedBrowserWindow(w, j.h) {
		return 1
	}
	for _, h := range j.hidden {
		if h == w {
			fixtureShow.Call(w, 0)
			return 1
		}
	}
	// Remember before submitting the asynchronous hide, so even a delayed
	// hide can be reversed by the next ordered show request.
	j.hidden = append(j.hidden, w)
	fixtureShow.Call(w, 0) // SW_HIDE
	return 1
}

var fixtureConcealCallback = syscall.NewCallback(fixtureConcealWindow)

// Called only under the owning bridge/general mutex, as is reveal and focus.
func (j *windowsFixtureJob) conceal() {
	req := fixtureConcealRequest{job: j}
	enumFixtureWindows.Call(fixtureConcealCallback, uintptr(unsafe.Pointer(&req)))
}
func (j *windowsFixtureJob) reveal() bool {
	if len(j.hidden) == 0 {
		return false
	}
	windows := j.hidden
	j.hidden = nil
	for _, w := range windows {
		if ownedBrowserWindow(w, j.h) {
			fixtureShow.Call(w, 8)
		} // SW_SHOWNA
	}
	// ShowWindowAsync posts to the browser's thread; wait briefly before
	// foreground enumeration (never block on a hung browser thread).
	deadline := time.Now().Add(500 * time.Millisecond)
	for {
		pending := false
		for _, w := range windows {
			if !ownedBrowserWindow(w, j.h) {
				continue
			}
			if visible, _, _ := fixtureVisible.Call(w); visible == 0 {
				pending = true
			}
		}
		if !pending || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Keep handles whose asynchronous restore has not yet become visible.
	for _, w := range windows {
		if ownedBrowserWindow(w, j.h) {
			if visible, _, _ := fixtureVisible.Call(w); visible == 0 {
				j.hidden = append(j.hidden, w)
			}
		}
	}
	return true
}
