// finding.go is CK1.1: every check speaks one finding shape, msg.Finding of MSG1.1, with a severity and four parts
// (cause, expectation, remedy, link; Q5). It gives the id rule, the link rule, a constructor, the shape
// of the rules of levels(), and the messages of findings/checks.
package checks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"se/internal/msg"
)

// The values the checks write. FindingsName holds the findings of the project, thousands in a large one. FaultsName
// holds SE's own faults (the rules se-...), a few at most. A hook and each line of the op log need SE's own faults
// only, so their cost does not grow with the project.
const (
	FindingsName = "findings/checks"
	FaultsName   = "findings/se"
)

// setOf gives the value that holds the findings of rule.
func setOf(rule string) string {
	if strings.HasPrefix(rule, "se-") {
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

// expectations are what each old rule of levels() expects (CK1 Open 1: one line per rule).
func expectations() map[string]string {
	return map[string]string{
		"des-004":          "every contract of the project is used by an element",
		"doc-001":          "every Markdown link resolves to a file of the repository",
		"doc-003":          "prose has sentences of at most 25 words and no word of the blocked list, and each table has a header row (Key and Value on a key-value table)",
		"tpl-001":          "each output of a step has every heading of the step's template",
		"trc-001":          "every item, code file and test names an item it serves, and each ID after serves: or traces: is an item of the project",
		lookRule:           "what rests on a text was looked at after the text changed",
		testRule:           "each test names the requirement it verifies",
		servedRule:         "each requirement is served by a design, by code or by a test",
		"mod-001":          "only a module's own folder holds the entries of its block list",
		"tst-001":          "every test passes",
		"tst-002":          "a test names each contract use and error of the project",
		"tst-003":          "the suite of an I/O module ran after its code and its contract last changed",
		"tst-004":          "each test that a change reaches passes on its inputs now",
		"tst-005":          "a test gives one result for its inputs",
		"arc-001":          "the build has the structure of the step that lists the elements",
		"step.output-says": "the output of a finished step says what the step must hold",
		ExampleRule:        "each requirement has an example: an input and the output you expect",
		"se-001":           "every check tool that a rule needs runs",
		"se-002":           "every stored file starts with its format line",
		"se-003":           "SE writes every operation to the op log",
		"se-005":           "a commit trailer names a step of the process",
		"se-006":           "SE answers every command without a failure of its own",
		"se-007":           "the tests run when a check needs their results",
		"se-008":           "SE's own machinery (its hooks and installed files) is in force",
		"se-009":           "the suite of the OS door passes on this machine",
		"ids-001":          "each ID names one item of the project",
		"ids-002":          "each item ID was taken from the ID service (se id)",
		"issuerefs.defers": "the repository reads without the issues: no sentence sends the reader to an issue",
		"issuerefs.bare":   "the repository reads without the issues: no sentence, list item or cell is only an issue reference",
	}
}

// Expectation gives what the old rule id expects, and false for a rule with no expectation.
func Expectation(rule string) (string, bool) {
	e, ok := expectations()[rule]
	return e, ok
}

// Shape gives an old finding (api.Finding) the one shape. A closed finding (no cause) and a rule with no
// expectation are refused.
func Shape(f Finding) (msg.Finding, error) {
	e, ok := Expectation(f.Rule)
	if !ok {
		return msg.Finding{}, &msg.Refusal{
			Cause:       "the rule " + f.Rule + " has no expectation",
			Expectation: "each rule of checks/check.go levels() has one line in expectations() (CK1.1)",
			Remedy:      "add the line of " + f.Rule + " to expectations() in se/internal/checks/finding.go"}
	}
	if strings.TrimSpace(f.Cause) == "" {
		return msg.Finding{}, &msg.Refusal{
			Cause:       "the finding of " + f.Rule + " on " + f.Path + " has no cause: it closes the rule's findings",
			Expectation: "an open finding with a cause",
			Remedy:      "drop the open findings of the rule on the path instead of shaping it"}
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

// messages gives fs as the messages of the set name (FindingsName, FaultsName), or the refusal of two findings with
// one id. A finding out of the shape is refused by the port (MSG1.4).
func messages(name string, fs []msg.Finding) ([]msg.Message, error) {
	seen := map[string]bool{}
	ms := make([]msg.Message, 0, len(fs))
	for i := range fs {
		f := fs[i]
		if seen[f.ID] {
			return nil, &msg.Refusal{
				Cause:       "two findings have the id " + f.ID,
				Expectation: name + " is a set keyed by id",
				Remedy:      "give each finding its own id: a line or a part (checks.ID)"}
		}
		seen[f.ID] = true
		ms = append(ms, &f)
	}
	return ms, nil
}
