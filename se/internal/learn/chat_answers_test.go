package learn

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/learn/notes"
	"se/internal/learn/retro"
	"se/internal/msg"
)

// session gives the words of the person as the session of their chat brings them.
func session(x sio.IO, words string) []retro.Said {
	return []retro.Said{{Body: words, At: x.Clock.Now()}}
}

// F54.c, F22.e: the person answers a retro in plain words, in a chat of a project without se-flow. A line on a note closes the
// note with what they said of it, a line on a decision decides it, and a note that no line names stays open.
//
// serves: F54.c
func TestWordsInTheChatAnswerNotesAndDecisions(t *testing.T) {
	x, b, _ := noteWorld(t)
	for _, text := range []string{"green tea is 2 minutes", "an odd clock"} {
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	r := mustRetro(t, x, Ask{})
	if _, err := AddFindings(x, "- {class: Slow, what: the texts, evidence: e, decision: {today: all, criteria: [{key: k, label: K, weight: 1}], "+
		"ways: [{name: One, action: a, marks: {k: 1}}, {name: Two, action: b, marks: {k: 2}}]}}"); err != nil {
		t.Fatal(err)
	}
	openIs(t, b, 2)
	first := slices.IndexFunc(r.Report.Noted, func(n retro.Noted) bool { return strings.HasPrefix(n.Text, "green") }) + 1
	out, _, err := Decide(x, retro.BySession, "", session(x, fmt.Sprintf("1 the script, but call it brew\nnote %d yes, put it into the need", first)))
	if err != nil || len(out) != 2 || !strings.Contains(out[0].Text, "put it into the need") || !strings.Contains(out[1].Text, "It stays open") || !strings.Contains(out[1].Text, "1 A or 1 B") {
		t.Fatalf("%+v %v", out, err)
	}
	openIs(t, b, 1)
	if page, _ := x.Files.Read(r.Dir + "/notes.md"); !strings.Contains(string(page), "you said through the session: yes, put it into the need") {
		t.Errorf("the chapter of the notes:\n%s", page)
	}
	other := r.Report.Noted[2-first].ID
	if out, _, err = Decide(x, retro.BySession, "", session(x, other+": that is rubbish")); err != nil || len(out) != 1 {
		t.Fatalf("by its id: %+v %v", out, err)
	}
	openIs(t, b, 0)
	// one thing is open: an answer to it needs no number
	if out, _, err = Decide(x, retro.BySession, "", session(x, "A, but call it brew")); err != nil || len(out) != 1 || out[0].Text != "Picked." || strings.Contains(out[0].Brief, "issue") {
		t.Fatalf("with no number: %+v %v", out, err)
	}
	// what names nothing answers the last question, and the first words stay
	for _, words := range []string{"The report is long.", "The tea is good."} {
		if _, _, err = Decide(x, retro.BySession, "", session(x, words)); err != nil {
			t.Fatal(err)
		}
	}
	if _, ds, err := Decisions(x.Files); err != nil || ds[len(ds)-1].Answer == nil || ds[len(ds)-1].Answer.Text != "The report is long.\nThe tea is good." {
		t.Errorf("the last question: %+v %v", ds, err)
	}
	if next := mustRetro(t, x, Ask{}); len(next.Report.Noted) != 0 {
		t.Errorf("an answer comes back as a note: %+v", next.Report.Noted)
	}
}

// F54.c: a note closes once somebody says what became of it, one or several at once. With a wrong number or no word it closes none.
//
// serves: F54.c
func TestANoteIsDoneWithAWord(t *testing.T) {
	x, b, _ := noteWorld(t)
	for _, text := range []string{"one", "two", "three"} {
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	p, err := b.Port("learn")
	if err != nil {
		t.Fatal(err)
	}
	done := func(ids, why string) (string, error) {
		ms, err := notes.Done(p, &msg.Request{Kind: notes.DoneName, Actor: "agent", Session: "s-2", Args: map[string]any{"ids": ids, "why": why}})
		if err != nil {
			return "", err
		}
		return ms[0].(*msg.Answer).Text, nil
	}
	one, two := notes.ID("s-1", "one"), notes.ID("s-1", "two")
	for _, bad := range [][2]string{{one + " n-000000000000", "worked in"}, {one, " "}, {"", "worked in"}} {
		if text, err := done(bad[0], bad[1]); err == nil {
			t.Errorf("%q: %s", bad, text)
		}
	}
	openIs(t, b, 3)
	if text, err := done(one+", "+two, "the design says it now"); err != nil || !strings.Contains(text, "2 notes are done; 1 stays open") {
		t.Errorf("%q %v", text, err)
	}
	openIs(t, b, 1)
	if left := mustRetro(t, x, Ask{}).Report.Noted; len(left) != 1 || left[0].Text != "three" {
		t.Errorf("the retro shows %+v", left)
	}
}

// F22.e: a blessed decision of a project without se-flow is taken up once a requirement names it; until then each retro says it.
//
// serves: F22.e
func TestABlessedDecisionIsTakenUpByARequirement(t *testing.T) {
	x, tree, _, _, _ := retroWorld(t)
	mustRetro(t, x, Ask{})
	if _, err := AddFindings(x, "- {class: Slow, what: the texts, evidence: e, decision: {today: all, criteria: [{key: k, label: K, weight: 1}], "+
		"ways: [{name: One, action: a, marks: {k: 1}}, {name: Two, action: b, marks: {k: 2}}]}}"); err != nil {
		t.Fatal(err)
	}
	out, _, err := Decide(x, retro.BySession, "", session(x, "1 yes"))
	if err != nil || !strings.Contains(out[0].Brief, "(retro-1/decision-01)") || strings.Contains(out[0].Brief, "issue") {
		t.Fatalf("%+v %v", out, err)
	}
	if got := Blessed(x); len(got) != 1 {
		t.Errorf("before: %q", got)
	}
	_ = tree.Seed("docs/need.md", []byte("- R2: It sorts the texts (retro-1/decision-01).\n"))
	if got := Blessed(x); len(got) != 0 {
		t.Errorf("a requirement takes it up: %q", got)
	}
}

// F22.i: a script that a session ran again and again leads to a proposal of a tool, also where no commit has it. The program of the
// project, which its other files name, and its tests lead to none.
//
// serves: F22.i
func TestAScriptThatRanAgainAndAgainBecomesAProposal(t *testing.T) {
	x, tree, g, h, _ := retroWorld(t)
	for p, text := range map[string]string{"src/tide.sh": "x", "docs/shape.md": "The program is src/tide.sh.", "scripts/try.sh": "x", "tests/all.sh": "x", "scripts/once.sh": "x"} {
		_ = tree.Seed(p, []byte(text))
	}
	if _, err := g.CommitAll("work", false); err != nil {
		t.Fatal(err)
	}
	x.Dir = "/w"
	n := 0
	ran := func(command string) {
		n++
		h.Chats["c1"] = append(h.Chats["c1"], fmt.Sprintf(`{"type":"assistant","uuid":"u%d","timestamp":"2026-01-08T08:%02d:00Z","message":{"content":[{"type":"tool_use","id":"t%d","name":"Bash","input":{"command":%q}}]}}`, n, n, n, command))
	}
	h.Chats = map[string][]string{}
	for range 3 {
		for _, c := range []string{"sh src/tide.sh", "sh tests/all.sh", "python3 -c 'print(1)'", "bash /tmp/s/count.sh"} {
			ran(c)
		}
	}
	for _, c := range []string{"sh scripts/try.sh", "./scripts/try.sh", "bash /w/scripts/try.sh", "sh scripts/once.sh"} {
		ran(c)
	}
	r := mustRetro(t, x, Ask{IsTest: func(p string) bool { return strings.HasPrefix(p, "tests/") }})
	var got []string
	for _, d := range retro.Dispositions(r.Report.Scripts) {
		got = append(got, d.Path+" "+string(d.Disposition)+": "+d.Reason)
	}
	if want := []string{"/tmp/s/count.sh promote: it ran 3 times", "scripts/try.sh promote: it ran 3 times"}; !slices.Equal(got, want) {
		t.Errorf("%q; want %q", got, want)
	}
	if _, ds, _ := Decisions(x.Files); len(ds) != 2 || ds[0].Title != "Ad hoc scripts" {
		t.Errorf("the person is asked: %+v", ds)
	}
}
