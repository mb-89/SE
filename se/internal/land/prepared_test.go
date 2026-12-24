package land

import (
	"strings"
	"testing"
	"time"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/io/clock"
)

// A place that fits, as an agent says, stops no push and shows nothing. One that does not fit waits for the person. The push of a card
// takes it along, for the bless of the card is the yes. Nobody blesses a push to the dev branch, and after it the look is forgotten:
// so that push stops until the person said yes.
// serves: F37.c, F64.c
func TestAMisfitStopsOnlyAPushThatNobodyBlesses(t *testing.T) {
	const waits = "1 look waits for the yes of the person: R1 does not fit UC1, see issue #7"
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
		const reqs, needs = "docs/requirements.md", "- R1: the pump is quiet (serves UC1)\n- R2: the pump is green (serves UC1)\n"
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
		if _, err := checks.Looks(x); err != nil { // SE looked at the project here first
			t.Fatal(err)
		}
		seed("docs/use-cases.md", "- UC1: a person sleeps beside the pump\n")
		save("a new word")
		if a := Push(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+a.Note.Remedy+notesOf(a), "look again at R1") {
			t.Fatalf("flow %v, an open look: %+v", flow, a)
		}
		x.Env = map[string]string{"SE_CHAT": "c1"}
		if a := checks.Fits(x, []string{"R1", "--issue", "7", "R2", "--why", "no colour changes"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		a := Push(x, schema(), "")
		if flow {
			if a.Kind != cli.Done || !strings.Contains(notesOf(a), waits) || strings.Contains(notesOf(a), "R2") {
				t.Errorf("the push of a card: %+v", a)
			}
			continue
		}
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+notesOf(a), waits) || strings.Contains(a.Note.Cause+notesOf(a), "R2") {
			t.Errorf("the push to main: %+v", a)
		}
		x.Env = map[string]string{}
		if a := checks.Fits(x, []string{"--yes"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		if a := Push(x, schema(), ""); a.Kind != cli.Done {
			t.Errorf("after the yes: %+v", a)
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
