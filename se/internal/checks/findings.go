package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

const (
	findingsPath   = ".se/findings.json"
	findingsFormat = "findings/1"
	owner          = "E6 Checks"
)

// Calls are the calls E6 offers (C05): report_finding, resolve_finding, and open_findings {rule}: the open findings
// of the rule, every open finding for none (the read of se findings --open).
func Calls() map[string]func(x sio.IO, args json.RawMessage) (any, error) {
	return map[string]func(x sio.IO, args json.RawMessage) (any, error){
		"E6.report_finding": func(x sio.IO, args json.RawMessage) (any, error) {
			var f Finding
			if err := json.Unmarshal(args, &f); err != nil {
				return nil, err
			}
			return nil, ReportFinding(x, f)
		},
		"E6.resolve_finding": func(x sio.IO, args json.RawMessage) (any, error) {
			var f Finding
			if err := json.Unmarshal(args, &f); err != nil {
				return nil, err
			}
			return nil, Resolve(x, f.Rule, f.Path)
		},
		"E6.open_findings": func(x sio.IO, args json.RawMessage) (any, error) {
			var a struct{ Rule string }
			if err := json.Unmarshal(args, &a); err != nil {
				return nil, err
			}
			ff, err := open(x.Files)
			return slices.DeleteFunc(ff.Findings, func(f Finding) bool { return a.Rule != "" && f.Rule != a.Rule }), err
		},
	}
}

// severities are the severities of a finding (F10), the most severe first.
func severities() []string { return []string{"critical", "error", "warning", "info"} }

// Finding is one finding (C05). Severity is info, warning, error or critical (F10).
type Finding = api.Finding

type findingsFile struct {
	Format   string    `json:"format"`
	Findings []Finding `json:"findings"`
}

// open reads the open findings; none when the file is not there.
func open(fs sio.Files) (findingsFile, error) {
	b, err := fs.Read(findingsPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return parse(nil)
	case err != nil:
		return findingsFile{Format: findingsFormat}, err
	}
	return parse(b)
}

// parse reads the bytes of the findings file (C41 findings/1); nil is no file. A newer major is refused
// (state.Newer); an older major, or a file with no format line, is read as it is (se-002 reports the missing line).
func parse(b []byte) (findingsFile, error) {
	ff := findingsFile{Format: findingsFormat}
	if b == nil {
		return ff, nil
	}
	if err := json.Unmarshal(b, &ff); err != nil {
		return ff, fmt.Errorf("%s: %w", findingsPath, err)
	}
	if ff.Format == "" {
		return ff, nil
	}
	if err := state.CheckFormat(ff.Format, findingsFormat); err != nil {
		return ff, fmt.Errorf("%s: %w", findingsPath, err)
	}
	return ff, nil
}

// change changes the open findings under the lock of the files module, so hooks that run at the same time lose
// no finding (C05). f answers false for no change.
func change(fs sio.Files, f func(ff *findingsFile) bool) error {
	return fs.Update(findingsPath, owner, func(old []byte) ([]byte, error) {
		ff, err := parse(old)
		if err != nil || !f(&ff) {
			return nil, err
		}
		b, err := json.MarshalIndent(ff, "", " ")
		return append(b, '\n'), err
	})
}

// Report is what the checks of a push to dev found (C05): the findings of the rules run now on the changed files, and
// the open findings a push to dev reads (F26): the error and critical findings on the changed files, and every critical
// finding wherever it sits, for SE is down (C25, CR-6 E1).
type Report struct {
	Found, Blocking []Finding
}

// Count gives the number of findings of the severity.
func Count(fs []Finding, severity string) int {
	n := 0
	for _, f := range fs {
		if f.Severity == severity {
			n++
		}
	}
	return n
}

// Blocking runs the rules on the changed files at the levels in force (the prose rules too: a person may raise
// them to error), and reports. Error findings on other files are not the push's; critical ones are. A deleted
// file has no findings: its open findings are removed.
func Blocking(x sio.IO, changed []string) (Report, error) {
	var r Report
	found, _, err := Paths(x, x.Harness.Caller(x.Env).Chat, changed)
	if err != nil {
		return r, err
	}
	r.Found = found
	ff, err := open(x.Files)
	if err != nil {
		return r, err
	}
	for _, f := range ff.Findings {
		mine := slices.Contains(changed, f.Path)
		if f.Severity != "critical" && (f.Severity != "error" || !mine) {
			continue
		}
		if _, err := x.Files.Read(f.Path); mine && errors.Is(err, sio.ErrNotFound) {
			if err := keep(x.Files, f.Path, nil, nil); err != nil {
				return r, err
			}
			continue
		}
		r.Blocking = append(r.Blocking, f)
	}
	return r, nil
}

// ReportFinding adds a finding to the open findings (C05 report_finding). A finding needs a remedy (Q5). The
// settings of its rule apply (Apply). Only an SE project keeps findings (C13).
func ReportFinding(x sio.IO, f Finding) error {
	switch {
	case f.Remedy == "":
		return errors.New("finding needs a remedy")
	case f.Rule == "" || f.Path == "":
		return errors.New("finding needs a rule and a path")
	case !slices.Contains(severities(), f.Severity):
		return fmt.Errorf("severity %q is not one of %s", f.Severity, strings.Join(severities(), ", "))
	case state.Mode(x) != "SE":
		return errors.New("foreign project: SE keeps no findings here")
	}
	return Apply(x, []Finding{f})
}

// Apply keeps and closes the findings a command met (C05), in one change of the findings file, which it writes
// only when something changes; nothing outside an SE project (C13). A finding with no severity closes the open
// findings of its rule on its path. The settings of a rule apply (C04, CR-6 E3): a rule that is off keeps no
// finding, and a level the person set replaces the reporter's severity. The same finding (rule, path, line and
// severity) reported again while it is open stays as first reported; with another severity it replaces the open
// one.
func Apply(x sio.IO, fs []Finding) error { return apply(x, x.Harness.Caller(x.Env).Chat, fs) }

// apply is Apply at the levels in force in the chat ("" for a release: the project settings and the defaults).
func apply(x sio.IO, chat string, fs []Finding) error {
	if len(fs) == 0 || state.Mode(x) != "SE" {
		return nil
	}
	var in state.Layers // read when a finding needs its level; what this read finds is not reported: no loop
	if slices.ContainsFunc(fs, func(f Finding) bool { return f.Severity != "" }) {
		in = state.Read(x, Settings(), chat)
	}
	put := func(ff *findingsFile) bool {
		changed := false
		for _, f := range fs {
			if f.Severity == "" {
				n := len(ff.Findings)
				ff.Findings = slices.DeleteFunc(ff.Findings, func(o Finding) bool { return o.Rule == f.Rule && o.Path == f.Path })
				changed = changed || len(ff.Findings) < n
				continue
			}
			severity, on := level(in, f.Rule, f.Severity)
			if !on {
				continue
			}
			f.Severity = severity
			i := slices.IndexFunc(ff.Findings, func(o Finding) bool { return o.Rule == f.Rule && o.Path == f.Path && o.Line == f.Line })
			switch {
			case i < 0:
				ff.Findings = append(ff.Findings, f)
			case ff.Findings[i].Severity == f.Severity:
				continue
			default:
				ff.Findings[i] = f
			}
			changed = true
		}
		return changed
	}
	if ff, err := open(x.Files); err == nil && !put(&ff) {
		return nil // no change: no lock, no write (most commands and hooks)
	}
	return change(x.Files, put)
}

// Resolve closes the open findings of the rule on the path p: the reporter found the cause gone. It writes
// nothing when none is open.
func Resolve(x sio.IO, rule, p string) error { return Apply(x, []Finding{api.Closed(rule, p)}) }

// Findings is `se findings --open` (C05): the count of the open findings by severity, then one line each.
func Findings(x sio.IO, args []string) cli.Answer {
	if len(args) > 1 || len(args) == 1 && args[0] != "--open" { // the open findings are the only list (C05)
		return cli.Refuse("se findings lists the open findings; it takes no "+strings.Join(args, " "), "se findings --open")
	}
	ff, err := open(x.Files)
	var nw state.Newer
	switch {
	case errors.As(err, &nw):
		return cli.Refuse(nw.Refusal())
	case err != nil:
		return cli.Fail("cannot read the findings ("+err.Error()+")", "repair or remove "+findingsPath+", then se check <path>")
	}
	head := fmt.Sprintf("%d open", len(ff.Findings))
	var counts []string
	for _, s := range severities() {
		if n := Count(ff.Findings, s); n > 0 {
			counts = append(counts, fmt.Sprintf("%d %s", n, s))
		}
	}
	if len(counts) > 0 {
		head += " (" + strings.Join(counts, ", ") + ")"
	}
	return cli.Result(strings.Join(append([]string{head}, lines(ff.Findings)...), "\n"))
}

// Open gives the open findings (C05): a release reads every warning, error and critical one (F16).
func Open(x sio.IO) ([]Finding, error) {
	ff, err := open(x.Files)
	return ff.Findings, err
}

// Critical gives the open critical findings, SE's own failures (F10), as notes; none when they cannot be read.
func Critical(x sio.IO) []cli.Note {
	ff, _ := open(x.Files)
	var out []cli.Note
	for _, f := range ff.Findings {
		if f.Severity == "critical" {
			out = append(out, cli.Note{Cause: f.Cause, Remedy: f.Remedy})
		}
	}
	return out
}

// keep puts found in the open findings in place of the open findings of path p by the rules ids; ids nil stands
// for every rule.
func keep(fs sio.Files, p string, ids []string, found []Finding) error {
	return change(fs, func(ff *findingsFile) bool {
		kept := []Finding{}
		for _, o := range ff.Findings {
			if o.Path != p || ids != nil && !slices.Contains(ids, o.Rule) {
				kept = append(kept, o)
			}
		}
		ff.Findings = append(kept, found...)
		return true
	})
}
