package retro

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"se/internal/msg"
)

func three() []Decision {
	return []Decision{
		{ID: "decision-01", Title: "Steps that repeat", Says: "Fix every instance of it: build one tool for it.",
			Findings: []Finding{plan("`git add` → `git commit`", "5 times", "build one tool for it"), plan("`gh api` → `jq`", "4 times", "build one tool for it")}},
		{ID: "decision-02", Title: "Slow checks", Says: "The check runs less often.", Options: []Option{{ID: "A", Text: "check what changed"}, {ID: "B", Text: "check at night"}}, Suggest: "A"},
		{ID: AnythingElse, Title: "Anything else?", Says: "This report read no source."},
	}
}

func answer(t *testing.T, ds []Decision, id string, a Answer) string {
	t.Helper()
	for _, d := range ds {
		if d.ID == id {
			a.Version = d.Version(3)
		}
	}
	said, err := Decide(3, ds, id, a)
	if err != nil {
		t.Fatalf("%s %+v: %v", id, a, err)
	}
	return said
}

// serves: F22.d, F22.e
// SE finds one good way for each finding: that is a plan, and it asks nobody. So a retro that no agent judged asks only the last
// question.
func TestSEItselfAsksNothing(t *testing.T) {
	v := Vault(sample(true))
	if s := v["the-person-decides.md"]; !strings.Contains(s, "Nothing waits for your decision.") || strings.Contains(s, "decision-01") || !strings.Contains(s, "- [[anything-else|Anything else?]]: open\n") {
		t.Errorf("the last chapters:\n%s", s)
	}
	if s := v["what-we-change.md"]; !strings.Contains(s, "each with one action.") || strings.Contains(s, "nothing to decide") {
		t.Errorf("the first chapter:\n%s", s)
	}
}

// serves: F22.e
// The answers stand in the document: a bless takes the recommended option, a pick another one, a question and a comment
// leave the decision open.
func TestDecideWritesTheAnswer(t *testing.T) {
	ds := three()
	if s := answer(t, ds, "decision-01", Answer{Act: AskBack, Text: "Which tool?"}); s != "Your question is with the session." || ds[0].Decided() {
		t.Errorf("a question: %q %+v", s, ds[0].Answer)
	}
	for range 2 { // the same answer again changes nothing
		if s := answer(t, ds, "decision-01", Answer{Act: Bless, Text: " With a short name. ", By: "session:s-41"}); s != "Blessed." || !ds[0].Decided() || ds[0].Answer.Text != "With a short name." {
			t.Errorf("a bless: %q %+v", s, ds[0].Answer)
		}
	}
	if s := answer(t, ds, "decision-02", Answer{Act: Pick, Option: "B", Text: "at night"}); s != "Picked." {
		t.Errorf("a pick: %q", s)
	}
	if o, _ := ds[1].Chosen(); o.ID != "B" {
		t.Errorf("the chosen option: %+v", o)
	}
	if s := answer(t, ds, AnythingElse, Answer{Text: "The report is long."}); s != "Your words are kept." || ds[2].Decided() {
		t.Errorf("a comment: %q", s)
	}
	files := Answered(3, ds)
	if s := files["the-person-decides.md"]; !strings.Contains(s, "Nothing waits for your decision.") || !strings.Contains(s, "[[decision-02|2. Slow checks]]: Picked. check at night") {
		t.Errorf("the chapter:\n%s", s)
	}
	if s := files["decision-01.md"]; !strings.Contains(s, "**Blessed.** “With a short name.”") {
		t.Errorf("the decision:\n%s", s)
	}
	ds = three()
	answer(t, ds, "decision-02", Answer{Act: Bless, Text: "yes"})
	if o, ok := ds[1].Chosen(); !ok || o.ID != "A" {
		t.Errorf("a bless takes the recommended option: %+v", o)
	}
}

// serves: F22.e
// A refusal names a remedy, and changes nothing.
func TestDecideRefuses(t *testing.T) {
	ds := three()
	now := func(i int) string { return ds[i].Version(3) }
	ds[1].Suggest = ""
	for name, c := range map[string]struct {
		id    string
		a     Answer
		cause string
	}{
		"an unknown decision":    {"decision-09", Answer{Act: Bless}, "no decision decision-09"},
		"an old text":            {"decision-01", Answer{Act: Bless, Version: ds[0].Version(2)}, "changed since you read it"},
		"an unknown act":         {"decision-01", Answer{Act: "accept", Version: now(0)}, "accept"},
		"a decline, no words":    {"decision-01", Answer{Act: Decline, Version: now(0)}, "no words"},
		"nothing":                {"decision-01", Answer{Version: now(0), Text: "  "}, "no words"},
		"a bless, no words":      {"decision-01", Answer{Act: Bless, Version: now(0)}, "no words"},
		"an option it lacks":     {"decision-02", Answer{Act: Pick, Option: "C", Text: "x", Version: now(1)}, "no option"},
		"a bless without advice": {"decision-02", Answer{Act: Bless, Text: "x", Version: now(1)}, "no option"},
		"a pick of nothing":      {"decision-02", Answer{Act: Pick, Text: "x", Version: now(1)}, "an option goes with a pick"},
		"no to anything else":    {AnythingElse, Answer{Act: Decline, Text: "x", Version: now(2)}, "decline"},
	} {
		_, err := Decide(3, ds, c.id, c.a)
		var r *msg.Refusal
		if !errors.As(err, &r) || !strings.Contains(r.Cause, c.cause) || r.Remedy == "" {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, d := range ds {
		if d.Answer != nil {
			t.Errorf("a refusal wrote %+v", d)
		}
	}
	answer(t, ds, "decision-01", Answer{Act: Decline, Text: "no"})
	if _, err := Decide(3, ds, "decision-01", Answer{Act: Bless, Version: now(0)}); err == nil || ds[0].Answer.Act != Decline {
		t.Errorf("a second decision: %v", err)
	}
}

// serves: F22.e
// The brief of a blessed decision holds every finding and the person's words, the option they chose, and for a repeated step
// what the tool names. A decision that is open or declined has none.
func TestBriefComesFromTheBlessedDecision(t *testing.T) {
	ds := three()
	if Brief(3, ds[0]) != "" {
		t.Error("an open decision has a brief")
	}
	answer(t, ds, "decision-01", Answer{Act: Bless, Text: "With a short name."})
	answer(t, ds, "decision-02", Answer{Act: Pick, Option: "B", Text: "at night"})
	answer(t, ds, AnythingElse, Answer{Text: "The report is long."})
	for i, wants := range [][]string{
		{"blessed: retro-3/decision-01, Steps that repeat", "the person's words: With a short name.", "`git add` → `git commit`: 5 times", "`gh api` → `jq`: 4 times", "`replaces:`", "F22.e",
			"SE-Decision: retro-3/decision-01"},
		{"the chosen option: check at night", "SE-Decision: retro-3/decision-02"},
	} {
		b := Brief(3, ds[i])
		for _, want := range wants {
			if !strings.Contains(b, want) {
				t.Errorf("the brief lacks %q:\n%s", want, b)
			}
		}
	}
	if Brief(3, ds[2]) != "" {
		t.Error("the last question has a brief")
	}
	ds = three()
	answer(t, ds, "decision-01", Answer{Act: Decline, Text: "no"})
	if Brief(3, ds[0]) != "" {
		t.Error("a declined decision has a brief")
	}
}

// serves: F22.e
// A person names a decision by its number, which stands before its title, in the list and at the decision.
func TestReportNumbersItsDecisions(t *testing.T) {
	ds := three()
	v := Renewed("", "The facts.", 3, nil, ds)
	for i, d := range ds[:len(ds)-1] {
		title := strconv.Itoa(i+1) + ". " + d.Title
		if IDOf(strconv.Itoa(i+1)) != d.ID || !strings.Contains(v[d.ID+".md"], "\n# "+title+"\n") || !strings.Contains(v["the-person-decides.md"], "|"+title+"]]: open\n") || !strings.Contains(v["manifest.md"], "|"+title+"]]\n") {
			t.Errorf("decision %d: %s\n%s", i+1, d.ID, v[d.ID+".md"])
		}
	}
	if !strings.Contains(v[AnythingElse+".md"], "\n# Anything else?\n") || IDOf(AnythingElse) != AnythingElse {
		t.Errorf("the last question has a number:\n%s", v[AnythingElse+".md"])
	}
}
