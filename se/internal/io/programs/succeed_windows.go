//go:build windows

package programs

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// detachedProcess starts the program with no console (DETACHED_PROCESS).
const detachedProcess = 0x00000008

// give hands the socket to the program run as an inherited handle, and detaches it. Windows has no ExtraFiles: the
// handle keeps its number in the child, and must be marked for inheritance. Built, not run: there is no Windows here.
func give(run *exec.Cmd, socket *os.File) {
	h := syscall.Handle(socket.Fd())
	_ = syscall.SetHandleInformation(h, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT)
	run.Env = append(run.Env, TakeEnv+"="+strconv.FormatUint(uint64(h), 10))
	run.SysProcAttr = &syscall.SysProcAttr{HideWindow: true,
		CreationFlags:              detachedProcess | syscall.CREATE_NEW_PROCESS_GROUP,
		AdditionalInheritedHandles: []syscall.Handle{h}}
}
