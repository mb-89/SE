//go:build !windows

package programs

import (
	"os/exec"
	"syscall"
	"time"

	"se/internal/io/clock"
)

// endWait is how long a program may take to end after it was asked to.
const endWait = 3 * time.Second

// lead makes run the leader of a group of its own, so that end reaches what it starts.
func lead(run *exec.Cmd) {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{}
	}
	run.SysProcAttr.Setpgid = true
}

// end asks run and what it started to end, as Ctrl-C does, and ends them when they do not. done closes once run ended.
func end(run *exec.Cmd, done <-chan struct{}) {
	group := -run.Process.Pid
	_ = syscall.Kill(group, syscall.SIGINT)
	select {
	case <-done:
	case <-clock.Real{}.After(endWait):
	}
	_ = syscall.Kill(group, syscall.SIGKILL)
}
