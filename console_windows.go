//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")

// setupConsoleUTF8 switches the console to UTF-8 so program output is shown
// correctly regardless of the system code page.
func setupConsoleUTF8() {
	setOut := kernel32.NewProc("SetConsoleOutputCP")
	setIn := kernel32.NewProc("SetConsoleCP")
	_, _, _ = setOut.Call(65001)
	_, _, _ = setIn.Call(65001)
}

// enableVT turns on ANSI escape sequence processing for the console.
func enableVT() bool {
	mode, ok := consoleMode(syscall.STD_OUTPUT_HANDLE)
	if !ok {
		return false
	}
	const enableVirtualTerminalProcessing = 0x0004
	setMode := kernel32.NewProc("SetConsoleMode")
	r, _, _ := setMode.Call(uintptr(syscall.Stdout), uintptr(mode|enableVirtualTerminalProcessing))
	return r != 0
}

func stdoutIsConsole() bool {
	_, ok := consoleMode(syscall.STD_OUTPUT_HANDLE)
	return ok
}

func consoleMode(stdHandle int) (uint32, bool) {
	getMode := kernel32.NewProc("GetConsoleMode")
	h, err := syscall.GetStdHandle(stdHandle)
	if err != nil {
		return 0, false
	}
	var mode uint32
	r, _, _ := getMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode)))
	return mode, r != 0
}

// isAdmin reports whether the current process has an elevated token.
func isAdmin() bool {
	advapi32 := syscall.NewLazyDLL("advapi32.dll")
	openProcessToken := advapi32.NewProc("OpenProcessToken")
	getTokenInformation := advapi32.NewProc("GetTokenInformation")
	closeHandle := kernel32.NewProc("CloseHandle")

	var token uintptr
	const (
		tokenQuery     = 0x0008
		tokenElevation = 20
		currentProcess = ^uintptr(0) // (HANDLE)-1
	)
	r, _, _ := openProcessToken.Call(currentProcess, tokenQuery, uintptr(unsafe.Pointer(&token)))
	if r == 0 {
		return false
	}
	defer closeHandle.Call(token)
	var elevated uint32
	var retLen uint32
	r, _, _ = getTokenInformation.Call(token, tokenElevation, uintptr(unsafe.Pointer(&elevated)), unsafe.Sizeof(elevated), uintptr(unsafe.Pointer(&retLen)))
	return r != 0 && elevated != 0
}

// acquireSingleInstance creates a global named mutex so two pbr instances do
// not fight over WinDivert. The returned release may be deferred.
func acquireSingleInstance() (func(), error) {
	createMutex := kernel32.NewProc("CreateMutexW")
	closeHandle := kernel32.NewProc("CloseHandle")
	name, err := syscall.UTF16PtrFromString(`Global\pbr-singleton-v1`)
	if err != nil {
		return nil, err
	}
	h, _, callErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if h == 0 {
		return nil, fmt.Errorf("failed to create the single-instance mutex: %v", callErr)
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		closeHandle.Call(h)
		return nil, errors.New("pbr is already running (another instance was found). Stop it (Ctrl+C in its window) and try again")
	}
	return func() { closeHandle.Call(h) }, nil
}
