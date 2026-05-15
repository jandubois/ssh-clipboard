//go:build windows

package main

import (
	"errors"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procEmptyClipboard             = user32.NewProc("EmptyClipboard")
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procSetClipboardData           = user32.NewProc("SetClipboardData")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")

	procGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	procGlobalFree   = kernel32.NewProc("GlobalFree")
	procGlobalLock   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	procLstrlenW     = kernel32.NewProc("lstrlenW")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

// fromUintptr launders a Win32-returned uintptr into an unsafe.Pointer
// without tripping vet's unsafeptr check. The memory is owned by Win32,
// not Go, so no GC interaction can invalidate p between syscall and use.
func fromUintptr(p uintptr) unsafe.Pointer {
	var x unsafe.Pointer
	*(*uintptr)(unsafe.Pointer(&x)) = p
	return x
}

// openClipboard retries because another process may briefly hold the clipboard.
func openClipboard() error {
	for i := 0; i < 10; i++ {
		r, _, _ := procOpenClipboard.Call(0)
		if r != 0 {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return errors.New("OpenClipboard: gave up after retries")
}

func getClipboardText() (string, bool, error) {
	avail, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText)
	if avail == 0 {
		return "", false, nil
	}
	if err := openClipboard(); err != nil {
		return "", false, err
	}
	defer procCloseClipboard.Call()

	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", false, errors.New("GetClipboardData returned NULL")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", false, errors.New("GlobalLock failed")
	}
	defer procGlobalUnlock.Call(h)

	n, _, _ := procLstrlenW.Call(ptr)
	if n == 0 {
		return "", true, nil
	}
	src := unsafe.Slice((*uint16)(fromUintptr(ptr)), n)
	buf := make([]uint16, n)
	copy(buf, src)
	return string(utf16.Decode(buf)), true, nil
}

func setClipboardText(s string) error {
	if err := openClipboard(); err != nil {
		return err
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	encoded := utf16.Encode([]rune(s))
	encoded = append(encoded, 0)
	nbytes := uintptr(len(encoded) * 2)

	h, _, _ := procGlobalAlloc.Call(gmemMoveable, nbytes)
	if h == 0 {
		return errors.New("GlobalAlloc failed")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		procGlobalFree.Call(h)
		return errors.New("GlobalLock failed")
	}
	dst := unsafe.Slice((*uint16)(fromUintptr(ptr)), len(encoded))
	copy(dst, encoded)
	procGlobalUnlock.Call(h)

	r, _, _ := procSetClipboardData.Call(cfUnicodeText, h)
	if r == 0 {
		procGlobalFree.Call(h)
		return errors.New("SetClipboardData failed")
	}
	// On success Windows owns the handle; we must not free it.
	return nil
}
