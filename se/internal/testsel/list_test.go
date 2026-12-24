package testsel

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// theList has a check of each kind; do-<name> is what each runs.
const theList = `format: checks/1
checks:
  - {name: format, run: do-format, touches: ["*.go"], with: change}
  - {name: vet, run: do-vet, touches: ["*.go"], with: push}
  - {name: suite, run: do-suite, touches: ["*.go"], suite: true, tests: [b/b_test.go]}
  - {name: walks, run: do-walks, touches: [a/], within: suite}
  - {name: plan, run: do-plan, touches: [docs/], with: change, can: do-can}
`

// listWorld is goWorld with the list and one changed file. ends gives the exit of each command, 0 for none, and ran those that ran.
func listWorld(t *testing.T, change string, ends map[string]int) (x doorset.IO, tree *fakefiles.Fake, ran *[]string) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	ran = &[]string{}
	p.TeachProgram("sh", func(args []string, _ string) sio.Result {
		_, name, _ := strings.Cut(args[len(args)-1], "\ndo-")
		*ran = append(*ran, name)
		if n := ends[name]; n != 0 {
			return sio.Result{Exit: n, Stdout: "the " + name + " is wrong\n"}
		}
		return sio.Result{}
	})
	if err := tree.Seed(ListPath, []byte(theList)); err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.(*vcs.Fake).CommitAll("list", false); err != nil {
		t.Fatal(err)
	}
	if err := tree.Seed(change, []byte("package a\n\nvar New int\n")); err != nil {
		t.Fatal(err)
	}
	return x, tree, ran
}

// se test runs the quick checks that the change touches, and names each other one that it touches. se push runs those of a push too, and
// not twice on the same code.
func TestTheChecksThatAChangeTouches(t *testing.T) {
	for name, c := range map[string]struct {
		change  string
		ends    map[string]int
		moments []string
		ran     []string
		line    string
		red     int
	}{
		"a change of code":    {"a/a.go", nil, []string{WithChange}, []string{"format"}, "checks passed: format; not run, and the job of the host runs them: vet (se push runs it), walks (se test --checks <name>)", 0},
		"a push of code":      {"a/a.go", nil, []string{WithChange, WithPush}, []string{"format", "vet"}, "checks passed: format, vet; not run, and the job of the host runs them: walks (se test --checks <name>)", 0},
		"one is red":          {"a/a.go", map[string]int{"format": 1}, []string{WithChange, WithPush}, []string{"format", "vet"}, "checks passed: vet; not run, and the job of the host runs them: walks (se test --checks <name>)", 1},
		"another folder":      {"docs/a.md", nil, []string{WithChange}, []string{"can", "plan"}, "checks passed: plan", 0},
		"it cannot run":       {"docs/a.md", map[string]int{"can": 1}, []string{WithChange}, []string{"can"}, "not run, and the job of the host runs them: plan (it cannot run here: do-can) (se test --checks <name>)", 0},
		"nothing of the list": {"notes.txt", nil, []string{WithChange}, nil, "", 0},
	} {
		x, _, ran := listWorld(t, c.change, c.ends)
		got, err := Checks(x, []string{c.change}, c.moments...)
		if err != nil || got.Line() != c.line || len(got.Red) != c.red || !slices.Equal(*ran, c.ran) {
			t.Errorf("%s: %q, red %v, ran %q, %v; want %q, ran %q", name, got.Line(), got.Red, *ran, err, c.line, c.ran)
		}
		if name == "a push of code" {
			*ran = nil
			if again, err := Checks(x, []string{c.change}, c.moments...); err != nil || again.Line() != c.line || !slices.Equal(*ran, []string{"format"}) {
				t.Errorf("again: %q ran %q, %v; want vet kept", again.Line(), *ran, err)
			}
		}
	}
	x, tree, ran := listWorld(t, "a/a.go", nil)
	_ = tree.Seed(ListPath, []byte(theList+"# more\n"))
	if got, err := Checks(x, []string{ListPath}, WithChange); err != nil || !slices.Equal(got.Passed, []string{"format", "plan"}) || len(got.Left) != 2 {
		t.Errorf("a change of the list: %+v, %v, ran %q; want each check touched", got, err, *ran)
	}
}

// se test ends red for a red check with green tests, and a run of named tests runs no check.
func TestARedCheckIsARedRun(t *testing.T) {
	x, _, ran := listWorld(t, "a/a.go", map[string]int{"format": 1})
	x.Programs.(*programs.Fake).TeachProgram("go", goPasses(new([]string), nil))
	a := Test(x, nil, nil)
	if a.Kind != cli.Done || a.Exit != exitFailed || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.Contains(n.Cause, "the check format of "+ListPath+" is red: exit 1: the format is wrong") && strings.Contains(n.Remedy, "check.format.output.txt")
	}) {
		t.Errorf("%+v", a)
	}
	*ran = nil
	if _ = Test(x, []string{"a"}, nil); len(*ran) != 0 {
		t.Errorf("a named test ran the checks %q", *ran)
	}
}

// se test --checks runs the whole list for the job of the host, and a red check hides none after it.
func TestTheWholeListRunsToItsEnd(t *testing.T) {
	x, tree, ran := listWorld(t, "a/a.go", map[string]int{"format": 1, "plan": 2})
	a := Test(x, []string{"--checks"}, nil)
	if a.Exit != exitFailed || !slices.Equal(*ran, []string{"format", "vet", "plan"}) || len(a.Warnings) != 2 || !strings.Contains(a.Result, "vet: passed") || !strings.Contains(a.Result, "the plan is wrong") {
		t.Errorf("%+v, ran %q; want all but the tests, which have jobs of their own", a, *ran)
	}
	*ran = nil
	if a := Test(x, []string{"--checks", "suite", "walks"}, nil); a.Exit != 0 || !slices.Equal(*ran, []string{"suite", "walks"}) {
		t.Errorf("by name: %+v, ran %q", a, *ran)
	}
	if a := Test(x, []string{"--checks", "nix"}, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "format, vet, suite, walks, plan") {
		t.Errorf("an unknown name: %+v", a)
	}
	for text, want := range map[string]string{
		"format: checks/1\nchecks: [{name: a}]\n":                            "no run",
		"format: checks/1\nchecks: [{name: a, run: b}, {name: a, run: c}]\n": "two checks",
		"format: checks/1\nchecks: [{name: a, run: b, with: night}]\n":       "with: night",
		"format: checks/1\nchecks: [{name: a, run: b, within: c}]\n":         "within c",
		"format: checks/1\nchecks: [{name: a, run: b, touch: [c]}]\n":        "touch",
		"format: checks/2\nchecks: []\n":                                     "checks/2",
	} {
		_ = tree.Seed(ListPath, []byte(text))
		if a := Test(x, []string{"--checks"}, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
			t.Errorf("%q: %+v; want a failure that says %q", text, a, want)
		}
	}
	tree.Delete(ListPath)
	if a := Test(x, []string{"--checks"}, nil); a.Kind != cli.Refusal {
		t.Errorf("no list: %+v", a)
	}
}

// A test that reads the code of other packages goes along with a change of that code, once the list names its file.
func TestTheListBringsTheReadersOfTheCode(t *testing.T) {
	x, _, _ := listWorld(t, "a/a.go", nil)
	if got, err := walked(x, "HEAD", []string{"a/a.go"}); err != nil || !got["b/b_test.go"] {
		t.Errorf("%v; want b/b_test.go", got)
	}
	if got, err := walked(x, "HEAD", []string{"docs/a.md"}); err != nil || got["b/b_test.go"] {
		t.Errorf("%v; a page touches no code", got)
	}
	a := Test(x, []string{"--dry-run"}, nil)
	if !strings.Contains(a.Result, "b/b_test.go::TestB") {
		t.Errorf("%+v; want TestB in the selection", a)
	}
}
