package programs

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// Ends runs exe with args and env until it ends, in the temp folder and with no standard streams, and gives why it did not
// end well. One that still runs after limit is ended.
func (Process) Ends(exe string, args, env []string, limit time.Duration) error {
	tail := &tailBuffer{}
	cmd := exec.Command(exe, args...)
	cmd.Env, cmd.Dir, cmd.Stderr, cmd.WaitDelay = env, os.TempDir(), tail, time.Second
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			err = fmt.Errorf("%w: %s", err, tail.last())
		}
		return err
	case <-time.After(limit):
		_ = cmd.Process.Kill()
		return fmt.Errorf("it did not end in %v", limit)
	}
}

// Try runs exe with args in a new folder until it ends, as Ends does. env gives its environment for that folder. It is
// well when the program made the file made in the folder. The folder goes.
func (p Process) Try(exe string, args []string, env func(dir string) []string, made string, limit time.Duration) error {
	dir, err := os.MkdirTemp("", "se-try-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := p.Ends(exe, args, env(dir), limit); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, made)); err != nil {
		return errors.New("it ended before it stood")
	}
	return nil
}

// Stop asks the process pid to end. false: this system has no such signal (Windows), or the process is not the person's.
func (Process) Stop(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = p.Signal(syscall.SIGTERM)
	return err == nil || errors.Is(err, os.ErrProcessDone)
}

// Running gives a path that starts another process of this program, also when its file is gone or another one now; "" where
// the system has none.
func (Process) Running() string {
	if StampOf(runningFile) == "" {
		return ""
	}
	return runningFile
}
