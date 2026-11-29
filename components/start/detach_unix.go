//go:build !windows

package start

import "syscall"

// detachedAttr makes the background check lead a session of its own, so the end of the hook's
// shell leaves it running.
func detachedAttr() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }
