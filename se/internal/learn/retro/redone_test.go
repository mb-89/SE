package retro

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io/port"
)

// did is a commit that gives the file f the text is, from the text was.
func did(id, subject, f, was, is string) Change {
	return Change{ID: id, Subject: subject, Files: []string{f}, Texts: map[string]sio.Text{f: {Was: was, Is: is}}}
}

// The log gives the newest commit first.
func newestFirst(cs ...Change) []Change {
	slices.Reverse(cs)
	return cs
}

// A file that comes back to an earlier text is counted with the commits that did and undid it, over any number of steps, also
// when the first text is older than the log. (F22.d)
func TestRedoneFindsWhatCameBack(t *testing.T) {
	got := RedoneIn(newestFirst(
		did("c1", "A1 slower", "a.go", "x", "y"),
		did("c2", "A1 slower still", "a.go", "y", "z"),
		did("c3", "A2 as before", "a.go", "z", "x"),
		did("c4", "A3 other", "b.go", "p", "q"),
		did("c5", "A4 other", "b.go", "q", "r"),
	))
	if len(got) != 1 || got[0].File != "a.go" || got[0].Returns != 1 || got[0].Corrections != 0 || !got[0].Costs() ||
		!slices.Equal(got[0].Works, []string{"A1", "A2"}) || len(got[0].Places) != 3 || got[0].Places[0].ID != "c1" {
		t.Errorf("%+v", got)
	}
}

// Two commits that say that they correct count; one alone, or two that say nothing, do not.
func TestRedoneFindsWhatWasCorrectedTwice(t *testing.T) {
	got := RedoneIn(newestFirst(
		did("c1", "A1 the pump", "a.go", "1", "2"),
		did("c2", "A2 fix the pump", "a.go", "2", "3"),
		did("c3", "A3 Correct the pump", "a.go", "3", "4"),
		did("c4", "A4 fix the lamp", "b.go", "1", "2"),
		did("c5", "A5 prefix the lamp", "b.go", "2", "3"),
	))
	if len(got) != 1 || got[0].File != "a.go" || got[0].Corrections != 2 || got[0].Returns != 0 || !slices.Equal(got[0].Works, []string{"A2", "A3"}) {
		t.Errorf("%+v", got)
	}
}

// What is no sign of work done again: the same commit on two branches, a bulk change, a file made and removed, a change of the
// mode alone.
func TestRedoneLeavesOut(t *testing.T) {
	bulk := func(id, was, is string) Change {
		c := did(id, "A1 fix all", "a.go", was, is)
		for i := range Bulk {
			c.Files = append(c.Files, fmt.Sprintf("f%d.go", i))
		}
		return c
	}
	begin := did("c1", "A1 fix a", "a.go", "", "1")
	begin.Cut = true
	for name, cs := range map[string][]Change{
		"the begin of a shallow clone": {begin, did("c2", "A2 fix b", "a.go", "1", "2")},
		"a commit on two branches":     {did("c1", "A1 x", "a.go", "1", "2"), did("c2", "A2 y", "a.go", "2", "3"), did("c3", "A1 x", "a.go", "1", "2")},
		"a bulk change":                {bulk("c1", "1", "2"), bulk("c2", "2", "1")},
		"made and removed":             {did("c1", "A1 a", "a.go", "", "1"), did("c2", "A2 b", "a.go", "1", "")},
		"the mode alone":               {did("c1", "A1 fix a", "a.go", "1", "1"), did("c2", "A2 fix b", "a.go", "1", "1")},
	} {
		if got := RedoneIn(newestFirst(cs...)); len(got) > 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// The report names the places. A decision comes only for what cost a further piece of work, and it is numbered after the one
// on the scripts.
func TestRedoneAsksOnlyWhatCost(t *testing.T) {
	cheap := RedoneIn(newestFirst(did("c1", "A1 a", "a.go", "1", "2"), did("c2", "A1 b", "a.go", "2", "1")))
	dear := RedoneIn(newestFirst(did("d1", "A1 a", "b.go", "1", "2"), did("d2", "A2 b", "b.go", "2", "1")))

	r := Report{Redone: cheap}
	cs := Classes(r)
	if len(cs) != 1 || len(cs[0].Findings) != 1 || !strings.Contains(cs[0].Findings[0].Evidence, "`c1` A1 a; `c2` A1 b") || !strings.HasPrefix(cs[0].Findings[0].Action, "nothing") {
		t.Errorf("no cost: %+v", cs)
	}
	if ds := Decisions(r); len(ds) != 1 || ds[0].ID != AnythingElse || strings.Contains(Count(cs, true), "decision") || Unfiled(cs) != 0 {
		t.Errorf("no cost asks: %+v; %s", ds, Count(cs, true))
	}

	r = Report{Redone: append(dear, cheap...), Scripts: []Script{{Path: "docs/scripts/x/a.py"}}}
	ds := Decisions(r)
	if len(ds) != 3 || ds[1].ID != "decision-02" || ds[1].Title != redoneClass || len(ds[1].Findings) != 1 || !strings.Contains(ds[1].Findings[0].Evidence, "2 pieces of work") {
		t.Errorf("with a cost: %+v", ds)
	}
	if n := Count(Classes(r), true); !strings.Contains(n, "2 are decisions of yours") {
		t.Errorf("the count: %s", n)
	}
}
