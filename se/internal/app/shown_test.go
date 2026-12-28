package app

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc"
)

// shownSteps is a process with a chapter whose steps are shown, and one with a real choice.
const shownSteps = `package model
uses: {
	"2.1": #Step & {name: "User stories", tags: "chapter-2": true, owns: ["ch2/a/"], holds: [{in: "ch2/a/", items: {prefix: "S", says: "one story"}}]}
	"2.2": #Step & {name: "Context", tags: "chapter-2": true, inputs: ["2.1"], owns: ["ch2/b/"], holds: [{in: "ch2/b/", sections: [{name: "Outside", says: "who"}]}]}
	"2.3": #Step & {tags: {"chapter-2": true, "gate-prep": true}, inputs: ["2.1", "2.2"], owns: ["ch2/gate-prep/"]}
	"gate-2": #Step & {kind: "gate", tags: "chapter-2": true, inputs: ["2.3"], owns: ["ch2/gate/"], holds: [{in: "ch2/gate/", verdict: true}]}
	"5.1": #Step & {name: "Pugh matrix", tags: {"chapter-5": true, asks: true}, inputs: ["2.2"], owns: ["ch5/a/"], holds: [{in: "ch5/a/", sections: [{name: "Winner", says: "which one"}]}]}
	"5.2": #Step & {tags: {"chapter-5": true, asks: true}, inputs: ["5.1"], owns: ["ch5/b/"]}
	"5.7": #Step & {tags: {"chapter-5": true, "gate-prep": true}, inputs: ["5.1", "5.2"], owns: ["ch5/gate-prep/"]}
	"gate-5": #Step & {kind: "gate", tags: "chapter-5": true, inputs: ["5.7"], owns: ["ch5/gate/"], holds: [{in: "ch5/gate/", verdict: true}]}
}
`

// serves: F8.c
// Each step of the first chapters is shown to the person as it ends, and nothing waits. SE knows what they saw, also after a new start of the
// session. The one yes at the gate takes all, and its text names what they did not see.
func TestTheStepsOfAChapterAreShown(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, shownSteps)
	x.Env["SE_CHAT"] = "c1"
	h := harness.NewFake(nil)
	h.Chats["c1"] = []string{} // the record is there
	x.Harness = h
	shown := func(step string, texts ...string) string {
		t.Helper()
		code, out, errs := run(x, "", step)
		for _, w := range append(texts, "go on without waiting") {
			if code != 0 || !strings.Contains(out, w) {
				t.Fatalf("se %s: %d %q; no %q in %q", step, code, errs, w, out)
			}
		}
		return out[strings.Index(out, "word for word, and go on without waiting:")+len("word for word, and go on without waiting:"):]
	}
	unseen := func(when string, want ...string) {
		t.Helper()
		if st, err := state.ReadStatus(x); err != nil || !slices.Equal(st.Unseen, want) || (len(want) > 0) != strings.Contains(strings.Join(st.Lines(), "\n"), "not seen by the person yet: ") {
			t.Errorf("%s: not seen %v, %v; want %v: %q", when, st.Unseen, err, want, st.Lines())
		}
	}
	write("ch2/a/a.md", "# Stories\n\n- S1: Rae rides at dusk, and the light turns on.\n- S2: Rae parks, and it turns off.\n")
	one := shown("2.1", "**User stories** is written. Nothing waits for you", "- Rae rides at dusk, and the light turns on.\n- Rae parks", "All the rest is in ch2/a/ (step 2.1, text ")
	unseen("nobody wrote", "2.1")
	h.Chats["c1"] = []string{agentRow("Done.\n\n" + one), personRow("fine, but call her Kim", nil)}
	write("ch2/b/b.md", "## Outside\n\nThe rider, and the road.\n")
	two := shown("2.2", "- Outside: The rider, and the road.")
	unseen("the first was seen, and that is on record", "2.2")
	h.Chats = map[string][]string{"c1": {agentRow(two)}} // a new session; the person says nothing to the second
	write("ch2/gate-prep/p.md", "handed over")
	ends(t, x, "", "2.3", "committed")
	write("ch2/gate/r.md", review("passed"))
	ends(t, x, "", "gate-2", "Your yes passes chapter 2. You have not seen 1 step of it yet: Context.\n")
	unseen("before the yes", "2.2")
	if _, err := x.VCS.CommitEmpty("the yes", mustBless(t, x, "gate-2")); err != nil {
		t.Fatal(err)
	}
	unseen("the yes to the gate takes them")
	h.Chats = map[string][]string{"c1": {}} // a step can be shown again

	write("ch2/a/a.md", "# Stories\n\n- S1: Kim rides at dusk.\n")
	shown("2.1", "- Kim rides at dusk.")
	unseen("another text", "2.1")
	again := shown("2.1", "the person did not see it in the chat yet", "- Kim rides at dusk.")
	h.Chats["c1"] = []string{agentRow("It is done. " + again[strings.Index(again, "(step 2.1"):]), personRow("what is the weather?", nil)}
	if got := state.SeenInChat(x); len(got) != 0 {
		t.Errorf("the mark alone shows nothing: %v", got)
	}
	write("se.yaml", "process.with-person: 0\n")
	unseen("a project that shows none")
}

// serves: F8.c, F61.d
// At a real choice the work goes on behind the proposal of the agent, marked, until the person types yes and its number. Their yes stands while
// the text is the same. The yes to the gate takes a choice that is still open, and its text says so.
func TestARealChoiceWaitsForNobody(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, shownSteps)
	x.Env["SE_CHAT"] = "c1"
	h := harness.NewFake(nil)
	h.Chats["c1"] = []string{} // the record is there
	x.Harness = h
	write("ch2/a/a.md", "- S1: Rae rides.\n")
	ends(t, x, "", "2.1", "committed")
	write("ch2/b/b.md", "## Outside\n\nThe rider, and the road.\n")
	ends(t, x, "", "2.2", "committed")
	write("ch5/a/a.md", "## Winner\n\nThe sensor beats the switch.\n")
	_, out, errs := run(x, "", "5.1")
	yes := regexp.MustCompile(`yes 51\d\d`).FindString(out)
	if !strings.Contains(out, "**What it is.** Pugh matrix: a real choice of yours.") || !strings.Contains(out, "- Winner: The sensor beats the switch.") || yes == "" || !strings.Contains(errs, "only the person says yes to 5.1") {
		t.Fatalf("the choice: %q %q", out, errs)
	}
	text := out[strings.Index(out, "**What it is.**"):regexp.MustCompile(`type: yes \d+`).FindStringIndex(out)[1]]
	if n := len(strings.Fields(text)); n > 120 {
		t.Errorf("%d words: %s", n, text)
	}
	is := func(when string, open []string, mark string) {
		t.Helper()
		st, err := state.ReadStatus(x)
		if lines := strings.Join(st.Lines(), "\n"); err != nil || !slices.Equal(st.Choices, open) || strings.Contains(lines, "on an open choice: ") != (mark != "") || !strings.Contains(lines, mark) {
			t.Errorf("%s: open %v, %v; want %v, %q in %q", when, st.Choices, err, open, mark, st.Lines())
		}
	}
	is("open", []string{"5.1"}, "on an open choice: 5.1 waits for the yes of the person; se 5.1 says how")
	write("ch5/b/b.md", "the next, on the proposal")
	ends(t, x, "", "5.2", "**What it is.** Step 5.2: a real choice of yours.")
	_, two, _ := run(x, "", "5.2")
	two = two[strings.Index(two, "**What it is.**"):regexp.MustCompile(`type: yes \d+`).FindStringIndex(two)[1]]
	yes2 := regexp.MustCompile(`yes 52\d\d`).FindString(two)
	is("the work went on", []string{"5.1", "5.2"}, "on 5.1 stand: 5.2")
	h.Chats["c1"] = []string{agentRow(text), agentRow("I take it myself: " + yes)}
	run(x, "", "5.1")
	is("the agent typed it", []string{"5.1", "5.2"}, "5.1, 5.2 wait")
	h.Chats["c1"] = []string{agentRow(strings.Replace(text, "The sensor beats the switch.", "", 1)), personRow(yes, nil)}
	if _, _, errs := run(x, "", "5.1"); !strings.Contains(errs, "your message left out a part of what their yes takes") {
		t.Errorf("a message without the proposal: %q", errs)
	}
	is("a yes to a text without the proposal", []string{"5.1", "5.2"}, "5.1, 5.2 wait")
	both := []string{agentRow("Two questions.\n\n" + text + "\n\n" + two), personRow(yes+" and "+yes2[4:], nil), agentRow("Good."), personRow("The next chapter is not to be long, but fine.", nil)}
	h.Chats["c1"] = both
	back := x.VCS.(*vcs.Fake)
	if err := back.CheckoutNew("both"); err != nil {
		t.Fatal(err)
	}
	write("ch2/gate-prep/p.md", "handed over, while two answers are there") // any step takes the answers
	ends(t, x, "", "2.3", "5.2 is taken by the person in the chat\ncommitted")
	is("both answered in one message", nil, "")
	if err := back.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	h.Chats["c1"] = []string{agentRow(text), personRow(yes, nil), personRow("no, not 5.1", nil)}
	run(x, "", "5.1")
	is("taken back by name", []string{"5.1", "5.2"}, "5.1, 5.2 wait")
	h.Chats["c1"] = []string{agentRow(text), personRow(yes, nil)}
	ends(t, x, "", "5.1", "5.1 is taken by the person in the chat")
	is("their yes", []string{"5.2"}, "5.2 waits")
	if st, _ := state.ReadStatus(x); st.ChosenBy["5.1"].Word != vc.ByWords || !st.Is("5.2", "green") {
		t.Errorf("the record: %+v, green %v", st.ChosenBy["5.1"], st.Green)
	}
	ends(t, x, "", "5.1", "up to date")

	write("ch5/gate-prep/p.md", "handed over")
	ends(t, x, "", "5.7", "committed")
	write("ch5/gate/r.md", review("passed"))
	_, out, _ = run(x, "", "gate-5")
	for _, w := range []string{"It also takes what an agent chose for you: step 5.2.", "the open choice 5.2: the next, on the proposal."} {
		if !strings.Contains(out, w) {
			t.Errorf("the text of the gate lacks %q:\n%s", w, out)
		}
	}
	if _, err := x.VCS.CommitEmpty("the yes", mustBless(t, x, "gate-5")); err != nil {
		t.Fatal(err)
	}
	is("the yes to the gate takes the rest", nil, "")
	write("ch5/a/a.md", "## Winner\n\nThe switch, after all.\n")
	if _, out, _ = run(x, "", "5.1"); strings.Contains(out, "type: "+yes) || !strings.Contains(out, "The switch, after all.") {
		t.Errorf("another proposal: %q", out)
	}
	is("another proposal", []string{"5.1"}, "on an open choice: 5.1 waits")
}

// mustBless gives the lines of the merge of the blessed issue of the gate.
func mustBless(t *testing.T, x sio.IO, gate string) sio.Trailers {
	t.Helper()
	ts, err := outputs.Blessed(x.VCS.(*vcs.Fake), gate)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

// serves: F8.c
// The flow tool squashes a card into one commit: for each step it keeps the newest checkpoint with its line SE-Review. The yes to a choice
// stands after it. A choice that changed after the yes to the gate, in the same squash, is open.
func TestAChoiceOutlivesASquash(t *testing.T) {
	for _, later := range []bool{false, true} {
		x, write := gates(t, nil, false)
		g := x.VCS.(*vcs.Fake)
		write(fivesteps.Path, shownSteps)
		if _, err := g.Commit("the process", nil, []string{fivesteps.Path}); err != nil {
			t.Fatal(err)
		}
		if err := g.CheckoutNew("card"); err != nil {
			t.Fatal(err)
		}
		for _, s := range [][3]string{{"2.1", "ch2/a/a.md", "- S1: Rae rides.\n"}, {"2.2", "ch2/b/b.md", "## Outside\n\nThe rider, and the road.\n"}, {"5.1", "ch5/a/a.md", "## Winner\n\nThe sensor beats the switch.\n"},
			{"5.2", "ch5/b/b.md", "the next"}, {"5.7", "ch5/gate-prep/p.md", "handed over"}, {"gate-5", "ch5/gate/r.md", review("passed")}} {
			write(s[1], s[2])
			ends(t, x, "", s[0], "committed")
		}
		if later {
			if _, err := g.CommitEmpty("the yes", mustBless(t, x, "gate-5")); err != nil {
				t.Fatal(err)
			}
			write("ch5/a/a.md", "## Winner\n\nThe switch, after all.\n")
			ends(t, x, "", "5.1", "committed")
		} else if a := state.BlessStep(x, "5.1", vc.ByWords); !strings.Contains(a.Result, "5.1 is taken") {
			t.Fatal(a)
		}
		before, err := state.ReadStatus(x)
		if err != nil || slices.Contains(before.Choices, "5.1") != later {
			t.Fatalf("later %v: %v %v", later, before.Choices, err)
		}
		own, _, err := g.Trailed("main..card", vc.TrailerStep)
		if err != nil {
			t.Fatal(err)
		}
		trailers := outputs.Squashed(own, sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#9"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-24T21:08:00Z"}})
		if later { // a squash by hand keeps every line, oldest first
			trailers = nil
			for _, c := range slices.Backward(own) {
				trailers = append(trailers, c.Trailers...)
			}
		}
		text := map[string]string{}
		for _, p := range []string{"ch2/a/a.md", "ch2/b/b.md", "ch5/a/a.md", "ch5/b/b.md", "ch5/gate-prep/p.md", "ch5/gate/r.md"} {
			b, _ := x.Files.Read(p)
			text[p] = string(b)
		}
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		for p, b := range text {
			write(p, b)
		}
		if _, err := g.Commit("Merge card", trailers, slices.Sorted(maps.Keys(text))); err != nil {
			t.Fatal(err)
		}
		if st, err := state.ReadStatus(x); err != nil || slices.Contains(st.Choices, "5.1") != later || !st.Is("5.1", "green") {
			t.Errorf("later %v, squashed: open %v, green %v, %v", later, st.Choices, st.Green, err)
		}
	}
}

// serves: F8.c
// The short text holds what the step says: an item with all its lines, the rows of a table with their heads, no code, and the word of a step that
// is left out.
func TestTheShortTextOfAStep(t *testing.T) {
	text := "---\nid: x\n---\n# Outside\n\n| Who | What |\n| --- | --- |\n| Rider | rides |\n\n```mermaid\nflowchart LR\n```\n- S1: As a rider I want\n  the light at dusk,\n  but never by day.\n1. first\n\nA paragraph\nof two lines.\n"
	want := []string{"Who: Rider; What: rides", "S1: As a rider I want the light at dusk, but never by day.", "first", "A paragraph of two lines."}
	if got := sentences(text); !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	x, write := gates(t, nil, false)
	write("ch5/a/a.md", "Skipped: the choice holds.\n")
	got, err := shortOf(x, state.Step{ID: "5.2", Owns: []string{"ch5/a/"}, End: "choice"})
	if err != nil || !slices.Equal(got, []string{"The agent wants to leave this step out. Skipped: the choice holds."}) {
		t.Errorf("a step that is left out: %q %v", got, err)
	}
}
