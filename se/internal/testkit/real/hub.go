package real

import (
	"os"
	"syscall"
	"time"
)

// StopHub ends the hub daemon pid, which a test started, as a person does: a hub that is killed starts again by itself.
// It waits until the process is gone. Windows knows only the kill, so the module host, which would start the next hub, is
// killed in the same moment.
func StopHub(pid int) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if p.Signal(syscall.SIGTERM) != nil {
		ends := []*os.Process{p}
		if id := Child(pid, "se"); id != 0 {
			if host, err := os.FindProcess(id); err == nil {
				ends = append(ends, host)
			}
		}
		for _, x := range ends {
			_ = x.Kill()
		}
		for _, x := range ends {
			_, _ = x.Wait() // their program file is free only then
		}
		return
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if p.Signal(syscall.Signal(0)) != nil {
			return
		}
	}
	_ = p.Kill()
}
