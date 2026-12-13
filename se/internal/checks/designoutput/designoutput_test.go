package designoutput

import (
	"strings"
	"testing"

	"se/internal/checks/designinput"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// input is the input half of a page. It has a "Bottom line" of its own.
const input = `---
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

## Test plan

- G1: a table test.
`

// output is a full output half.
const output = `
# Design output

## Bottom line

Built as planned; no decision needed.

## Deviations you accept

None.

## Checks handed to later packages

- O1: WQ5.3 blocks on the findings.

## Result

Branch b, commit c.

## Evidence

- G1: ` + "`go test ./...`" + ` passed.

## Learnings

- LN1: none.

## Planned versus actual files

| Planned | Actual |
|---|---|
| a.go | a.go |

## What Accept means

a.go merges.
`

const samplePath = "ch7/i2/packages/XX1.md"

func only(t *testing.T, fs []msg.Finding, what string) msg.Finding {
	t.Helper()
	if len(fs) != 1 || fs[0].Rule != RuleSection || !strings.Contains(fs[0].Cause, what) {
		t.Fatalf("got %d findings, want 1 of %s naming %q: %+v", len(fs), RuleSection, what, fs)
	}
	return fs[0]
}

func drop(s, section string) string {
	i := strings.Index(s, "## "+section+"\n")
	j := strings.Index(s[i+3:], "\n## ")
	return s[:i] + s[i+3+j+1:]
}

// T1: a full output half gives no finding.
func TestCompleteOutputIsClean(t *testing.T) {
	if fs := CheckFile(samplePath, []byte(input+output)); len(fs) != 0 {
		t.Errorf("findings: %+v", fs)
	}
}

// T2, the card: a planted missing evidence section gives one finding.
func TestPlantedMissingEvidence(t *testing.T) {
	only(t, CheckFile(samplePath, []byte(input+drop(output, "Evidence"))), "Evidence")
}

// T3, the card: a planted missing deviation section gives one finding.
func TestPlantedMissingDeviations(t *testing.T) {
	only(t, CheckFile(samplePath, []byte(input+drop(output, "Deviations you accept"))), "Deviations you accept")
}

// T4: the input half's "Bottom line" does not fill the output's.
func TestInputHalfDoesNotCount(t *testing.T) {
	only(t, CheckFile(samplePath, []byte(input+drop(output, "Bottom line"))), "Bottom line")
}

// T5: a page with no output half gives no finding.
func TestNoOutputYet(t *testing.T) {
	if fs := CheckFile(samplePath, []byte(input)); len(fs) != 0 {
		t.Errorf("findings: %+v", fs)
	}
}

// T6: an item of the template design-output is an output as a whole.
func TestOutputItem(t *testing.T) {
	body := strings.Replace(drop(output, "Learnings"), Heading+"\n", "", 1)
	it := &msg.Item{Path: "docs/packages/WP-12-output.md", Template: Template + "/1", Hash: "h",
		Fields: map[string]any{}, Body: body}
	only(t, Check(it), "Learnings")
}

// T7: each finding meets the finding type and the kit; through CheckFile it has the line of the heading.
func TestFindingsMeetTheType(t *testing.T) {
	page := input + drop(drop(output, "Evidence"), "Result")
	fs := CheckFile(samplePath, []byte(page))
	if len(fs) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(fs), fs)
	}
	want := strings.Count(page[:strings.Index(page, Heading)], "\n") + 1
	for i := range fs {
		f := fs[i]
		if err := f.Check(); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		if f.Line != want || f.Severity != "error" || f.Link != "se help "+RuleSection {
			t.Errorf("the finding: %+v; want line %d", f, want)
		}
		kit.Sends(t, &f, "finding/a-link-that-names-no-item.yaml")
	}
	if fs[0].ID == fs[1].ID {
		t.Errorf("two findings with the id %s", fs[0].ID)
	}
	if f := Check(designinput.Parse(samplePath, []byte(page))); len(f) != 2 || f[0].Line != 0 {
		t.Errorf("an item of the hub has no line in the file: %+v", f)
	}
}

// T8: a value of items/changed gives the findings of its pages only.
func TestChanged(t *testing.T) {
	page := designinput.Parse(samplePath, []byte(input+drop(output, "Evidence")))
	req := kit.Load(t, "item/a-hand-edit-of-f12.yaml")[0]
	fs, err := Changed(sio.Value{Name: "items/changed", Messages: []msg.Message{page, req}, Provided: true})
	if err != nil {
		t.Fatal(err)
	}
	only(t, fs, "Evidence")
}
