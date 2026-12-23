//go:build windows

package programs

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// noWindow starts the starter with no console window.
const noWindow = 0x08000000

// detached runs the daemon through a starter (cmd /c start /b) that ends at once, so a tree kill of the caller
// walks past the daemon. Ported from quackitect src/index/detach_windows.go. Not run here: open (HUB1.1, Open).
func detached(run *exec.Cmd) *exec.Cmd {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = "cmd.exe"
	}
	words := []string{syscall.EscapeArg(run.Path)}
	for _, one := range run.Args[1:] {
		words = append(words, syscall.EscapeArg(one))
	}
	starter := exec.Command(shell)
	starter.Dir, starter.Env = run.Dir, run.Env
	starter.Stdin, starter.Stdout, starter.Stderr = run.Stdin, run.Stdout, run.Stderr
	starter.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       syscall.EscapeArg(shell) + ` /d /s /c "start "" /b ` + strings.Join(words, " ") + `"`,
		HideWindow:    true,
		CreationFlags: noWindow,
	}
	return starter
}

// LeadsSession has no meaning on Windows, where the starter detaches the daemon; the door suite skips its case.
func LeadsSession(int) (bool, error) { return false, ErrSessionsUnknown }

// passOn lets run have the handle f too, and gives its number there. It detaches run with no starter, which passes no
// handle on: this program ends soon, and then a tree kill walks past run too. run gets a console that nobody sees, so
// its own programs open no window.
func passOn(run *exec.Cmd, f *os.File) int {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{CreationFlags: noWindow}
	}
	return pass(run, f)
}

// pass lets run have the handle f too, and gives its number there.
func pass(run *exec.Cmd, f *os.File) int {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{}
	}
	h := syscall.Handle(f.Fd())
	_ = syscall.SetHandleInformation(h, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT) // else run does not start
	run.SysProcAttr.AdditionalInheritedHandles = append(run.SysProcAttr.AdditionalInheritedHandles, h)
	return int(h)
}

// inherited gives the handle of the starter, closed to the children of this program. A socket keeps the tie to the queue of the
// last program that listened on it, also after its end, and Windows then lets no other program listen. So the tie goes first.
// An error is no matter: a pipe has no tie, and for a socket the listener says what is wrong.
func inherited(h int) *os.File {
	syscall.CloseOnExec(syscall.Handle(h))
	var none [2]uintptr // FILE_COMPLETION_INFORMATION with no port and no key
	_ = windows.NtSetInformationFile(windows.Handle(h), &windows.IO_STATUS_BLOCK{}, (*byte)(unsafe.Pointer(&none)), uint32(unsafe.Sizeof(none)), windows.FileReplaceCompletionInformation)
	return os.NewFile(uintptr(h), "inherited")
}
