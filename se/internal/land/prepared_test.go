package land

import (
	"strings"
	"testing"
	"time"

	"se/internal/checks/looks"
	"se/internal/cli"
	"se/internal/io/clock"
)

// A look that an agent prepared waits for the person. The push of a card takes it along, for the bless of the card is the yes.
// Nobody blesses a push to the dev branch, and after it the look is forgotten: so that push stops until the person said yes.
// serves: F37.c, F64.c
func TestAPreparedLookStopsOnlyAPushThatNobodyBlesses(t *testing.T) {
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
		const reqs, needs = "docs/requirements.md", "- R1: the pump is quiet (serves UC1)\n"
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
		if _, err := looks.Looks(x); err != nil { // SE looked at the project here first
			t.Fatal(err)
		}
		seed("docs/use-cases.md", "- UC1: a person sleeps beside the pump\n")
		save("a new word")
		if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+a.Note.Remedy+notesOf(a), "look again at R1") {
			t.Fatalf("flow %v, an open look: %+v", flow, a)
		}
		x.Env = map[string]string{"SE_CHAT": "c1"}
		if a := looks.Fits(x, []string{"R1", "--why", "quiet is quiet"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		a := Push(x, schema(), "", verify)
		if flow {
			if a.Kind != cli.Done || !strings.Contains(notesOf(a), "1 look waits for the yes of the person: R1 still fits UC1: quiet is quiet") {
				t.Errorf("the push of a card: %+v", a)
			}
			continue
		}
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+notesOf(a), "1 look waits for the yes of the person: R1 still fits UC1: quiet is quiet") {
			t.Errorf("the push to main: %+v", a)
		}
		x.Env = map[string]string{}
		if a := looks.Fits(x, []string{"--yes"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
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
