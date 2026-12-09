//go:build !windows

package tests

import (
	"os/exec"
	"syscall"
)

// ownGroup starts the command in its own process group, so that killGroup stops its background jobs too.
func ownGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func killGroup(cmd *exec.Cmd) error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
