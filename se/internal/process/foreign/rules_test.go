package foreign_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/process/foreign"
)

// recorder wraps the fakes and keeps every folder listed; bad is a folder that does not list.
type recorder struct {
	*files.Fake
	reads []string
	bad   string
}

func (r *recorder) List(dir string) ([]string, error) {
	r.reads = append(r.reads, dir)
	if dir == r.bad {
		return nil, errors.New("no access")
	}
	return r.Fake.List(dir)
}

// seed gives a tree with the files.
func seed(t *testing.T, fs map[string]string) *recorder {
	t.Helper()
	r := &recorder{Fake: files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})}
	for p, text := range fs {
		if err := r.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// history gives a repository on the tree of r with a commit for each message, oldest first, and the branches.
func history(t *testing.T, r *recorder, messages, branches []string) *vcs.Fake {
	t.Helper()
	g := vcs.NewFake(r.Fake)
	g.Init("main")
	for _, m := range messages {
		if _, err := g.CommitEmpty(m, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range branches {
		if err := errors.Join(g.CheckoutNew(b), g.Checkout("main")); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

// IF9: in a foreign project with a source file and a secret, only the folders of the IF9 list are read, and no file. The
// written rules are the agent files and the guides, whatever the case of a guide's name.
func TestReadsStayWithinIF9(t *testing.T) {
	r := seed(t, map[string]string{"AGENTS.md": "x", "CLAUDE.md": "x", ".github/copilot-instructions.md": "x",
		"CONTRIBUTING.md": "y", "docs/contributing-code.md": "z", "docs/CLAUDE.md": "x", "src/CONTRIBUTING.md": "x",
		"main.go": "package main", ".env": "SECRET=1"})
	rules, err := foreign.Read(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.reads {
		if !foreign.InIF9(p) {
			t.Errorf("read %s: outside IF9", p)
		}
	}
	want := []string{"AGENTS.md", "CLAUDE.md", "CONTRIBUTING.md", ".github/copilot-instructions.md", "docs/contributing-code.md"}
	if !slices.Equal(rules.Written, want) {
		t.Errorf("Written %v, want %v", rules.Written, want)
	}
	for p, in := range map[string]bool{"AGENTS.md": true, "docs/CONTRIBUTING.md": true, "docs": true, ".": true,
		"main.go": false, ".env": false, "docs/AGENTS.md": false, "src": false, "src/CONTRIBUTING.md": false} {
		if foreign.InIF9(p) != in {
			t.Errorf("InIF9(%s) is %v", p, !in)
		}
	}
}

// F13.a: the text puts the house rules over SE's guidance and names each written rule; the code is a rule too.
func TestRulesComeFirst(t *testing.T) {
	want := "This project is foreign. Its house rules come first, over SE's guidance.\n" +
		"Read and follow AGENTS.md, CONTRIBUTING.md.\nFollow the style that the code shows."
	if got := (foreign.Rules{Written: []string{"AGENTS.md", "CONTRIBUTING.md"}}).Text(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	want = "This project is foreign. Its house rules come first, over SE's guidance.\nFollow the style that the code shows."
	if got := (foreign.Rules{}).Text(); got != want {
		t.Errorf("no rules:\n%s\nwant\n%s", got, want)
	}
}

// The history shows conventional subjects, a common trailer and the branch prefixes; at most 50 commits are read.
func TestHistoryStyle(t *testing.T) {
	r := seed(t, map[string]string{"main.go": "x"})
	var ms []string
	for i := range 20 {
		ms = append(ms, fmt.Sprintf("an old subject with no form at all, and much longer than the others %d", i))
	}
	for i := range 50 {
		m := fmt.Sprintf("fix(x): repair %02d", i)
		if i%2 == 0 {
			m += "\n\nWhy.\n\nSigned-off-by: A <a@b.c>"
		}
		ms = append(ms, m)
	}
	rules, err := foreign.Read(r, history(t, r, ms, []string{"feature/a", "feature/b", "fix/a"}))
	if err != nil {
		t.Fatal(err)
	}
	if !rules.Conventional || rules.SubjectMax != len("fix(x): repair 00") || !slices.Equal(rules.Trailers, []string{"Signed-off-by"}) ||
		!slices.Equal(rules.Examples, []string{"fix(x): repair 49", "fix(x): repair 48", "fix(x): repair 47"}) ||
		!slices.Equal(rules.Branches, []string{"feature/"}) {
		t.Errorf("%+v", rules)
	}
	want := "Write a commit subject as the history does: type(scope): subject, up to 17 characters, with the trailer Signed-off-by, " +
		"such as \"fix(x): repair 49\", \"fix(x): repair 48\", \"fix(x): repair 47\".\nName a branch as the others: feature/."
	if !strings.Contains(rules.Text(), want) {
		t.Errorf("the text:\n%s\nlacks\n%s", rules.Text(), want)
	}
}

// Subjects of no common form: the text gives their length and examples only.
func TestPlainHistory(t *testing.T) {
	r := seed(t, map[string]string{"main.go": "x"})
	rules, err := foreign.Read(r, history(t, r, []string{"[T-1] rules", "fix: one", "[T-2] more"}, nil))
	if err != nil || rules.Conventional || len(rules.Trailers) > 0 || len(rules.Branches) > 0 {
		t.Errorf("%+v %v", rules, err)
	}
	if want := `Write a commit subject as the history does: up to 11 characters, such as "[T-2] more", "fix: one", "[T-1] rules".`; !strings.Contains(rules.Text(), want) {
		t.Errorf("the text:\n%s\nlacks\n%s", rules.Text(), want)
	}
}

// No repository, and one with no commit: the written rules only, and no error.
func TestNoHistory(t *testing.T) {
	r := seed(t, map[string]string{"AGENTS.md": "x"})
	g := vcs.NewFake(r.Fake)
	g.Init("main")
	for _, h := range []foreign.History{nil, g} {
		rules, err := foreign.Read(r, h)
		if err != nil || !slices.Equal(rules.Written, []string{"AGENTS.md"}) || len(rules.Examples) > 0 {
			t.Errorf("%T: %+v %v", h, rules, err)
		}
	}
}

// broken is a history that cannot be read.
type broken struct{}

func (broken) Newest(string, int) ([]sio.Commit, error) { return nil, errors.New("git broke") }
func (broken) Branches() ([]string, error)              { return []string{"a/1", "a/2"}, nil }

// A read that fails says so, and the others count.
func TestReadErrorSaysSo(t *testing.T) {
	r := seed(t, map[string]string{"AGENTS.md": "x", "docs/CONTRIBUTING.md": "y"})
	r.bad = "docs"
	rules, err := foreign.Read(r, broken{})
	if err == nil || !strings.Contains(err.Error(), "docs: no access") || !strings.Contains(err.Error(), "git broke") ||
		!slices.Equal(rules.Written, []string{"AGENTS.md"}) || !slices.Equal(rules.Branches, []string{"a/"}) {
		t.Errorf("%+v %v", rules, err)
	}
}
