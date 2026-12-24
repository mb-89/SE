package checks

import (
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/io/clock"
	"se/internal/io/doorset"
)

// CK3.5: se check --cost gives the time of each rule with what it found, the dearest first, and keeps nothing.
func TestCostOfTheRules(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n\nThis text leverages the tool.\n")
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	x.Clock = c
	a := Check(x, []string{"--cost"})
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "a check of 2 files took 0 ms; nothing was kept\n") ||
		!strings.Contains(a.Result, "    1 files    1 found  "+proseGroup()) || !strings.Contains(a.Result, "chk-030 link.broken") {
		t.Fatalf("the answer: %+v", a)
	}
	if open := openOf(x); len(open) != 0 {
		t.Errorf("it kept %+v", open)
	}
	k := &costs{clock: c, of: map[string]*ruleCost{}}
	k.timed("cheap", func() []Finding { c.Advance(time.Millisecond); return nil })
	for range 2 {
		k.timed("dear", func() []Finding { c.Advance(20 * time.Millisecond); return []Finding{{}} })
	}
	want := "a check of 3 files took 50 ms; nothing was kept\n    40 ms  80 %      2 files    2 found  dear\n     1 ms   2 %      1 files    0 found  cheap"
	if got := k.table(3, 50*time.Millisecond); got != want {
		t.Errorf("the table:\n%s\nwant\n%s", got, want)
	}
}

// The two rules of the issue references read a file in one go, and an edit between two reads counts.
func TestIssueReferencesAreReadOnce(t *testing.T) {
	run := newRun(doorset.IO{})
	defers, bare := issueRefs("issuerefs.defers"), issueRefs("issuerefs.bare")
	text := []byte("See #12.\n")
	defers(doorset.IO{}, run, "a.md", text)
	first := run.refs.found
	bare(doorset.IO{}, run, "a.md", text)
	if len(first) == 0 || &run.refs.found[0] != &first[0] {
		t.Errorf("the second rule read the file again: %+v, %+v", first, run.refs.found)
	}
	if bare(doorset.IO{}, run, "a.md", []byte("This has words of its own.\n")); len(run.refs.found) != 0 {
		t.Errorf("the text of before the edit counts: %+v", run.refs.found)
	}
}
