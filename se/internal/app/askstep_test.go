package app

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/vc"
)

// asking is a chapter in which the person decides at 5.1.
const asking = `package model
uses: {
	"5.1": #Step & {name: "Pugh matrix", owns: ["ch5/a/"], holds: [{in: "ch5/a/", sections: [{name: "Winner", says: "the candidate that wins"}], person: ["which candidate goes on"]}]}
	"5.2": #Step & {inputs: ["5.1"], owns: ["ch5/b/"]}
	"5.3": #Step & {inputs: ["5.1", "5.2"], owns: ["ch5/gate-prep/"]}
	"gate-5": #Step & {kind: "gate", inputs: ["5.3"], owns: ["ch5/gate/"], holds: [{in: "ch5/gate/", verdict: true}]}
}
`

// asker is a project in which the person decides at 5.1, with the record of the chat c1.
type asker struct {
	t     *testing.T
	x     sio.IO
	h     *harness.Fake
	write func(p, text string)
}

func startAsking(t *testing.T, process string) asker {
	t.Helper()
	x, write := gates(t, nil, false)
	a := asker{t, x, harness.NewFake(nil), write}
	a.x.Harness, a.x.Env["SE_CHAT"] = a.h, "c1"
	a.h.Chats["c1"] = []string{}
	a.process(process)
	return a
}

// process puts another process there.
func (a asker) process(text string) {
	a.t.Helper()
	a.write(fivesteps.Path, text)
	if _, err := a.x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		a.t.Fatal(err)
	}
}

func (a asker) status() state.Status {
	a.t.Helper()
	st, err := state.ReadStatus(a.x)
	if err != nil {
		a.t.Fatal(err)
	}
	return st
}

var (
	stepsText = regexp.MustCompile(`(?s)\*\*[^*\n]*: your word is needed\.\*\*.*say what you want instead`)
	gatesText = regexp.MustCompile(`(?s)\*\*What it is\.\*\*.*type: no \d+`)
	yesOf     = regexp.MustCompile(`type: (yes \d+)`)
)

// ask runs the step or the gate, which has to ask, and gives the text for the person, the yes that it asks for and all that SE says.
func (a asker) ask(id string) (text, yes, all string) {
	a.t.Helper()
	code, out, errs := run(a.x, "y\n", id)
	form := stepsText
	if strings.HasPrefix(id, "gate") {
		form = gatesText
	}
	text = form.FindString(out)
	m := yesOf.FindStringSubmatch(text)
	if code != 0 || m == nil {
		a.t.Fatalf("%s does not ask: %d %q %q", id, code, out, errs)
	}
	return text, m[1], out + errs
}

// chat puts the rows into the record of the chat.
func (a asker) chat(rows ...string) { a.h.Chats["c1"] = rows }

// done gives the project with 5.1 written and the question of it.
func (a asker) done(text string) (question, yes string) {
	a.t.Helper()
	a.write("ch5/a/a.md", "# Winner\n\n"+text+"\n")
	question, yes, _ = a.ask("5.1")
	return question, yes
}

// serves: F64.a, F64.b, F61.d
// A step in which the person decides is not done before their own word: it is found in the chat, on exactly this text, and an agent cannot give
// it. The work goes on behind it, and SE says that it is provisional. Another text asks again.
func TestAStepWaitsForTheWordOfThePerson(t *testing.T) {
	a := startAsking(t, asking)
	a.write("ch5/a/a.md", "# Winner\n\nThe sensor beats the switch.\n")
	text, yes, all := a.ask("5.1")
	if !strings.Contains(all, "committed") || !strings.Contains(all, "only the person decides at 5.1") || !strings.Contains(text, "- which candidate goes on") || !strings.Contains(text, "The sensor beats the switch.") {
		t.Errorf("the text: %q", all)
	}
	if st := a.status(); st.Is("5.1", "green") || !slices.Contains(st.HandIn, "5.1") || st.Next == nil || st.Next.ID != "5.2" {
		t.Errorf("before the word: %+v", st)
	}
	a.write("ch5/b/b.md", "the next work")
	ends(t, a.x, "", "5.2", "provisional: 5.1 waits for the word of the person; se 5.1 says how")
	for name, rows := range map[string][]string{"the agent": {agentRow(text), agentRow(yes)}, "no question": {personRow(yes, nil)}, "other words": {agentRow(text), personRow("no, the switch", nil)}} {
		a.chat(rows...)
		if a.ask("5.1"); a.status().Is("5.1", "green") {
			t.Errorf("%s: the step is done", name)
		}
	}
	a.chat(agentRow(text), personRow("no "+yes[4:], nil))
	ends(t, a.x, "", "5.1", "the person said no, and it waits")
	if a.status().Is("5.1", "green") {
		t.Error("a no: the step is done")
	}
	a.chat(agentRow(text), personRow(yes, nil))
	ends(t, a.x, "", "5.1", "5.1: passed, by the person in the chat")
	if st := a.status(); !st.Is("5.1", "green") || !st.Is("5.2", "green") || len(st.HandIn) > 0 || st.Blessed["5.1"].Word != vc.ByWords {
		t.Errorf("after the word: %+v", st)
	}
	if again, _ := a.done("The switch beats the sensor."); again == text || a.status().Is("5.1", "green") {
		t.Error("the word to the old text counts for the new one")
	}
}

// serves: F64.a, F61.d
// A yes that an agent writes into the record of the step is no word of the person.
func TestTheYesOfAnAgentIsNoWordOnAStep(t *testing.T) {
	a := startAsking(t, asking)
	a.done("The sensor beats the switch.")
	if r := state.BlessStep(a.x, "5.1", "agent"); r.Kind != cli.Done {
		t.Fatalf("the record of the agent: %+v", r)
	}
	if st := a.status(); st.Is("5.1", "green") || !slices.Contains(st.HandIn, "5.1") {
		t.Errorf("the yes of an agent ends the step: %+v", st)
	}
}

// serves: F64.a, F61.d
// The yes counts only below the whole text of SE, for a step and for a gate, and a later message of the person that does not plainly go on takes it back.
func TestAYesCountsForTheWholeTextAndUntilItIsTakenBack(t *testing.T) {
	for _, id := range []string{"5.1", "gate-5"} {
		a := startAsking(t, asking)
		text, yes := a.done("The sensor beats the switch.\n\nIt fails below zero degrees.")
		line := "It fails below zero degrees."
		if id == "gate-5" {
			a.toTheGate()
			text, yes, _ = a.ask(id)
			line = "**What you decide.**"
		}
		if !strings.Contains(text, line) {
			t.Fatalf("%s: the text has no %q: %s", id, line, text)
		}
		q := func(before string) string { return before + "\n\n" + text }
		for name, rows := range map[string][]string{
			"a line is missing":        {agentRow(strings.Replace(text, line, "", 1)), personRow(yes, nil)},
			"a line is another":        {agentRow(strings.Replace(text, line, "It never fails.", 1)), personRow(yes, nil)},
			"words between":            {agentRow(strings.Replace(text, line, line+" But that is rare.", 1)), personRow(yes, nil)},
			"words behind":             {agentRow(text + "\n\nI would say yes."), personRow(yes, nil)},
			"a short text after it":    {agentRow(text), agentRow("It never fails." + text[strings.LastIndex(text, "\n\n")-60:]), personRow(yes, nil)},
			"the switch instead":       {agentRow(text), personRow(yes, nil), personRow("I want the switch instead", nil)},
			"cancel":                   {agentRow(text), personRow(yes, nil), personRow("cancel that, wrong one", nil)},
			"good, and something else": {agentRow(text), personRow(yes, nil), personRow("ok, use the switch", nil)},
			"a sender in doubt":        {agentRow(text), personRow(yes, nil), personRow("the switch", map[string]any{"origin": nil})},
		} {
			a.chat(rows...)
			if a.ask(id); a.status().Is(id, "green") {
				t.Fatalf("%s: %s: the yes counts", id, name)
			}
		}
		a.chat(agentRow(strings.ReplaceAll(q("The work is done."), "\n", "\r\n")), personRow(yes, nil), personRow("Thanks, go on with 5.2.", nil))
		if code, out, errs := run(a.x, "", id); code != 0 || !a.status().Is(id, "green") || !strings.Contains(out, "your yes is taken for this: ") || !strings.Contains(out, "To take it back, ") {
			t.Errorf("%s: the whole text: %d %q %q", id, code, out, errs)
		}
	}
}

// toTheGate ends the steps after 5.1, and writes the report of the gate.
func (a asker) toTheGate() {
	a.t.Helper()
	a.write("ch5/b/b.md", "the next work")
	ends(a.t, a.x, "", "5.2", "committed")
	a.write("ch5/gate-prep/p.md", "handed over")
	ends(a.t, a.x, "", "5.3", "committed")
	a.write("ch5/gate/r.md", review())
	a.ask("gate-5")
}

// serves: F64.a, F64.c, F61.d
// A step that waits for the word goes out of date with its inputs like every other: what stands on it is not done, and the yes to the same text on the
// older inputs does not count.
func TestAWaitingStepGoesOutOfDateWithItsInputs(t *testing.T) {
	for _, said := range []bool{false, true} {
		a := startAsking(t, strings.Replace(asking, `	"5.1": #Step & {`, `	"5.0": #Step & {owns: ["ch5/z/"]}
	"5.1": #Step & {inputs: ["5.0"], `, 1))
		a.write("ch5/z/z.md", "two candidates")
		ends(t, a.x, "", "5.0", "committed")
		text, yes := a.done("The sensor beats the switch.")
		a.write("ch5/b/b.md", "the next work")
		ends(t, a.x, "", "5.2", "committed")
		if said {
			a.chat(agentRow(text), personRow(yes, nil))
			ends(t, a.x, "", "5.1", "5.1: passed, by the person in the chat")
		}
		a.write("ch5/z/z.md", "three candidates")
		ends(t, a.x, "", "5.0", "committed")
		if st := a.status(); st.Is("5.1", "green") || st.Is("5.2", "green") || slices.Contains(st.HandIn, "5.1") || st.Next == nil || st.Next.ID != "5.1" {
			t.Errorf("said %v: the input changed: %+v", said, st)
		}
		a.chat(agentRow(text), personRow(yes, nil))
		if code, out, errs := run(a.x, "", "step", "done", "5.1", "--reason", "the third candidate is no better"); code != 0 {
			t.Fatalf("the text still holds: %d %q %q", code, out, errs)
		}
		if again, _, _ := a.ask("5.1"); again == text || a.status().Is("5.1", "green") {
			t.Errorf("said %v: the yes on the older inputs counts: %s", said, again)
		}
	}
}

// serves: F64.a, F61.d
// The yes is to the question and the text together: another question asks again.
func TestAnotherQuestionAsksAgain(t *testing.T) {
	a := startAsking(t, asking)
	text, yes := a.done("The sensor beats the switch.")
	a.chat(agentRow(text), personRow(yes, nil))
	ends(t, a.x, "", "5.1", "5.1: passed, by the person in the chat")
	a.process(strings.Replace(asking, "which candidate goes on", "which candidate stops", 1))
	if a.status().Is("5.1", "green") {
		t.Error("the yes to the old question counts")
	}
	if again, _, _ := a.ask("5.1"); !strings.Contains(again, "- which candidate stops") || a.status().Is("5.1", "green") {
		t.Errorf("the new question: %s", again)
	}
}

// serves: F64.a, F61.d
// SE says each cut of the text: a line that is too long, and lines that are left out.
func TestTheTextOfAStepSaysWhatIsCut(t *testing.T) {
	a := startAsking(t, asking)
	short, _ := a.done("The sensor wins.")
	long, _ := a.done("The sensor wins " + strings.Repeat("and wins ", 60) + "in summer.")
	many, _ := a.done(strings.Repeat("One more reason.\n\n", 30))
	if strings.Contains(short, "cut") || strings.Contains(short, "not shown") {
		t.Errorf("nothing is cut: %s", short)
	}
	if !strings.Contains(long, "1 long line is cut") || strings.Contains(long, "in summer") {
		t.Errorf("a long line: %s", long)
	}
	if !strings.Contains(many, "more lines are not shown") {
		t.Errorf("many lines: %s", many)
	}
}

// serves: F64.a, F61.d
// No two steps share the digits with which the numbers of their questions begin.
func TestNoTwoQuestionsShareANumber(t *testing.T) {
	ids := []string{"vision", "need", "gate-5", "gate-51", "5.1", "5.10", "5.11", "7.1", "7.10", "7.1.W1", "7.1.W3", "7.1.W13", "7.10.W3", "7.11.W3", "7.1.W10", "7.2.W1"}
	model, err := state.Model(startAsking(t, asking).x.Files, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range model {
		if !slices.Contains(ids, s.ID) {
			ids = append(ids, s.ID)
		}
	}
	of := map[string]string{}
	for _, id := range ids {
		if n := numberOf(id); of[n] != "" && id != "gate-51" && of[n] != "gate-51" { // no process has that many chapters
			t.Errorf("%s and %s have one number: %s", of[n], id, n)
		} else {
			of[n] = id
		}
	}
}

// serves: F64.a, F61.d
// The yes to the gate is no word on a step that still waits: its text names the step, also one that asks since the text was sent, and the step waits
// on. In a terminal of their own the person answers y.
func TestTheGateNamesAStepWithNoWord(t *testing.T) {
	a := startAsking(t, asking)
	a.done("The sensor beats the switch.")
	a.toTheGate()
	text, yes, _ := a.ask("gate-5")
	if !strings.Contains(text, "Your word is still missing in 5.1 Pugh matrix. Your yes to this chapter does not give it") {
		t.Errorf("one step: %s", text)
	}
	a.process(strings.Replace(asking, `owns: ["ch5/b/"]`, `name: "Element structure", owns: ["ch5/b/"], holds: [{in: "ch5/b/", person: ["the structure"]}]`, 1))
	a.chat(agentRow(text), personRow(yes, nil))
	for _, id := range []string{"5.2", "5.3", "gate-5"} { // the process changed, and each says that its text still holds
		run(a.x, "", id)
	}
	if st := a.status(); st.Gate["gate-5"] == "passed" {
		t.Errorf("the yes to a text that does not name 5.2 passes the gate: %+v", st)
	}
	text, yes, _ = a.ask("gate-5")
	if !strings.Contains(text, "Your word is still missing in 2 steps: 5.1 Pugh matrix, 5.2 Element structure.") {
		t.Errorf("two steps: %s", text)
	}
	a.chat(agentRow(text), personRow(yes, nil))
	ends(t, a.x, "", "gate-5", "gate-5: passed, by the person in the chat")
	if st := a.status(); st.Is("5.1", "green") || st.Is("5.2", "green") || !slices.Contains(st.HandIn, "5.1") || st.Gate["gate-5"] != "passed" {
		t.Errorf("after the gate: %+v", st)
	}
	a.x.VCS.(*vcs.Fake).SetIdentity("kim", "kim@example.com")
	delete(a.x.Env, "SE_CHAT")
	a.write("ch5/a/a.md", "# Winner\n\nThe switch beats the sensor.\n")
	ends(t, a.x, "y\n", "5.1", "5.1: passed, by kim")
	if !a.status().Is("5.1", "green") {
		t.Error("their y in a terminal")
	}
}
