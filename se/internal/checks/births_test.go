package checks

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
)

// serves: F9
// The search for the commit that gave a test its form reads every commit since the last push, so it is done once for each test,
// and not again for each text that the test rests on: with some hundred commits that took minutes. The log is taken away after
// the first text, and the second one still gets its answer.
func TestTheFormOfATestIsLookedForOnce(t *testing.T) {
	x, write, commit := chain(t)
	form := strings.Replace(chainTst, "== 15", "== 15.0", 1)
	write("tests/test_fee.py", form)
	commit("the test gets its form")
	write("docs/requirements.md", strings.NewReplacer("at most 15", "at most 20", "first hour", "first two hours").Replace(chainReq))
	commit("two texts change")
	base, err := settled(x)
	if err != nil {
		t.Fatal(err)
	}
	h := &past{x: x, needs: func() []string { return nil }, base: base, files: map[string][]Node{}, place: map[string]string{},
		versions: map[[2]string]string{}, holders: map[[2]string][]string{}, births: map[[3]string]int{}}
	if h.changed, err = x.VCS.Changed(base); err != nil {
		t.Fatal(err)
	}
	now := func(p, id string) Node {
		b, err := x.Files.Read(p)
		if err != nil {
			t.Fatal(err)
		}
		ns := nodesOf(p, b, nil)
		i := slices.IndexFunc(ns, func(n Node) bool { return n.ID == id || n.Name == id })
		if i < 0 {
			t.Fatalf("no %s in %s: %+v", id, p, ns)
		}
		return ns[i]
	}
	test := now("tests/test_fee.py", "test_max")
	for i, c := range []struct{ id, was string }{{"R1", "at most 15"}, {"R2", "first hour"}} {
		if was, _, err := h.fits(test, now("docs/requirements.md", c.id)); err != nil || !strings.Contains(was, c.was) {
			t.Errorf("%s: it was written for %q (%v), want %q", c.id, was, err, c.was)
		}
		if i == 0 {
			if len(h.log) != 2 {
				t.Fatalf("%d commits since the last push, want 2", len(h.log))
			}
			h.log = []sio.Commit{h.log[0], {ID: h.log[1].ID}} // the older one names no file any more
		}
	}
}
