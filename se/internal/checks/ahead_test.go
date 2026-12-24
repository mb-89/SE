package checks

import (
	"fmt"
	"slices"
	"testing"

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
