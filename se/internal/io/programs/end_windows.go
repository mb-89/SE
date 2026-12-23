//go:build windows

package programs

import (
	"os/exec"
	"strconv"
	"syscall"
)

// lead does nothing: taskkill finds what run started.
func lead(*exec.Cmd) {}

// end ends run and what it started. A program there has no signal that it could take.
func end(run *exec.Cmd, _ <-chan struct{}) {
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(run.Process.Pid))
	kill.SysProcAttr = &syscall.SysProcAttr{CreationFlags: noWindow}
	if kill.Run() != nil {
		_ = run.Process.Kill()
	}
}
