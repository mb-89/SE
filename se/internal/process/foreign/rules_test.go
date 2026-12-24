package foreign_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/process/foreign"
)

// recorder wraps the fakes and keeps every folder listed; bad is a folder that does not list.
type recorder struct {
	*fakefiles.Fake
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
	r := &recorder{Fake: fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})}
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
// serves: IF9
func TestReadsStayWithinIF9(t *testing.T) {
	r := seed(t, map[string]string{"AGENTS.md": "x", "CLAUDE.md": "x", ".github/copilot-instructions.md": "x",
		"CONTRIBUTING.md": "y", "docs/contributing-code.md": "z", "HACKING.md": "x", ".github/PULL_REQUEST_TEMPLATE.md": "x", "hack.sh": "x", "docs/CLAUDE.md": "x", "src/CONTRIBUTING.md": "x",
		"main.go": "package main", ".env": "SECRET=1"})
	rules, err := foreign.Read(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".", ".github", "docs"}; !slices.Equal(r.reads, want) {
		t.Errorf("read %v, want the folders of IF9 %v", r.reads, want)
	}
	want := []string{"AGENTS.md", "CLAUDE.md", "CONTRIBUTING.md", "HACKING.md", ".github/PULL_REQUEST_TEMPLATE.md", ".github/copilot-instructions.md", "docs/contributing-code.md"}
	if !slices.Equal(rules.Written, want) {
		t.Errorf("Written %v, want %v", rules.Written, want)
	}
}

// F13.a: the text puts the house rules over SE's guidance and names each written rule; the code is a rule too.
func TestRulesComeFirst(t *testing.T) {
	want := "This project is foreign. Its house rules come first, over SE's guidance.\n" +
		"Read and follow AGENTS.md, CONTRIBUTING.md.\nFollow the style that the code shows.\n" + strings.Join(foreign.Output(), "\n")
	if got := (foreign.Rules{Written: []string{"AGENTS.md", "CONTRIBUTING.md"}}).Text(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	want = "This project is foreign. Its house rules come first, over SE's guidance.\nFollow the style that the code shows.\n" + strings.Join(foreign.Output(), "\n")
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
		if i%5 != 0 {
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

// Story 4: a word before a colon is no type of a conventional commit, a short history shows no habit, and what the project wrote
// down comes before what its history shows.
func TestTheHistoryClaimsNoMoreThanItShows(t *testing.T) {
	r := seed(t, map[string]string{"CLAUDE.md": "x"})
	var ms []string
	for i := range 6 {
		ms = append(ms, fmt.Sprintf("pump: hours %d", i))
	}
	few, err := foreign.Read(r, history(t, r, ms[:3], nil))
	if err != nil || !strings.Contains(few.Text(), "write a subject as the history does, such as \"pump: hours 2\"") {
		t.Errorf("three commits show no style: %v\n%s", err, few.Text())
	}
	rules, err := foreign.Read(r, history(t, r, ms, nil))
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.Text(); strings.Contains(got, "type(scope)") ||
		!strings.Contains(got, "Read and follow CLAUDE.md.\nWhere they say nothing of commits, write a subject as the history does: up to 13 characters, such as \"pump: hours 5\"") {
		t.Errorf("the text:\n%s", got)
	}
}

// A trailer is advice only when a clear majority of the commits that a person made carries it, with a value that a new
// commit can have too. The counts of obs, obs-html, runme and se-flow are those of their newest 50 commits.
func TestTrailersOfTheHistory(t *testing.T) {
	kinds := []string{"patch", "minor", "patch"}
	kind := func(i int) string { return "Release-kind: " + kinds[i%3] }
	agent := func(int) string { return "Co-Authored-By: An agent <a@b.c>\nClaude-Session: https://x.example/1" }
	type some struct {
		n       int
		subject string
		trailer func(i int) string // nil: none
	}
	for _, c := range []struct {
		name string
		cs   []some
		want []string
	}{
		{"obs", []some{{45, "Integrate part-%d", kind}, {5, "Release v10.%d.0", nil}}, nil},
		{"obs-html", []some{{44, "Integrate part-%d", kind}, {3, "Release v0.%d.0", nil}, {3, "Stand alone, step %d", nil}}, nil},
		{"runme", []some{{6, "Windows: start %d", agent}}, nil},
		{"se-flow", []some{{14, "Merge card/%d", agent}, {36, "The page shows card %d", agent}}, nil},
		{"a new value each time", []some{{50, "repair %d", func(i int) string { return fmt.Sprintf("Change-Id: I%d", i) }}}, nil},
		{"just over half", []some{{26, "repair %d", kind}, {24, "more %d", nil}}, nil},
		{"too few to tell", []some{{4, "repair %d", kind}}, nil},
		{"a clear majority beside merges", []some{{30, "Merge branch 'b%d'", nil}, {4, "more %d", nil}, {16, "repair %d", kind}},
			[]string{"Release-kind"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ms []string
			for _, s := range c.cs {
				for i := range s.n {
					m := fmt.Sprintf(s.subject, i)
					if s.trailer != nil {
						m += "\n\n" + s.trailer(i)
					}
					ms = append(ms, m)
				}
			}
			r := seed(t, map[string]string{"main.go": "x"})
			rules, err := foreign.Read(r, history(t, r, ms, nil))
			if err != nil || !slices.Equal(rules.Trailers, c.want) {
				t.Errorf("the trailers are %v, %v; want %v", rules.Trailers, err, c.want)
			}
			if got := strings.Contains(rules.Text(), "with the trailer"); got != (c.want != nil) {
				t.Errorf("the text:\n%s", rules.Text())
			}
		})
	}
}

// Subjects of no common form: the text gives their length and examples only.
func TestPlainHistory(t *testing.T) {
	r := seed(t, map[string]string{"main.go": "x"})
	rules, err := foreign.Read(r, history(t, r, []string{"[T-1] rules", "fix: one", "[T-2] more"}, nil))
	if err != nil || rules.Conventional || len(rules.Trailers) > 0 || len(rules.Branches) > 0 {
		t.Errorf("%+v %v", rules, err)
	}
	if want := `Write a commit subject as the history does, such as "[T-2] more", "fix: one", "[T-1] rules".`; !strings.Contains(rules.Text(), want) {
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
