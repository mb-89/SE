// Package api has the values that cross between elements: a finding, its level, and what a stored file that SE cannot read says.
package api

// Finding is one finding (C05): rule, path, line, severity (info, warning, error or critical: F10), cause and
// remedy. A read gives the findings it met as values; the command reports them (E6). A finding with no severity
// closes the open findings of its rule on its path (C05 resolve_finding).
type Finding struct {
	Rule     string `json:"rule"`
	Path     string `json:"path"`
	Line     int    `json:"line,omitempty"`
	Severity string `json:"severity"`
	Cause    string `json:"cause"`
	Remedy   string `json:"remedy"`
}

// Closed is the finding that closes the open findings of the rule on the path p.
func Closed(rule, p string) Finding { return Finding{Rule: rule, Path: p} }
