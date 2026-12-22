package retro

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
)

func proposals() []Proposal {
	return Proposals([]Class{
		{"Costly steps", []Finding{{"`go build`", "31 % of the working time in 9 runs", "make it faster, or run it less often"}}},
		{"Steps that repeat", []Finding{{"`git add` → `git commit`", "5 times", "build one tool for it"}, {"`gh api` → `jq`", "4 times", "build one tool for it"}}},
	})
}

// serves: F22.e
// Accepting proposal 2 gives every finding of class 2, and nothing of another class.
func TestAcceptGivesTheWholeClass(t *testing.T) {
	ps := proposals()
	p, err := Accept(ps, " 2", 0)
	if err != nil || !p.Accepted || p.Issue != 0 || p.Name != "Steps that repeat" || len(p.Findings) != 2 {
		t.Fatalf("%+v %v", p, err)
	}
	b := Brief(3, p)
	for _, want := range []string{"proposal 2 of retro 3", "`git add` → `git commit`: 5 times; build one tool for it", "`gh api` → `jq`: 4 times",
		"node .flow/flow.html new work-item <file>", "se retro --accept 2 --of 3 --issue <number>"} {
		if !strings.Contains(b, want) {
			t.Errorf("the brief lacks %q:\n%s", want, b)
		}
	}
	if strings.Contains(b, "go build") || ps[0].Accepted {
		t.Errorf("another class is in it:\n%s", b)
	}
}

// serves: F22.e
func TestAcceptTwiceGivesTheSameIssue(t *testing.T) {
	ps := proposals()
	for _, issue := range []int{0, 2950, 0, 2950} {
		if _, err := Accept(ps, "2", issue); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Accept(ps, "2", 0)
	if b := Brief(3, p); err != nil || p.Issue != 2950 || !strings.Contains(b, "Its issue is #2950.") || strings.Contains(b, "new work-item") {
		t.Errorf("%+v %v\n%s", p, err, b)
	}
}

// serves: F22.e
// A refusal names a remedy and changes nothing.
func TestAcceptRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		number string
		issue  int
		first  int // the issue recorded before; 0: not accepted
		cause  string
	}{
		"an unknown number":             {number: "7", cause: "1 (Costly steps), 2 (Steps that repeat)"},
		"no number":                     {number: "x", cause: "no proposal X"},
		"an issue that nobody accepted": {number: "2", issue: 5, cause: "nobody accepted the proposal 2"},
		"a second issue":                {number: "2", issue: 5, first: 4, cause: "has the issue #4 already"},
		"a wrong issue":                 {number: "2", issue: -1, cause: "-1 is no issue"},
	} {
		ps := proposals()
		if c.first > 0 {
			ps[1].Accepted, ps[1].Issue = true, c.first
		}
		before := append([]Proposal{}, ps...)
		_, err := Accept(ps, c.number, c.issue)
		var r *msg.Refusal
		if !errors.As(err, &r) || !strings.Contains(r.Cause, c.cause) || r.Remedy == "" || r.Expectation == "" {
			t.Errorf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(ps, before) {
			t.Errorf("%s: it changed the proposals: %+v", name, ps)
		}
	}
	if _, err := Accept(nil, "1", 0); err == nil || !strings.Contains(err.Error(), "proposes nothing") {
		t.Errorf("a report with no class: %v", err)
	}
}

// serves: F22.e
func TestBriefNamesTheReplacedStep(t *testing.T) {
	ps := proposals()
	if b := Brief(1, ps[1]); !strings.Contains(b, "under `replaces:` in its manifest") || !strings.Contains(b, "F22.e") {
		t.Errorf("a repeated step:\n%s", b)
	}
	if b := Brief(1, ps[0]); strings.Contains(b, "replaces") || strings.Contains(b, "F22.e") {
		t.Errorf("a costly step:\n%s", b)
	}
}
