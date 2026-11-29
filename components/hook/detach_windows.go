//go:build windows

package hook

import "syscall"

// detachedAttr gives a started program a process group and a console of its own that has no
// window: CREATE_NEW_PROCESS_GROUP and CREATE_NO_WINDOW, as the start's background check.
func detachedAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: 0x00000200 | 0x08000000, HideWindow: true}
}
