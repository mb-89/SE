//go:build windows

package hub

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

// modesHold says whether file modes guard the hub's files on this system. On Windows the folder under
// %LOCALAPPDATA% is the user's own; Go's file modes do not map to its access lists.
const modesHold = false

// leadsSession has no meaning on Windows, where the starter detaches the daemon; the door suite skips its case.
func leadsSession(int) (bool, error) { return false, errSessionsUnknown }
