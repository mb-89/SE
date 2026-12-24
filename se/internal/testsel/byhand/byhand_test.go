package byhand

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// project gives a committed project with the files (path -> text), and the way to write one more. Its tools start.
func project(t *testing.T, texts map[string]string) (sio.IO, func(p, text string)) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	write := func(p, text string) {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	for p, text := range texts {
		write(p, text)
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	for name, asks := range map[string]string{"go": `list -buildvcs=false -deps -test -json=\S*\bDeps,\S* \./\.\.\.`, "pytest": "--testmon --version --version", "jest": "--version"} {
		p.TeachProgram(name, func(args []string, _ string) sio.Result {
			if line := strings.Join(args, " "); !regexp.MustCompile("^" + asks + "$").MatchString(line) {
				t.Errorf("%s was asked %q", name, line)
			}
			return sio.Result{}
		})
	}
	return sio.IO{Files: tree, VCS: g, Programs: p}, write
}

func goProject(t *testing.T) (sio.IO, func(p, text string)) {
	return project(t, map[string]string{"se.yaml": "{}\n", "go.mod": "module m\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n\nfunc TestA2(t *testing.T) {}\n",
		"b/b_test.go": "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n"})
}

func pyProject(t *testing.T) (sio.IO, func(p, text string)) {
	return project(t, map[string]string{"se.yaml": "{}\n", "fee.py": "def fee(h): return 15\n", "tests/test_fee.py": "def test_fee(): pass\n"})
}

// noTestmon is a pytest without the plugin.
func noTestmon(p *programs.Fake) {
	p.TeachProgram("pytest", func(args []string, _ string) sio.Result {
		return sio.Result{Exit: 4, Stderr: "pytest: error: unrecognized arguments: --testmon\n"}
	})
}

// A test command by hand is refused only where se test can run that language in that project now. Where it cannot, the
// command passes, and one line says why and what makes se test run. A project that sets the rule to block itself stays
// strict, and so does SE's own.
func TestTheUsersRunnerPassesWhereSeTestCannotRun(t *testing.T) {
	py := func(teach func(p *programs.Fake)) func(t *testing.T) (sio.IO, func(p, text string)) {
		return func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := pyProject(t)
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
		{"go runs", "go test ./...", "", goProject, ""},
		{"no python test", "pytest", "the project has no python test that se test sees", goProject, ""},
		{"go list fails", "cd a && go test .", "go list: no required module provides package x", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := goProject(t)
			x.Programs.(*programs.Fake).TeachProgram("go", func([]string, string) sio.Result {
				return sio.Result{Exit: 1, Stderr: "no required module provides package x\n"}
			})
			return x, write
		}, ""},
		{"jest only through npx", "npx jest", "jest is not installed", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := goProject(t)
			write("web/a.test.js", "test('a', () => {});\n")
			x.Programs.(*programs.Fake).Missing("jest")
			return x, write
		}, ""},
		{"jest runs", "npx jest", "", func(t *testing.T) (sio.IO, func(p, text string)) {
			x, write := goProject(t)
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
		got := Why(gate.For("sentinel", x), match) // as the sentinel asks it
		if c.why == "" && got != "" || c.why != "" && (!strings.HasPrefix(got, "se test cannot run the ") || !strings.Contains(got, c.why)) {
			t.Errorf("%s: %q; want %q", c.name, got, c.why)
		}
	}
}

// A door that SE itself holds shut says nothing of the tests here: the rule holds, and somebody hears of it.
func TestARefusedDoorLiftsNoRule(t *testing.T) {
	golang, _ := goProject(t)
	py, _ := pyProject(t)
	for match, x := range map[string]sio.IO{"go test": golang, "pytest": py} {
		heard := 0
		x.Refused = func(error) { heard++ }
		for _, names := range []map[string]string{nil, {"project-files": "a", "se-yaml": "b", "vcs": "c"}} {
			if got := Why(gate.Through(x, gate.Of("demo", names, x.Refused)), match); got != "" {
				t.Errorf("%s with the doors %v: %q; want the rule to hold", match, names, got)
			}
		}
		if heard < 2 {
			t.Errorf("%s: %d refusals were told", match, heard)
		}
	}
}

// The refusal of a run by hand names the line of se test that does the same, ready to copy.
// serves: F29.a
func TestTheLineInsteadOfARunByHand(t *testing.T) {
	x, write := goProject(t)
	write("tests/test_y.py", "def test_f(): pass\n")
	write("web/a.test.js", "test('a', () => {})\n")
	for hand, want := range map[string]string{
		"go test ./...":                           "se test",
		"go test -v ./...":                        "se test -v",
		"go test ./a":                             "se test a",
		"go test ./a/...":                         "se test a",
		"go test -count=1 -run TestA ./a":         "se test a -- -run TestA", // it fits TestA2 too
		"go test -run TestA2 ./a":                 "se test a TestA2",
		"go test -run TestB ./b":                  "se test b TestB",
		"go test -run TestB ./b/...":              "se test b -- -run TestB", // a folder below may have one more
		"go test -run ^TestA$ ./a -v":             "se test a TestA -v",
		"go test -run ^TestA$/one ./a":            "se test a TestA/one",
		"go test -run Tes ./a":                    "se test a -- -run Tes",
		"go test -race -timeout 5m ./a ./b":       "se test a b -- -race -timeout 5m",
		"go test -run xxx -bench . -benchmem ./a": "se test a -- -run xxx -bench . -benchmem",
		"go test -count=20 -run TestB ./b":        "se test b TestB -- -count=20",
		"go test -race ./...":                     "se test . -- -race",
		"go test ./a -args -deep":                 "se test a -- -args -deep",
		"go -C a test -run TestA2":                "se test a TestA2",
		"go test":                                 "se test",
		"go test ./gone":                          "",
		"go test m/a":                             "",
		"pytest":                                  "se test",
		"pytest -q tests/test_y.py::test_f":       "se test tests/test_y.py::test_f",
		"pytest -k f tests":                       "se test tests -- -k f",
		"npx jest web/a.test.js -t a --coverage":  "se test web/a.test.js -- -t a --coverage",
		"go build ./...":                          "",
		// a word that nobody but the shell of the agent can read stays open for it; another one is one word
		"go test -run $T ./a":                  `se test a -- -run "$T"`,
		"go test -run ${T}x ./a":               `se test a -- -run "${T}x"`,
		"go test -run `x` ./a":                 "se test a -- -run \"`x`\"",
		"go test -cpuprofile ~/cpu.out ./a":    "se test a -- -cpuprofile ~/cpu.out",
		"go test -run Tes|Two$ ./a":            "se test a -- -run 'Tes|Two$'",
		"go test -run ^(Tes)$ ./a -timeout=5m": "se test a -- -run '^(Tes)$' -timeout=5m",
	} {
		if got := Instead(x, "", strings.Fields(hand)); got != want {
			t.Errorf("%s: %q; want %q", hand, got, want)
		}
	}
	if got := Instead(x, "a", strings.Fields("go test -run TestA2 .")); got != "se test a TestA2" {
		t.Errorf("in the folder a: %q", got)
	}
}
