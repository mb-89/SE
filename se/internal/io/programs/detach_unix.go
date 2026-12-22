//go:build !windows

package programs

import (
	"os/exec"
	"syscall"
)

// detached makes the daemon lead a session of its own, so the end of its starter's group leaves it standing.
// Ported from quackitect src/index/detach_unix.go.
func detached(run *exec.Cmd) *exec.Cmd {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{}
	}
	run.SysProcAttr.Setsid = true
	return run
}

// lower gives the process pid a low priority (nice 10), so a background run leaves the machine to the person's work
// (CK3.3 L5). A failure leaves the priority as it is.
func lower(pid int) { _ = syscall.Setpriority(syscall.PRIO_PROCESS, pid, 10) }
