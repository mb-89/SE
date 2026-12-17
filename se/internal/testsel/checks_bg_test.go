package testsel

import (
	"slices"
	"sync"
	"testing"
	"time"
)

// checker records the check runs of the element; with hold, each run waits until release.
type checker struct {
	mu      sync.Mutex
	runs    [][]string
	at      []int
	now     func() int
	hold    chan struct{}
	started chan struct{} // with hold: one signal per run, once it is recorded
}

func (c *checker) run(args []string) error {
	c.mu.Lock()
	c.runs, c.at = append(c.runs, args), append(c.at, c.now())
	hold, started := c.hold, c.started
	c.mu.Unlock()
	if hold != nil {
		started <- struct{}{}
		<-hold
	}
	return nil
}

// withChecks gives the background world with a checker as the element's check runner.
func withChecks(t *testing.T) (*bg, *checker) {
	w := newBG(t)
	start := w.c.Now()
	c := &checker{now: func() int { return int(w.c.Now().Sub(start) / time.Minute) }}
	w.b.Check = c.run
	return w, c
}

// look makes a look at each of the next n minutes, with the edits of each minute, and waits for the runs it started.
func (w *bg) look(m Mode, from, n int, edits map[int][]string) {
	w.t.Helper()
	for i := from; i < from+n; i++ {
		for _, p := range edits[i] {
			w.edit(p)
		}
		w.b.Minute(m)
		w.b.wait()
		w.c.Advance(time.Minute)
	}
}

var checksOn = ReadMode(settingsOf()) // the defaults: checks on, tests off, quiet 5 minutes

// CK3.3 C-3: the first check of the whole tree starts once every changed file is quiet, once only.
func TestFirstCheckWaitsForQuiet(t *testing.T) {
	w, c := withChecks(t)
	w.look(checksOn, 0, 12, map[int][]string{0: {"c/c.go"}, 3: {"b/b.go"}})
	if !slices.Equal(c.at, []int{8}) || !slices.Equal(c.runs[0], []string{"check", "--all"}) {
		t.Fatalf("check runs %v at minutes %v; want se check --all once, at minute 8 (5 after the last edit)", c.runs, c.at)
	}
}

// CK3.3 C-4: after the first check, a changed file that is quiet again is checked alone.
func TestQuietFilesChecked(t *testing.T) {
	w, c := withChecks(t)
	w.look(checksOn, 0, 16, map[int][]string{0: {"c/c.go"}, 7: {"c/c.go"}})
	if !slices.Equal(c.at, []int{5, 12}) || !slices.Equal(c.runs[1], []string{"check", "c/c.go"}) {
		t.Fatalf("check runs %v at minutes %v; want --all at 5, then c/c.go at 12", c.runs, c.at)
	}
}

// CK3.3 C-5: a run that still goes makes the next minutes start nothing.
func TestOneRunAtATime(t *testing.T) {
	w, c := withChecks(t)
	c.hold, c.started = make(chan struct{}), make(chan struct{}, 10)
	for i := range 9 {
		if i == 0 || i == 6 {
			w.edit("c/c.go")
		}
		w.b.Minute(checksOn)
		w.c.Advance(time.Minute)
	}
	<-c.started // the first run is recorded; it holds, so no look after it may start another
	c.mu.Lock()
	n := len(c.runs)
	c.mu.Unlock()
	close(c.hold)
	w.b.wait()
	if n != 1 {
		t.Fatalf("%d runs started while the first still ran; want 1", n)
	}
}

// CK3.3 C-6: with checks.background off no check starts; the tests follow tests.background.
func TestChecksBackgroundOff(t *testing.T) {
	w, c := withChecks(t)
	m := ReadMode(settingsOf(ChecksKey, "off", "project", BackgroundKey, "on", "project"))
	w.look(m, 0, 7, map[int][]string{0: {"c/c.go"}})
	if len(c.runs) != 0 || len(w.p.Detached) != 1 {
		t.Fatalf("check runs %v, test runs %v; want no check and the open test run", c.runs, w.p.Detached)
	}
}
