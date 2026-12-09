package checks

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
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

// alert is one alert of `vale --output=JSON` (Vale 3): stdout is a map of each path to its alerts. Vale 3.9.1
// writes no suggestions: the action names the fix (finding 12 of the wave 4 review).
type alert struct {
	Action struct {
		Name   string
		Params []string
	}
	Check   string
	Message string
	Link    string
	Match   string
	Line    int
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

// remedy is what the alert's action asks, on the text it matched: replace (its params), remove, suggest
// (spellings) and edit (Vale 3.9.1: regex, trim, trim_left, trim_right, truncate, split); else rewrite.
func (a alert) remedy() string {
	var fix []string
	switch a.Action.Name {
	case "replace":
		fix = a.Action.Params
	case "edit":
		if f, ok := edit(a.Match, a.Action.Params); ok {
			fix = []string{f}
		}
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
	case a.Action.Name == "suggest" && slices.Equal(a.Action.Params, []string{"spellings"}):
		s = fmt.Sprintf("fix the spelling of %q", a.Match)
	}
	if a.Link != "" {
		s += " (" + a.Link + ")"
	}
	return s
}

// edit gives the text Vale's edit action makes of match; false when the action is not one SE knows or fails.
func edit(match string, params []string) (string, bool) {
	arg := func(i int) string {
		if i < len(params) {
			return params[i]
		}
		return ""
	}
	if len(params) == 0 {
		return "", false
	}
	switch params[0] {
	case "regex":
		re, err := regexp.Compile(arg(1))
		if err != nil {
			return "", false
		}
		return re.ReplaceAllString(match, arg(2)), true
	case "trim_right":
		return strings.TrimRight(match, arg(1)), true
	case "trim_left":
		return strings.TrimLeft(match, arg(1)), true
	case "trim":
		return strings.Trim(match, arg(1)), true
	case "truncate":
		return strings.Split(match, arg(1))[0], true
	case "split":
		parts := strings.Split(match, arg(1))
		if i, err := strconv.Atoi(arg(2)); err == nil && i >= 0 && i < len(parts) {
			return parts[i], true
		}
	}
	return "", false
}

// runError is a Vale run that stopped with a runtime error (exit 2): Vale's code and the lines of its text, joined
// into one line (C43).
type runError struct{ text string }

func (e runError) Error() string { return e.text }

// valeError is the error of a Vale run that failed: its code and text (Vale writes them as JSON with
// --output=JSON) in one line, else the first line of stderr, else the exit code.
func valeError(r sio.Result) error {
	var e struct{ Code, Text string }
	if json.Unmarshal([]byte(r.Stderr), &e) == nil && e.Text != "" {
		var parts []string
		for _, l := range strings.Split(e.Text, "\n") {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "Execution stopped") {
				parts = append(parts, l)
			}
		}
		text := strings.Join(parts, ": ")
		if !strings.HasPrefix(text, e.Code) {
			text = strings.TrimSpace(e.Code + " " + text)
		}
		return runError{text}
	}
	for _, l := range strings.Split(r.Stderr, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return runError{l}
		}
	}
	return runError{fmt.Sprintf("exit %d", r.Exit)}
}

// ValeConfig is Vale's settings file of the project (C41, CR-8 H2: E6 owns it; se new writes it).
const ValeConfig = ".vale.ini"

// valeSettings is the .vale.ini se new writes (CR-8 H2): Vale's own style on the person's Markdown files. It names
// no StylesPath: Vale 3.9.1 stops (E100) when that folder is not there, and Git keeps no empty folder.
const valeSettings = "# Vale settings of this SE project (E6 Checks; Vale 3)\nMinAlertLevel = suggestion\n\n[*.md]\nBasedOnStyles = Vale\n"

// Start writes the files of E6 that an SE project in f lacks (C41, CR-8 H2): .vale.ini. It gives the paths it wrote.
func Start(f sio.Files) ([]string, error) {
	if exists(f, ValeConfig) {
		return nil, nil
	}
	return []string{ValeConfig}, f.Write(ValeConfig, []byte(valeSettings), owner)
}
