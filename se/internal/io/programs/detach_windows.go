//go:build windows

package programs

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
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

// passesHandles: a program of Windows gets the three standard streams and no other handle, so it gets no socket.
const passesHandles = false

// handOver makes cmd a successor and gives it says as its standard output. The successor needs no starter: this program,
// its parent, ends, so no tree kill reaches it. The starter would hide a file that does not start, and show a window
// about it that nobody closes.
func handOver(cmd *exec.Cmd, _, says *os.File) string {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: noWindow}
	cmd.Stdout = says
	return "word"
}

// inherited gives the one handle that handOver passes.
func inherited(int) *os.File { return os.Stdout }
