package programs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// Process is this program as a process on this machine (sio.Process). Ported from the hub's own start (HUB1.1),
// which moved behind this door (DEC-U63).
type Process struct{}

func (Process) Exe() (string, error) { return os.Executable() }

// Installed gives the path of this program with its links resolved: the file of the installed copy that runs
// (TL1.1 L3). A link that cannot be resolved gives the path as it is.
func (p Process) Installed() (string, error) {
	exe, err := p.Exe()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return exe, nil
}

func (Process) Pid() int { return os.Getpid() }

// Stamp gives the stamp of this program's file (StampOf).
func (p Process) Stamp() string {
	exe, err := p.Exe()
	if err != nil {
		return ""
	}
	return StampOf(exe)
}

// StampOf gives the size and the change time of the file at path, which a new install changes (HUB1.10); "" when
// the file is gone or cannot be read.
func StampOf(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d %d", fi.Size(), fi.ModTime().UnixNano())
}

// Detached starts exe so that it outlives this process. It runs in the temp folder, not in the folder of the caller: that
// one may go away while the program runs, and Git then fails in it.
func (Process) Detached(exe string, args, env []string) error {
	if _, err := os.Stat(exe); err != nil {
		return fmt.Errorf("no program at %s to start: %w", exe, err)
	}
	cmd := detached(exec.Command(exe, args...))
	cmd.Env, cmd.Dir = env, os.TempDir() // the folder of the caller may go away while the program runs
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // reaps the program (Unix) or its starter (Windows) if it ends first
	return nil
}

// ErrSessionsUnknown is LeadsSession's error where the system has no process sessions (Windows).
var ErrSessionsUnknown = errors.New("no process sessions on this system")

// Sibling runs the program exe, which SE installed beside this one (se beside se-hook), with args and the streams,
// and waits: the shell guard's hook (CI1.3). A program that ends with a code gives that code; one that cannot
// start gives the error.
func (Process) Sibling(exe string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	c := exec.Command(exe, args...)
	c.Stdin, c.Stdout, c.Stderr = stdin, stdout, stderr
	return exitOf(c.Run())
}
