package testsel

import (
	"strings"
	"testing"

	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/programs"
)

// A test command by hand is refused only where se test can run that language in that project now. Where it cannot, the
// command passes, and one line says why and what makes se test run. A project that sets the rule to block itself stays
// strict, and so does SE's own.
func TestTheUsersRunnerPassesWhereSeTestCannotRun(t *testing.T) {
	py := func(teach func(p *programs.Fake)) func(t *testing.T) (doorset.IO, func(p, text string)) {
		return func(t *testing.T) (doorset.IO, func(p, text string)) {
			x, write, _ := feeWorld(t)
			if teach != nil {
				teach(x.Programs.(*programs.Fake))
			}
			return x, write
		}
	}
	golang := func(t *testing.T) (doorset.IO, func(p, text string)) {
		x, tree, _, _ := goWorld(t)
		return x, func(p, text string) { _ = tree.Seed(p, []byte(text)) }
	}
	for _, c := range []struct {
		name, line, why string // why "": refused
		world           func(t *testing.T) (doorset.IO, func(p, text string))
		strict          string // the file that makes the project strict
	}{
		{"python runs", "pytest -q", "", py(nil), ""},
		{"no plugin", "pytest -q", "pytest-testmon is not installed", py(func(p *programs.Fake) { noTestmon(doorset.IO{Programs: p}) }), ""},
		{"no pytest on SE's PATH", "pytest -q", "pytest is not installed", py(func(p *programs.Fake) { p.Missing("pytest") }), ""},
		{"no plugin, strict", "pytest -q", "", py(func(p *programs.Fake) { noTestmon(doorset.IO{Programs: p}) }), "se.yaml"},
		{"no plugin, SE's own", "pytest -q", "", py(func(p *programs.Fake) { noTestmon(doorset.IO{Programs: p}) }), ownRepo},
		{"no Go in the project", "go test ./...", "the project has no go test that se test sees", py(nil), ""},
		{"go runs", "go test ./...", "", golang, ""},
		{"no python test", "pytest", "the project has no python test that se test sees", golang, ""},
		{"go list fails", "cd a && go test .", "go list: no required module provides package x", func(t *testing.T) (doorset.IO, func(p, text string)) {
			x, write := golang(t)
			x.Programs.(*programs.Fake).Teach(programs.Line("go", goListArgs()), sio.Result{Exit: 1, Stderr: "no required module provides package x\n"})
			return x, write
		}, ""},
		{"jest only through npx", "npx jest", "jest is not installed", func(t *testing.T) (doorset.IO, func(p, text string)) {
			x, write := golang(t)
			write("web/a.test.js", "test('a', () => {});\n")
			x.Programs.(*programs.Fake).Missing("jest")
			return x, write
		}, ""},
		{"jest runs", "npx jest", "", func(t *testing.T) (doorset.IO, func(p, text string)) {
			x, write := golang(t)
			write("web/a.test.js", "test('a', () => {});\n")
			x.Programs.(*programs.Fake).Teach("jest --version", sio.Result{Stdout: "30.0.0\n"})
			return x, write
		}, ""},
	} {
		x, write := c.world(t)
		if c.strict != "" {
			write(c.strict, "components: {se: {config: {sentinel: {rule.chk-121.level: block}}}}\n")
		}
		match := "go test"
		if strings.HasPrefix(c.line, "pytest") {
			match = "pytest"
		} else if strings.HasPrefix(c.line, "npx") {
			match = "npx jest"
		}
		x.Refused = func(err error) { t.Errorf("%s: %v", c.name, err) }
		got := ByHand(gate.For("sentinel", x), match) // as the sentinel asks it
		if c.why == "" && got != "" || c.why != "" && (!strings.HasPrefix(got, "se test cannot run the ") || !strings.Contains(got, c.why)) {
			t.Errorf("%s: %q; want %q", c.name, got, c.why)
		}
	}
}

// A door that SE itself holds shut says nothing of the tests here: the rule holds, and somebody hears of it.
func TestARefusedDoorLiftsNoRule(t *testing.T) {
	golang, _, _, _ := goWorld(t)
	py, _, _ := feeWorld(t)
	for match, x := range map[string]doorset.IO{"go test": golang, "pytest": py} {
		heard := 0
		x.Refused = func(error) { heard++ }
		for _, names := range []map[string]string{nil, {"project-files": "a", "se-yaml": "b", "vcs": "c"}} {
			if got := ByHand(gate.Through(x, gate.Of("demo", names, x.Refused)), match); got != "" {
				t.Errorf("%s with the doors %v: %q; want the rule to hold", match, names, got)
			}
		}
		if heard < 2 {
			t.Errorf("%s: %d refusals were told", match, heard)
		}
	}
}
