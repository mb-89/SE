package checks

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/checks/finds"
	"se/internal/checks/issuerefs"
	"se/internal/checks/wording"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
)

// CK3.5: se check --cost gives the time of each rule with what it found, the dearest first, and keeps nothing.
func TestCostOfTheRules(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n\nThis text leverages the tool.\n")
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	x.Clock = c
	a := Check(x, []string{"--cost"})
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "a check of 2 files took 0 ms; nothing was kept\n") ||
		!strings.Contains(a.Result, "    1 files    1 found  "+strings.Join(wording.ProseRules(), " ")) || !strings.Contains(a.Result, "chk-030 link.broken") {
		t.Fatalf("the answer: %+v", a)
	}
	if open := openOf(x); len(open) != 0 {
		t.Errorf("it kept %+v", open)
	}
	k := &costs{clock: c, of: map[string]*ruleCost{}}
	k.timed("cheap", func() []finds.Finding { c.Advance(time.Millisecond); return nil })
	for range 2 {
		k.timed("dear", func() []finds.Finding { c.Advance(20 * time.Millisecond); return []finds.Finding{{}} })
	}
	want := "a check of 3 files took 50 ms; nothing was kept\n    40 ms  80 %      2 files    2 found  dear\n     1 ms   2 %      1 files    0 found  cheap"
	if got := k.table(3, 50*time.Millisecond); got != want {
		t.Errorf("the table:\n%s\nwant\n%s", got, want)
	}
}

// reading counts the values that are read from the hub.
type reading struct {
	sio.Hub
	n *int
}

type readingPort struct {
	sio.HubPort
	n *int
}

func (h reading) Port(module string) (sio.HubPort, error) {
	p, err := h.Hub.Port(module)
	return readingPort{p, h.n}, err
}

func (p readingPort) Read(name string, keys ...string) (sio.Value, error) {
	*p.n++
	return p.HubPort.Read(name, keys...)
}

// A run reads the settings once, whatever the number of its files: with a question to the hub for each file, the first look at a
// project of 2,000 files took a third longer.
func TestARunReadsTheSettingsOnce(t *testing.T) {
	reads := func(files int) (n int) {
		x, tree := proseWorld(t, "", "# A\n")
		x.Hub = reading{x.Hub, &n}
		run := newRun(x)
		for i := range files {
			p := fmt.Sprintf("docs/n%d.md", i)
			_ = tree.Seed(p, []byte("# N\n\nSee [it](none.md).\n"))
			if res, err := run.check("", p, true); err != nil || len(res.Found) == 0 {
				t.Fatalf("%s: %+v, %v", p, res, err)
			}
		}
		return n
	}
	if one, many := reads(1), reads(20); one == 0 || many != one {
		t.Errorf("%d reads for one file and %d for 20", one, many)
	}
}

// One look answers for the two rules of the issue references.
func TestIssueReferencesAreReadOnce(t *testing.T) {
	run, looked := newRun(sio.IO{}), 0
	for _, r := range fileRules(nil) {
		if !slices.Contains(r.ids(), issuerefs.Defers) && !slices.Contains(r.ids(), issuerefs.Bare) {
			continue
		}
		looked++
		var got []string
		for _, f := range r.find(sio.IO{}, run, "a.md", []byte("See #12.\n\nSee #12 for the rule of the parking fee.\n\n- #3\n")) {
			got = append(got, f.Rule)
		}
		if !slices.Contains(got, issuerefs.Defers) || !slices.Contains(got, issuerefs.Bare) {
			t.Errorf("one look finds %v", got)
		}
		if fs := r.find(sio.IO{}, run, "a.md", []byte("This has words of its own.\n")); len(fs) != 0 {
			t.Errorf("the text of before the edit counts: %+v", fs)
		}
	}
	if looked != 1 {
		t.Errorf("%d looks; want one", looked)
	}
}
