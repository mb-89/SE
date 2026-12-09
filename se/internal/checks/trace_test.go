package checks

import (
	"testing"

	"se/internal/cli"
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
