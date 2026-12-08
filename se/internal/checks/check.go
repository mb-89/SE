// Package checks is E6 Checks.
package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/state"
)

// Check is `se check <path>` (C17). Built so far: the rules of fileRules, and the prose check of the person's
// Markdown files up to running Vale. Other kinds of file and the options are not built yet.
func Check(x sio.IO, args []string) cli.Answer {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return cli.Stub
	}
	p := args[0]
	if path.Ext(p) == ".md" && files.Default.Owner(p) == "" {
		return prose(x, p)
	}
	found, ok, err := checkFile(x, x.Harness.Caller(x.Env).Chat, p)
	var nw state.Newer
	switch {
	case !ok:
		return cli.Stub
	case errors.As(err, &nw):
		return cli.Refuse(nw.Refusal())
	case err != nil:
		return cli.Fail("cannot check "+p+" ("+err.Error()+")", "se check "+p)
	}
	return cli.Result(summary(found))
}

// After answers a tool call after it ran (C29): the findings on the file it changed go to the agent. The file
// path is the repository's: Claude Code sends an absolute path. No check runs in a foreign project (C13), or on a
// file outside the repository. Built so far: the Write and Edit tools.
func After(x sio.IO, ev sio.Event) cli.Answer {
	var in struct {
		Path string `json:"file_path"`
	}
	if ev.Name != "Write" && ev.Name != "Edit" || json.Unmarshal([]byte(ev.Args), &in) != nil || in.Path == "" {
		return cli.Stub
	}
	p, err := x.Files.Rel(in.Path)
	if err != nil || state.Mode(x.Files) != "SE" {
		return cli.Result("")
	}
	found, _, err := checkFile(x, ev.Chat, p)
	if err != nil {
		return cli.Result("").Warn("cannot check "+p+" ("+err.Error()+")", "se check "+p)
	}
	if len(found) == 0 {
		return cli.Result("")
	}
	return cli.Result(summary(found))
}

// prose runs Vale on the person's Markdown file. Built so far: up to running Vale. Only an SE project keeps the
// finding (C13).
func prose(x sio.IO, p string) cli.Answer {
	if _, err := x.Programs.Run("vale", []string{"--output=JSON", p}, ""); err != nil {
		f := Finding{Rule: "se-001", Path: p, Severity: "critical", Cause: "vale did not run (" + err.Error() + ")",
			Remedy: "se install --repair"}
		if state.Mode(x.Files) != "SE" {
			return cli.Fail(f.Cause, f.Remedy)
		}
		if err := keep(x.Files, p, []string{f.Rule}, []Finding{f}); err != nil {
			f.Cause += " and the finding was not kept (" + err.Error() + ")"
		}
		return cli.Fail(f.Cause, f.Remedy)
	}
	return cli.Stub // reading Vale's findings
}

// rule is a check of one kind of file. Its level in force comes from C04.
type rule struct {
	id    string
	reads func(p string) bool
	find  func(p string, b []byte) []Finding // checkFile sets Rule, Path and Severity
}

var fileRules = []rule{
	{id: "des-004", reads: func(p string) bool { return path.Base(p) == "contracts.json" }, find: noUsers},
	{id: "se-002", reads: func(p string) bool { return formatOf(p) != "" }, find: noFormat},
}

// levels are the default levels of E6's rules (C04); fileRules holds the checks built so far.
var levels = map[string]string{"des-004": "error", "doc-003": "warning", "se-002": "error", "tst-002": "error"}

// Settings are the settings E6 reads, with their defaults (C04).
func Settings() map[string]any {
	m := map[string]any{"rule.all.on": true}
	for id, level := range levels {
		m["rule."+id+".on"], m["rule."+id+".level"] = true, level
	}
	for _, s := range replaced() {
		m["step."+s.ID+".manual"] = manualDefault
	}
	return m
}

// checkFile runs the rules that read p, at the levels in force in the chat, and keeps their findings in an SE
// project. ok is false when no rule reads p. A deleted file has no findings: its open findings are removed, and the
// error is sio.ErrNotFound.
func checkFile(x sio.IO, chat, p string) (found []Finding, ok bool, err error) {
	var in state.Layers // the settings, read once when a rule reads p
	on := func(key string) bool {
		v, _ := in.Get(key)
		return v.Value != false
	}
	var ids []string
	var b []byte
	for _, r := range fileRules {
		if !r.reads(p) {
			continue
		}
		if ids == nil {
			in = state.Read(x, Settings(), chat)
			if b, err = x.Files.Read(p); errors.Is(err, sio.ErrNotFound) && state.Mode(x.Files) == "SE" {
				if e := keep(x.Files, p, nil, nil); e != nil {
					err = e
				}
			}
			if err != nil {
				return nil, true, err
			}
		}
		ids = append(ids, r.id)
		if !on("rule.all.on") || !on("rule."+r.id+".on") {
			continue
		}
		level, _ := in.Get("rule." + r.id + ".level")
		for _, f := range r.find(p, b) {
			f.Rule, f.Path, f.Severity = r.id, p, fmt.Sprint(level.Value)
			found = append(found, f)
		}
	}
	if len(ids) == 0 {
		return nil, false, nil
	}
	if state.Mode(x.Files) == "SE" {
		err = keep(x.Files, p, ids, found)
	}
	return found, true, err
}

// noUsers is des-004: a contract that no element uses.
func noUsers(_ string, b []byte) []Finding {
	var doc struct {
		Contracts map[string]struct {
			Users []string `json:"users"`
		} `json:"contracts"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	var out []Finding
	for _, id := range slices.Sorted(maps.Keys(doc.Contracts)) {
		if len(doc.Contracts[id].Users) == 0 {
			out = append(out, Finding{Line: lineOf(b, `"`+id+`"`), Cause: id + " has no users",
				Remedy: "name the elements that use " + id + " in its users, or remove " + id})
		}
	}
	return out
}

// lineOf is the line of the first s in b, or 0.
func lineOf(b []byte, s string) int {
	i := strings.Index(string(b), s)
	if i < 0 {
		return 0
	}
	return strings.Count(string(b[:i]), "\n") + 1
}

// summary is the answer of a check (C17): the count, then one line per finding with its remedy.
func summary(found []Finding) string {
	head := fmt.Sprintf("%d findings", len(found))
	if len(found) == 1 {
		head = "1 finding"
	}
	return strings.Join(append([]string{head}, lines(found)...), "\n")
}

// lines gives one line per finding with its remedy.
func lines(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		cause := ""
		if f.Cause != "" {
			cause = " (" + f.Cause + ")"
		}
		out = append(out, fmt.Sprintf("%s:%d: %s %s%s; remedy: %s", f.Path, f.Line, f.Rule, f.Severity, cause, f.Remedy))
	}
	return out
}
