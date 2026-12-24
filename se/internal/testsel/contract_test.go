package testsel

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/programs"
)

// SelectAsk is Select for the tests of the ask.
func SelectAsk(x doorset.IO, ask Ask, base string, changed []string, tree string) (Outcome, error) {
	return selectTests(x, ask, base, changed, nil, tree, nil, extra{})
}

// The element tests of CK3.2. Its fifth test is the eighth of CK3.1,
// TestRippleStopsAtPassingContract, kept as it is.

// keptSuitePass runs the world of contractWorld once in full on c v1 (both tests pass and are kept), then changes
// c to v2 and asks for c's suite only, in the tree t2: the suite's result for v2 is kept, b does not run.
func keptSuitePass(t *testing.T, fail map[string]bool) (doorset.IO, *[]string) {
	t.Helper()
	x, tree, p := contractWorld(t)
	runs := &[]string{}
	p.TeachProgram("go", goPasses(runs, fail))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// v1\n"))
	if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1"); err != nil || o.Passed != 2 {
		t.Fatalf("v1: %+v %v", o, err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// v2\n"))
	if o, err := SelectAsk(x, Ask{Names: []string{"c"}}, "HEAD", []string{"c/c.go"}, "t2"); err != nil ||
		len(o.Tests) != 1 || o.Left["b/b_test.go::TestB"] != ReasonNotAsked {
		t.Fatalf("suite on v2: %+v %v", o, err)
	}
	return x, runs
}

// K-1 (the card, F29.c): a helper change with unchanged contract results leaves its users closed. The suite of c
// passed on v2 in an earlier call: b does not run, its reason is the contract.
func TestHelperChangeKeepsUsersClosed(t *testing.T) {
	x, runs := keptSuitePass(t, map[string]bool{})
	n := len(*runs)
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t3")
	if err != nil || len(*runs) != n || o.Left["b/b_test.go::TestB"] != ReasonContract {
		t.Fatalf("%+v %v %q", o, err, (*runs)[n:])
	}
}

// K-2 (C3): with no kept pass of the suite for the inputs now, the user runs; the suite is not added to the ask.
func TestNoKeptPassRunsUsers(t *testing.T) {
	x, tree, p := contractWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// v1\n"))
	if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1"); err != nil || o.Passed != 2 {
		t.Fatalf("v1: %+v %v", o, err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// v2\n"))
	o, err := SelectAsk(x, Ask{Names: []string{"b"}}, "HEAD", []string{"c/c.go"}, "t2")
	if err != nil || !slices.Equal(runs[2:], []string{"test -json -count=1 -run ^(TestB)$ m/b"}) {
		t.Fatalf("%+v %v %q", o, err, runs)
	}
}

// K-3 (C5): a suite test with a kept fail for the inputs now does not hold the contract: the user runs.
func TestFailedSuiteTestOpensUsers(t *testing.T) {
	fail := map[string]bool{}
	x, tree, p := contractWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, fail))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// v1\n"))
	if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1"); err != nil || o.Passed != 2 {
		t.Fatalf("v1: %+v %v", o, err)
	}
	fail["m/c.TestContract"] = true
	_ = tree.Seed("c/c.go", []byte("package c\n\n// v2\n"))
	if o, err := SelectAsk(x, Ask{Names: []string{"c"}}, "HEAD", []string{"c/c.go"}, "t2"); err != nil || o.Failed != 1 {
		t.Fatalf("suite fails: %+v %v", o, err)
	}
	o, err := SelectAsk(x, Ask{Names: []string{"b"}}, "HEAD", []string{"c/c.go"}, "t3")
	if err != nil || runs[len(runs)-1] != "test -json -count=1 -run ^(TestB)$ m/b" || o.Passed != 1 {
		t.Fatalf("%+v %v %q", o, err, runs)
	}
}

// K-4 (C4): after the change of K-1, the PostToolUse hook's Pending gives no finding for b, nor for the suite.
func TestPendingSkipsClosedUser(t *testing.T) {
	x, runs := keptSuitePass(t, map[string]bool{})
	n := len(*runs)
	if f := pending(new(Kept), x, "c/c.go"); len(f) != 0 || len(*runs) != n {
		t.Fatalf("%+v %q", f, (*runs)[n:])
	}
}

// Q11.e: one side's contract is part of the other side's tests. A change of the contract alone runs the module's own
// suite and the tests of its users, though the users build from none of its files, and also when they passed before.
func TestContractChangeSelectsBothSides(t *testing.T) {
	const list = `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["contract_test.go"]}
{"ImportPath": "m/d", "Dir": "/r/d", "GoFiles": ["d.go"], "XTestGoFiles": ["d_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/c.test", "Dir": "/tmp/go-build", "Deps": ["m/c [m/c.test]", "testing"]}
{"ImportPath": "m/d.test", "Dir": "/tmp/go-build", "Deps": ["m/d", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "testing"]}
`
	for _, manifest := range []bool{false, true} { // the module c stands in modules.yaml, or has a module.yaml
		x, tree, p := contractWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: list})
		_ = tree.Seed("d/d.go", []byte("package d\n"))
		_ = tree.Seed("d/d_test.go", []byte("package d_test\n\nimport \"testing\"\n\nfunc TestD(t *testing.T) {}\n"))
		if manifest {
			tree.Delete("modules.yaml")
			_ = tree.Seed("c/module.yaml", []byte("template: manifest/1\nelement: c\n"))
		}
		commitAll(t, x, "the users")
		_ = tree.Seed("b/b.go", []byte("package b\n\n// changed\n"))
		if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"b/b.go"}, "t1"); err != nil || o.Passed != 1 {
			t.Fatalf("%+v %v", o, err)
		}
		runs = nil
		_ = tree.Seed("c/contract_test.go", []byte("package c\n\nimport \"testing\"\n\n// more\nfunc TestContract(t *testing.T) {}\n"))
		o, err := SelectAsk(x, AskAll(), "HEAD", []string{"b/b.go", "c/contract_test.go"}, "t2")
		all := strings.Join(runs, "\n")
		if err != nil || o.Passed != 2 || !strings.Contains(all, "TestContract") || !strings.Contains(all, "TestB") || strings.Contains(all, "TestD") {
			t.Errorf("module.yaml %v: %+v %v\n%s", manifest, o, err, all)
		}
		// The hook after an edit opens no test of a user: it says what the edited file itself touches.
		if f := pending(new(Kept), x, "c/contract_test.go"); len(f) > 1 {
			t.Errorf("module.yaml %v: the hook opened %+v", manifest, f)
		}
	}
}
