package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
)

// The Vale adapter (C38): Vale behind the programs module, the rules it serves (CR-7 G7), and the reading of its
// output into findings.

// proseRule is the prose rule Vale serves: each of Vale's alerts is a finding of it (F32).
const proseRule = "doc-003"

// served gives the rules a check tool serves (C38, CR-7 G7): Vale serves the prose rules.
func served(tool string) []string {
	if tool == "vale" {
		return []string{proseRule}
	}
	return nil
}

// alert is one alert of `vale --output=JSON` (Vale 3): stdout is a map of each path to its alerts.
type alert struct {
	Action struct {
		Name   string
		Params []string
	}
	Suggestions []string // what the action resolves to, when Vale knows it
	Check       string
	Message     string
	Link        string
	Match       string
	Line        int
}

// Vale runs Vale on the file p, the prose check of a changed file (F32), and gives its alerts as findings of the
// prose rule with no severity (the level in force sets it). An error is a Vale that did not run: missing, a
// runtime error (exit 2, its error on stderr), or output it cannot read. The bench times it (C31 use 3).
func Vale(x sio.IO, p string) ([]Finding, error) {
	r, err := x.Programs.Run("vale", []string{"--output=JSON", p}, "")
	switch {
	case err != nil:
		return nil, err
	case r.Exit != 0 && r.Exit != 1: // 1: an alert at Vale's error level
		return nil, valeError(r)
	}
	var out map[string][]alert
	if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil {
		return nil, fmt.Errorf("cannot read its output: %w", err)
	}
	var found []Finding
	for _, path := range slices.Sorted(maps.Keys(out)) {
		for _, a := range out[path] {
			found = append(found, Finding{Rule: proseRule, Path: p, Line: a.Line, Cause: a.Check + ": " + a.Message,
				Remedy: a.remedy()})
		}
	}
	return found, nil
}

// remedy is what the alert's action asks, on the text it matched.
func (a alert) remedy() string {
	fix := a.Suggestions
	if len(fix) == 0 && a.Action.Name == "replace" {
		fix = a.Action.Params
	}
	s := fmt.Sprintf("rewrite %q", a.Match)
	switch {
	case len(fix) > 0:
		s = fmt.Sprintf("replace %q with %q", a.Match, fix[0])
		for _, f := range fix[1:] {
			s += fmt.Sprintf(" or %q", f)
		}
	case a.Action.Name == "remove":
		s = fmt.Sprintf("remove %q", a.Match)
	}
	if a.Link != "" {
		s += " (" + a.Link + ")"
	}
	return s
}

// valeError is the error of a Vale run that failed: its code and text (Vale writes them as JSON with
// --output=JSON), else the first line of stderr, else the exit code.
func valeError(r sio.Result) error {
	var e struct{ Code, Text string }
	if json.Unmarshal([]byte(r.Stderr), &e) == nil && e.Text != "" {
		return errors.New(strings.TrimSpace(e.Code + " " + e.Text))
	}
	for _, l := range strings.Split(r.Stderr, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return errors.New(l)
		}
	}
	return fmt.Errorf("exit %d", r.Exit)
}
