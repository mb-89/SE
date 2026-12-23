package retro

import (
	"strings"
	"testing"
)

func same(s string) string { return s }

func classes() []Class {
	return []Class{{"Costly steps", []Finding{plan("`go build`", "31 % of the working time in 9 runs", "make it faster, or run it less often")}}}
}

func last() []Decision { return []Decision{{ID: AnythingElse, Title: "Anything else?", Says: "x"}} }

const twoWays = `
- class: Slow checks
  what: the check of the texts takes long
  evidence: 31 % of the time | one run
  decision:
    today: every text is checked
    criteria: [{key: speed, label: Speed, weight: 3}, {key: safety, label: Safety, weight: 2}]
    ways:
      - {name: Changed, action: check what changed, marks: {speed: 2, safety: -1}}
      - {name: Nightly, action: check at night, marks: {speed: 1, safety: 0}}
      - {name: Nothing, action: Every text is checked, marks: {speed: 0, safety: 0}}
`

// serves: F22.d
// Only a finding with two or more good ways is a decision. "Do nothing" is no way: a finding with one way beside it has a
// planned action. The others are rows of their class.
func TestOnlyContestedFindingsAsk(t *testing.T) {
	cs, ds, n, err := Judge(classes(), last(), twoWays+`
- {class: costly steps, what: the build, evidence: a note, action: cache it}
- class: Costly steps
  what: the start
  evidence: a note
  decision: {today: as it is, ways: [{name: A, action: start less}, {name: B, action: As it is}, {name: C}]}
`, same)
	if err != nil || n != 3 || len(cs) != 2 || len(ds) != 2 || ds[1].ID != AnythingElse {
		t.Fatalf("%d %v %+v %+v", n, err, cs, ds)
	}
	if d := ds[0]; d.ID != "decision-01" || len(d.Options) != 2 || d.Suggest != "A" {
		t.Errorf("the decision: %+v", d)
	}
	if fs := cs[0].Findings; len(fs) != 3 || fs[1].Action != "cache it" || fs[2].Action != "start less" {
		t.Errorf("the class of before: %+v", fs)
	}
	files := Renewed("- [[what-we-change|What we change]]\n- [[time|Where the time went]]\n- [[the-person-decides|The person decides]]\n  - [[anything-else|Anything else?]]\n", "The facts.", 3, cs, ds, true)
	if m := files["manifest.md"]; m != "- [[what-we-change|What we change]]\n- [[time|Where the time went]]\n- [[the-person-decides|The person decides]]\n  - [[decision-01|1. the check of the texts takes long]]\n  - [[anything-else|Anything else?]]\n" {
		t.Errorf("the manifest:\n%s", m)
	}
	for file, wants := range map[string][]string{
		"what-we-change.md": {"The facts. 4 findings in 2 classes. 1 is a decision of yours. 3 have no issue yet.",
			"| the check of the texts takes long | 31 % of the time \\| one run | [[decision-01\\|your decision]] |", "| the start | a note | start less |"},
		"the-person-decides.md": {"1 decision waits for you.", "[[decision-01|1. the check of the texts takes long]]: open"},
		"decision-01.md":        {"- **A** (recommended): Changed: check what changed", "- **B**: Nightly: check at night", "```pugh\n", "prefer:\n        - today", "Today: every text is checked"},
	} {
		for _, want := range wants {
			if !strings.Contains(files[file], want) {
				t.Errorf("%s lacks %q:\n%s", file, want, files[file])
			}
		}
	}
}

// Two ways with the same marks, or no way better than today: SE recommends none, and a bless alone chooses nothing.
func TestNoBestWayIsNoAdvice(t *testing.T) {
	_, ds, _, err := Judge(nil, last(), "- {class: c, what: w, evidence: e, decision: {today: t, criteria: [{key: k, label: K, weight: 1}], ways: [{name: A, action: a, marks: {k: 1}}, {name: B, action: b, marks: {k: 1}}]}}", same)
	if err != nil || ds[0].Suggest != "" {
		t.Errorf("%+v %v", ds, err)
	}
}

// serves: F22.d
// Each correction with no check is a finding.
func TestCorrectionsWithoutARule(t *testing.T) {
	cs := Classes(Report{Corrections: []string{"no slang", "one table | per page"}})
	if len(cs) != 1 || cs[0].Name != "Corrections without a rule" || len(cs[0].Findings) != 2 || cs[0].Findings[0].Action != "make it a rule" {
		t.Errorf("%+v", cs)
	}
}

// A refusal names every fault, and adds nothing.
func TestJudgeNamesEveryFault(t *testing.T) {
	cs := classes()
	_, _, _, err := Judge(cs, last(), `
- {class: Costly steps, what: a}
- {what: b, evidence: c, action: d}
- class: x
  what: y
  evidence: z
  decision:
    today: t
    criteria: [{key: Bad Key, label: L, weight: 9}, {key: k, label: K, weight: 1}]
    ways: [{name: A, action: a, marks: {k: 3}}, {name: B, action: b, marks: {k: 1}}]
- {class: Costly steps, what: fine, evidence: e, action: f}
`, same)
	for _, want := range []string{"finding 1: no evidence, no action", "finding 2: no class", "criterion 1 needs a key", "the way A needs a mark from -2 to 2 for k"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v lacks %q", err, want)
		}
	}
	if len(cs[0].Findings) != 1 {
		t.Errorf("a finding was added: %+v", cs[0])
	}
	for _, text := range []string{"", "[]", "what: a", "- {class: c, trivial: true}", "- ["} {
		if _, _, _, err := Judge(cs, last(), text, same); err == nil || strings.Contains(err.Error(), "struct") {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// The same finding given again takes the place of the first one, and one with an answer stays.
func TestJudgeAgain(t *testing.T) {
	cs, ds, _, _ := Judge(classes(), last(), twoWays, same)
	cs, ds, _, err := Judge(cs, ds, twoWays, same)
	if err != nil || len(cs) != 2 || len(cs[1].Findings) != 1 || len(ds) != 2 || ds[0].ID != "decision-01" {
		t.Errorf("%v %+v %+v", err, cs, ds)
	}
	ds[0].Answer = &Answer{Act: Bless}
	if _, _, _, err := Judge(cs, ds, twoWays, same); err == nil || !strings.Contains(err.Error(), "answered it already") {
		t.Errorf("an answered decision: %v", err)
	}
}

// serves: F22.d
// The report names the issue of each finding: a whole class at once, or one finding. What a person does on this machine needs
// none, and neither does a decision.
func TestTheReportNamesWhereAFindingWent(t *testing.T) {
	cs, ds, _, err := Judge(append(classes(), Class{missingLogs, []Finding{plan("a log", "gone", "keep it")}}), last(),
		twoWays+"- {class: Costly steps, what: the lint, evidence: e, action: run it once}\n", same)
	if err != nil || Unfiled(cs) != 2 {
		t.Fatalf("%v, %d without an issue", err, Unfiled(cs))
	}
	cs, ds, n, err := Judge(cs, ds, "- {class: costly steps, what: the lint, issue: 12}\n- {class: Costly steps, issue: 2950}", same)
	if err != nil || n != 2 || Unfiled(cs) != 0 {
		t.Fatalf("%v %d %+v", err, n, cs)
	}
	s := Renewed("", "", 3, cs, ds, true)["what-we-change.md"]
	if !strings.Contains(s, "| run it once (#12) |") || !strings.Contains(s, "or run it less often (#2950) |") || strings.Contains(s, "no issue yet") || strings.Contains(s, "keep it (#") || strings.Contains(s, "your decision]] (#") {
		t.Errorf("%s", s)
	}
	if again, _, _, _ := Judge(cs, ds, "- {class: Costly steps, what: the lint, evidence: more, action: run it once}", same); again[0].Findings[1].Issue != 12 {
		t.Errorf("the finding lost its issue: %+v", again[0])
	}
	if _, _, _, err := Judge(cs, ds, "- {class: Costly steps, what: other, issue: 5}", same); err == nil || !strings.Contains(err.Error(), "no such finding") {
		t.Errorf("an issue of nothing: %v", err)
	}
}
