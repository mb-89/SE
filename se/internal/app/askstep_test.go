package app

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/io/harness"
	"se/internal/io/programs"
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

// serves: F64.a, F64.b, F61.d
// A step in which the person decides is not done before their own word: it is found in the chat, on exactly this text, and an agent cannot give
// it. The work goes on behind it, and SE says that it is provisional. Another text asks again; the same text on other inputs does not.
func TestAStepWaitsForTheWordOfThePerson(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, asking)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	h := harness.NewFake(nil)
	x.Harness, x.Env["SE_CHAT"] = h, "c1"
	ask := func() (text, yes, all string) {
		t.Helper()
		code, out, errs := run(x, "y\n", "5.1")
		i, j := strings.Index(out, "**Pugh matrix: your word is needed.**"), strings.Index(out, "say what you want instead.")
		if code != 0 || i < 0 || j < i || !strings.Contains(errs, "only the person decides at 5.1") {
			t.Fatalf("%d %q %q", code, out, errs)
		}
		text = out[i : j+len("say what you want instead.")]
		return text, regexp.MustCompile(`yes 5\d\d`).FindString(text), out
	}
	status := func() state.Status {
		t.Helper()
		st, err := state.ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	write("ch5/a/a.md", "# Winner\n\nThe sensor beats the switch.\n")
	text, yes, all := ask()
	if !strings.Contains(all, "committed") || !strings.Contains(text, "- which candidate goes on") || !strings.Contains(text, "The sensor beats the switch.") || yes == "" {
		t.Errorf("the text: %q", all)
	}
	if st := status(); st.Is("5.1", "green") || !slices.Contains(st.HandIn, "5.1") || st.Next == nil || st.Next.ID != "5.2" {
		t.Errorf("before the word: %+v", st)
	}
	write("ch5/b/b.md", "the next work")
	ends(t, x, "", "5.2", "provisional: 5.1 waits for the yes of the person; se 5.1 says how")
	for name, rows := range map[string][]string{"the agent": {agentRow(text), agentRow(yes)}, "no question": {personRow(yes, nil)}, "a no": {agentRow(text), personRow("no, the switch", nil)}} {
		h.Chats["c1"] = rows
		if ask(); status().Is("5.1", "green") {
			t.Errorf("%s: the step is done", name)
		}
	}
	h.Chats["c1"] = []string{agentRow(text), personRow(yes, nil)}
	ends(t, x, "", "5.1", "5.1 is blessed by the person in the chat")
	if st := status(); !st.Is("5.1", "green") || !st.Is("5.2", "green") || len(st.HandIn) > 0 || st.Blessed["5.1"].Word != vc.ByWords {
		t.Errorf("after the word: %+v", st)
	}
	write("ch5/a/a.md", "# Winner\n\nThe switch beats the sensor.\n")
	if again, _, _ := ask(); again == text {
		t.Error("another text has the same question")
	}
	if status().Is("5.1", "green") {
		t.Error("the word to the old text counts for the new one")
	}
	write("ch5/a/a.md", "# Winner\n\nThe sensor beats the switch.\n")
	if code, _, errs := run(x, "", "5.1"); code != 0 || !status().Is("5.1", "green") {
		t.Errorf("the text that they said yes to is back: %d %q", code, errs)
	}
}

// serves: F64.a, F61.d
// The yes to the gate is no word on a step that still waits: its text names the step and how to answer, and the step waits on. In a terminal of their own the person answers y.
func TestTheGateNamesAStepWithNoWord(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, asking)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.VCS.(*vcs.Fake).SetIdentity("kim", "kim@example.com")
	p := x.Programs.(*programs.Fake)
	p.Headless = true
	write("ch5/a/a.md", "# Winner\n\nThe sensor beats the switch.\n")
	ends(t, x, "", "5.1", "the person decides here")
	write("ch5/b/b.md", "the next work")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate-prep/p.md", "handed over")
	ends(t, x, "", "5.3", "committed")
	write("ch5/gate/r.md", review("passed"))
	ends(t, x, "", "gate-5", "These steps still wait for your own word: 5.1 Pugh matrix. Your yes here does not answer them; ask the agent for the question of each, which se 5.1 gives.")
	p.Headless = false
	ends(t, x, "y\n", "gate-5", "gate-5 is blessed by kim")
	st, err := state.ReadStatus(x)
	if err != nil || st.Is("5.1", "green") || !slices.Contains(st.HandIn, "5.1") || st.Gate["gate-5"] != "passed" {
		t.Errorf("after the gate: %+v %v", st, err)
	}
	write("ch5/a/a.md", "# Winner\n\nThe switch beats the sensor.\n")
	ends(t, x, "y\n", "5.1", "5.1 is blessed by kim")
	if st, err = state.ReadStatus(x); err != nil || !st.Is("5.1", "green") {
		t.Errorf("their y in a terminal: %+v %v", st, err)
	}
}
