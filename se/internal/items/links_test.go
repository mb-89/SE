package items

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/cost"
)

// sample is a small project with links of every form IT1.1 resolves.
func sample() *Index {
	var es []Entry
	for p, text := range map[string]string{
		"docs/a.md": "---\nid: A\nlinks: [\"[[docs/b.md]]\"]\n---\nSee [[docs/c]], [[C-id]], [[A]] and [[nowhere]].\n",
		"docs/b.md": "---\nid: B\n---\nBack to [[docs/a#part|the start]]. Twice: [[docs/sub/c]] and [[docs/sub/c]].\n" +
			"The name [[c]] is two files'. By file name: [[lonely]].\n",
		"docs/sub/c.md":   "---\nid: C-id\n---\nNo links.\n",
		"docs/c.md":       "---\nid: c2\n---\nA second c, so the name c is not one file's.\n",
		"notes/lonely.md": "No front matter, no links.\n",
	} {
		es = append(es, parse(p, []byte(text)))
	}
	return fromEntries(es)
}

// K1: links both ways on a sample project.
func TestLinksBothWays(t *testing.T) {
	x := sample()
	l := func(from, target, to string) Link { return Link{From: from, Target: target, To: to} }
	for _, c := range []struct {
		path     string
		from, to []Link
	}{
		{"docs/a.md",
			[]Link{l("docs/a.md", "docs/b.md", "docs/b.md"), l("docs/a.md", "docs/c", "docs/c.md"),
				l("docs/a.md", "C-id", "docs/sub/c.md"), l("docs/a.md", "A", "docs/a.md"),
				l("docs/a.md", "nowhere", "")},
			[]Link{l("docs/a.md", "A", "docs/a.md"), l("docs/b.md", "docs/a#part|the start", "docs/a.md")}},
		{"docs/b.md",
			[]Link{l("docs/b.md", "docs/a#part|the start", "docs/a.md"), l("docs/b.md", "docs/sub/c", "docs/sub/c.md"),
				l("docs/b.md", "docs/sub/c", "docs/sub/c.md"), l("docs/b.md", "c", ""),
				l("docs/b.md", "lonely", "notes/lonely.md")},
			[]Link{l("docs/a.md", "docs/b.md", "docs/b.md")}},
		{"docs/c.md", nil, []Link{l("docs/a.md", "docs/c", "docs/c.md")}},
		{"docs/sub/c.md", nil, []Link{l("docs/a.md", "C-id", "docs/sub/c.md"),
			l("docs/b.md", "docs/sub/c", "docs/sub/c.md"), l("docs/b.md", "docs/sub/c", "docs/sub/c.md")}},
		{"notes/lonely.md", nil, []Link{l("docs/b.md", "lonely", "notes/lonely.md")}},
		{"docs/missing.md", nil, nil},
	} {
		from, to := x.Linked(c.path)
		if !reflect.DeepEqual(norm(from), norm(c.from)) {
			t.Errorf("links from %s:\n got %v\nwant %v", c.path, from, c.from)
		}
		if !reflect.DeepEqual(norm(to), norm(c.to)) {
			t.Errorf("links to %s:\n got %v\nwant %v", c.path, to, c.to)
		}
		if b := x.Backlinks(c.path); !reflect.DeepEqual(norm(b), norm(c.to)) {
			t.Errorf("Backlinks(%s) = %v, Linked gives %v", c.path, b, to)
		}
	}
}

// norm makes an empty list nil, so that DeepEqual compares contents.
func norm(ls []Link) []Link {
	if len(ls) == 0 {
		return nil
	}
	return ls
}

// K2: the backlinks follow a change of an item.
func TestBacklinksFollowAPut(t *testing.T) {
	x := sample()
	x.apply([]Entry{parse("docs/a.md", []byte("---\nid: A\n---\nNow only [[B]].\n"))}, nil)
	if to := x.Backlinks("docs/sub/c.md"); len(to) != 2 || to[0].From != "docs/b.md" {
		t.Errorf("links to docs/sub/c.md after the put: %v; want the two of docs/b.md", to)
	}
	want := []Link{{From: "docs/a.md", Target: "B", To: "docs/b.md"}}
	if to := x.Backlinks("docs/b.md"); !reflect.DeepEqual(to, want) {
		t.Errorf("links to docs/b.md after the put: %v; want %v", to, want)
	}
	x.apply([]Entry{parse("notes/new.md", []byte("A new note on [[lonely]].\n"))}, nil)
	want = []Link{{From: "docs/b.md", Target: "lonely", To: "notes/lonely.md"},
		{From: "notes/new.md", Target: "lonely", To: "notes/lonely.md"}}
	if to := x.Backlinks("notes/lonely.md"); !reflect.DeepEqual(to, want) {
		t.Errorf("links to notes/lonely.md after a new item: %v; want %v", to, want)
	}
}

// K3: an index made from the saved entries gives the same backlinks.
func TestBacklinksAfterRestart(t *testing.T) {
	x := sample()
	y := fromEntries(x.All())
	for _, e := range x.All() {
		if a, b := x.Backlinks(e.Path), y.Backlinks(e.Path); !reflect.DeepEqual(a, b) {
			t.Errorf("links to %s: %v before, %v after", e.Path, a, b)
		}
	}
}

// K4: the answers are copies.
func TestBacklinksAreCopies(t *testing.T) {
	x := sample()
	to := x.Backlinks("docs/sub/c.md")
	if len(to) == 0 {
		t.Fatal("no links to docs/sub/c.md")
	}
	to[0].From = "changed"
	if again := x.Backlinks("docs/sub/c.md"); again[0].From == "changed" {
		t.Error("a change of an answer changed the index")
	}
}

// K5, the card: links both ways within half the Q21 budget at 50,000 items, counted in instructions
// (internal/testkit/cost). The wall time is in overhaul_test.go.
func TestLinksBothWaysAtFiftyThousand(t *testing.T) {
	if testing.Short() {
		t.Skip("50,000 items: not in -short")
	}
	const n, hub = 50000, 5000
	const budget = 100 * time.Millisecond
	es := linkEntries(n, hub)
	x := fromEntries(es)
	for _, q := range linkQueries(x, hub) {
		if !q.ok() {
			t.Errorf("%s: wrong answer", q.name)
		}
		cost.AtMost(t, q.name, budget/2, func() { q.ok() })
	}
}

// linkEntries gives n entries with three links each; every n/hub-th entry also links to HUB, entry 0.
func linkEntries(n, hub int) []Entry {
	es := make([]Entry, 0, n)
	for i := range n {
		text := fmt.Sprintf("Traces to [[R%d]], [[docs/R%d]] and [[docs/R%d.md]]. %s", (i+1)%n, (i+7)%n,
			(i*31+3)%n, strings.Repeat("Prose of a real item. ", 10))
		if i%(n/hub) == 0 {
			text += " Part of [[HUB]]."
		}
		id := fmt.Sprintf("R%d", i)
		if i == 0 {
			id = "HUB"
		}
		es = append(es, parse(fmt.Sprintf("docs/R%d.md", i), []byte(item(id, "Requirement", text))))
	}
	return es
}

// query is one timed question to the index, with the check of its answer.
type query struct {
	name string
	ok   func() bool
}

// linkQueries are the link queries of K5 at 50,000 items (TestLinksBothWaysAtFiftyThousand, and the overhaul).
func linkQueries(x *Index, hub int) []query {
	return []query{
		{"links from an item", func() bool {
			from, _ := x.Linked("docs/R49999.md")
			return len(from) == 3 && from[0].To == "docs/R0.md"
		}},
		{"links to an item", func() bool {
			_, to := x.Linked("docs/R4242.md")
			return len(to) >= 2
		}},
		{"links to the item with 5,000 backlinks", func() bool {
			return len(x.Backlinks("docs/R0.md")) >= hub
		}},
	}
}
