package testsel

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
)

// A test command by hand is refused only where se test can run that language in that project now. Where it cannot, the
// command passes, and one line says why and what makes se test run. A project that sets the rule to block itself stays
// strict, and so does SE's own.
func TestTheUsersRunnerPassesWhereSeTestCannotRun(t *testing.T) {
	py := func(teach func(p *programs.Fake)) func(t *testing.T) (sio.IO, func(p, text string)) {
		return func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write, _ := feeWorld(t)
			if teach != nil {
				teach(x.Programs.(*programs.Fake))
			}
			return x, write
		}
	}
	golang := func(t *testing.T) (sio.IO, func(p, text string)) {
		x, tree, _, _ := goWorld(t)
		return x, func(p, text string) { _ = tree.Seed(p, []byte(text)) }
	}
	for _, c := range []struct {
		name, line, why string // why "": refused
		world           func(t *testing.T) (sio.IO, func(p, text string))
		strict          string // the file that makes the project strict
	}{
		{"python runs", "pytest -q", "", py(nil), ""},
		{"no plugin", "pytest -q", "pytest-testmon is not installed", py(func(p *programs.Fake) { noTestmon(sio.IO{Programs: p}) }), ""},
		{"no pytest on SE's PATH", "pytest -q", "pytest is not installed", py(func(p *programs.Fake) { p.Missing("pytest") }), ""},
		{"no plugin, strict", "pytest -q", "", py(func(p *programs.Fake) { noTestmon(sio.IO{Programs: p}) }), "se.yaml"},
		{"no plugin, SE's own", "pytest -q", "", py(func(p *programs.Fake) { noTestmon(sio.IO{Programs: p}) }), ownRepo},
		{"no Go in the project", "go test ./...", "the project has no go test that se test sees", py(nil), ""},
		{"go runs", "go test ./...", "", golang, ""},
		{"no python test", "pytest", "the project has no python test that se test sees", golang, ""},
		{"go list fails", "cd a && go test .", "go list: no required module provides package x", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := golang(t)
			x.Programs.(*programs.Fake).Teach(programs.Line("go", goListArgs()), sio.Result{Exit: 1, Stderr: "no required module provides package x\n"})
			return x, write
		}, ""},
		{"jest only through npx", "npx jest", "jest is not installed", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := golang(t)
			write("web/a.test.js", "test('a', () => {});\n")
			x.Programs.(*programs.Fake).Missing("jest")
			return x, write
		}, ""},
		{"jest runs", "npx jest", "", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := golang(t)
			write("web/a.test.js", "test('a', () => {});\n")
			x.Programs.(*programs.Fake).Teach("jest --version", sio.Result{Stdout: "30.0.0\n"})
			return x, write
		}, ""},
	} {
		x, write := c.world(t)
		if c.strict != "" {
			write(c.strict, "components: {se: {config: {checks: {guard.tests.direct: block}}}}\n")
		}
		match := "go test"
		if strings.HasPrefix(c.line, "pytest") {
			match = "pytest"
		} else if strings.HasPrefix(c.line, "npx") {
			match = "npx jest"
		}
		got := ByHand(x, match, c.line)
		if c.why == "" && got != "" || c.why != "" && (!strings.HasPrefix(got, "se test cannot run the ") || !strings.Contains(got, c.why)) {
			t.Errorf("%s: %q; want %q", c.name, got, c.why)
		}
	}
}

// What se test has no form of passes by hand, also in a strict project; a flag that only says what se test does anyway passes
// nothing.
func TestWhatSeTestHasNoFormOfPassesByHand(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {checks: {guard.tests.direct: block}}}}\n"))
	for _, c := range []struct{ match, line, flag string }{
		{"go test", "go test -bench=. -run ^$ ./a", "-bench=."},
		{"go test", "go test -race ./...", "-race"},
		{"go test", "go test -run TestX -count 20 ./a", "-count"},
		{"go test", "go test --cpuprofile cpu.out ./a", "--cpuprofile"},
		{"go test", "go test -fuzz FuzzX ./a", "-fuzz"},
		{"pytest", "pytest --pdb a_test.py", "--pdb"},
		{"npx jest", "npx jest --coverage", "--coverage"},
		{"go test", "go test ./...", ""},
		{"go test", "go test -v -count=1 -run TestX ./a", ""},
		{"go test", "go test -count 1 -timeout 60s ./a", ""},
		{"go test", "go test ./a -args -race", ""},
		{"go test", "go test ./race ./bench", ""},
		{"pytest", "pytest -q -k trace", ""},
	} {
		want := ""
		if c.flag != "" {
			want = "se test has no " + c.flag
		}
		if got := ByHand(x, c.match, c.line); got != want {
			t.Errorf("%s: %q, want %q", c.line, got, want)
		}
	}
}
