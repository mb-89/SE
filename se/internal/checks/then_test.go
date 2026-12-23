package checks

import (
	"fmt"
	"math/rand/v2"
	"path"
	"slices"
	"testing"

	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"

	sio "se/internal/io"
)

// slowThen is then with no index: it reads each file that can hold the node, one after the other, and each commit until one names the
// file. What then and names say must be the same.
func slowThen(h *past, rev string, n Node, exact bool) (Node, bool) {
	for i, p := range slowPlaces(h, n) {
		at := rev
		if j := slices.IndexFunc(h.log, func(c sio.Commit) bool { return c.ID == rev }); j >= 0 && (!exact || i > 0) {
			at = h.base
			if k := slices.IndexFunc(h.log[j:], func(c sio.Commit) bool { return slices.Contains(c.Files, p) }); k >= 0 {
				at = h.log[j+k].ID
			}
		}
		for _, o := range h.at(at, p) {
			if o.ID == n.ID || n.Kind == kindTest && o.Kind == kindTest && o.Name == n.Name || n.Kind == kindCode && o.Kind == kindCode && o.Hash == n.Hash {
				return o, true
			}
		}
	}
	return Node{}, false
}

func slowPlaces(h *past, n Node) []string {
	more := []string{h.place[n.ID]}
	if n.Kind == kindTest || n.Kind == kindCode {
		more = h.changed
	}
	ps := []string{n.Path}
	for _, p := range more {
		if p != "" && p != n.Path && path.Ext(p) == path.Ext(n.Path) && IsTest(p) == IsTest(n.Path) {
			ps = append(ps, p)
		}
	}
	return ps
}

// A test or a piece of code that moved between files is found where a search of every file finds it, at each commit.
// serves: F31.b
func TestThenFindsWhatASearchOfEveryFileFinds(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	g := vcs.NewFake(tree)
	if err := g.Init("main"); err != nil {
		t.Fatal(err)
	}
	places := []string{"a/a_test.go", "b/b_test.go", "c/c_test.go", "a/a.go", "b/b.go", "tests/x.py", "docs/requirements.md", "docs/more.md"}
	write := func(p string) {
		text := "package x\n"
		for i := range 4 {
			switch {
			case r.IntN(2) == 0:
			case path.Ext(p) == ".md":
				text += fmt.Sprintf("- R%d: it costs %d euros\n", i, r.IntN(3))
			case IsTest(p) && path.Ext(p) == ".go":
				text += fmt.Sprintf("\n// serves: R%d\nfunc TestT%d(t *testing.T) { f(%d) }\n", i, i, r.IntN(3))
			case path.Ext(p) == ".py":
				text += fmt.Sprintf("\n# serves: R%d\ndef test_t%d():\n    f(%d)\n", i, i, r.IntN(2))
			default:
				text += fmt.Sprintf("\n// serves: R%d\n", r.IntN(2))
			}
		}
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	var ids []string
	for range 25 {
		for range 1 + r.IntN(3) {
			write(places[r.IntN(len(places))])
		}
		c, err := g.CommitAll("step", false)
		if err != nil {
			continue // the same text again
		}
		ids = append(ids, c)
	}
	h := &past{x: sio.IO{Files: tree, VCS: g}, needs: func() []string { return nil }, base: ids[2], files: map[string][]Node{}, place: map[string]string{"R1": "docs/more.md"},
		known: map[string]class{}, moved: map[string]map[trait][2]Node{}, births: map[[3]string]int{}}
	var err error
	if h.changed, err = g.Changed(h.base); err != nil {
		t.Fatal(err)
	}
	log, err := h.commits()
	if err != nil || len(log) < 10 {
		t.Fatalf("%d commits: %v", len(log), err)
	}
	var nodes []Node
	for _, rev := range ids[2:] {
		for _, p := range places {
			nodes = append(nodes, h.at(rev, p)...)
		}
	}
	moved := 0
	for _, n := range nodes {
		for i, c := range append(slices.Clone(log), sio.Commit{ID: h.base}) {
			for _, exact := range []bool{false, true} {
				got, ok := h.then(c.ID, n, exact)
				want, has := slowThen(h, c.ID, n, exact)
				if ok != has || got.ID != want.ID || got.Hash != want.Hash {
					t.Fatalf("%s at %d, exact %v: %+v %v; want %+v %v", n.ID, i, exact, got, ok, want, has)
				}
				if ok && got.Path != n.Path {
					moved++
				}
			}
			if i < len(log) {
				if got, want := h.names(i, n), slices.ContainsFunc(c.Files, func(p string) bool { return slices.Contains(slowPlaces(h, n), p) }); got != want {
					t.Fatalf("%s: commit %d names a file of it: %v, want %v", n.ID, i, got, want)
				}
			}
		}
	}
	if moved < 100 {
		t.Errorf("only %d finds in another file: the history says too little", moved)
	}
}
