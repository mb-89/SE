// Package shape makes a finding in the one shape (CK1.1): its id, its link and its parts.
package shape

import (
	"fmt"

	"se/internal/msg"
)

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
