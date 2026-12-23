package main

import (
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Six new builds come while many other programs keep the machine busy, and three sessions call without a pause (SE_OVERHAUL=1 SE_REAL=1).
// No call may pass with no verdict.
func TestRealInstallsOnABusyMachine(t *testing.T) {
	if os.Getenv("SE_BUSY_SELF") != "" { // one of the busy programs
		for {
		}
	}
	if os.Getenv("SE_OVERHAUL") != "1" {
		t.Skip("a measurement of time, overhaul tier: set SE_OVERHAUL=1")
	}
	const busy = 20
	r := newFaultRig(t)
	for range busy {
		c := exec.Command(os.Args[0], "-test.run=TestRealInstallsOnABusyMachine")
		c.Env = append(os.Environ(), "SE_BUSY_SELF=1")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	}
	for i := range 6 {
		var calls, open atomic.Int64
		var worst atomic.Int64
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for range sessions {
			wg.Go(func() {
				for {
					select {
					case <-stop:
						return
					default:
					}
					from := time.Now()
					if !r.force(r.proj) {
						open.Add(1)
					}
					if d := int64(time.Since(from)); d > worst.Load() {
						worst.Store(d)
					}
					calls.Add(1)
				}
			})
		}
		time.Sleep(200 * time.Millisecond)
		old := r.pid()
		r.install()
		r.until("a new hub stands", 30*time.Second, func() bool { p := r.pid(); return p != 0 && p != old })
		time.Sleep(3 * time.Second)
		close(stop)
		wg.Wait()
		say := t.Logf
		if open.Load() > 0 {
			say = t.Errorf
		}
		say("%d busy programs, install %d: %d of %d calls got no verdict in time, the slowest took %s", busy, i+1, open.Load(), calls.Load(), time.Duration(worst.Load()).Round(time.Millisecond))
	}
}
