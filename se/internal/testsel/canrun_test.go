package testsel

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
)

// byHand gives the guard's answer to a shell line of the agent.
func byHand(x sio.IO, line string) cli.Answer {
	if x.Calls == nil {
		x.Calls = sio.Calls{}
	}
	x.Calls["E7.can_run"] = CanRunCall
	args, _ := json.Marshal(map[string]string{"command": line})
	return checks.Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Chat: "c1", Args: string(args)})
}

// A test command by hand is refused only where se test can run that language in that project now. Where it cannot, the
// command passes, and one line says why and what makes se test run. A project that sets step.test.manual to refuse
// (SE's own) stays strict.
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
			write(c.strict, "step.test.manual: refuse\n")
		}
		a := byHand(x, c.line)
		if c.why == "" {
			if a.Kind != cli.Refusal || a.Note.Remedy != "se test" {
				t.Errorf("%s: %+v; want a refusal", c.name, a)
			}
			continue
		}
		if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "se test cannot run the ") ||
			!strings.Contains(a.Warnings[0].Cause, c.why) {
			t.Errorf("%s: %+v; want a pass that says %q", c.name, a, c.why)
		}
	}
}

// Two runners on one line: one that se test can run is refused, whatever the other.
func TestOneRunnerOfTwo(t *testing.T) {
	x, _, _ := feeWorld(t)
	if a := byHand(x, "npx jest; pytest -q"); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "pytest by hand") {
		t.Errorf("%+v", a)
	}
}
