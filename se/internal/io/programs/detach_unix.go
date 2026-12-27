//go:build !windows

package programs

import (
	"os"
	"os/exec"
	"syscall"
)

// Untie does nothing here: only Windows ties a socket to a program.
func Untie(*os.File) {}

// detached makes the daemon lead a session of its own, so the end of its starter's group leaves it standing.
// Ported from quackitect src/index/detach_unix.go.
func detached(run *exec.Cmd) *exec.Cmd {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{}
	}
	run.SysProcAttr.Setsid = true
	return run
}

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

// passOn lets run, which is detached, have the handle f too, and gives its number there.
func passOn(run *exec.Cmd, f *os.File) int { return pass(detached(run), f) }

// pass lets run have the handle f too, and gives its number there.
func pass(run *exec.Cmd, f *os.File) int {
	run.ExtraFiles = append(run.ExtraFiles, f)
	return 2 + len(run.ExtraFiles)
}

// inherited gives the handle fd of the starter, closed to the children of this program.
func inherited(fd int) *os.File {
	syscall.CloseOnExec(fd)
	return os.NewFile(uintptr(fd), "inherited")
}
