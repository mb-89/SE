package testsel

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/programs"
)

// told is what an edit hears, at once or late.
type told struct {
	found []api.Finding
	line  string
}

// soonOf gives the answer that an edit gets, once the clock has moved past its wait.
func soonOf(t *testing.T, c *clock.Fake, edit func() ([]api.Finding, string)) told {
	t.Helper()
	got := make(chan told, 1)
	go func() {
		found, line := edit()
		got <- told{found, line}
	}()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); { // hang safety
		select {
		case a := <-got:
			return a
		case <-time.After(100 * time.Millisecond):
			c.Advance(EditWait)
		}
	}
	t.Fatal("the edit waits for go")
	return told{}
}

// A go list that takes long does not hold the agent: the answer says that nobody looked yet, and what the look finds comes
// after it, once for each edit, from one start of go. The tests that the agent ran since count, a tree that go cannot
// list is said, and so is a look that breaks.
func TestAnEditDoesNotWaitForASlowGo(t *testing.T) {
	const cannot = "SE cannot say which tests the change of b/b.go affects"
	for name, c := range map[string]struct {
		ran    bool // the tests ran before go answered
		broken bool // go cannot list the tree
		breaks bool // the look breaks
		found  int
		line   string
	}{
		"a test without a pass": {found: 1},
		"the tests ran since":   {ran: true},
		"no list":               {broken: true, line: cannot},
		"it breaks":             {breaks: true, line: cannot},
	} {
		t.Run(name, func(t *testing.T) {
			x, _, _, clk := goWorld(t)
			p := programs.NewFake()
			x.Programs = p
			var runs []string
			passes := goPasses(&runs, nil)
			hang, hangs := make(chan bool), make(chan bool)
			var lists atomic.Int32
			p.TeachProgram("go", func(args []string, dir string) sio.Result {
				if args[0] != "list" {
					return passes(args, dir)
				}
				if lists.Add(1) == 1 {
					close(hangs)
					<-hang
				}
				switch {
				case c.breaks:
					panic("a fault")
				case c.broken:
					return sio.Result{Exit: 1, Stderr: "a.go:1: expected package"}
				}
				return sio.Result{Stdout: goList}
			})
			kept, late := new(Kept), make(chan told, 9)
			edit := func() ([]api.Finding, string) {
				return kept.Soon(x, "b/b.go", func(found []api.Finding, line string) { late <- told{found, line} })
			}
			for range 2 {
				if a := soonOf(t, clk, edit); len(a.found) != 0 || !strings.HasPrefix(a.line, "[SE] not checked yet: ") || !strings.Contains(a.line, "b/b.go") {
					t.Errorf("while go lists, the edit hears %+v; want that nobody looked yet", a)
				}
			}
			<-hangs
			if n := lists.Load(); n != 1 || len(late) != 0 {
				t.Errorf("%d starts of go list and %d late answers before the first one ended; want 1 and 0", n, len(late))
			}
			if c.ran {
				if a := Test(x, []string{"--all"}, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "3 passed") {
					t.Fatalf("se test: %+v", a)
				}
			}
			close(hang)
			for range 2 {
				select {
				case a := <-late:
					if len(a.found) != c.found || !strings.HasPrefix(a.line, c.line) || c.line == "" && strings.Contains(a.line, "SE cannot say") {
						t.Errorf("late: %+v; want %d findings and the line %q", a, c.found, c.line)
					}
				case <-time.After(10 * time.Second): // hang safety
					t.Fatal("what the look found never comes")
				}
			}
			if a := soonOf(t, clk, edit); c.line == "" && (len(a.found) != c.found || strings.Contains(a.line, "not checked yet")) {
				t.Errorf("the next edit: %+v; want its answer at once", a)
			}
		})
	}
}
