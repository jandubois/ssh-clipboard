//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValName = `ssh-clipboard`

	hkcuRoot    = 0x80000001
	keySetValue = 0x0002
	regSZ       = 1
)

var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")
	procRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW = advapi32.NewProc("RegDeleteValueW")

	procMessageBoxW  = user32.NewProc("MessageBoxW")
	procCreateMutexW = kernel32.NewProc("CreateMutexW")
)

const errorAlreadyExists = 183

// ensureSingleton claims a named mutex. It returns false when another
// instance already holds the mutex, in which case the caller should exit.
// The handle is intentionally leaked so the OS releases it at process exit.
func ensureSingleton() bool {
	nameW, _ := syscall.UTF16PtrFromString("ssh-clipboard-singleton")
	h, _, errno := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(nameW)))
	if h == 0 {
		return false
	}
	return errno != syscall.Errno(errorAlreadyExists)
}

// install registers the running executable for autostart at user logon and
// returns the registered path.
func install() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	h, err := openRunKey()
	if err != nil {
		return "", err
	}
	defer procRegCloseKey.Call(uintptr(h))

	nameW, _ := syscall.UTF16PtrFromString(runValName)
	valueW, _ := syscall.UTF16FromString(`"` + exe + `"`)
	r, _, e := procRegSetValueExW.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(nameW)),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&valueW[0])),
		uintptr(len(valueW)*2),
	)
	if r != 0 {
		return "", fmt.Errorf("RegSetValueEx: %w", e)
	}
	return exe, nil
}

func uninstall() error {
	h, err := openRunKey()
	if err != nil {
		return err
	}
	defer procRegCloseKey.Call(uintptr(h))

	nameW, _ := syscall.UTF16PtrFromString(runValName)
	r, _, e := procRegDeleteValueW.Call(uintptr(h), uintptr(unsafe.Pointer(nameW)))
	if r != 0 {
		return fmt.Errorf("RegDeleteValue: %w", e)
	}
	return nil
}

func openRunKey() (syscall.Handle, error) {
	pathW, _ := syscall.UTF16PtrFromString(runKeyPath)
	var h syscall.Handle
	r, _, e := procRegOpenKeyExW.Call(
		uintptr(hkcuRoot),
		uintptr(unsafe.Pointer(pathW)),
		0,
		uintptr(keySetValue),
		uintptr(unsafe.Pointer(&h)),
	)
	if r != 0 {
		return 0, fmt.Errorf("RegOpenKeyEx: %w", e)
	}
	return h, nil
}

// notify shows a modal message box. The GUI subsystem build has no console,
// so this is the only user-visible feedback channel for one-shot commands.
func notify(msg string) {
	title, _ := syscall.UTF16PtrFromString("ssh-clipboard")
	body, _ := syscall.UTF16PtrFromString(msg)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0)
}
