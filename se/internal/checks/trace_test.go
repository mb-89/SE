package checks

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/files"
)

// C30: the chains to a requirement, what serves only it, a gap for a requirement with no design, and a refusal for
// an id that is no item.
func TestTrace(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"reqs/R1.md":    "---\nid: R1\nkind: requirement\ntraces: []\n---\n",
		"reqs/R2.md":    "---\nid: R2\nkind: requirement\ntraces: []\n---\n",
		"reqs/R3.md":    "---\nid: R3\nkind: requirement\ntraces: []\n---\n",
		"design/D1.md":  "---\nid: D1\nkind: element\ntraces: [R1]\n---\n",
		"design/D2.md":  "---\nid: D2\nkind: element\ntraces: [R1, R2]\n---\n",
		"src/a.go":      "// traces: D1\npackage src\n",
		"src/a_test.go": "// traces: R1\npackage src\n",
	})
	want := "R1 -> D1 (design/D1.md) -> src/a.go\nR1 -> D2 (design/D2.md)\nR1 -> src/a_test.go\n" +
		"serves only R1: D1 (design/D1.md), src/a.go, src/a_test.go"
	if a := Trace(x, []string{"R1"}); a.Kind != cli.Done || a.Result != want {
		t.Fatalf("%q", a.Result)
	}
	if a := Trace(x, []string{"R3"}); a.Kind != cli.Done || a.Result != "R3: no design (a gap)" {
		t.Fatalf("%+v", a)
	}
	if a := Trace(x, []string{"R4"}); a.Kind != cli.Refusal || a.Note.Cause != "no item R4" || a.Note.Remedy != "se trace R1 or se trace R2 or se trace R3" {
		t.Fatalf("%+v", a)
	}
}

// The trace a person reads is of the tree as it is: a file that is gone is in no chain, a file with two lines of
// traces is in both, items that trace to each other end the chain, and a file with no item in it is no node to ask for.
func TestTraceOfTheTreeAsItIs(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"reqs/R1.md":  "---\nid: R1\nkind: requirement\ntraces: []\n---\n",
		"reqs/R2.md":  "---\nid: R2\nkind: requirement\ntraces: []\n---\n",
		"a/D1.md":     "---\nid: D1\nkind: element\ntraces: [R1, D2]\n---\n",
		"a/D2.md":     "---\nid: D2\nkind: element\ntraces: [D1]\n---\n",
		"notes.md":    "No item here: R1.\n",
		"src/both.go": "// traces: R1\n\npackage src\n\n// traces: R2\nvar A = 1\n",
		"src/gone.go": "// traces: R1\npackage src\n",
	})
	x.Files.(*files.Fake).Delete("src/gone.go")
	want := "R1 -> D1 (a/D1.md) -> D2 (a/D2.md)\nR1 -> src/both.go\nserves only R1: D1 (a/D1.md), D2 (a/D2.md)"
	if a := Trace(x, []string{"R1"}); a.Kind != cli.Done || a.Result != want {
		t.Errorf("R1:\n%s\nwant\n%s", a.Result, want)
	}
	if a := Trace(x, []string{"R2"}); a.Result != "R2 -> src/both.go\nserves only R2: nothing" {
		t.Errorf("R2: %q", a.Result)
	}
	if a := Trace(x, []string{"notes"}); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "no item notes") {
		t.Errorf("notes: %+v", a)
	}
	if a := Trace(x, nil); a.Kind != cli.Refusal || a.Note.Remedy != "se trace <id>" {
		t.Errorf("no id: %+v", a)
	}
}
