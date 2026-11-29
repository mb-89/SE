//go:build windows

package start

import "syscall"

// detachedAttr gives the background check a process group and a console of its own that has no
// window (detachedFlags).
func detachedAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: detachedFlags, HideWindow: true}
}
