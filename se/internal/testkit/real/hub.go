package real

import (
	"os"
	"slices"
	"syscall"
	"time"
)

// Child gives the first of Children; 0: none.
func Child(parent int, name string) int {
	if ids := Children(parent, name); len(ids) > 0 {
		return ids[0]
	}
	return 0
}

// StopHub ends the hub daemon pid, which a test started, as a person does: a hub that is killed starts again by itself.
// It waits until the process is gone. Windows knows only the kill, so the programs that it started, one of which
// would start the next hub, are killed in the same moment.
func StopHub(pid int) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if p.Signal(syscall.SIGTERM) != nil {
		ends := []*os.Process{p}
		for _, id := range slices.Concat(Children(pid, "se"), Children(pid, "se-guard")) {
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
