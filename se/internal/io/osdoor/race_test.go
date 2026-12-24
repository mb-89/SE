package osdoor

import (
	"fmt"
	"sync"
	"testing"

	sio "se/internal/io/port"
)

// Two parts of SE use the system at the same time: the fake takes that, and one of them gets a lock. The race detector
// sees each call that does not (go test -race).
func TestFakeTakesCallsAtTheSameTime(t *testing.T) {
	f := NewFake("linux")
	got := make([]int, 4)
	var wg sync.WaitGroup
	for n := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				if _, held, _ := f.TryLock(fmt.Sprint("/lock", i)); !held {
					got[n]++
				}
				unlock, _, _ := f.TryLock(fmt.Sprint("/own", n))
				unlock()
				pkg := fmt.Sprint("p", n)
				if err := f.Install(pkg + "=1"); err != nil {
					t.Error(err)
				}
				if err := f.Remove(pkg); err != nil {
					t.Error(err)
				}
				_, _ = f.Packages()
				f.SetEnv(pkg, "x")
				_, _, _ = f.Env(pkg)
				f.Teach(pkg, sio.Result{})
			}
		}()
	}
	wg.Wait()
	if sum := got[0] + got[1] + got[2] + got[3]; sum != 50 {
		t.Errorf("%d locks were given for 50 paths", sum)
	}
}
