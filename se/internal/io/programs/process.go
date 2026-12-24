package programs

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Process is this program as a process on this machine (sio.Process). Ported from the hub's own start (HUB1.1),
// which moved behind this door (DEC-U63).
type Process struct{}

func (Process) Exe() (string, error) { return os.Executable() }

// Env gives the environment of this process.
func (Process) Env() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return env
}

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

// runningFile is the file that this program runs from, also when another build has taken its name since (Linux).
const runningFile = "/proc/self/exe"

// Stamp gives the stamp of the build that this program runs (StampOf). Where the system does not say which file runs, it
// is the stamp of the file with the program's name: a program takes it as its first act.
func (p Process) Stamp() string {
	if s := StampOf(runningFile); s != "" {
		return s
	}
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
