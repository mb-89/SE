package guidance

import (
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
)

func TestNext(t *testing.T) {
	if n := Next([]string{"0002-b.md", "0010-c.md", "README.md", "0011-d.txt", "x-1.md"}); n != 11 {
		t.Errorf("Next = %d, want 11", n)
	}
	if n := Next(nil); n != 1 {
		t.Errorf("Next(nil) = %d, want 1", n)
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Store state in commit trailers": "store-state-in-commit-trailers",
		"  Use C++ / Go?  ":              "use-c-go",
		"--":                             "",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

// decideIn runs se decide in a repository in memory; with se it is an SE project.
func decideIn(t *testing.T, se bool, args ...string) (cli.Answer, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	if se {
		_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	}
	x := sio.IO{Files: tree, Git: repo(tree), Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))}
	return Decide(x, args), tree
}

// C07 use 1 and error 1 (CR-5 D9): the options go into the record; fewer than two are refused.
func TestDecideOptions(t *testing.T) {
	a, tree := decideIn(t, true, "Use X", "--option", "a", "--option=b c")
	b, _ := tree.Read("docs/decisions/0001-use-x.md")
	if a.Kind != cli.Done || !strings.HasPrefix(string(b), "---\nformat: madr/4\n") ||
		!strings.Contains(string(b), "* a\n* b c\n") {
		t.Fatalf("%+v %q", a, b)
	}
	if a, _ := decideIn(t, true, "Use X", "--option", "a"); a.Kind != cli.Refusal ||
		a.Note.Cause != "a decision names at least two options" {
		t.Fatalf("%+v", a)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project se decide refuses and writes nothing.
func TestDecideInForeignProject(t *testing.T) {
	a, tree := decideIn(t, false, "Use X", "--option", "a", "--option", "b")
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "foreign project") {
		t.Fatalf("%+v", a)
	}
	if names, _ := tree.List("docs/decisions"); len(names) > 0 {
		t.Fatalf("wrote %v", names)
	}
}
