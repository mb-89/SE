// Package detach starts a program that outlives its starter: the hub daemon, started by se or by the hook
// forwarder. It holds no other code, so a small program can use it without the hub.
package detach

import (
	"errors"
	"os/exec"
)

// ErrSessionsUnknown is LeadsSession's error where the system has no process sessions (Windows).
var ErrSessionsUnknown = errors.New("no process sessions on this system")

// Start starts the program exe with args, detached, with no standard streams, and does not wait for it.
func Start(exe string, args ...string) error {
	cmd := Detached(exec.Command(exe, args...))
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
