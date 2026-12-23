package checks

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// se check --all lists what the status bar counts: the findings of the other parts too, and says that they stop no push.
func TestCheckAllListsTheFindingsOfTheOtherParts(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	if a := Check(x, []string{"--all"}); strings.Contains(a.Result, "stop no push") {
		t.Fatalf("no other part has a finding: %s", a.Result)
	}
	p, err := x.Hub.Port("items")
	if err != nil {
		t.Fatal(err)
	}
	f := &msg.Finding{Type: "finding", V: 1, ID: "itm-001@docs/a.md#gone", Rule: "itm-001", Severity: "error", Path: "docs/a.md", Line: 4,
		Cause: "the link [[NOPE1]] names no item", Expectation: "each link names an item", Remedy: "correct the link", Link: "se help itm-001"}
	if err := p.Write("findings/items", f); err != nil {
		t.Fatal(err)
	}
	a := Check(x, []string{"--all"})
	if want := "and 1 open in the project, which stop no push:\ndocs/a.md:4: itm-001 error (the link [[NOPE1]] names no item)"; !strings.Contains(a.Result, want) {
		t.Errorf("got\n%s\nwant %q", a.Result, want)
	}
}
