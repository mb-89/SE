package programs

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Process is this program as a process on this machine (sio.Process). Ported from the hub's own start (HUB1.1),
// which moved behind this door (DEC-U63).
type Process struct{}

func (Process) Exe() (string, error) { return os.Executable() }

func (Process) Pid() int { return os.Getpid() }

func (Process) Detached(exe string, args, env []string) error {
	if _, err := os.Stat(exe); err != nil {
		return fmt.Errorf("no program at %s to start: %w", exe, err)
	}
	cmd := detached(exec.Command(exe, args...))
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // reaps the program (Unix) or its starter (Windows) if it ends first
	return nil
}

// ErrSessionsUnknown is LeadsSession's error where the system has no process sessions (Windows).
var ErrSessionsUnknown = errors.New("no process sessions on this system")
