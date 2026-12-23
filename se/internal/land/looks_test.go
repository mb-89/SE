package land

import (
	"strings"
	"testing"
	"time"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/io/clock"
)

// A look stops no push, to the dev branch or of a card. The push names the looks that nobody did, for SE asks for them no more
// after it. What an agent looked at is one line, and only the place that does not fit has a name in it, with its issue.
// serves: F37.c, F64.c
func TestALookStopsNoPush(t *testing.T) {
	for _, flow := range []bool{false, true} {
		x, tree, g := world(t)
		x.Clock = clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
		seed := func(p, s string) {
			if err := tree.Seed(p, []byte(s)); err != nil {
				t.Fatal(err)
			}
		}
		save := func(msg string) {
			t.Helper()
			if _, err := g.CommitAll(msg, false); err != nil {
				t.Fatal(err)
			}
		}
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		const reqs, needs = "docs/requirements.md", "- R1: the pump is quiet (serves UC1)\n- R2: the pump has a chair (serves UC1)\n- R3: the pump is warm (serves UC1)\n"
		seed(reqs, needs)
		seed("docs/use-cases.md", "- UC1: a person rests beside the pump\n")
		if flow {
			seed(".flow/flow.html", "the flow tool")
		}
		save("the chain")
		far(t, g)
		if err := g.CheckoutNew("work/P1"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := checks.Line(x); err != nil { // SE looked at the project here first
			t.Fatal(err)
		}
		seed("docs/use-cases.md", "- UC1: a person sleeps beside the pump\n")
		save("a new word")
		x.Env = map[string]string{"SE_CHAT": "c1"}
		if a := checks.Fits(x, []string{"R1", "--why", "quiet is quiet", "R2", "--issue", "12"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		a := Push(x, schema(), "")
		const line = "\n2 looks by an agent, each with its reason; for the person: R2 does not fit UC1, see issue #12; se check --trace lists them"
		if said := notesOf(a); a.Kind != cli.Done || !strings.Contains(a.Result, line) || strings.Contains(a.Result+said, "quiet is quiet") ||
			!strings.Contains(said, "look again at R3") || !strings.Contains(said, "SE asks for it no more once main has this") {
			t.Errorf("flow %v: %+v", flow, a)
		}
	}
}

// notesOf gives every note of the answer as one text.
func notesOf(a cli.Answer) string {
	var out []string
	for _, n := range append(a.Each, a.Warnings...) {
		out = append(out, n.Cause)
	}
	return strings.Join(out, "\n")
}
