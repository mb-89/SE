//go:build !windows

package programs

import (
	"os"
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

// passesHandles says whether a successor gets a handle on a socket.
const passesHandles = true

// handOver makes cmd a successor, which lives on after this program, and gives it the handles door (nil: none) and
// says. It gives their names, in their order.
func handOver(cmd *exec.Cmd, door, says *os.File) string {
	detached(cmd)
	if door == nil {
		cmd.ExtraFiles = []*os.File{says}
		return "word"
	}
	cmd.ExtraFiles = []*os.File{door, says}
	return "door,word"
}

// inherited gives the handle fd of the starter, closed to the children of this program.
func inherited(fd int) *os.File {
	syscall.CloseOnExec(fd)
	return os.NewFile(uintptr(fd), "inherited")
}
