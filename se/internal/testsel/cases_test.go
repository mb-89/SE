package testsel

import (
	"fmt"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/programs"
)

// A Go test that runs the cases of a table keeps the result of each: a case that passed counts as passed, one that failed
// as failed, and one that was skipped as not run. A pass that holds for the inputs of the Go test holds for its cases too,
// but not for one that changed since.
// serves: F29.b, F31.b
func TestACaseKeepsItsResult(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	x.Calls = sio.Calls{"E7.seen": SeenCall, "E7.holds": HoldsCall}
	table := func(more string) {
		_ = tree.Seed("tests/cases.yaml", []byte(`[
 {"id": "one", "serves": ["R1"], "status": "ready"},
 {"id": "two/b", "serves": ["R2"], "status": "ready"`+more+`},
 {"id": "three", "serves": ["R3"], "status": "ready"},
 {"id": "four", "serves": ["R4"], "status": "ready"}
]`))
	}
	table("")
	// both tests name the table that they run
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nvar table = \"../tests/cases.yaml\"\n\nfunc TestA(t *testing.T) {}\n\nfunc TestA2(t *testing.T) {}\n"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\nvar tables = \"../tests\"\n\nfunc TestB(t *testing.T) {}\n"))
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n- R3: c\n- R4: d\n"))
	// TestA and TestB run the same table, and each skips what the other runs
	ran := func(a, b string) {
		var out strings.Builder
		for _, l := range strings.Split(a+"\n"+b, "\n") {
			pkg, rest, _ := strings.Cut(l, " ")
			test, res, _ := strings.Cut(rest, " ")
			fmt.Fprintf(&out, "{\"Action\":%q,\"Package\":%q,\"Test\":%q}\n", res, pkg, test)
		}
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			if args[0] == "list" {
				return sio.Result{Stdout: goList}
			}
			return sio.Result{Stdout: out.String()}
		})
		x.Clock.(*clock.Fake).Advance(time.Minute)
	}
	ran("m/a TestA/one pass\nm/a TestA/two/b skip\nm/a TestA/three skip\nm/a TestA/four pass\nm/a TestA/other pass\nm/a TestA pass\nm/a TestA2 pass",
		"m/b TestB/one skip\nm/b TestB/two/b pass\nm/b TestB/three skip\nm/b TestB/four pass\nm/b TestB pass")
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine, R3 not run, R4 fine" {
		t.Fatalf("after the run: %s", got)
	}
	for _, r := range runs(x.Files)[0].Tests {
		if _, ok := r.Cases["other"]; ok {
			t.Errorf("a sub-test that is no case is kept: %+v", r)
		}
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n")) // b builds from c, a does not
	if got := reqStates(t, x); got != "R1 fine, R2 not run, R3 not run, R4 fine" {
		t.Errorf("after a change of c: %s", got)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n"))
	table(`, "text": "changed"`)
	if got := reqStates(t, x); got != "R1 fine, R2 not run, R3 not run, R4 fine" {
		t.Errorf("after a change of a case: %s", got)
	}
	ran("m/a TestA/one pass\nm/a TestA/four pass\nm/a TestA pass\nm/a TestA2 pass", "m/b TestB/two/b pass\nm/b TestB/four fail\nm/b TestB fail")
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine, R3 not run, R4 test failed" {
		t.Errorf("one fail wins: %s", got)
	}
}

// Many a sub-test has a common name. It is the case of a table only where its test reads this table; a case whose ID has a blank
// is found under the name that Go gives it.
// serves: F29.b, F31.b
func TestASubTestIsACaseOfItsOwnTable(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	x.Calls = sio.Calls{"E7.seen": SeenCall, "E7.holds": HoldsCall}
	_ = tree.Seed("tests/one.yaml", []byte(`[{"id": "empty", "serves": ["R1"], "status": "ready"}, {"id": "a full tank", "serves": ["R2"], "status": "ready"}]`))
	_ = tree.Seed("tests/two.yaml", []byte(`[{"id": "empty", "serves": ["R3"], "status": "ready"}]`))
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n- R3: c\n"))
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nvar table = \"../tests/one.yaml\"\n\nfunc TestA(t *testing.T) {}\n"))
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if args[0] == "list" {
			return sio.Result{Stdout: goList}
		}
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA/a_full_tank"}
{"Action":"skip","Package":"m/a","Test":"TestA/empty"}
{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB/empty"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`}
	})
	for _, c := range []struct{ b, want string }{
		{"", "R1 not run, R2 fine, R3 not run"}, // TestB/empty is no case
		{"var table = \"../tests/two.yaml\"\n", "R1 not run, R2 fine, R3 fine"},
	} {
		_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\n"+c.b+"\nfunc TestB(t *testing.T) {}\n"))
		x.Clock.(*clock.Fake).Advance(time.Minute)
		Test(x, []string{"--all"}, nil)
		if got := reqStates(t, x); got != c.want {
			t.Errorf("with %q: %s, want %s", c.b, got, c.want)
		}
	}
}

// pytest names a case by its parameter and Jest by its title.
// serves: F29.b, F31.b
func TestACaseOfPytestAndJest(t *testing.T) {
	x, write, out := feeWorld(t)
	write("docs/requirements.md", "# Requirements\n\n- R1: a\n- R2: b\n- R3: c\n")
	write("tests/test_fee.py", "def test_case(): pass\n")
	write("tests/fees.yaml", `[{"id": "first hour", "serves": ["R1"], "status": "ready"}, {"id": "max", "serves": ["R2"], "status": "ready"}]`)
	write("web/table.spec.js", "require('../tests/web.yaml')\n")
	write("tests/web.yaml", `[{"id": "a wide table", "serves": ["R3"], "status": "ready"}]`)
	*out = "PASSED tests/test_fee.py::test_case[first hour]\nFAILED tests/test_fee.py::test_case[max] - assert 1 == 2\n1 failed, 1 passed in 0.01s\n"
	x.Programs.(*programs.Fake).TeachProgram("jest", func([]string, string) sio.Result {
		return sio.Result{Stdout: `{"numTotalTests": 1, "testResults": [{"name": "/r/web/table.spec.js", "status": "passed", "assertionResults": [
 {"fullName": "the page a wide table", "title": "a wide table", "status": "passed"}]}]}`}
	})
	a := Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 test failed, R3 fine" {
		t.Errorf("%s\n%+v", got, a)
	}
}
