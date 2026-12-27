package testsel

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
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

// --counts keeps the numbers of the run. A run that says nothing of the change keeps none, and does not end with 0.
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
	all := map[string]string{"go.mod": "module m\n\ngo 1.24\n\n// changed\n"}
	list := programs.Line("go", goListArgs())
	for _, c := range []struct {
		name    string
		changed map[string]string
		teach   func(p *programs.Fake)
		want    string // "" for none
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
		{"code that no test uses", map[string]string{"a/new.go": "package a\n\nfunc new1() {}\n"}, nil, "", exitNotRun},
		{"a script that no test reads", map[string]string{"tools/a.sh": "true\n", "README.md": "# Hello\n"}, nil, "", exitNotRun},
		{"a start file that no test reads", map[string]string{"RUNME.cmd": "true\n"}, nil, "", exitNotRun},
		{"nothing changed", nil, nil, "", exitNotRun},
		{"each test skipped itself", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.TeachProgram("go", events(ev("skip", "TestB")))
		}, "", exitNotRun},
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
		}, "", exitNotRun},
		{"go has no memory", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) {
			p.Teach(list, sio.Result{Exit: 1, Stderr: "fatal error: out of memory\nruntime/panic.go:1245\n"})
		}, "", exitNotRun},
		{"a page", map[string]string{"flow.html": "<script></script>\n"}, nil, "", exitNotRun},
		{"a test failed, and python has no tool", map[string]string{"c/c.go": changedC, "tests/test_fee.py": "def test_fee(): pass\n"},
			func(p *programs.Fake) {
				p.Missing("pytest")
				p.TeachProgram("go", events(ev("fail", "TestB")))
			}, `{"ran":1,"passed":0,"failed":1,"not_run":0}`, 1},
		{"a text alone, with tests.exit on", map[string]string{"README.md": "# Hello\n", "se.yaml": "components: {se: {config: {checks: {tests.exit: \"on\"}}}}\n"}, nil,
			`{"ran":0,"passed":0,"failed":0,"not_run":0,"why":"SE finds no test that reads the changed files"}`, 0},
		{"a data file of a suite-only test", map[string]string{"a/testdata/x.txt": "x\n", "a/a_test.go": "// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"}, nil, "", exitNotRun},
		{"no go", map[string]string{"c/c.go": changedC}, func(p *programs.Fake) { p.Missing("go") }, "", exitNotRun},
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
		got, _ := json.Marshal(countsOf(t, x))
		if w, _ := json.Marshal(want); string(got) != string(w) || a.Exit != c.exit || a.Kind != cli.Done {
			t.Errorf("%s: counts %s, exit %d; want %s, %d\n%+v", c.name, got, a.Exit, w, c.exit, a)
		}
	}
}

// A test can read a file outside its Go module: a change of that file alone chooses it, against a commit.
func TestSinceAsksGoOfAFileOutsideTheModule(t *testing.T) {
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
			return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestFlow"}`}
		}
		return sio.Result{Stdout: `{"ImportPath": "m/a", "Dir": "/r/se/a", "TestGoFiles": ["a_test.go"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a"]}`}
	})
	a := Test(x, []string{"--since", base, "--counts"}, nil)
	if got, _ := json.Marshal(countsOf(t, x)); string(got) != `{"failed":0,"not_run":0,"passed":1,"ran":1}` || a.Exit != 0 {
		t.Errorf("counts %s\n%+v", got, a)
	}
}
