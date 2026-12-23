package programs

import (
	"errors"
	"os"
	"syscall"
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
