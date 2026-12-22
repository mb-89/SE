package real

import (
	"os"
	"syscall"
	"time"
)

// StopHub ends the hub daemon pid, which a test started, as a person does: a hub that is killed starts again by itself.
// It waits until the process is gone. Windows knows only the kill, which ends the hub's children too.
func StopHub(pid int) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if p.Signal(syscall.SIGTERM) != nil {
		_ = p.Kill()
		_, _ = p.Wait() // its program file is free only then
		return
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if p.Signal(syscall.Signal(0)) != nil {
			return
		}
	}
	_ = p.Kill()
}
