package state

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/io/vcs"
)

func textOf(t *testing.T, tree *files.Fake, p string) string {
	t.Helper()
	b, err := tree.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// F4.d: a new project names the SE that made it, also in a repository that becomes one.
func TestANewProjectNamesItsSE(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: owner, "se.yaml": "settings", ".gitignore": owner}})
	x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Env: map[string]string{}}
	if a := New(x, []string{"p"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if got := textOf(t, tree, "se.yaml"); got != "project:\n  name: p\n  se: "+releases.This()+"\n" || On(x) != releases.This() || Behind(x) != "" {
		t.Errorf("se.yaml %q", got)
	}
}

// F4.d: se new with no name writes the version of this SE, and all else in se.yaml stays.
func TestOnlyTheVersionChanges(t *testing.T) {
	for was, want := range map[string]string{
		"project:\n  name: demo\n\n# theirs\nrunme:\n    need:   git   go\n":             "project:\n  name: demo\n  se: " + releases.This() + "\n\n# theirs\nrunme:\n    need:   git   go\n",
		"runme:\r\n  se: x\r\nproject: # us\r\n  name: demo\r\n  se: \"7.9.1\" # hm\r\n": "runme:\r\n  se: x\r\nproject: # us\r\n  name: demo\r\n  se: \"" + releases.This() + "\" # hm\r\n",
		"project: {}\n":           "project:\n  se: " + releases.This() + "\n",
		"project: {name: demo}\n": "project: {name: demo, se: " + releases.This() + "}\n",
		"project:\n":              "project:\n  se: " + releases.This() + "\n",
	} {
		x, tree, _ := project(t, "work")
		x.Dir = "/w/demo"
		_ = New(x, nil) // .gitignore
		_ = tree.Seed("se.yaml", []byte(was))
		a := New(x, nil)
		if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "SE project: wrote se.yaml; commit it") {
			t.Errorf("%q: %+v", was, a)
		}
		if got := textOf(t, tree, "se.yaml"); got != want && On(x) != releases.This() || strings.Contains(was, "runme") && got != want {
			t.Errorf("%q becomes %q; want %q", was, got, want)
		}
	}
}

// F4.d, Q6: the first session after another SE says so and names the way; a session on the same SE says nothing.
func TestASessionSaysThatTheProjectIsBehind(t *testing.T) {
	x, tree, _ := project(t, "work")
	for on, want := range map[string][]string{
		releases.This(): nil,
		"":              {"names no version of SE yet; SE here is " + releases.This(), "run se new"},
		"7.1.0":         {"this project is on SE 7.1.0, SE here is " + releases.This(), "run se new"},
		"99.0.1":        {"this project is on SE 99.0.1, SE here is " + releases.This(), "RUNME.cmd setup upgrade", "on purpose, run se new"},
	} {
		line := ""
		if on != "" {
			line = "  se: " + on + "\n"
		}
		_ = tree.Seed("se.yaml", []byte("project:\n  name: demo\n"+line))
		a := Start(x, startEvent("startup"))
		if a.Kind != cli.Done || want == nil && a.Result != "" {
			t.Errorf("on %q: %+v", on, a)
		}
		for _, w := range want {
			if !strings.Contains(a.Result, w) {
				t.Errorf("on %q: %q lacks %q", on, a.Result, w)
			}
		}
	}
}
