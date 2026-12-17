package designinput

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// sample is a design input of the full shape, with three goals and a test for each.
const sample = `---
id: XX1
title: A sample package
status: preliminary
element: Checks
serves: [F1.a]
in: []
review: agent
---
# XX1 A sample package

## Bottom line

It does one thing.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | one | two | three |

## Open points

None.

## What this package covers

The finding type.

## Settled inputs

- DEC1.

## Story

A person runs it.

## Example

` + "```" + `
se check
` + "```" + `

## Goals and non-goals

- G1: the first goal.
- G2: the second goal, on two
  lines.
- G3: the third goal.
- Non-goals: the rest.

## How

` + "`se/internal/x/`" + `.

## Test plan

- G1: a table test.
- G2: a planted file.
- G3: a fake hub.

## Builds on

- Nothing.

## Sources

F1.
`

const samplePath = "prelim/design-input/XX1.md"

// only gives the findings of fs when there is exactly one, of rule; else it fails the test.
func only(t *testing.T, fs []msg.Finding, rule string) msg.Finding {
	t.Helper()
	if len(fs) != 1 || fs[0].Rule != rule {
		t.Fatalf("got %d findings, want 1 of %s: %+v", len(fs), rule, fs)
	}
	return fs[0]
}

func TestSampleIsClean(t *testing.T) {
	if fs := Check(Parse(samplePath, []byte(sample))); len(fs) != 0 {
		t.Errorf("the sample gives findings: %+v", fs)
	}
}

// T1, the card: the preliminary design inputs pass.
func TestPreliminaryInputsPass(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "..", "prelim", "design-input")
	ps, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil || len(ps) == 0 {
		t.Fatalf("no preliminary design inputs in %s: %v", dir, err)
	}
	for _, p := range ps {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		rel := "prelim/design-input/" + filepath.Base(p)
		it := Parse(rel, b)
		if it == nil || !Applies(it) {
			t.Errorf("%s is not taken as a design input", rel)
			continue
		}
		for _, f := range Check(it) {
			t.Errorf("%s: %s: %s", rel, f.Rule, f.Cause)
		}
	}
}

// T2, the card: a planted missing section gives one finding.
func TestPlantedMissingSection(t *testing.T) {
	planted := strings.Replace(sample, "## Story\n\nA person runs it.\n\n", "", 1)
	f := only(t, Check(Parse(samplePath, []byte(planted))), RuleSection)
	if !strings.Contains(f.Cause, "Story") || f.Path != samplePath {
		t.Errorf("the finding: %+v", f)
	}
}

// T3, the card: a planted missing field gives one finding.
func TestPlantedMissingField(t *testing.T) {
	planted := strings.Replace(sample, "element: Checks\n", "", 1)
	f := only(t, Check(Parse(samplePath, []byte(planted))), RuleField)
	if !strings.Contains(f.Cause, "element") {
		t.Errorf("the finding: %+v", f)
	}
	empty := strings.Replace(sample, "title: A sample package\n", "title: \"\"\n", 1)
	only(t, Check(Parse(samplePath, []byte(empty))), RuleField)
}

// T4, the card: a goal with no test gives one finding, with the goal's line.
func TestPlantedGoalWithoutTest(t *testing.T) {
	planted := strings.Replace(sample, "- G2: a planted file.\n", "", 1)
	want := strings.Count(planted[:strings.Index(planted, "- G2:")], "\n") + 1
	f := only(t, CheckFile(samplePath, []byte(planted)), RuleGoalTest)
	if !strings.Contains(f.Cause, "G2") || f.Line != want {
		t.Errorf("the finding: %+v; want G2 at line %d", f, want)
	}
	if f := only(t, Check(Parse(samplePath, []byte(planted))), RuleGoalTest); f.Line != 0 {
		t.Errorf("an item of the hub has no line in the file: %+v", f)
	}
}

// T5: ranges and lists of goals in the test plan.
func TestGoalRanges(t *testing.T) {
	for _, plan := range []string{"G1 to G3 with fakes.\n", "G1-G3: fakes.\n", "- G1, G2 and G3: fakes.\n",
		"G1 to G2, G3: fakes.\n"} {
		s := strings.Replace(sample, "- G1: a table test.\n- G2: a planted file.\n- G3: a fake hub.\n", plan, 1)
		if fs := Check(Parse(samplePath, []byte(s))); len(fs) != 0 {
			t.Errorf("test plan %q: %+v", plan, fs)
		}
	}
	s := strings.Replace(sample, "- G1: a table test.\n- G2: a planted file.\n- G3: a fake hub.\n", "G1 to G2.\n", 1)
	only(t, Check(Parse(samplePath, []byte(s))), RuleGoalTest)
}

const spike = `---
id: SP9
title: A spike
status: preliminary
element: Hub
serves: [Q1]
in: []
review: person
---
# SP9 A spike

## Claim

It works.

## Prediction

Fast.

## What refutes it

Slow.

## Budget

One hour.

## Builds on

- Nothing.

## Sources

Q1.
`

// T6: a spike has the spike shape.
func TestSpikeShape(t *testing.T) {
	p := "prelim/design-input/SP9.md"
	if fs := Check(Parse(p, []byte(spike))); len(fs) != 0 {
		t.Errorf("the spike gives findings: %+v", fs)
	}
	planted := strings.Replace(spike, "## Budget\n\nOne hour.\n\n", "", 1)
	f := only(t, Check(Parse(p, []byte(planted))), RuleSection)
	if !strings.Contains(f.Cause, "Budget") {
		t.Errorf("the finding: %+v", f)
	}
}

// T7: an item that is no design input gives no finding.
func TestNotADesignInput(t *testing.T) {
	it := kit.Load(t, "item/a-hand-edit-of-f12.yaml")[0].(*msg.Item)
	if Applies(it) {
		t.Errorf("a requirement is taken as a design input")
	}
	if fs := Check(it); len(fs) != 0 {
		t.Errorf("a requirement gives findings: %+v", fs)
	}
	it = Parse("ch7/i2/packages/XX1.md", []byte(strings.Replace(sample, "status: preliminary\n",
		"status: preliminary\ntemplate: design-input/1\n", 1)))
	if !Applies(it) {
		t.Errorf("an item of the template design-input/1 is not taken as a design input")
	}
}

// T8: each finding meets the finding type and the kit.
func TestFindingsMeetTheType(t *testing.T) {
	planted := strings.Replace(sample, "element: Checks\n", "", 1)
	planted = strings.Replace(planted, "## Story\n\nA person runs it.\n\n", "", 1)
	planted = strings.Replace(planted, "- G2: a planted file.\n", "", 1)
	fs := CheckFile(samplePath, []byte(planted))
	if len(fs) != 3 {
		t.Fatalf("no finding to check: got %d, want 3: %+v", len(fs), fs)
	}
	ids := map[string]bool{}
	check := kit.Checker(t)
	for i := range fs {
		f := fs[i]
		if err := check(&f); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		if f.Severity != "error" || f.Expectation == "" || f.Remedy == "" || !strings.HasPrefix(f.Link, "se help ") {
			t.Errorf("not in the Q5 shape: %+v", f)
		}
		if ids[f.ID] {
			t.Errorf("two findings with the id %s", f.ID)
		}
		ids[f.ID] = true
		fixture := "finding/a-design-input-without-a-story.yaml"
		if f.Line > 0 {
			fixture = "finding/a-link-that-names-no-item.yaml"
		}
		kit.Sends(t, &f, fixture)
	}
}
