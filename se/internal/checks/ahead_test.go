package checks

import (
	"fmt"
	"slices"
	"testing"

	"se/internal/checks/store"
	"se/internal/io/files"
	"se/internal/io/watch"
)

// The first look at a project of many files reads their texts ahead, on all processors. It finds what a look at one file after the other
// finds, and asks for no text twice. A file that changes after it was read ahead is checked as it is then.
func TestTheFirstLookAtManyFiles(t *testing.T) {
	fs, want := map[string]string{}, []string{}
	for i := range 3*passBatch + 5 {
		p := fmt.Sprintf("docs/n%03d.md", i)
		fs[p] = "# N\n\nA short text.\n"
		if i%7 == 0 {
			fs[p] += "\nWe leverage it. See [it](none.md).\n"
			want = append(want, "chk-011 "+p, "chk-030 "+p)
		}
	}
	slices.Sort(want)
	w := newOwned(t, fs)
	if got := w.open(); !slices.Equal(got, want) {
		t.Errorf("the open findings: %v\nwant %v", got, want)
	}
	for p := range fs {
		if n := w.reads.reads[p]; n > 1 {
			t.Errorf("%s: %d reads", p, n)
		}
	}
	if w.o.early != nil {
		t.Error("the texts stay in memory after the look")
	}

	w = unowned(t, fs, watch.NewFake())
	w.start(w.x)
	const p = "docs/n000.md"
	first := <-w.told // the look goes on, and one file changes
	for _, q := range []string{p, "docs/n007.md", "docs/n098.md"} {
		_ = w.disk().Seed(q, []byte("# N\n\nA short text.\n"))
		w.src.Emit(q)
	}
	_ = first
	w.wait()
	for range 50 {
		if got := w.open(); !slices.Contains(got, "chk-030 "+p) && !slices.Contains(got, "chk-030 docs/n007.md") && !slices.Contains(got, "chk-030 docs/n098.md") && len(got) == len(want)-6 {
			return
		}
		w.wait()
	}
	t.Errorf("after the change: %v", w.open())
}

// What was read ahead counts for that text alone: a file that changes before its turn, and of which no watcher tells, is checked as it is then.
func TestATextThatChangesAfterItWasReadAhead(t *testing.T) {
	const p = "docs/a.md"
	x := ruleWorld(t, map[string]string{p: "---\nid: A\nkind: note\n---\n\nWe leverage it.\n"})
	r := newRun(x)
	r.early = r.ahead([]string{p}, r.Needs())
	if r.early[p] == nil || len(r.early[p].prose()) == 0 || len(r.early[p].nodes) == 0 {
		t.Fatalf("read ahead: %+v; want a finding and a node", r.early[p])
	}
	early := r.early
	r = newRun(x) // the owner reads ahead with one run, and checks with another
	r.early = early
	now := []byte("---\nid: B\nkind: note\n---\n\nWe use it.\n")
	_ = x.Files.(*files.Fake).Seed(p, now)
	res, err := r.checkAll("", []string{p}, true)
	if err != nil || slices.ContainsFunc(res.Found, func(f store.Finding) bool { return f.Rule == "chk-011" }) {
		t.Errorf("%+v, %v; want no finding of the text before", res.Found, err)
	}
	if ns := r.nodesIn(p, now); len(ns) != 1 || ns[0].ID != "B" {
		t.Errorf("the nodes are %+v; want B", ns)
	}
}
