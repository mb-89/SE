package testsel

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// The contract tests of programs/run for its caller, the instance checks (verification.md, CK3.1: programs/run 2).

// reply is a scripted answer of programs/run with the text.
func reply(t *testing.T, text string) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(map[string]any{"answer": map[string]any{"type": "answer", "v": msg.Version("answer"),
		"text": text, "needs_person": false}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// selectOnHub runs a one-file change with the programs of x sent as programs/run on a fake hub, as the instance
// checks. The door under ViaHub knows no program: every run must go through the hub.
func selectOnHub(t *testing.T) (*fakehub.Hub, Outcome, error) {
	t.Helper()
	x, tree, _, _ := goWorld(t)
	h := fakehub.New(t, "checks")
	list, _ := json.Marshal(map[string]any{"args": map[string]any{"program": "go", "args": goListArgs()}})
	run, _ := json.Marshal(map[string]any{"args": map[string]any{"program": "go",
		"args": []string{"test", "-json", "-count=1", "-run", "^(TestB)$", "m/b"}}})
	build, _ := json.Marshal(map[string]any{"args": map[string]any{"program": "go", "args": goBuildArgs([]string{"m/c"})}})
	h.Script(fakehub.Call{Name: "programs/run", Ask: list, Reply: reply(t, goList)},
		fakehub.Call{Name: "programs/run", Ask: run, Reply: reply(t, `{"Action":"pass","Package":"m/b","Test":"TestB"}`+"\n")},
		fakehub.Call{Name: "programs/run", Ask: build, Reply: reply(t, `{"ImportPath": "m/c"}`)})
	x.Programs = ViaHub(programs.NewFake(), h.Port())
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1")
	return h, o, err
}

// Sends within assume: each ask the instance sends is one PR1's Runner takes, which refuses any ask outside
// assume before it runs (close({program: go | vale | jj, args: [...string]})).
func TestContractProgramsRunSendsWithinAssume(t *testing.T) {
	h, _, err := selectOnHub(t)
	if err != nil {
		t.Fatal(err)
	}
	made := h.Made()
	if len(made) != 3 {
		t.Fatalf("%d calls, want go list, go test and the build of c: %+v", len(made), made)
	}
	door := programs.NewFake()
	door.TeachProgram("go", func([]string, string) sio.Result { return sio.Result{} })
	r := programs.NewRunner(door)
	for _, c := range made {
		var q msg.Request
		if err := json.Unmarshal(c.Ask, &q); err != nil {
			t.Fatalf("ask %s: %v", c.Ask, err)
		}
		if _, err := r.Run(&q); err != nil {
			t.Errorf("outside assume: %s: %v", c.Ask, err)
		}
	}
}

// Takes the answer of example "vale on the changed prose": the scripted answers of programs/run are taken; the
// caller does not fail and reads the result from the answer's text.
func TestContractProgramsRunTakesTheAnswer(t *testing.T) {
	h, o, err := selectOnHub(t)
	if err != nil || o.Passed != 1 || len(o.Tests) != 1 || o.Tests[0].ID != "b/b_test.go::TestB" {
		t.Fatalf("%+v %v", o, err)
	}
	h.Done()
	// A refusal of programs/run is a note with the refusal's cause: in doubt, no Go test is affected (F29).
	x, tree, _, _ := goWorld(t)
	h = fakehub.New(t, "checks")
	h.Script(fakehub.Call{Name: "programs/run", Reply: json.RawMessage(
		`{"refused": {"cause": "go is not installed", "expectation": "go on the PATH", "remedy": "RUNME setup repair"}}`)})
	x.Programs = ViaHub(programs.NewFake(), h.Port())
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	o, err = SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t2")
	if err != nil || o.Selected != 0 || !strings.Contains(strings.Join(noteCauses(o), " "), "go is not installed") {
		t.Errorf("refused: %+v %v", o, err)
	}
	h.Done()
}

func noteCauses(o Outcome) []string {
	var out []string
	for _, n := range o.Notes {
		out = append(out, n.Cause)
	}
	return out
}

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
