package byhand

import (
	"strings"
	"testing"

	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// world is an SE project with the files committed, and with the program that answers each call with nothing.
func world(t *testing.T, program string, texts map[string]string) (sio.IO, func(p, text string)) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	write := func(p, text string) {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	write("se.yaml", "{}\n")
	for p, text := range texts {
		write(p, text)
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.TeachProgram(program, func([]string, string) sio.Result { return sio.Result{} })
	return sio.IO{Files: tree, VCS: g, Programs: p, Harness: harness.NewFake(nil)}, write
}

func goWorld(t *testing.T) (sio.IO, func(p, text string)) {
	return world(t, "go", map[string]string{"go.mod": "module m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n\nfunc TestA2(t *testing.T) {}\n\nfunc Testhelper(t *testing.T) {}\n",
		"b/b_test.go": "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n"})
}

func pyWorld(t *testing.T) (sio.IO, func(p, text string)) {
	return world(t, "pytest", map[string]string{"tests/test_fee.py": "def test_max():\n    pass\n"})
}

// noTestmon is a pytest without its plugin.
func noTestmon(p *programs.Fake) {
	p.TeachProgram("pytest", func(args []string, _ string) sio.Result {
		if args[0] == "--testmon" {
			return sio.Result{Exit: 4, Stderr: "ERROR: usage: pytest\npytest: error: unrecognized arguments: --testmon\n"}
		}
		return sio.Result{}
	})
}

// A test command by hand is refused only where se test can run that language in that project now. Where it cannot, the
// command passes, and one line says why and what makes se test run. A project that sets the rule to block itself stays
// strict, and so does SE's own.
func TestTheUsersRunnerPassesWhereSeTestCannotRun(t *testing.T) {
	py := func(teach func(p *programs.Fake)) func(t *testing.T) (sio.IO, func(p, text string)) {
		return func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := pyWorld(t)
			if teach != nil {
				teach(x.Programs.(*programs.Fake))
			}
			return x, write
		}
	}
	for _, c := range []struct {
		name, line, why string // why "": refused
		world           func(t *testing.T) (sio.IO, func(p, text string))
		strict          string // the file that makes the project strict
	}{
		{"python runs", "pytest -q", "", py(nil), ""},
		{"no plugin", "pytest -q", "pytest-testmon is not installed", py(noTestmon), ""},
		{"no pytest on SE's PATH", "pytest -q", "pytest is not installed", py(func(p *programs.Fake) { p.Missing("pytest") }), ""},
		{"no plugin, strict", "pytest -q", "", py(noTestmon), "se.yaml"},
		{"no plugin, SE's own", "pytest -q", "", py(noTestmon), ownRepo},
		{"no Go in the project", "go test ./...", "the project has no go test that se test sees", py(nil), ""},
		{"go runs", "go test ./...", "", goWorld, ""},
		{"no python test", "pytest", "the project has no python test that se test sees", goWorld, ""},
		{"go list fails", "cd a && go test .", "go list: no required module provides package x", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := goWorld(t)
			x.Programs.(*programs.Fake).TeachProgram("go", func([]string, string) sio.Result {
				return sio.Result{Exit: 1, Stderr: "no required module provides package x\n"}
			})
			return x, write
		}, ""},
		{"jest only through npx", "npx jest", "jest is not installed", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := goWorld(t)
			write("web/a.test.js", "test('a', () => {});\n")
			x.Programs.(*programs.Fake).Missing("jest")
			return x, write
		}, ""},
		{"jest runs", "npx jest", "", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := goWorld(t)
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
	golang, _ := goWorld(t)
	py, _ := pyWorld(t)
	for match, x := range map[string]sio.IO{"go test": golang, "pytest": py} {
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
