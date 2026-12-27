package testsel

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// The element tests of CK3.1 (ch7/i2/packages/CK3.1.md, "Tests").

// goPasses answers each `go test -json` with a pass for each test of -run in each package, except the tests in
// fail ("<import path>.<test>"), and records each run.
func goPasses(runs *[]string, fail map[string]bool) func(args []string, _ string) sio.Result {
	return func(args []string, _ string) sio.Result {
		*runs = append(*runs, strings.Join(args, " "))
		var names, pkgs []string
		for i := 3; i < len(args); i++ {
			if args[i] == "-run" && i+1 < len(args) {
				names = strings.Split(strings.Trim(args[i+1], "^()$"), "|")
				i++
				continue
			}
			pkgs = append(pkgs, args[i])
		}
		if names == nil { // the release suite names no test: every test of goWorld and of contractWorld
			names = []string{"TestA", "TestA2", "TestB", "TestContract"}
		}
		var out strings.Builder
		for _, p := range pkgs {
			for _, n := range names {
				action := "pass"
				if fail[p+"."+n] {
					action = "fail"
				}
				out.WriteString(`{"Action":"` + action + `","Package":"` + p + `","Test":"` + n + `"}` + "\n")
			}
		}
		return sio.Result{Stdout: out.String()}
	}
}

// touchAll changes go.mod, which touches every Go test (CK3.1 S3).
func touchAll(t *testing.T, x sio.IO) {
	t.Helper()
	if err := x.Files.(*files.Fake).Seed("go.mod", []byte("module m\n\ngo 1.24\n\n// changed\n")); err != nil {
		t.Fatal(err)
	}
}

// CK3.1 S9: se test --all is the ask "all", and not every test. With no change it runs none; after a change of one file
// it runs what se test runs. Every test runs only in the release suite, and no answer or remedy sends anybody to --all.
func TestAllIsTheAskAll(t *testing.T) {
	var answers []string
	for _, args := range [][]string{nil, {"--all"}} {
		x, tree, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		a := Test(x, args, nil)
		if len(runs) != 0 || !strings.HasPrefix(a.Result, "NO TEST RAN: no file changed since HEAD") || strings.Contains(a.Result, "--all") {
			t.Errorf("%q with no change: %q %+v", args, runs, a)
		}
		_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
		a = Test(x, args, nil)
		if !slices.Equal(runs, []string{"test -json -count=1 -run ^(TestB)$ m/b"}) || !strings.Contains(a.Result, "2 not run: "+ReasonNotTouched) {
			t.Errorf("%q after one file changed: %q %+v", args, runs, a)
		}
		answers = append(answers, a.Result)
		files, _ := x.VCS.Files("HEAD")
		if o, err := All(x, files, "t1"); err != nil || o.Selected != 3 {
			t.Errorf("the release suite: %+v %v", o, err)
		}
	}
	if answers[0] != answers[1] {
		t.Errorf("--all answers\n%s\nand se test\n%s", answers[1], answers[0])
	}
}

// No folder brings back the run of every test: the top folder runs what se test runs, and nothing with no change or after
// a pass; a folder and a file together run what the change touches in the one, and the other.
func TestAFolderRunsWhatIsTouchedInIt(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	say := func(want string, tests []string, args ...string) {
		t.Helper()
		runs = nil
		if a := Test(x, args, nil); a.Kind != cli.Done || !slices.Equal(runs, tests) || !strings.HasPrefix(a.Result, want) {
			t.Errorf("%q: %q %+v", args, runs, a)
		}
	}
	say("NO TEST RAN: the change touches no test of .; ", nil, ".")
	say("NO TEST RAN: the change touches no test of a b; ", nil, "a", "b")
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	b := []string{"test -json -count=1 -run ^(TestB)$ m/b"}
	say("1 selected of 3 ", b, ".")
	say("0 selected of 3 (asked: .; changed: 1 file): each passed before on the same inputs", nil, ".")
	say("1 selected of 3 ", b, "b/b_test.go")
	say("2 selected of 3 ", []string{"test -json -count=1 -run ^(TestA|TestA2)$ m/a"}, ".", "a/a_test.go")
}

// The same for pytest and Jest: their own selection narrows a folder, and a file runs whole.
func TestAFolderOfOtherRunners(t *testing.T) {
	x, write, _ := feeWorld(t)
	var runs []string
	p := x.Programs.(*programs.Fake)
	p.TeachProgram("pytest", func(args []string, _ string) sio.Result {
		runs = append(runs, strings.Join(args, " "))
		if slices.Contains(args, "--testmon") {
			return sio.Result{Exit: 5, Stdout: "no tests ran in 0.01s\n"}
		}
		return sio.Result{Stdout: "PASSED tests/test_fee.py::test_max\n1 passed in 0.01s\n"}
	})
	p.TeachProgram("jest", func(args []string, _ string) sio.Result {
		runs = append(runs, "jest "+strings.Join(args, " "))
		if slices.Contains(args, "--listTests") { // of the files that a change touches
			return sio.Result{Stdout: "web/a.test.js\nweb/sub/c.test.js\nweb2/d.test.js\n"}
		}
		return sio.Result{Stdout: `{"numTotalTests": 1, "testResults": [{"name": "web/a.test.js", "status": "passed",
			"assertionResults": [{"fullName": "a", "status": "passed"}]}]}`}
	})
	if a := Test(x, []string{"tests"}, nil); len(runs) != 0 || !strings.HasPrefix(a.Result, "NO TEST RAN: the change touches no test of tests; ") {
		t.Errorf("no change: %q %+v", runs, a)
	}
	write("web/a.test.js", "test('a', () => {});\n")
	write("fee.py", "def fee(h): return 20\n")
	write("v1.2/test_x.py", "def test_x(): pass\n")
	const py, list, jest = "--testmon -q -rA", "jest --ci --listTests --passWithNoTests --changedSince=HEAD", "jest --ci --json --passWithNoTests "
	for _, c := range []struct {
		args, runs []string
		says       string
	}{
		{[]string{"tests"}, []string{py + " tests", list}, "NO TEST RAN: the change touches no test of tests; "},
		{[]string{"."}, []string{py + " .", list, jest + "web/a.test.js web/sub/c.test.js web2/d.test.js"}, "1 selected of 1 "},
		{[]string{"web"}, []string{py + " web", list, jest + "web/a.test.js web/sub/c.test.js"}, "1 selected of 1 "},
		{[]string{"v1.2"}, []string{py + " v1.2", list}, "NO TEST RAN: "},
		{[]string{"tests", "tests/test_fee.py"}, []string{py + " tests", "-q -rA tests/test_fee.py", list}, "1 selected of 1 "},
	} {
		runs = nil
		a := Test(x, c.args, nil)
		slices.Sort(runs)
		slices.Sort(c.runs)
		if !slices.Equal(runs, c.runs) || a.Kind != cli.Done || len(a.Warnings) != 0 || !strings.HasPrefix(a.Result, c.says) {
			t.Errorf("%q: %q %+v", c.args, runs, a)
		}
	}
}

// S-1 (the card, F29.a): after a one-file change, asking for all tests runs the tests of the packages that build
// from the file, not the module; each other test is named with its reason.
func TestOneFileChangeRunsSmallSubset(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed.\") }\n"))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1")
	if err != nil || o.Selected != 1 || o.Total != 3 || len(runs) != 1 || runs[0] != "test -json -count=1 -run ^(TestB)$ m/b" {
		t.Fatalf("%+v %v %q", o, err, runs)
	}
	want := map[string]string{"a/a_test.go::TestA": ReasonNotTouched, "a/a_test.go::TestA2": ReasonNotTouched}
	if !mapsEqual(o.Left, want) {
		t.Errorf("left %v, want %v", o.Left, want)
	}
	a := Test(x, nil, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "2 not run: "+ReasonNotTouched) {
		t.Errorf("se test: %+v", a)
	}
}

// S-2 (the card, F29.a): the sentinel rule of a direct test command loads, names se test and matches the runners; the
// sentinel's own tests refuse the commands.
func TestDirectTestCommandRule(t *testing.T) {
	fsys, root := resolve.Builtin() // the sentinel rule tests.direct of the Checks manifest (PS3.1)
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	var patterns []string
	for _, m := range ms {
		for _, r := range m.Sentinel {
			if r.Name != "tests.direct" {
				continue
			}
			if m.Element != "checks" || r.Remedy != "se test" || r.Expectation == "" || r.Level != "block" {
				t.Errorf("rule %+v of %s", r, m.Element)
			}
			for _, p := range r.Match {
				if p.Cause == "" {
					t.Errorf("pattern %+v has no cause", p)
				}
				patterns = append(patterns, p.Pattern)
			}
		}
	}
	if !slices.Equal(patterns, []string{"go test", "pytest", "npx jest"}) {
		t.Errorf("patterns %q", patterns)
	}
}

// S-3 (F29.b): a change of unclear reach, go.mod, touches every test of its module.
func TestUnclearReachRunsModule(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"go.mod"}, "t1")
	if err != nil || o.Selected != 3 || len(o.Left) != 0 || runs[0] != "test -json -count=1 -run ^(TestA|TestA2|TestB)$ m/a m/b" {
		t.Fatalf("%+v %v %q", o, err, runs)
	}
}

// S-4 (F29.b): a change that no package builds from touches no test: nothing runs.
func TestDocChangeRunsNone(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	_ = tree.Seed("c/notes.txt", []byte("a note\n"))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"README.md", "c/notes.txt"}, "t1")
	if err != nil || o.Selected != 0 || len(runs) != 0 {
		t.Fatalf("%+v %v %q", o, err, runs)
	}
}

// S-5 (S4): a test that passed before on the same inputs does not run again; a changed input runs it.
func TestPassedOnSameInputsReused(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed.\") }\n"))
	if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1"); err != nil || o.Passed != 1 {
		t.Fatalf("first: %+v %v", o, err)
	}
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t2")
	if err != nil || o.Selected != 0 || len(runs) != 1 || o.Left["b/b_test.go::TestB"] != ReasonPassed {
		t.Fatalf("second: %+v %v %q", o, err, runs)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed again.\") }\n"))
	if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t3"); err != nil || o.Selected != 1 || len(runs) != 2 {
		t.Fatalf("changed: %+v %v %q", o, err, runs)
	}
}

// S-7 (bless change 2): of an ask for all or for a folder, only the touched tests run; a test named by its id or file
// runs, touched or not.
func TestAskAndTouched(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	// c touches b only. Asked for the folder a: nothing runs. Asked for the file of its tests: they run, b is not asked.
	o, err := SelectAsk(x, Ask{Names: []string{"a"}}, "HEAD", []string{"c/c.go"}, "t0")
	if err != nil || o.Selected != 0 || len(runs) != 0 || !mapsEqual(o.Left, map[string]string{"a/a_test.go::TestA": ReasonNotTouched,
		"a/a_test.go::TestA2": ReasonNotTouched, "b/b_test.go::TestB": ReasonNotAsked}) {
		t.Fatalf("asked the folder a: %+v %v %q", o, err, runs)
	}
	o, err = SelectAsk(x, Ask{Names: []string{"a/a_test.go"}}, "HEAD", []string{"c/c.go"}, "t1")
	if err != nil || o.Selected != 2 || len(runs) != 1 || !mapsEqual(o.Left, map[string]string{"b/b_test.go::TestB": ReasonNotAsked}) {
		t.Fatalf("asked a: %+v %v %q", o, err, runs)
	}
	runs = nil
	// Asked for the touched test by its id: it runs.
	o, err = SelectAsk(x, Ask{Names: []string{"b/b_test.go::TestB"}}, "HEAD", []string{"c/c.go"}, "t2")
	if err != nil || o.Selected != 1 || len(runs) != 1 || runs[0] != "test -json -count=1 -run ^(TestB)$ m/b" {
		t.Fatalf("asked TestB: %+v %v %q", o, err, runs)
	}
	// go.mod touches all; asked for one test file: only its tests run.
	o, err = SelectAsk(x, Ask{Names: []string{"a/a_test.go"}}, "HEAD", []string{"go.mod"}, "t3")
	if err != nil || o.Selected != 2 || runs[1] != "test -json -count=1 -run ^(TestA|TestA2)$ m/a" ||
		o.Left["b/b_test.go::TestB"] != ReasonNotAsked {
		t.Fatalf("asked a/a_test.go: %+v %v %q", o, err, runs)
	}
	// The CLI takes names: se test <name>...
	if a := Test(x, []string{"b/"}, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "asked: b/") {
		t.Errorf("se test b/: %+v", a)
	}
}

// S-7 for pytest and Jest: the names of the ask narrow their own selection; an ask that names nothing of the
// language does not start its runner.
func TestAskNarrowsOtherRunners(t *testing.T) {
	x, _, p, _ := goWorld(t)
	p.Teach("pytest --testmon -q -rA tests/test_y.py::test_f src", sio.Result{Stdout: "PASSED tests/test_y.py::test_f\n1 passed in 0.01s\n"})
	p.Teach("jest --ci --listTests --passWithNoTests --changedSince=HEAD", sio.Result{Stdout: "/repo/src/a.test.js\n/repo/web/b.test.js\n"})
	p.Teach("jest --ci --json --passWithNoTests src/a.test.js", sio.Result{Stdout: `{"numTotalTests": 0, "testResults": []}`})
	ask := Ask{Names: []string{"tests/test_y.py::test_f", "src", "a/a_test.go"}} // a folder goes to every runner
	if r, err := pyTests(x, selection{ask: ask}); err != nil || len(r.tests) != 1 {
		t.Errorf("pytest: %+v %v", r, err)
	}
	if _, err := jestTests(x, selection{ask: ask, base: "HEAD"}); err != nil {
		t.Errorf("jest: %v", err)
	}
	if _, err := jestTests(x, selection{ask: Ask{Names: []string{"src/a.test.js::a adds"}}, base: "HEAD"}); err != nil {
		t.Errorf("jest file: %v", err)
	}
	if r, err := pyTests(x, selection{ask: Ask{Names: []string{"a/a_test.go"}}}); err != nil || r.total != 0 {
		t.Errorf("pytest not asked: %+v %v", r, err)
	}
}

// Choose is the rule alone: ask AND touched, then the filter; each test not run has one reason.
func TestChoose(t *testing.T) {
	known := []string{"x/x_test.go::TestX", "x/y_test.go::TestY", "z/z_test.go::TestZ", "w/w_test.go::TestW"}
	touched := func(id string) bool { return !strings.HasPrefix(id, "z/") }
	filter := func(id string) string {
		if strings.HasSuffix(id, "TestY") {
			return ReasonSuiteOnly
		}
		return ""
	}
	c := Choose(Ask{Names: []string{"x", "z/z_test.go"}}, known, touched, filter)
	want := map[string]string{"x/y_test.go::TestY": ReasonSuiteOnly, "z/z_test.go::TestZ": ReasonNotTouched,
		"w/w_test.go::TestW": ReasonNotAsked}
	if !slices.Equal(c.Run, []string{"x/x_test.go::TestX"}) || !mapsEqual(c.Left, want) {
		t.Errorf("%+v", c)
	}
	c = Choose(AskAll(), known, touched, nil)
	if !slices.Equal(c.Run, []string{"x/x_test.go::TestX", "x/y_test.go::TestY", "w/w_test.go::TestW"}) ||
		c.Left["z/z_test.go::TestZ"] != ReasonNotTouched {
		t.Errorf("all: %+v", c)
	}
	for _, tc := range []struct {
		name, id string
		want     bool
	}{{"x", "x/x_test.go::TestX", true}, {"x/", "x/x_test.go::TestX", true}, {"x", "xy/x_test.go::TestX", false},
		{"x/x_test.go", "x/x_test.go::TestX", true}, {"x/x_test.go::TestX", "x/x_test.go::TestX2", false}, {".", "x/x_test.go::TestX", true}} {
		if got := (Ask{Names: []string{tc.name}}).Wants(tc.id); got != tc.want {
			t.Errorf("%q wants %q: %v", tc.name, tc.id, got)
		}
	}
}

// contractWorld is a module m with package c, whose contract suite c/contract_test.go is c's module suite in
// modules.yaml, and package b, whose test builds from c.
func contractWorld(t *testing.T) (sio.IO, *files.Fake, *programs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	for p, s := range map[string]string{
		"se.yaml": "{}\n", "go.mod": "module m\n\ngo 1.24\n",
		"modules.yaml": "format: modules/1\nmodule:\n  - {name: c, folder: c/, suite: c/contract_test.go}\n",
		"c/c.go":       "package c\n\nfunc F() int { return 0 }\n", "c/contract_test.go": "package c\n\nimport \"testing\"\n\nfunc TestContract(t *testing.T) { F() }\n",
		"b/b.go": "package b\n\nfunc F() int { return 0 }\n", "b/b_test.go": "package b_test\n\nimport (\n\t\"testing\"\n\n\t\"m/b\"\n\t\"m/c\"\n)\n\nfunc TestB(t *testing.T) { t.Log(b.F(), c.F()) }\n",
	} {
		_ = tree.Seed(p, []byte(s))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["contract_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/c.test", "Dir": "/tmp/go-build", "Deps": ["m/c [m/c.test]", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "testing"]}
`})
	p.Teach(programs.Line("go", goBuildArgs([]string{"m/b"})), sio.Result{Stdout: `{"ImportPath": "m/b"}`}) // stopped at c's contract
	x := sio.IO{Files: tree, VCS: g, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)),
		Harness: harness.NewFake(nil)}
	return x, tree, p
}

// S-8 (DEC-8g, bless change 1): the ripple stops at a passing contract. A change in c runs c's contract suite
// first; b passed before and builds from c only through the contract, so b does not run while the suite passes.
// A failing suite lets the ripple through: b runs.
func TestRippleStopsAtPassingContract(t *testing.T) {
	x, tree, p := contractWorld(t)
	var runs []string
	fail := map[string]bool{}
	p.TeachProgram("go", goPasses(&runs, fail))
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	o, err := SelectAsk(x, both(), "HEAD", []string{"c/c.go"}, "t1")
	if err != nil || o.Passed != 2 || !slices.Equal(runs, []string{"test -json -count=1 -run ^(TestContract)$ m/c",
		"test -json -count=1 -run ^(TestB)$ m/b"}) {
		t.Fatalf("first: %+v %v %q", o, err, runs)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v2\") }\n"))
	o, err = SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t2")
	if err != nil || o.Passed != 1 || len(runs) != 3 || o.Left["b/b_test.go::TestB"] != ReasonContract {
		t.Fatalf("contract holds: %+v %v %q", o, err, runs)
	}
	fail["m/c.TestContract"] = true
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v3\") }\n"))
	o, err = SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t3")
	if err != nil || o.Failed != 1 || len(runs) != 5 || runs[4] != "test -json -count=1 -run ^(TestB)$ m/b" {
		t.Fatalf("contract fails: %+v %v %q", o, err, runs)
	}
}

// S-9 (bless change 3): the tool filter takes a suite-only test out of a work run, with its reason.
func TestFilterReasons(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	_ = tree.Seed("a/a_test.go", []byte("// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"))
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"changed\") }\n"))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"a/a_test.go", "c/c.go"}, "t1")
	if err != nil || o.Selected != 1 || o.Left["a/a_test.go::TestA"] != ReasonSuiteOnly {
		t.Fatalf("%+v %v %q", o, err, runs)
	}
}

// S-3 (F29.b): a changed file a package embeds, or one in its testdata folder, touches that package's tests.
func TestEmbeddedAndTestdataTouch(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: regexp.MustCompile(`("ImportPath": "m/a", "Dir": "/r/a", "GoFiles": \["a.go"\])`).
		ReplaceAllString(goList, `$1, "EmbedFiles": ["page.html"]`)})
	_ = tree.Seed("a/page.html", []byte("<p>changed</p>\n"))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"a/page.html"}, "t1")
	if err != nil || o.Selected != 2 || runs[0] != "test -json -count=1 -run ^(TestA|TestA2)$ m/a" {
		t.Fatalf("embedded: %+v %v %q", o, err, runs)
	}
	_ = tree.Seed("b/testdata/in.txt", []byte("x\n"))
	o, err = SelectAsk(x, AskAll(), "HEAD", []string{"b/testdata/in.txt"}, "t2")
	if err != nil || o.Selected != 1 || runs[1] != "test -json -count=1 -run ^(TestB)$ m/b" {
		t.Fatalf("testdata: %+v %v %q", o, err, runs)
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// A file that is gone touches the tests that used a declaration of it: go list names only the files that are there. A
// page touches each test of its package.
func TestGoneFileTouches(t *testing.T) {
	for gone, want := range map[string][]string{
		"c/reg.go": {"b/b_test.go::TestB"}, "c/help_test.go": nil, "a/pages/deep/x.html": {"a/a_test.go::TestA", "a/a_test.go::TestA2"},
		"b/help_test.go": {"b/b_test.go::TestB"}, "c/unused.go": nil,
	} {
		x, tree, p, _ := goWorld(t)
		for f, text := range map[string]string{"c/reg.go": "package c\n\nfunc Reg() {}\n", "c/unused.go": "package c\n\nfunc Unused() {}\n",
			"c/help_test.go": "package c\n\nfunc help() {}\n", "b/help_test.go": "package b_test\n\nfunc help() {}\n", "a/pages/deep/x.html": "x",
			"b/b_test.go": "package b_test\n\nimport (\n\t\"testing\"\n\n\t\"m/c\"\n)\n\nfunc TestB(t *testing.T) { c.Reg(); help() }\n"} {
			_ = tree.Seed(f, []byte(text))
		}
		if _, err := x.VCS.(*vcs.Fake).CommitAll("all", false); err != nil {
			t.Fatal(err)
		}
		tree.Delete(gone)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		o, err := SelectAsk(x, AskAll(), "HEAD", []string{gone}, "t1")
		var ran []string
		for _, r := range o.Tests {
			ran = append(ran, r.ID)
		}
		if err != nil || !slices.Equal(ran, want) {
			t.Errorf("%s is gone: ran %q, %v; want %q", gone, ran, err, want)
		}
	}
}

// Each kind of file that a build takes touches the tests, also one of a language that SE runs no tests of; a go.work
// touches all.
func TestEveryKindOfSourceTouches(t *testing.T) {
	for _, f := range []string{"CgoFiles c/x.go", "SFiles c/x_amd64.s", "CFiles c/x.c", "HFiles c/x.h", "SysoFiles c/x.syso",
		"IgnoredGoFiles c/x_nocgo.go", "EmbedFiles c/page.rb", "Go.Work go.work"} {
		kind, file, _ := strings.Cut(f, " ")
		x, tree, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: strings.Replace(goList, `"Dir": "/r/c", "GoFiles": ["c.go"]`,
			`"Dir": "/r/c", "GoFiles": ["c.go"], "`+kind+`": ["`+path.Base(file)+`"]`, 1)})
		for _, text := range []string{"one", "two"} { // the second change is one of its content alone
			_ = tree.Seed(file, []byte(text))
			if a := Test(x, nil, nil); !strings.Contains(a.Result, "b/b_test.go::TestB: pass") {
				t.Errorf("%s: %s\n%s", f, text, a.Result)
			}
		}
	}
}

// F54.e: a one-off script in docs/scripts/ is no code of the project. It starts no run and builds nothing, pytest does not
// collect it when it has the name of a test, and nobody says that its tests did not run.
func TestKeptScriptsAreNoTests(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	const kept = "docs/scripts/work/test_a.py"
	_ = tree.Seed(kept, []byte("print(1)\n"))
	o, err := Select(x, "HEAD", []string{kept}, "t9")
	if err != nil || o.Selected != 0 || len(o.Notes) != 0 || o.Unproven([]string{kept}) != "" {
		t.Errorf("a kept script changed: %+v %v, unproven: %q", o, err, o.Unproven([]string{kept}))
	}
	p.Teach("pytest --testmon -q -rA --ignore=docs/scripts/", sio.Result{Stdout: "PASSED tests/test_y.py::test_f\n1 passed in 0.01s\n"})
	if r, err := pyTests(x, selection{ask: AskAll()}); err != nil || len(r.tests) != 1 {
		t.Errorf("pytest: %+v %v", r, err)
	}
}

// The same for a script of Go in a module that holds docs/: go lists it as a package, and one that does not build is no fault.
func TestAKeptGoScriptIsNotBuilt(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	const kept = "docs/scripts/work/count.go"
	_ = tree.Seed(kept, []byte("package main\n\nfunc main() { gone() }\n"))
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: goList + `{"ImportPath": "m/docs/scripts/work", "Name": "main", "Dir": "/r/docs/scripts/work", "GoFiles": ["count.go"]}`})
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		t.Errorf("go %q", args)
		return sio.Result{}
	})
	if o, err := Select(x, "HEAD", []string{kept}, "t9"); err != nil || o.Selected != 0 {
		t.Errorf("%+v %v", o, err)
	}
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	_ = tree.Seed("b/b.go", []byte("package b\n\nfunc F() int { return 3 }\n"))
	if o, err := Select(x, "HEAD", []string{"b/b.go", kept}, "t8"); err != nil || o.Passed != 1 || o.Failed != 0 || len(runs) != 1 {
		t.Errorf("beside a change of the code: %+v %v %q", o, err, runs)
	}
}

// Go does not list a module with a script that imports a package which is not there. SE then asks for all that go can list,
// and only a fault of the project's own code stops the tests.
func TestAKeptGoScriptThatDoesNotListStopsNoTest(t *testing.T) {
	const script = `{"ImportPath": "example.com/gone", "Error": {"Err": "no required module provides package example.com/gone"}}
{"ImportPath": "m/docs/scripts/work", "Dir": "/r/docs/scripts/work", "GoFiles": ["count.go"], "DepsErrors": [{"Err": "no required module provides package example.com/gone"}]}
`
	for own, want := range map[string]string{
		"": "",
		`{"ImportPath": "m/d", "Dir": "/r/d", "GoFiles": ["d.go"], "DepsErrors": [{"Err": "no x"}]}`: "go tests not run: go list: no required module",
		`{"ImportPath": "m/d", "Dir": "/r/d", "Error": {"Err": "found packages d and e"}}`:           "go tests not run: go list: no required module",
	} {
		x, tree, p, _ := goWorld(t)
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Exit: 1, Stderr: "no required module provides package example.com/gone\n"})
		p.Teach(programs.Line("go", goListAllArgs()), sio.Result{Stdout: goList + script + own})
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		_ = tree.Seed("b/b.go", []byte("package b\n\nfunc F() int { return 3 }\n"))
		if o, err := Select(x, "HEAD", []string{"b/b.go"}, "t"); err != nil || len(o.Stopped) != 1 {
			t.Errorf("with no script the fault stops the tests: %+v %v", o, err)
		}
		_ = tree.Seed("docs/scripts/work/count.go", []byte("package main\n\nimport _ \"example.com/gone\"\n"))
		o, err := Select(x, "HEAD", []string{"b/b.go"}, "t")
		if said := strings.Join(o.Stopped, ""); err != nil || !strings.HasPrefix(said, want) || (said == "") != (want == "") || want == "" && o.Passed != 1 {
			t.Errorf("own code %q: %+v %v", own, o, err)
		}
	}
}

// Jest has no word that leaves out one folder beside those of the project: SE does not count what a kept script gave.
func TestAKeptJestScriptIsNotCounted(t *testing.T) {
	x, _, p, _ := goWorld(t)
	file := func(name, status string) string {
		return `{"name":"/r/` + name + `","status":"` + status + `","assertionResults":[{"fullName":"it","status":"` + status + `"}]}`
	}
	for _, c := range []struct {
		results      string
		exit, passed int
		fails        bool
	}{
		{file("a.test.js", "passed") + "," + file("docs/scripts/work/count.test.js", "failed"), 1, 1, false},
		{file("a.test.js", "failed") + "," + file("docs/scripts/work/count.test.js", "failed"), 1, 0, true},
	} {
		p.TeachProgram("jest", func([]string, string) sio.Result {
			return sio.Result{Exit: c.exit, Stdout: `{"numTotalTests":2,"testResults":[` + c.results + `]}`}
		})
		r, err := jestTests(x, selection{ask: AskAll(), base: "HEAD"})
		if err != nil || r.total != 1 || len(r.tests) != 1 || (r.tests[0].Result == "fail") != c.fails {
			t.Errorf("%+v %v", r, err)
		}
	}
}

// A kept script with a module of its own is no module of the project, and keeping one takes no result from the code.
func TestAKeptScriptChangesNothingForTheTests(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	code, err := codeHash(x)
	if err != nil {
		t.Fatal(err)
	}
	loose, whole := treeHashes(x)
	_ = tree.Seed("docs/scripts/work/go.mod", []byte("module count\n"))
	_ = tree.Seed("docs/scripts/work/count.go", []byte("package main\n"))
	_ = tree.Seed("docs/scripts/work/count.txt", []byte("3\n"))
	if ms, err := goModules(x, []string{"docs/scripts/work/go.mod"}); err != nil || !slices.Equal(ms, []string{"."}) {
		t.Errorf("modules %q (%v)", ms, err)
	}
	if now, err := codeHash(x); err != nil || now != code {
		t.Errorf("the code counts as changed (%v)", err)
	}
	if l, w := treeHashes(x); l != loose || w != whole {
		t.Error("the files that a test can read count as changed")
	}
}
