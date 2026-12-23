package programs

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Try starts exe with args in a new folder and ends it once stands says of the folder that it does its work there. env gives its
// environment for that folder. It gives why it did not stand within limit. The folder goes.
func (p Process) Try(exe string, args []string, env func(dir string) []string, stands func(dir string) bool, limit time.Duration) error {
	dir, err := os.MkdirTemp("", "se-try-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	tail := &tailBuffer{}
	cmd := exec.Command(exe, args...)
	cmd.Env, cmd.Dir, cmd.Stderr, cmd.WaitDelay = env(dir), os.TempDir(), tail, time.Second
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	good, over := false, time.After(limit)
	for {
		select {
		case err := <-ended: // it may end by itself once it stood: it is idle
			if good {
				return nil
			}
			return fmt.Errorf("it ended before it stood (%v): %s", err, tail.last())
		case <-over:
			_ = cmd.Process.Kill()
			if <-ended; good {
				return nil
			}
			return fmt.Errorf("it did not stand in %v", limit)
		case <-time.After(tryEvery):
			if !good && stands(dir) {
				good, over = true, time.After(takeWait+tryIdle)
				_ = p.Stop(cmd.Process.Pid) // Windows has no such signal: there it ends when it is idle
			}
		}
	}
}

// tryEvery is how often Try looks, and tryIdle how long a program may stand idle before it ends by itself.
const (
	tryEvery = 50 * time.Millisecond
	tryIdle  = 15 * time.Second
)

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
