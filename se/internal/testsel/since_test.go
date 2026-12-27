package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/testkit/faults"
)

// joinedWorld is goWorld with one more commit on the first one, base: the files changed, and a clean working tree.
func joinedWorld(t *testing.T, changed map[string]string) (x sio.IO, p *programs.Fake, base string) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	base, err := x.VCS.Tip("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	for f, text := range changed {
		if err := tree.Seed(f, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if len(changed) > 0 {
		if _, err := x.VCS.Commit("joined", nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
	}
	return x, p, base
}

const changedC = "package c\n\nfunc F() int { return len(\"changed\") }\n"

// countsOf gives the counts that the run kept; nil for none.
func countsOf(t *testing.T, x sio.IO) map[string]any {
	t.Helper()
	b, err := x.Files.Read(countsFile)
	if errors.Is(err, sio.ErrNotFound) {
		return nil
	}
	var got map[string]any
	if err == nil {
		err = json.Unmarshal(b, &got)
	}
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// A clean commit is tested against the commit that --since names, and with no --since it runs nothing.
func TestSinceTestsACleanCommit(t *testing.T) {
	x, p, base := joinedWorld(t, map[string]string{"c/c.go": changedC})
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	if a := Test(x, nil, nil); len(runs) != 0 || !strings.HasPrefix(first(a), "NO TEST RAN: ") {
		t.Fatalf("against HEAD: %q %+v", runs, a)
	}
	a := Test(x, []string{"--since", base}, nil)
	if len(runs) != 1 || runs[0] != "test -json -count=1 -run ^(TestB)$ m/b" || !strings.HasPrefix(a.Result, "1 selected of 3 (changed: 1 file since "+base+"); 1 passed") {
		t.Errorf("%q %+v", runs, a)
	}
	head, _ := x.VCS.Tip("HEAD")
	if r, err := ResultsFor(x.Files, head); err != nil || r.Passed != 1 {
		t.Errorf("the results of the commit: %+v %v", r, err)
	}
	if a := Test(x, []string{"--since", head}, nil); !strings.HasPrefix(first(a), "NO TEST RAN: no file changed since "+head+",") {
		t.Errorf("since itself: %+v", a)
	}
}

func TestSinceRefuses(t *testing.T) {
	x, _, base := joinedWorld(t, map[string]string{"c/c.go": changedC})
	for want, args := range map[string][]string{
		"unknown option --since":                              {"--since"},
		"Git knows no commit nowhere":                         {"--since", "nowhere"},
		"--since does not go with --update or --mutate":       {"--mutate", "--since", base},
		"--counts takes no name, no --update and no --mutate": {"--counts", "b/b_test.go"},
	} {
		if a := Test(x, args, nil); a.Kind != cli.Refusal || a.Note.Cause != want {
			t.Errorf("%q: %+v; want %s", args, a, want)
		}
	}
}

// --counts keeps the numbers of the run. Where nobody knows whether the change passes, it does not end with 0: with no test
// that ran it says why, and with some it keeps no numbers, for they would read as a red.
func TestCounts(t *testing.T) {
	events := func(lines ...string) programs.Program {
		return func(args []string, _ string) sio.Result {
			if args[0] == "list" {
				return sio.Result{}
			}
			return sio.Result{Stdout: strings.Join(lines, "\n")}
		}
	}
	ev := func(action, test string) string {
		return `{"Action":"` + action + `","Package":"m/` + strings.ToLower(test[4:5]) + `","Test":"` + test + `"}`
	}
	unknown := func(why string) string {
		return `{"ran":0,"passed":0,"failed":0,"not_run":0,"why":"` + why + `"}`
	}
	all := map[string]string{"go.mod": "module m\n\ngo 1.24\n\n// changed\n"}
	list := programs.Line("go", goListArgs())
	for _, c := range []struct {
		name    string
		changed map[string]string
		teach   func(p *programs.Fake)
		want    string // "" for none; a reason that ends with "..." is only the start
		exit    int
	}{
		{"passed, failed and not run", all, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA"), ev("fail", "TestA2"), ev("skip", "TestB")))
		}, `{"ran":2,"passed":1,"failed":1,"not_run":1}`, 1},
		{"green, with one not run", all, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA"), ev("pass", "TestA2"), ev("skip", "TestB")))
		}, `{"ran":2,"passed":2,"failed":0,"not_run":1}`, 0},
		{"a package that does not build", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.TeachProgram("go", events(`{"Action":"fail","Package":"m/b"}`))
		}, `{"ran":1,"passed":0,"failed":1,"not_run":0}`, 1},
		{"go cannot read the module", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.Teach(list, sio.Result{Exit: 1, Stderr: "c/c.go:3:8: package gone is not in std\n"})
		}, `{"ran":1,"passed":0,"failed":1,"not_run":0}`, 1},
		{"a text alone", map[string]string{"README.md": "# Hello\n"}, nil,
			`{"ran":0,"passed":0,"failed":0,"not_run":0,"why":"SE finds no test that reads the changed files"}`, 0},
		{"code that no test uses, in a package with tests", map[string]string{"a/new.go": "package a\n\nfunc new1() {}\n"}, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA"), ev("fail", "TestA2")))
		}, `{"ran":2,"passed":1,"failed":1,"not_run":0}`, 1},
		{"code of a package with no test", map[string]string{"d/d.go": "package d\n\nfunc D() {}\n", "README.md": "# Hello\n"}, nil,
			unknown("code changed, and no test was chosen for it, nor has its folder one: d/d.go; write a test for it"), exitNotRun},
		{"only comments and spaces of code", map[string]string{"a/a.go": "// Package a is new.\npackage a\n\n// F is new.\nfunc F() int {\n\treturn 0 // new\n}\n"}, nil,
			unknown("only comments or spaces of the code changed"), 0},
		{"a script that no test reads", map[string]string{"tools/a.sh": "true\n", "README.md": "# Hello\n"}, nil,
			unknown("code changed, and no test was chosen for it, nor has its folder one: tools/a.sh; write a test for it"), exitNotRun},
		{"nothing changed", nil, nil, unknown("no file changed"), exitNotRun},
		{"each test skipped itself", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("skip", "TestB")))
		}, unknown("no chosen test gave a result: c/c.go"), exitNotRun},
		{"a package at its time limit", all, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA"), `{"Action":"output","Package":"m/a","Output":"panic: test timed out after 10m0s\n"}`,
				`{"Action":"fail","Package":"m/a"}`, ev("pass", "TestB")))
		}, "", 1},
		{"the machine killed a test", all, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA"), ev("pass", "TestA2"), `{"Action":"output","Package":"m/b","Output":"signal: killed\n"}`,
				`{"Action":"fail","Package":"m/b"}`))
		}, "", 1},
		{"the machine killed one, and another failed", all, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA"), ev("fail", "TestA2"), `{"Action":"output","Package":"m/b","Output":"signal: killed\n"}`,
				`{"Action":"fail","Package":"m/b"}`))
		}, `{"ran":2,"passed":1,"failed":1,"not_run":1}`, 1},
		{"go has no temp folder", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.Teach(list, sio.Result{Exit: 1, Stderr: "go: creating work dir: stat /gone: no such file or directory\n"})
		}, unknown("go tests did not run: ..."), exitNotRun},
		{"go has no memory", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.Teach(list, sio.Result{Exit: 1, Stderr: "fatal error: out of memory\nruntime/panic.go:1245\n"})
		}, unknown("go tests did not run: ..."), exitNotRun},
		{"a page", map[string]string{"flow.html": "<script></script>\n"}, nil,
			unknown("code changed, and no test was chosen for it, nor has its folder one: flow.html; write a test for it"), exitNotRun},
		{"python with no testmon", map[string]string{"tests/test_fee.py": "def test_fee(): pass\n"}, func(p *programs.Fake) {
			p.TeachProgram("pytest", func([]string, string) sio.Result {
				return sio.Result{Exit: 4, Stderr: "pytest: error: unrecognized arguments: --testmon\n"}
			})
		}, unknown("python tests did not run: pytest-testmon is not installed; pip install pytest-testmon..."), exitNotRun},
		{"a test failed, and python has no tool", map[string]string{"c/c.go": changedC, "tests/test_fee.py": "def test_fee(): pass\n"},
			func(p *programs.Fake) {
				p.Missing("pytest")
				p.TeachProgram("go", events(ev("fail", "TestB")))
			}, `{"ran":1,"passed":0,"failed":1,"not_run":0}`, 1},
		{"a text alone, with tests.exit on", map[string]string{"README.md": "# Hello\n", "se.yaml": "components: {se: {config: {checks: {tests.exit: \"on\"}}}}\n"}, nil,
			`{"ran":0,"passed":0,"failed":0,"not_run":0,"why":"SE finds no test that reads the changed files"}`, 0},
		{"a data file of a suite-only test", map[string]string{"a/testdata/x.txt": "x\n", "a/a_test.go": "// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"}, nil, unknown("only tests of the release suite..."), exitNotRun},
		{"a table that no test says it reads", map[string]string{"a/tests/cases/S4.json": "[]\n", "README.md": "# Hello\n"}, nil,
			unknown("a file of the tests changed, and no test says that it reads it: a/tests/cases/S4.json; write // se: reads <path> into the test file that does"), exitNotRun},
		{"a text beside the tests", map[string]string{"a/tests/README.md": "# Hello\n"}, nil,
			`{"ran":0,"passed":0,"failed":0,"not_run":0,"why":"SE finds no test that reads the changed files"}`, 0},
		{"a table that a test reads", map[string]string{"a/tests/cases/S4.json": "[]\n", "a/a_test.go": "package a\n\n// se: reads tests/cases/*.json\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"}, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestA")))
		}, `{"ran":1,"passed":1,"failed":0,"not_run":0}`, 0},
		{"a table that nobody reads, beside a tested change", map[string]string{"a/tests/cases/S4.json": "[]\n", "c/c.go": changedC}, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestB")))
		}, "", exitNotRun},
		{"a table that a test reads, beside a tested change", map[string]string{"a/tests/cases/S4.json": "[]\n", "c/c.go": changedC, "b/b_test.go": "package b\n\n// se: reads ../a/tests/cases/*.json\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { G() }\n"}, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("pass", "TestB")))
		}, `{"ran":1,"passed":1,"failed":0,"not_run":0}`, 0},
		{"a new version of the flow tool", map[string]string{".flow/flow.html": "<script></script>\n"}, nil,
			unknown("SE finds no test that reads the changed files"), 0},
		{"no go", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) { p.Missing("go") }, unknown("go tests did not run: ..."), exitNotRun},
		{"one of two languages has no tool", map[string]string{"c/c.go": changedC, "tests/test_fee.py": "def test_fee(): pass\n"},
			func(p *programs.Fake) {
				p.Missing("pytest")
				p.TeachProgram("go", events(ev("pass", "TestB")))
			}, "", exitNotRun},
	} {
		x, p, base := joinedWorld(t, c.changed)
		p.TeachProgram("go", events())
		if c.teach != nil {
			c.teach(p)
		}
		if err := x.Files.Write(countsFile, []byte(`{"ran":9}`), owner); err != nil { // of a run before
			t.Fatal(err)
		}
		a := Test(x, []string{"--since", base, "--counts"}, nil)
		var want map[string]any
		if c.want != "" {
			if err := json.Unmarshal([]byte(c.want), &want); err != nil {
				t.Fatal(err)
			}
		}
		counts := countsOf(t, x)
		if start, ok := strings.CutSuffix(fmt.Sprint(want["why"]), "..."); ok && strings.HasPrefix(fmt.Sprint(counts["why"]), start) {
			counts["why"] = want["why"]
		}
		if counts != nil && counts["ran"] == 0.0 { // how many were chosen says the answer
			delete(counts, "not_run")
			delete(want, "not_run")
		}
		got, _ := json.Marshal(counts)
		if w, _ := json.Marshal(want); string(got) != string(w) || a.Exit != c.exit || a.Kind != cli.Done {
			t.Errorf("%s: counts %s, exit %d; want %s, %d\n%+v", c.name, got, a.Exit, w, c.exit, a)
		}
	}
}

// A choice of tests that breaks is a red for a merge, with the cause, and never a change with nothing to test. When the machine is at
// fault, there is no result.
func TestABrokenChoiceIsNoPassOfAMerge(t *testing.T) {
	for where, x := range brokenWorlds(t) {
		a := Test(x, []string{"--counts"}, nil)
		got := countsOf(t, x)
		if a.Exit != exitFailed || got["ran"] != 1.0 || got["failed"] != 1.0 || got["passed"] != 0.0 || !strings.Contains(fmt.Sprintf("%+v", a.Warnings), "planted in "+where) {
			t.Errorf("%s: exit %d, counts %v, %+v; want one failed and the cause", where, a.Exit, got, a.Warnings)
		}
	}
	// a break outside the reading of the types: in the list of the files, and in the reading of the changed code after the tests ran
	for name, spoil := range map[string]func(sio.IO) sio.IO{
		"the first look at the files": func(x sio.IO) sio.IO { x.VCS = &noFiles{VersionControl: x.VCS}; return x },
		"the changed code":            func(x sio.IO) sio.IO { x.VCS = &lateBreak{VersionControl: x.VCS}; return x },
	} {
		x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n",
			"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"})
		_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 2 }\n"))
		a := Test(spoil(x), []string{"--counts"}, nil)
		if got := countsOf(t, x); a.Exit != exitFailed || got["failed"] != 1.0 || !strings.Contains(fmt.Sprintf("%+v", a.Warnings), "planted") {
			t.Errorf("%s: exit %d, counts %v, %+v; want a red with the cause", name, a.Exit, got, a.Warnings)
		}
	}
	x := brokenWorlds(t)["the comparison"]
	x.VCS = planted{x.VCS, "fatal error: out of memory"}
	if a := Test(x, []string{"--counts"}, nil); a.Exit == 0 || countsOf(t, x)["ran"] != 0.0 {
		t.Errorf("no memory: exit %d, counts %v; want no result", a.Exit, countsOf(t, x))
	}
}

// noFiles breaks at the first look at the files of the repository: the choice of the tests has that one.
type noFiles struct {
	sio.VersionControl
	n int
}

func (f *noFiles) Files(ref string) ([]string, error) {
	if f.n++; f.n == 1 {
		panic("planted")
	}
	return f.VersionControl.Files(ref)
}

// lateBreak breaks at the second look at the old text of a file: the choice of the tests has had the first one.
type lateBreak struct {
	sio.VersionControl
	n int
}

func (l *lateBreak) Show(ref, p string) ([]byte, error) {
	if l.n++; l.n > 1 {
		panic("planted")
	}
	return l.VersionControl.Show(ref, p)
}

// A test can read a file outside its Go module: a change of that file alone chooses it, against a commit.
func TestSinceAsksGoOfAFileOutsideTheModule(t *testing.T) {
	x, base := outsideWorld(t, "pass")
	a := Test(x, []string{"--since", base, "--counts"}, nil)
	if got, _ := json.Marshal(countsOf(t, x)); string(got) != `{"failed":0,"not_run":0,"passed":1,"ran":1}` || a.Exit != 0 {
		t.Errorf("counts %s\n%+v", got, a)
	}
}

// outsideWorld has a commit since base that changes a file alone that a test of the module in se/ reads; the test ends with result.
func outsideWorld(t *testing.T, result string) (sio.IO, string) {
	t.Helper()
	const text = "package a\n\nimport \"testing\"\n\n// se: reads ../../flow.yaml\n\nfunc TestFlow(t *testing.T) {}\n"
	x, tree, p, _ := goWorld(t)
	seed := func(f, text string) {
		if err := tree.Seed(f, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"go.mod", "a/a.go", "a/a_test.go", "b/b.go", "b/b_test.go", "c/c.go"} {
		if err := x.Files.Remove(f, ""); err != nil {
			t.Fatal(err)
		}
	}
	seed("se/go.mod", "module m\n\ngo 1.24\n")
	seed("se/a/a_test.go", text)
	seed("flow.yaml", "a: 1\n")
	if _, err := x.VCS.Commit("base", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	base, _ := x.VCS.Tip("HEAD")
	seed("flow.yaml", "a: 2\n")
	if _, err := x.VCS.Commit("joined", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if strings.Contains(strings.Join(args, " "), "test -json -count") {
			return sio.Result{Stdout: `{"Action":"` + result + `","Package":"m/a","Test":"TestFlow"}`}
		}
		return sio.Result{Stdout: `{"ImportPath": "m/a", "Dir": "/r/se/a", "TestGoFiles": ["a_test.go"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a"]}`}
	})
	return x, base
}

// The joined change breaks a test. Whatever door fails in the run, the merge does not pass, and the answer names the failed test or
// the fault. So it is with a changed file that no language owns: then SE asks for the modules of the repository first.
func TestAFaultIsNoPassOfAMerge(t *testing.T) {
	for name, world := range map[string]func() (sio.IO, string){
		"a change of code": func() (sio.IO, string) {
			x, p, base := joinedWorld(t, map[string]string{"c/c.go": changedC})
			var runs []string
			p.TeachProgram("go", goPasses(&runs, map[string]bool{"m/b.TestB": true}))
			return x, base
		},
		"a change outside the module": func() (sio.IO, string) { return outsideWorld(t, "fail") },
	} {
		faults.Each(t, func(d *faults.Doors) {
			x, base := world()
			a := Test(d.Wrap(x), []string{"--since", base, "--counts"}, nil)
			told := fmt.Sprintf("%+v", a)
			if a.Kind == cli.Done && a.Exit == 0 {
				t.Errorf("%s: %s fails, and the merge passes: %s", name, d.Last, told)
			}
			if !strings.Contains(told, ": fail") && !strings.Contains(told, faults.Err.Error()) {
				t.Errorf("%s: %s fails, and nothing tells it: %s", name, d.Last, told)
			}
		})
	}
}

// The counts of a merge take no pass from before: a kept one does not see each file that its test reads.
func TestCountsTakeNoKeptPass(t *testing.T) {
	x, p, base := joinedWorld(t, map[string]string{"c/c.go": changedC})
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	for range 2 {
		Test(x, []string{"--since", base, "--counts"}, nil)
		if got := countsOf(t, x); got["ran"] != 1.0 {
			t.Errorf("%v", got)
		}
	}
	if Test(x, []string{"--since", base}, nil); len(runs) != 2 {
		t.Errorf("without --counts it runs again what passed: %q", runs)
	}
}

// Only what the compiler and SE read as a comment is one: a directive, the output of an example and the code of cgo are not.
func TestSameCode(t *testing.T) {
	const was = "package a\n\n// F gives 1.\nfunc F() int { return 1 }\n"
	for now, want := range map[string]bool{
		"package a\n\n/* new */ func F() int {\n\treturn 1 // one\n}\n":          true,
		"package a\n\nfunc F() int { return 1 }\n":                               true,
		"package a\n\n// F gives 1.\nfunc F() int { return 2 }\n":                false,
		"package a\n\n// F gives 1.\nfunc F() string { return `1` }\n":           false,
		"package a\n\n// F gives 1.\n//go:noinline\nfunc F() int { return 1 }\n": false,
		"//go:build linux\n\npackage a\n\nfunc F() int { return 1 }\n":           false,
		"package a\n\n//line b.go:1\nfunc F() int { return 1 }\n":                false,
		"package a\n\n// se: reads x.md\nfunc F() int { return 1 }\n":            false,
		"package a\n\n// F gives 1.\nfunc F() int { return 1 }\n// Output: 2\n":  false,
		"package a\n\n// F gives 1.\nfunc F( int { return 1 }\n":                 false,
	} {
		if got := sameCode([]byte(was), []byte(now)); got != want {
			t.Errorf("%q: %v", now, got)
		}
	}
	const c = "package a\n\n// int x;\nimport \"C\"\n"
	if sameCode([]byte(c), []byte(strings.Replace(c, "x", "y", 1))) {
		t.Error("the code of cgo is no comment")
	}
}
