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

// lower gives the process pid a low priority (nice 10), so a background run leaves the machine to the person's work
// (CK3.3 L5). A failure leaves the priority as it is.
func lower(pid int) { _ = syscall.Setpriority(syscall.PRIO_PROCESS, pid, 10) }

// passesHandles says whether a detached program gets its starter's handles.
const passesHandles = true

// inherited gives the handle fd of the starter, closed to the children of this program.
func inherited(fd int) *os.File {
	syscall.CloseOnExec(fd)
	return os.NewFile(uintptr(fd), "inherited")
}
