//go:build !windows

package detach

import (
	"os/exec"
	"syscall"
)

// Detached makes the daemon lead a session of its own, so the end of its starter's group leaves it standing.
// Ported from quackitect src/index/detach_unix.go.
func Detached(run *exec.Cmd) *exec.Cmd {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{}
	}
	run.SysProcAttr.Setsid = true
	return run
}

// ModesHold says whether file modes guard the hub's files on this system.
const ModesHold = true

// LeadsSession says whether the process pid leads a process group and a session of its own (the door suite).
func LeadsSession(pid int) (bool, error) {
	group, err := syscall.Getpgid(pid)
	if err != nil {
		return false, err
	}
	session, _, errno := syscall.RawSyscall(syscall.SYS_GETSID, uintptr(pid), 0, 0)
	if errno != 0 {
		return false, errno
	}
	return group == pid && int(session) == pid, nil
}
