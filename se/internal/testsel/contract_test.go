package testsel

import (
	"slices"
	"testing"

	sio "se/internal/io"
)

// The element tests of CK3.2 (ch7/i2/packages/CK3.2.md, "Tests"). K-5 is CK3.1's S-8,
// TestRippleStopsAtPassingContract, kept as it is.

// keptSuitePass runs the world of contractWorld once in full on c v1 (both tests pass and are kept), then changes
// c to v2 and asks for c's suite only, in the tree t2: the suite's result for v2 is kept, b does not run.
func keptSuitePass(t *testing.T, fail map[string]bool) (sio.IO, *[]string) {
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
	if f := Pending(x, "c/c.go"); len(f) != 0 || len(*runs) != n {
		t.Fatalf("%+v %q", f, (*runs)[n:])
	}
}
