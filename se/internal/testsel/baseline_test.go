package testsel

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// shareWorld is goWorld with the shared passes on and a remote that has the default branch; it also gives how to make
// another checkout of the remote. on is what go env says of the toolchain; runs has the packages of each test run.
func shareWorld(t *testing.T, on *string, runs *[]string) (x sio.IO, tree *files.Fake, g *vcs.Fake, checkout func() (sio.IO, *files.Fake)) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	g = x.VCS.(*vcs.Fake)
	seed(t, tree, "se.yaml", "components: {se: {config: {checks: {tests.baseline: \"on\"}}}}\n")
	if _, err := g.CommitAll("share the passed tests", false); err != nil {
		t.Fatal(err)
	}
	g.InitBare("/srv/app.git")
	if err := g.AddRemote("origin", "/srv/app.git"); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	teach := func(p *programs.Fake) {
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			switch line := strings.Join(args, " "); {
			case args[0] == "env":
				return sio.Result{Stdout: *on}
			case strings.HasPrefix(line, "test -json"):
				*runs = append(*runs, line)
				out := `{"Action":"pass","Package":"m/a","Test":"TestA"}` + "\n" + `{"Action":"output","Package":"m/a","Test":"TestA2/x","Output":"    a_test.go:1: no tool"}` +
					"\n" + `{"Action":"skip","Package":"m/a","Test":"TestA2/x"}` + "\n" + `{"Action":"pass","Package":"m/a","Test":"TestA2"}` + "\n"
				return sio.Result{Stdout: out + `{"Action":"pass","Package":"m/b","Test":"TestB"}` + "\n"}
			case line == programs.Line("", goListArgs())[1:]:
				return sio.Result{Stdout: goList}
			case strings.Contains(line, "-export"):
				return sio.Result{Stdout: `{"ImportPath": "m/c"}`}
			}
			return sio.Result{Exit: 2, Stderr: "unexpected: go " + strings.Join(args, " ")}
		})
	}
	teach(p)
	return x, tree, g, func() (sio.IO, *files.Fake) {
		y, _, p, _ := goWorld(t)
		teach(p)
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
		c, err := g.Clone("/srv/app.git", tree)
		if err != nil {
			t.Fatal(err)
		}
		y.Files, y.VCS = tree, c
		return y, tree
	}
}

func seed(t *testing.T, tree *files.Fake, p, s string) {
	t.Helper()
	if err := tree.Seed(p, []byte(s)); err != nil {
		t.Fatal(err)
	}
}

// F15.a: a new checkout of a commit whose tests passed elsewhere runs none of them again, but the one with a case that
// could not run there. It runs what its own change touches, and it asks the remote once.
func TestANewCheckoutReusesThePasses(t *testing.T) {
	on, runs := "go1.27.5\nlinux\namd64\n", []string(nil)
	x, _, g, checkout := shareWorld(t, &on, &runs)
	if a := Test(x, []string{"--all"}, nil); a.Exit != 0 || !strings.Contains(a.Result, "3 passed") {
		t.Fatalf("the first checkout: %+v", a)
	}
	tip, _ := g.Tip("HEAD")
	if n := Share(x, "origin", tip, tip); n != nil {
		t.Fatalf("share: %+v", n)
	}

	y, tree := checkout()
	runs = nil
	a := Test(y, []string{"--all"}, nil)
	if a.Exit != 0 || len(runs) != 1 || !strings.Contains(runs[0], "^(TestA2)$ m/a") || !strings.Contains(a.Result, "2 not run: "+ReasonPassed) {
		t.Fatalf("the new checkout ran %q: %+v", runs, a)
	}
	seed(t, tree, "c/c.go", "package c\n\n// C changed.\n")
	runs = nil
	if Test(y, nil, nil); len(runs) != 1 || !strings.Contains(runs[0], "^(TestB)$ m/b") {
		t.Fatalf("after a change of c, which b builds from: %q", runs)
	}

	on = "go1.28.0\nlinux\namd64\n"
	z, _ := checkout()
	runs = nil
	if Test(z, []string{"--all"}, nil); len(runs) != 1 || !strings.Contains(runs[0], "TestB") {
		t.Errorf("with another version of go every test runs: %q", runs)
	}
}

// A remote that does not answer costs one note and one ask: every test runs here then. A remote that refuses the notes
// stops nothing, and the note says what helps. With the setting off nothing is asked and nothing written.
func TestTheRemoteOfThePassesFails(t *testing.T) {
	on, runs := "go1.27.5\nlinux\namd64\n", []string(nil)
	x, tree, g, _ := shareWorld(t, &on, &runs)
	git := &noNotes{VersionControl: g}
	x.VCS = git
	for i, want := range []bool{true, false} {
		a := Test(x, []string{"--all"}, nil)
		said := slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, "cannot be read (no answer)") })
		if a.Exit != 0 || said != want || git.asked != 1 {
			t.Errorf("run %d: %+v, asked %d times", i+1, a, git.asked)
		}
	}
	tip, _ := g.Tip("HEAD")
	if n := Share(x, "origin", tip, tip); n == nil || !strings.Contains(n.Cause, "no answer") || !strings.Contains(n.Remedy, BaselineKey) {
		t.Errorf("the refused note: %+v", n)
	}
	seed(t, tree, "se.yaml", "{}\n")
	_ = tree.Remove(resultsDir+"shared-"+tip+".json", owner)
	Test(x, []string{"--all"}, nil)
	if n := Share(x, "origin", tip, tip); n != nil || git.asked != 2 {
		t.Errorf("switched off: %+v, asked %d times", n, git.asked)
	}
}

type noNotes struct {
	sio.VersionControl
	asked int
}

func (g *noNotes) Annotations(string, string, string, int) ([]string, error) {
	g.asked++
	return nil, errors.New("no answer")
}

func (g *noNotes) Annotate(string, string, string, string) error {
	g.asked++
	return errors.New("no answer")
}

// What does not read, another form and an entry with no inputs give no pass.
func TestABrokenNoteGivesNoPass(t *testing.T) {
	good := `{"format":"baseline/1","on":"go1 linux","passed":[{"inputs":"i","rest":"r","tests":{"a/a_test.go":["TestA"]}}]}`
	for note, want := range map[string]int{good: 1, good + "\n\n" + good: 2, "{": 0, strings.Replace(good, "baseline/1", "baseline/2", 1): 0,
		strings.Replace(good, "go1 linux", "go2 linux", 1): 0, strings.Replace(good, `"i"`, `""`, 1): 0} {
		if got := passesOf(note, "go1 linux"); len(got) != want || want > 0 && !reflect.DeepEqual(got[0], Result{ID: "a/a_test.go::TestA", Result: "pass", Inputs: "i", Rest: "r"}) {
			t.Errorf("%s: %+v", note, got)
		}
	}
}
