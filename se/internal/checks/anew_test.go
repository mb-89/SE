package checks

import (
	"slices"
	"strings"
	"testing"

	"se/internal/checks/finds"
	"se/internal/cli"
)

// A release looks at each file itself. The owner in the hub keeps what it found as long as the watcher of the files tells of no
// change, and a watcher can miss one: se check --all, which only tells, then says what held before.
func TestAReleaseLooksAnew(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "A.\n", "docs/b.md": "B.\n"})
	_ = w.disk().Seed("docs/a.md", []byte("[gone](gone.md)\n")) // and the watcher misses it
	if a := Check(w.x, []string{"--all"}); a.Kind != cli.Done || !strings.Contains(a.Result, "0 findings") {
		t.Fatalf("se check --all: %+v; want what the hub keeps, else this test shows nothing", a)
	}
	r, err := Release(w.x)
	if err != nil || !slices.ContainsFunc(r.Found, func(f finds.Finding) bool { return f.Rule == "chk-030" && f.Path == "docs/a.md" }) {
		t.Errorf("a release finds %+v, %v; want the link that goes nowhere", r.Found, err)
	}
	if got := w.open(); !slices.Equal(got, []string{"chk-030 docs/a.md"}) {
		t.Errorf("the open findings after it are %v", got)
	}
}

// It looks at the whole tree, so it finds a file that breaks because another one goes.
func TestAReleaseFindsWhatAFileThatWentBreaks(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "See [it](b.md).\n", "docs/b.md": "B.\n"})
	w.disk().Delete("docs/b.md") // and the watcher misses it
	r, err := Release(w.x)
	if err != nil || !slices.ContainsFunc(r.Found, func(f finds.Finding) bool { return f.Rule == "chk-030" && f.Path == "docs/a.md" }) {
		t.Errorf("a release finds %+v, %v; want the link that goes nowhere", r.Found, err)
	}
	if got := w.open(); !slices.Equal(got, []string{"chk-030 docs/a.md"}) {
		t.Errorf("the open findings after it are %v", got)
	}
}
