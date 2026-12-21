//go:build !windows

package programs

import (
	"os"
	"os/exec"
	"syscall"
)

// give hands the socket to the program run, as its descriptor 3, and makes it lead a session of its own.
func give(run *exec.Cmd, socket *os.File) {
	run.ExtraFiles = []*os.File{socket}
	run.Env = append(run.Env, TakeEnv+"=3")
	run.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
