package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
)

// owner is the element of the checks in the old element list (files.Default, settings).
const owner = ModuleName

// Instance is the element instance of the checks in the wiring: the one writer of findings/checks.
const Instance = ModuleName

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
			o, err := openRule(x, a.Rule)
			return slices.DeleteFunc(o.Findings, func(f Finding) bool { return a.Rule != "" && f.Rule != a.Rule }), err
		},
	}
}

// severities are the severities of a finding (F10), the most severe first.
func severities() []string { return []string{"critical", "error", "warning", "info"} }

// Finding is one finding (C05). Severity is info, warning, error or critical (F10).
type Finding = api.Finding

// lockOf gives the name of the lock that makes the writes of the set name one at a time, also across processes: each is
// a read, a merge and a write. SE's own faults have a lock of their own: they do not wait for a check of the whole
// tree. The files module keeps the locks in the system temp folder; it writes no file here.
func lockOf(name string) string {
	if name == FaultsName {
		return ".se/faults"
	}
	return ".se/findings"
}

// portOf gives the port of the checks on the hub of x; nil when x has no hub (a test that keeps no findings).
func portOf(x sio.IO) (sio.HubPort, error) {
	if x.Hub == nil {
		return nil, nil
	}
	return x.Hub.Port(Instance)
}

// readSet gives the set name on port p, and false while no check of the whole tree wrote it since the hub started (F5).
func readSet(p sio.HubPort, name string) ([]msg.Finding, bool, error) {
	v, err := p.Read(name)
	if err != nil {
		return nil, false, err
	}
	var out []msg.Finding
	known := v.Provided || !v.Unknown
	for _, m := range v.Messages {
		switch f, ok := m.(*msg.Finding); {
		case ok && f.Rule == sio.NotCheckedRule:
			known = false
		case ok:
			out = append(out, *f)
		}
	}
	return out, known, nil
}

// change reads the set name, gives it to f, and writes what f gives when f says it changed (F2), or when whole says that
// the set is the one of the whole tree and it was not known yet. Until then the set of the project carries the finding
// that marks it as a part. Nothing is kept when x has no hub.
func change(x sio.IO, name string, whole bool, f func(set []msg.Finding) ([]msg.Finding, bool, error)) error {
	p, err := portOf(x)
	if p == nil || err != nil {
		return err
	}
	return x.Files.Update(lockOf(name), owner, func([]byte) ([]byte, error) {
		set, known, err := readSet(p, name)
		if err != nil {
			return nil, err
		}
		set, changed, err := f(set)
		if err != nil || !changed && (known || !whole) {
			return nil, err
		}
		if n := unknown(); name == FindingsName && !known && !whole {
			set = append(set, New(sio.NotCheckedRule, "info", "", 0, "", n.Error(), "the open findings are those of the whole tree", n.Remedy))
		}
		return nil, Publish(p, name, set) // nil: the lock's file is never written
	})
}

// old gives the finding f in the shape the callers of the checks read.
func old(f msg.Finding) Finding {
	return Finding{Rule: f.Rule, Path: f.Path, Line: f.Line, Severity: f.Severity, Cause: f.Cause, Remedy: f.Remedy}
}

// Report is what the checks of a push to dev found (C05): the findings of the rules run now on the changed files, and
// the open findings a push to dev reads (F26): the error and critical findings on the changed files, and every critical
// finding wherever it sits, for SE is down (C25, CR-6 E1).
type Report struct {
	Result
	Blocking []Finding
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
// file has no findings: its open findings are removed. While no check of the whole tree ran, the open findings are not
// known, and no push passes on that: it is the error sio.NotChecked.
func Blocking(x sio.IO, changed []string) (Report, error) {
	var r Report
	o, err := Open(x) // before this run writes findings of its own
	if err != nil {
		return r, err
	}
	if !o.Known {
		return r, unknown()
	}
	if r.Result, err = Paths(x, x.Harness.Caller(x.Env).Chat, changed); err != nil {
		return r, err
	}
	if o, err = Open(x); err != nil {
		return r, err
	}
	for _, f := range o.Findings {
		mine := slices.Contains(changed, f.Path)
		if f.Severity != "critical" && (f.Severity != "error" || !mine) {
			continue
		}
		if _, err := x.Files.Read(f.Path); mine && errors.Is(err, sio.ErrNotFound) {
			if err := keep(x, f.Path, nil, nil); err != nil {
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
	of := map[string][]Finding{}
	for _, f := range fs {
		of[setOf(f.Rule)] = append(of[setOf(f.Rule)], f)
	}
	for _, name := range slices.Sorted(maps.Keys(of)) {
		if err := change(x, name, false, merge(in, of[name])); err != nil {
			return err
		}
	}
	return nil
}

// merge gives the change of a set that keeps and closes fs at the levels in force in in.
func merge(in state.Layers, fs []Finding) func([]msg.Finding) ([]msg.Finding, bool, error) {
	return func(set []msg.Finding) ([]msg.Finding, bool, error) {
		changed := false
		for _, f := range fs {
			if f.Severity == "" {
				n := len(set)
				set = slices.DeleteFunc(set, func(o msg.Finding) bool { return o.Rule == f.Rule && o.Path == f.Path })
				changed = changed || len(set) < n
				continue
			}
			severity, on := level(in, f.Rule, f.Severity)
			if !on {
				continue
			}
			f.Severity = severity
			s, err := Shape(f)
			if err != nil {
				return nil, false, err
			}
			i := slices.IndexFunc(set, func(o msg.Finding) bool { return o.ID == s.ID })
			switch {
			case i < 0:
				set = append(set, s)
			case set[i].Severity == s.Severity:
				continue
			default:
				set[i] = s
			}
			changed = true
		}
		return set, changed, nil
	}
}

// Resolve closes the open findings of the rule on the path p: the reporter found the cause gone. It writes
// nothing when none is open.
func Resolve(x sio.IO, rule, p string) error { return Apply(x, []Finding{api.Closed(rule, p)}) }

// Findings is `se findings --open` (C05): the count of the open findings by severity, then one line each.
func Findings(x sio.IO, args []string) cli.Answer {
	if len(args) > 1 || len(args) == 1 && args[0] != "--open" { // the open findings are the only list (C05)
		return cli.Refuse("se findings lists the open findings; it takes no "+strings.Join(args, " "), "se findings --open")
	}
	o, err := Open(x)
	if err != nil {
		return cli.Fail("cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
	}
	head := fmt.Sprintf("%d open", len(o.Findings))
	if !o.Known { // SE's own faults are known before any check ran
		n := unknown()
		head = "? open: " + n.Error() + "; " + n.Remedy
	}
	var counts []string
	for _, s := range severities() {
		if n := Count(o.Findings, s); n > 0 {
			counts = append(counts, fmt.Sprintf("%d %s", n, s))
		}
	}
	if len(counts) > 0 && o.Known {
		head += " (" + strings.Join(counts, ", ") + ")"
	}
	return cli.Result(strings.Join(append([]string{head}, lines(o.Findings)...), "\n"))
}

// unknown is the answer of a reader of the open findings while no check of the whole tree ran since the hub started.
func unknown() sio.NotChecked {
	return sio.NotChecked{Input: "a check of the whole tree", Remedy: "run se check --all"}
}

// Open gives the open findings (C05): a release reads every warning, error and critical one (F16). Known is false
// while no check of the whole tree ran since the hub started: a reader shows "?", never "no findings" (F5). SE's own
// faults, which each command writes, say nothing about the tree.
func Open(x sio.IO) (OpenFindings, error) { return openRule(x, "") }

// openRule is Open for a reader that needs the findings of one rule: it reads the set of that rule only; "" reads both.
func openRule(x sio.IO, rule string) (OpenFindings, error) {
	out := OpenFindings{Findings: []Finding{}}
	p, err := portOf(x)
	if p == nil || err != nil {
		return out, err
	}
	names := []string{FindingsName, FaultsName}
	if rule != "" {
		names = []string{setOf(rule)}
	}
	for _, name := range names {
		set, known, err := readSet(p, name)
		if err != nil {
			return out, err
		}
		out.Known = out.Known || known && (name == FindingsName || rule != "")
		for _, f := range set {
			out.Findings = append(out.Findings, old(f))
		}
	}
	return out, nil
}

// OpenFindings are the open findings; Known is false while no check of the whole tree ran since the hub started.
type OpenFindings struct {
	Findings []Finding
	Known    bool
}

// Critical gives the open critical findings, SE's own failures (F10), as notes; none when they cannot be read.
func Critical(x sio.IO) []cli.Note {
	o, _ := Open(x)
	var out []cli.Note
	for _, f := range o.Findings {
		if f.Severity == "critical" {
			out = append(out, cli.Note{Cause: f.Cause, Remedy: f.Remedy})
		}
	}
	return out
}

// keep puts found in the open findings in place of the open findings of path p by the rules ids; ids nil stands
// for every rule.
func keep(x sio.IO, p string, ids []string, found []Finding) error {
	shaped, err := ShapeAll(found)
	if err != nil {
		return err
	}
	return keepAll(x, []keptFile{{p: p, ids: ids, shaped: shaped}}, false)
}

// keepAll puts the findings of each entry of ks in place of the entry's earlier ones, with one write per set.
// whole is that of flush.
func keepAll(x sio.IO, ks []keptFile, whole bool) error {
	for _, name := range []string{FindingsName, FaultsName} {
		err := change(x, name, whole && name == FindingsName, func(set []msg.Finding) ([]msg.Finding, bool, error) {
			out := set
			for _, k := range ks {
				mine := slices.DeleteFunc(slices.Clone(k.shaped), func(f msg.Finding) bool { return setOf(f.Rule) != name })
				out = replace(out, k.p, k.ids, mine)
			}
			return out, !slices.EqualFunc(set, out, same), nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// replace gives set with shaped in place of its findings of path p by the rules ids (nil: every rule).
func replace(set []msg.Finding, p string, ids []string, shaped []msg.Finding) []msg.Finding {
	kept := []msg.Finding{}
	for _, o := range set {
		if o.Path != p || ids != nil && !slices.Contains(ids, o.Rule) {
			kept = append(kept, o)
		}
	}
	return append(kept, shaped...)
}

// same says whether two findings are the same entry of the set.
func same(a, b msg.Finding) bool {
	msg.SetStamp(&a, msg.Stamp{})
	msg.SetStamp(&b, msg.Stamp{})
	return a == b
}

// Change is one finding that is new, changed or closed (F4). Closed findings carry the last entry seen.
type Change struct {
	ID      string
	Finding msg.Finding
	Closed  bool
}

// Watch calls fn once for each finding of the value name (findings/checks, or another findings value) that is new,
// changed or closed by a write. The set at the call is the start: it gives no call. port is the watcher's port.
func Watch(port sio.HubPort, name string, fn func(Change)) (stop func(), err error) {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()
	last := map[string]msg.Finding{}
	stop, err = port.Watch(name, func(v sio.Value) {
		mu.Lock()
		defer mu.Unlock()
		now := map[string]msg.Finding{}
		for _, m := range v.Messages {
			if f, ok := m.(*msg.Finding); ok {
				now[f.ID] = *f
			}
		}
		for _, id := range slices.Sorted(maps.Keys(now)) {
			if o, ok := last[id]; !ok || !same(o, now[id]) {
				fn(Change{ID: id, Finding: now[id]})
			}
		}
		for _, id := range slices.Sorted(maps.Keys(last)) {
			if _, ok := now[id]; !ok {
				fn(Change{ID: id, Finding: last[id], Closed: true})
			}
		}
		last = now
	})
	if err != nil {
		return nil, err
	}
	set, _, err := readSet(port, name)
	if err != nil {
		stop()
		return nil, err
	}
	for _, f := range set {
		last[f.ID] = f
	}
	return stop, nil
}
