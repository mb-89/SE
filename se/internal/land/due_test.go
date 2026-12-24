package land

import (
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/testkit/faults"
)

// F7.e: a release is due when a major change waits and the last release is a week old. The history is read after a new
// commit only.
func TestReleaseDue(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	c := clock.NewFake(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	g.Clock, x.Clock = c, c
	commit(t, tree, g, "a.txt", "feat!: the first shape")
	var kept Waiting
	due := func(want bool, when string) {
		t.Helper()
		if got, err := kept.ReleaseDue(x); got != want || err != nil {
			t.Errorf("%s: %v %v; want %v", when, got, err, want)
		}
	}
	c.Advance(30 * 24 * time.Hour)
	due(false, "with no release yet")
	commit(t, tree, g, "b.txt", "fix: a slip")
	if err := g.Tag("v1.9.0", ""); err != nil {
		t.Fatal(err)
	}
	c.Advance(8 * 24 * time.Hour)
	commit(t, tree, g, "c.txt", "feat: more of it")
	due(false, "a minor change waits")
	commit(t, tree, g, "d.txt", "feat!: another shape")
	due(true, "a major change waits for a release of 8 days ago")
	if err := g.Tag("v2.0.0", ""); err != nil {
		t.Fatal(err)
	}
	commit(t, tree, g, "e.txt", "fix!: a third shape")
	due(false, "the last release is new")
	c.Advance(dueAfter - time.Minute)
	due(false, "a minute before the week is over")
	x.VCS = noHistory{x.VCS}
	c.Advance(time.Minute)
	due(true, "a week later, with nothing read again")
}

// A history that does not read says so: the band never says "nothing is due" by it.
func TestReleaseDueWithAFault(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	c := clock.NewFake(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	g.Clock, x.Clock = c, c
	mustDo(t, g.Tag("v1.0.0", ""))
	commit(t, tree, g, "a.txt", "feat!: another shape")
	c.Advance(dueAfter)
	faults.Each(t, func(d *faults.Doors) {
		if due, err := new(Waiting).ReleaseDue(d.Wrap(x)); !due && err == nil {
			t.Errorf("%s fails, and nothing is due", d.Last)
		}
	}, inLand)
}

// noHistory is a repository whose history must not be read.
type noHistory struct{ sio.VersionControl }

func (noHistory) Tags() ([]sio.Tag, error) { panic("the tags are read again") }

func (noHistory) Log(string) ([]sio.Commit, error) { panic("the log is read again") }
