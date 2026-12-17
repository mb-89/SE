//go:build windows

package osdoor

import (
	"os"
	"syscall"
	"unsafe"
)

const lockExclusive = 2 // LOCKFILE_EXCLUSIVE_LOCK

// Lock takes an exclusive LockFileEx lock on the path and waits for it.
func (Real) Lock(path string) (func(), error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	lockFileEx, unlockFileEx := kernel32.NewProc("LockFileEx"), kernel32.NewProc("UnlockFileEx")
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	var ol syscall.Overlapped
	if r, _, err := lockFileEx.Call(f.Fd(), lockExclusive, 0, 1, 0, uintptr(unsafe.Pointer(&ol))); r == 0 {
		f.Close()
		return nil, err
	}
	return func() {
		unlockFileEx.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
		f.Close()
	}, nil
}

// TryLock takes an exclusive LockFileEx lock on the path at once (LOCKFILE_FAIL_IMMEDIATELY); held is true when
// another holder has it (HUB1.4 S2).
func (Real) TryLock(path string) (unlock func(), held bool, err error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	lockFileEx, unlockFileEx := kernel32.NewProc("LockFileEx"), kernel32.NewProc("UnlockFileEx")
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, false, err
	}
	var ol syscall.Overlapped
	if r, _, err := lockFileEx.Call(f.Fd(), lockExclusive|lockFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&ol))); r == 0 {
		f.Close()
		if err == errLockViolation {
			return nil, true, nil
		}
		return nil, false, err
	}
	return func() {
		unlockFileEx.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
		f.Close()
	}, false, nil
}

const (
	lockFailImmediately = 1                   // LOCKFILE_FAIL_IMMEDIATELY
	errLockViolation    = syscall.Errno(0x21) // ERROR_LOCK_VIOLATION
)
