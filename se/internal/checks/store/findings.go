package store

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
)

// Owner is the element of the checks in the old element list (files.Default, settings).
const Owner = sentinelname.ModuleName

// Instance is the element instance of the checks in the wiring: the one writer of findings/sentinel.
const Instance = sentinelname.ModuleName

// Calls are the calls E6 offers (C05): report_finding, resolve_finding, and open_findings {rule}: the open findings
// of the rule, every open finding for none (the read of se findings --open).
func Calls() map[string]func(x sio.IO, args json.RawMessage) (any, error) {
	about := func(do func(x sio.IO, f Finding) (any, error)) func(x sio.IO, args json.RawMessage) (any, error) {
		return func(x sio.IO, args json.RawMessage) (any, error) {
			var f Finding
			if err := json.Unmarshal(args, &f); err != nil {
				return nil, err
			}
			return do(x, f)
		}
	}
	return map[string]func(x sio.IO, args json.RawMessage) (any, error){
		"E6.report_finding":  about(func(x sio.IO, f Finding) (any, error) { return nil, ReportFinding(x, f) }),
		"E6.resolve_finding": about(func(x sio.IO, f Finding) (any, error) { return nil, Resolve(x, f.Rule, f.Path) }),
		"E6.open_findings": about(func(x sio.IO, a Finding) (any, error) {
			o, err := OpenAt(x, a.Rule)
			return slices.DeleteFunc(o.Findings, func(f Finding) bool { return a.Rule != "" && f.Rule != a.Rule }), err
		}),
	}
}

// Finding is one finding (C05). Severity is info, warning, error or critical (F10).
type Finding = api.Finding

// LockOf gives the name of the lock that makes the writes of the set name one at a time, also across processes: each is
// a read, a merge and a write. SE's own faults have a lock of their own: they do not wait for a check of the whole
// tree. The files module keeps the locks in the system temp folder; it writes no file here.
func LockOf(name string) string {
	if name == FaultsName {
		return ".se/faults"
	}
	return ".se/findings"
}

// PortOf gives the port of the checks on the hub of x; nil when x has no hub (a test that keeps no findings).
func PortOf(x sio.IO) (sio.HubPort, error) {
	if x.Hub == nil {
		return nil, nil
	}
	return x.Hub.Port(Instance)
}

// findingsIn gives the findings among ms.
func findingsIn(ms []msg.Message) []msg.Finding {
	var out []msg.Finding
	for _, m := range ms {
		if f, ok := m.(*msg.Finding); ok {
			out = append(out, *f)
		}
	}
	return out
}

// change gives f the findings of the paths ps in the set name, and keeps what f gives in their place (F2). A finding
// is kept under its path, so a change costs the findings of ps and not the set. whole says that the run checked the
// whole tree: after it the set is known, also when it is empty. Nothing is kept when x has no hub.
func change(x sio.IO, name string, ps []string, whole bool, f func(set []msg.Finding) ([]msg.Finding, error)) error {
	p, err := PortOf(x)
	if p == nil || err != nil {
		return err
	}
	if whole {
		ps = nil // no path stands for the whole set
	} else if len(ps) == 0 {
		return nil
	}
	return x.Files.Update(LockOf(name), Owner, func([]byte) ([]byte, error) {
		return nil, p.Change(name, ps, func(now []msg.Message) ([]msg.Message, error) { // nil: the lock's file is never written
			set, err := f(findingsIn(now))
			if err != nil {
				return nil, err
			}
			return Messages(name, set)
		})
	})
}

// old gives the finding f in the shape the callers of the checks read.
func old(f msg.Finding) Finding {
	return Finding{Rule: f.Rule, Path: f.Path, Line: f.Line, Severity: f.Severity, Cause: f.Cause, Remedy: f.Remedy}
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

// ReportFinding adds a finding to the open findings (C05 report_finding). A finding needs a remedy (Q5). The
// settings of its rule apply (Apply). Only an SE project keeps findings (C13).
func ReportFinding(x sio.IO, f Finding) error {
	switch {
	case f.Remedy == "":
		return errors.New("finding needs a remedy")
	case f.Rule == "" || f.Path == "":
		return errors.New("finding needs a rule and a path")
	case !slices.Contains(Severities(), f.Severity):
		return fmt.Errorf("severity %q is not one of %s", f.Severity, strings.Join(Severities(), ", "))
	case state.Mode(x) != "SE":
		return errors.New("foreign project: SE keeps no findings here")
	}
	if _, err := Shape(f); err != nil {
		return err
	}
	return Apply(x, []Finding{f})
}

// Apply keeps and closes the findings a command met (C05), in one change of each set they belong to (setOf), which it
// writes only when something changes; nothing outside an SE project (C13). A finding with no severity closes the open
// findings of its rule on its path. The settings of a rule apply (C04, CR-6 E3): a rule that is off keeps no
// finding, and a level the person set replaces the reporter's severity. The same finding (rule, path, line and
// severity) reported again while it is open stays as first reported; with another severity it replaces the open
// one.
func Apply(x sio.IO, fs []Finding) error { return ApplyIn(x, x.Harness.Caller(x.Env).Chat, fs) }

// InForce gives fs at the levels in force in the chat (rule.<id>), as Apply keeps them, for a finding that is told and
// not kept; one of a rule that is off is left out.
func InForce(x sio.IO, fs []Finding) []Finding {
	if len(fs) == 0 {
		return nil
	}
	in, _ := Split(x, fs)
	return in
}

// ApplyIn is Apply at the levels in force in the chat ("" for a release: the project settings and the defaults).
func ApplyIn(x sio.IO, chat string, fs []Finding) error {
	if len(fs) == 0 || state.Mode(x) != "SE" {
		return nil
	}
	var in state.Layers // read when a finding needs its level; what this read finds is not reported: no loop
	if slices.ContainsFunc(fs, func(f Finding) bool { return f.Severity != "" }) {
		in = state.Read(x, Settings(), chat)
	}
	of := map[string][]Finding{}
	for _, f := range fs {
		of[setOf(f.Rule)] = append(of[setOf(f.Rule)], f)
	}
	for _, name := range slices.Sorted(maps.Keys(of)) {
		var ps []string
		for _, f := range of[name] {
			ps = append(ps, f.Path)
		}
		if err := change(x, name, ps, false, merge(in, of[name])); err != nil {
			return err
		}
	}
	return nil
}

// merge gives the change of a set that keeps and closes fs at the levels in force in in.
func merge(in state.Layers, fs []Finding) func([]msg.Finding) ([]msg.Finding, error) {
	return func(set []msg.Finding) ([]msg.Finding, error) {
		for _, f := range fs {
			if f.Severity == "" {
				set = slices.DeleteFunc(set, func(o msg.Finding) bool { return o.Rule == f.Rule && o.Path == f.Path })
				continue
			}
			severity, on := Level(in, f.Rule, f.Severity)
			if !on {
				continue
			}
			if f.Rule != string(errid.TraceLook) || f.Severity != "info" { // a prepared look waits for the person, at no other level
				f.Severity = severity
			}
			s, err := Shape(f)
			if err != nil {
				return nil, err
			}
			i := slices.IndexFunc(set, func(o msg.Finding) bool { return o.ID == s.ID })
			switch {
			case i < 0:
				set = append(set, s)
			case set[i].Severity != s.Severity:
				set[i] = s
			}
		}
		return set, nil
	}
}

// Resolve closes the open findings of the rule on the path p: the reporter found the cause gone. It writes
// nothing when none is open.
func Resolve(x sio.IO, rule, p string) error { return Apply(x, []Finding{api.Closed(rule, p)}) }

// Off is an open finding of a rule that a setting switched off: it counts nowhere the setting is in force.
type Off struct {
	Finding
	Key            string // the setting
	Scope, By, Why string // chat or project, with who set it and why
}

// Line shows the finding as off, with who switched it off and why.
func (o Off) Line() string {
	at := o.Path
	if o.Finding.Line > 0 {
		at += fmt.Sprintf(":%d", o.Finding.Line)
	}
	who := "for the " + o.Scope
	if o.By != "" {
		who += ", by the " + o.By
	}
	if o.Why != "" {
		who += ": " + o.Why
	}
	return fmt.Sprintf("off: %s in %s (%s off %s)", o.Rule, at, o.Key, who)
}

// Split gives the findings at the levels in force in the chat of the caller, and apart those of a rule that is off there.
func Split(x sio.IO, fs []Finding) (in []Finding, off []Off) {
	if len(fs) == 0 {
		return fs, nil
	}
	set := state.Read(x, Settings(), x.Harness.Caller(x.Env).Chat)
	in = []Finding{}
	for _, f := range fs {
		if severity, on := Level(set, f.Rule, f.Severity); on {
			f.Severity = severity
			in = append(in, f)
			continue
		}
		o := Off{Finding: f, Key: api.LevelKey(f.Rule)}
		o.Scope, o.By, o.Why = set.Who(o.Key)
		off = append(off, o)
	}
	return in, off
}

// Unknown is the answer of a reader of the open findings while no check of the whole tree ran since the hub started.
func Unknown() sio.NotChecked {
	return sio.NotChecked{Input: "a check of the whole tree", Remedy: "run se check --all"}
}

// Open gives the open findings (C05): a release reads every warning, error and critical one (F16). Known is false
// while no check of the whole tree ran since the hub started: a reader shows "?", never "no findings" (F5). SE's own
// faults, which each command writes, say nothing about the tree.
func Open(x sio.IO) (OpenFindings, error) { return OpenAt(x, "") }

// Checked says whether the open findings are known (OpenFindings.Known). It reads no finding.
func Checked(x sio.IO) (bool, error) {
	p, err := PortOf(x)
	if p == nil || err != nil {
		return false, err
	}
	v, err := p.Count(FindingsName)
	return known(v), err
}

// known says whether the set v is known: a run over the whole tree wrote it. One checked file does not make it known.
func known(v sio.Value) bool { return v.Provided || !v.Unknown }

// OpenAt is Open for a reader that needs less: with a rule, it reads the set of that rule only; with paths, the
// findings of these paths only.
func OpenAt(x sio.IO, rule string, ps ...string) (OpenFindings, error) {
	out := OpenFindings{Findings: []Finding{}}
	p, err := PortOf(x)
	if p == nil || err != nil {
		return out, err
	}
	names := []string{FindingsName, FaultsName}
	if rule != "" {
		names = []string{setOf(rule)}
	}
	for _, name := range names {
		v, err := p.Read(name, ps...)
		if err != nil {
			return out, err
		}
		out.Known = out.Known || known(v) && (name == FindingsName || rule != "")
		for _, f := range findingsIn(v.Messages) {
			if f.Path == TreePath {
				out.Left = append(out.Left, old(f))
				continue
			}
			out.Findings = append(out.Findings, old(f))
		}
	}
	return out, nil
}

// Beside gives the open findings of the parts of SE beside the checks, such as the item index and the settings: the status bar counts them, and
// a release reads those of its files. A push does not read them.
func Beside(x sio.IO) ([]Finding, error) {
	p, err := PortOf(x)
	if p == nil || err != nil {
		return nil, err
	}
	v, err := p.Read(familyName)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, f := range findingsIn(v.Messages) {
		if f.Source == Instance {
			continue
		}
		o := old(f)
		o.Path = cmp.Or(o.Path, "this machine")
		out = append(out, o)
	}
	return out, nil
}

// OpenFindings are the open findings; Known is false while no check of the whole tree ran since the hub started.
type OpenFindings struct {
	Findings []Finding
	Left     []Finding // the rules that the last check of the whole tree left out, each with its reason
	Known    bool
}

// Critical gives the open critical findings, SE's own failures (F10), as notes; one says why when they cannot be read.
func Critical(x sio.IO) []cli.Note {
	fs, err := AllCritical(x)
	var out []cli.Note
	if err != nil {
		out = append(out, cli.Note{Cause: "nobody knows the critical findings: they do not read (" + err.Error() + ")", Remedy: RemedyOf(err)})
	}
	for _, f := range fs {
		out = append(out, cli.Note{Cause: f.Cause, Remedy: f.Remedy})
	}
	return out
}

// AllCritical gives the open critical findings. It reads a set only when the counts of the set have one.
func AllCritical(x sio.IO) ([]Finding, error) {
	p, err := PortOf(x)
	if p == nil || err != nil {
		return nil, err
	}
	var out []Finding
	for _, name := range []string{FindingsName, FaultsName} {
		v, err := p.Count(name)
		if err == nil && v.Counts["critical"] > 0 {
			v, err = p.Read(name)
		}
		if err != nil {
			return nil, err
		}
		for _, f := range findingsIn(v.Messages) {
			if f.Severity == "critical" {
				out = append(out, old(f))
			}
		}
	}
	return out, nil
}

// KeepAll puts the findings of each entry of ks in place of the entry's earlier ones, with one change per set. whole is
// that of flush.
func KeepAll(x sio.IO, ks []KeptFile, whole bool) error {
	var ps []string
	for _, k := range ks {
		ps = append(ps, k.Path)
	}
	for _, name := range []string{FindingsName, FaultsName} {
		err := change(x, name, ps, whole && name == FindingsName, func(set []msg.Finding) ([]msg.Finding, error) {
			at := map[string][]msg.Finding{} // by path: a run over the tree has thousands of paths
			for _, f := range set {
				at[f.Path] = append(at[f.Path], f)
			}
			for _, k := range ks {
				mine := slices.DeleteFunc(slices.Clone(k.Shaped), func(f msg.Finding) bool { return setOf(f.Rule) != name })
				at[k.Path] = append(slices.DeleteFunc(at[k.Path], func(f msg.Finding) bool {
					return k.IDs == nil || slices.Contains(k.IDs, f.Rule)
				}), mine...)
			}
			return slices.Concat(slices.Collect(maps.Values(at))...), nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
