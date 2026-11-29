//go:build !windows

package hook

import "syscall"

// detachedAttr makes a started program lead a session of its own, as setsid did for the hook's
// shell.
func detachedAttr() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }
