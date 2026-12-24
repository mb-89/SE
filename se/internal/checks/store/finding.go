// Package store keeps the open findings of the project on the hub, each in the one shape: every check speaks msg.Finding (MSG1.1, CK1.1), with a
// severity and four parts (cause, expectation, remedy, link; Q5). It gives the id rule, the link rule, a constructor, the levels of
// the rules, and the messages of findings/sentinel.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"se/internal/errid"
	"se/internal/errid/register"
	"se/internal/msg"
	"se/internal/resolve"
)

// The values the checks write. FindingsName holds the findings of the project, thousands in a large one. FaultsName
// holds SE's own faults (OwnFault), a few at most. A hook and each line of the op log need SE's own faults
// only, so their cost does not grow with the project.
const (
	FindingsName = "findings/sentinel"
	FaultsName   = "findings/se"
	familyName   = "findings/*" // of every part
)

// OwnFault says whether a finding of rule is a fault of SE itself, or of its setup, and not one of the project.
func OwnFault(rule string) bool {
	switch rule {
	case string(errid.ToolMissing), string(errid.FormatMissing), string(errid.LogGap), string(errid.TrailerStep),
		string(errid.SeFailed), string(errid.TestNotRun), string(errid.SetupBroken), string(errid.TestOs):
		return true
	}
	return false
}

// setOf gives the value that holds the findings of rule.
func setOf(rule string) string {
	if OwnFault(rule) {
		return FaultsName
	}
	return FindingsName
}

// ID gives the id of a finding: <rule>@<path>, then #<part> when a named part tells it apart (a section, a link
// target), else :<line> when it has a line; <rule> alone with no path (K2). A part has no space and no @.
func ID(rule, p string, line int, part string) string {
	switch {
	case p == "":
		return rule
	case part != "":
		return rule + "@" + p + "#" + part
	case line > 0:
		return fmt.Sprintf("%s@%s:%d", rule, p, line)
	}
	return rule + "@" + p
}

// HelpLink gives the link of a finding of rule: the help entry that says why the rule exists (Q5.d).
func HelpLink(rule string) string { return "se help " + rule }

// New gives a finding in the one shape, with its id and link.
func New(rule, severity, p string, line int, part, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{
		Type: "finding", V: msg.Version("finding"),
		ID:          ID(rule, p, line, part),
		Rule:        rule,
		Severity:    severity,
		Path:        p,
		Line:        line,
		Cause:       cause,
		Expectation: expectation,
		Remedy:      remedy,
		Link:        HelpLink(rule),
	}
}

// Expectation gives what the rule id expects, as its entry in the register says, and false for a rule that says nothing.
func Expectation(rule string) (string, bool) {
	for _, e := range register.Rules() {
		if e.ID.String() == rule {
			return e.Expects, e.Expects != ""
		}
	}
	return "", false
}

// Shape gives an old finding (api.Finding) the one shape. A closed finding (no cause) and a rule with no
// expectation are refused.
func Shape(f Finding) (msg.Finding, error) {
	if f.Severity == resolve.LevelBlock { // what it did not stop is a finding of the highest level
		f.Severity = "critical"
	}
	e, ok := Expectation(f.Rule)
	if !ok {
		return msg.Finding{}, msg.Refuse(errid.ChecksFindingRule,
			"the rule "+f.Rule+" has no expectation",
			"the entry of a rule in the rules: of its module.yaml says what it expects",
			"add expects: to the entry "+f.Rule)
	}
	if strings.TrimSpace(f.Cause) == "" {
		return msg.Finding{}, msg.Refuse(errid.ChecksFindingClosed,
			"the finding of "+f.Rule+" on "+f.Path+" has no cause: it closes the rule's findings",
			"an open finding with a cause",
			"drop the open findings of the rule on the path instead of shaping it")
	}
	remedy := f.Remedy
	if strings.TrimSpace(remedy) == "" {
		remedy = "see " + HelpLink(f.Rule)
	}
	return New(f.Rule, f.Severity, f.Path, f.Line, "", f.Cause, e, remedy), nil
}

// ShapeAll shapes old findings and keeps each id once: a second finding at the same place gets the part of a hash
// of its line, its cause and a counter. Closed findings are left out.
func ShapeAll(fs []Finding) ([]msg.Finding, error) {
	var out []msg.Finding
	seen := map[string]bool{}
	for _, f := range fs {
		if strings.TrimSpace(f.Cause) == "" {
			continue
		}
		s, err := Shape(f)
		if err != nil {
			return nil, err
		}
		for n := 0; seen[s.ID]; n++ { // the line and a counter keep two seconds with one cause apart (MS1.1)
			sum := sha256.Sum256([]byte(fmt.Sprintf("%d\x00%d\x00%s", f.Line, n, f.Cause)))
			s.ID = ID(s.Rule, s.Path, 0, hex.EncodeToString(sum[:4]))
		}
		seen[s.ID] = true
		out = append(out, s)
	}
	return out, nil
}

// Messages gives fs as the messages of the set name (FindingsName, FaultsName), or the refusal of two findings with
// one id. A finding out of the shape is refused by the port (MSG1.4).
func Messages(name string, fs []msg.Finding) ([]msg.Message, error) {
	seen := map[string]bool{}
	ms := make([]msg.Message, 0, len(fs))
	for i := range fs {
		f := fs[i]
		if seen[f.ID] {
			return nil, msg.Refuse(errid.ChecksFindingTwice,
				"two findings have the id "+f.ID,
				name+" is a set keyed by id",
				"give each finding its own id: a line or a part (store.ID)")
		}
		seen[f.ID] = true
		ms = append(ms, &f)
	}
	return ms, nil
}
