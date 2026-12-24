package checks

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
)

// owner is the element of the checks in the old element list (files.Default, settings).
const owner = sentinelname.ModuleName

// Instance is the element instance of the checks in the wiring: the one writer of findings/sentinel.
const Instance = sentinelname.ModuleName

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
			o, err := openAt(x, a.Rule)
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
	p, err := portOf(x)
	if p == nil || err != nil {
		return err
	}
	if whole {
		ps = nil // no path stands for the whole set
	} else if len(ps) == 0 {
		return nil
	}
	return x.Files.Update(lockOf(name), owner, func([]byte) ([]byte, error) {
		return nil, p.Change(name, ps, func(now []msg.Message) ([]msg.Message, error) { // nil: the lock's file is never written
			set, err := f(findingsIn(now))
			if err != nil {
				return nil, err
			}
			return messages(name, set)
		})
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
	Waits    string // the looks that wait for the yes of the person, with what the agent says of each; "" for none
	Shown    string // the consequences of a changed text that nobody wanted, as an agent says; they stop nothing. "" for none
}

// Tell adds to the answer of a push what it shows the person and stops for nothing, and the missing inputs.
func (r Report) Tell(a cli.Answer) cli.Answer {
	if r.Shown != "" {
		a = a.Warn(unwanted+" "+r.Shown, "read the issue; the push does not wait for it")
	}
	return r.Result.Tell(a)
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

// sureFor is how long a gate asks again while a rule that can stop it got no answer: a part of SE that starts on a slow machine
// comes in it.
const sureFor = 30 * time.Second

// sure gives the answer of run, once each rule that counts did check. A rule that got no answer in time says nothing, and a gate
// must not take that for no finding: after sureFor the error says what did not check. An input that the project does not have
// holds nothing up.
func sure(x sio.IO, run func() (Result, error), counts func(rule string) bool) (Result, error) {
	var end time.Time
	for {
		res, err := run()
		if err != nil {
			return res, err
		}
		i := slices.IndexFunc(res.Missed, func(m Missed) bool { return m.Later && slices.ContainsFunc(m.Rules, counts) })
		if i < 0 {
			return res, nil
		}
		no := res.Missed[i].NotChecked
		no.Input = strings.Join(res.Missed[i].Rules, ", ") + " needs " + no.Input
		if x.Clock == nil {
			return res, no
		}
		if now := x.Clock.Now(); end.IsZero() {
			end = now.Add(sureFor)
		} else if !now.Before(end) {
			return res, no
		}
		x.Clock.Sleep(time.Second)
	}
}

// Release checks each file of the commit HEAD for a release: at the levels of the project, and with every rule that is on. It takes no
// finding from the owner in the hub, which rests on the watcher of the files: a change that this one misses would go out. The IDs of the
// project and its trace still come from the hub.
func Release(x sio.IO) (Result, error) {
	files, err := x.VCS.Files("HEAD") // never a part that the caller names: a file breaks by a change of another one too
	if err != nil {
		return Result{}, err
	}
	in := state.Read(x, Settings(), "")
	return sure(x, func() (Result, error) { return anew(x, "", files) }, func(id string) bool { l, on := level(in, id, ""); return on && l != "info" })
}

// Blocking runs the rules on the changed files at the levels in force (the prose rules too: a person may raise
// them to error), and reports. Error findings on other files are not the push's; critical ones are. A deleted
// file has no findings: its open findings are removed. No push passes while the open findings are not known, such as
// after a start of the hub: it then waits for the check of the whole tree.
func Blocking(x sio.IO, changed []string) (Report, error) {
	var r Report
	chat := x.Harness.Caller(x.Env).Chat
	ok, err := checked(x)
	if err != nil {
		return r, err
	}
	if !ok {
		tree, err := Tree(x.VCS)
		if err != nil {
			return r, err
		}
		if _, err := Whole(x, chat, tree); err != nil {
			return r, err
		}
	}
	in := state.Read(x, Settings(), chat)
	if r.Result, err = sure(x, func() (Result, error) { return Paths(x, chat, changed) }, func(id string) bool {
		l, on := level(in, id, "")
		return on && (l == "error" || l == "critical")
	}); err != nil {
		return r, err
	}
	var o OpenFindings
	if len(changed) > 0 { // no path stands for every path
		if o, err = openAt(x, "", changed...); err != nil {
			return r, err
		}
		o.Findings = InForce(x, o.Findings) // they were kept at the levels of whoever ran the check: here those of this chat count (F11)
	}
	stop, err := critical(x)
	if err != nil {
		return r, err
	}
	// Every open look stops a push, also on a file that the push does not hold: it is open because of this push. The kept
	// findings of the rule can be of the tree before the merge.
	o.Findings = slices.DeleteFunc(o.Findings, func(f Finding) bool { return f.Rule == lookRule })
	open, err := Looks(x)
	if err != nil {
		return r, err
	}
	if head, rows := preparedLines(open); len(rows) > 0 {
		r.Waits = head + ": " + strings.Join(rows, "; ")
	}
	if _, shown := followers(open); len(shown) > 0 {
		r.Shown = strings.Join(shown, "; ")
	}
	if severity, on := level(state.Read(x, Settings(), chat), lookRule, ""); on {
		for _, l := range open {
			f := l.finding()
			if l.Prepared != "" || l.Follows { // it waits for the person, who reads it with the work, or for nobody
				r.Found = append(r.Found, f)
				continue
			}
			f.Severity = severity
			if severity == "error" || severity == "critical" {
				r.Blocking = append(r.Blocking, f)
			}
			r.Found = append(r.Found, f)
		}
	}
	for _, f := range r.Found { // the code of a project with no item, when a person made that an error: it is kept for the whole tree
		if f.Path == codePath && (f.Severity == "error" || f.Severity == "critical") {
			r.Blocking = append(r.Blocking, f)
		}
	}
	stop = slices.DeleteFunc(stop, func(f Finding) bool { return slices.Contains(changed, f.Path) })
	for _, f := range append(o.Findings, stop...) {
		mine := slices.Contains(changed, f.Path)
		if f.Severity != "critical" && f.Severity != "error" {
			continue
		}
		if _, err := x.Files.Read(f.Path); mine && errors.Is(err, sio.ErrNotFound) {
			if err := keepFindings(x, f.Path, nil, nil); err != nil {
				return r, err
			}
			continue
		}
		r.Blocking = append(r.Blocking, f)
	}
	wrong, err := WrongDocuments(x, changed)
	r.Blocking = append(r.Blocking, wrong...)
	return r, err
}

// WrongDocuments gives the errors in the documents among the files changed of an SE project: a requirement that does not fit its form,
// or a link to nothing (F44.d). They come from the files as they are in the folder now, and from no finding that was kept before.
func WrongDocuments(x sio.IO, changed []string) ([]Finding, error) {
	if state.Mode(x) != "SE" || !slices.ContainsFunc(changed, func(p string) bool { return path.Ext(p) == ".md" }) {
		return nil, nil
	}
	all, err := x.VCS.Files("HEAD") // a file that is in no commit does not go out, so no link reaches it
	if err != nil {
		if _, none := x.VCS.Tip("HEAD"); !errors.Is(none, sio.ErrNotFound) { // else no commit is there yet
			return nil, err
		}
	}
	wrong, err := items.Wrong(x.Files, all, changed)
	if err != nil {
		return nil, err
	}
	fs := []Finding{}
	for _, f := range wrong {
		if f.Rule != string(errid.StoredEntry) { // the rules of the checks have it
			fs = append(fs, old(f))
		}
	}
	return slices.DeleteFunc(InForce(x, fs), func(f Finding) bool { return f.Severity != "error" && f.Severity != "critical" }), nil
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

// InForce gives fs at the levels in force in the chat (rule.<id>), as Apply keeps them, for a finding that is told and
// not kept; one of a rule that is off is left out.
func InForce(x sio.IO, fs []Finding) []Finding {
	if len(fs) == 0 {
		return nil
	}
	in, _ := split(x, fs)
	return in
}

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
			severity, on := level(in, f.Rule, f.Severity)
			if !on {
				continue
			}
			if f.Rule != lookRule || f.Severity != "info" { // what waits for the person, or follows with nobody asked, has no other level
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

// Findings is `se findings --open` (C05): the count of the open findings by severity, then one line each.
func Findings(x sio.IO, args []string) cli.Answer {
	if len(args) > 1 || len(args) == 1 && args[0] != "--open" { // the open findings are the only list (C05)
		return cli.Refuse(errid.CliUsage, "se findings lists the open findings; it takes no "+strings.Join(args, " "), "se findings --open")
	}
	o, err := Open(x)
	if err != nil {
		return cli.Fail(errid.ChecksFindings, "cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
	}
	n := unknown()
	lacks := n.Error() + "; " + n.Remedy
	if !o.Known { // the first command after a start of the hub
		begun, why := Begun(x)
		if begun {
			if o, err = Open(x); err != nil {
				return cli.Fail(errid.ChecksFindings, "cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
			}
		}
		lacks = cmp.Or(why, lacks)
	}
	in, off := split(x, o.Findings)
	o.Findings = in
	head := fmt.Sprintf("%d open", len(o.Findings))
	if !o.Known { // SE's own faults are known before any check ran
		head = "? open: " + lacks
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
	head += leftOut(len(o.Left))
	said := append(append([]string{head}, leftLines(o.Left)...), lines(o.Findings)...)
	for _, f := range off {
		said = append(said, f.Line())
	}
	return cli.Result(strings.Join(said, "\n"))
}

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

// split gives the findings at the levels in force in the chat of the caller, and apart those of a rule that is off there.
func split(x sio.IO, fs []Finding) (in []Finding, off []Off) {
	if len(fs) == 0 {
		return fs, nil
	}
	set := state.Read(x, Settings(), x.Harness.Caller(x.Env).Chat)
	in = []Finding{}
	for _, f := range fs {
		if severity, on := level(set, f.Rule, f.Severity); on {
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

// leftLines gives one line per rule that the check of the whole tree left out.
func leftLines(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Cause+"; remedy: "+f.Remedy)
	}
	return out
}

// unknown is the answer of a reader of the open findings while no check of the whole tree ran since the hub started.
func unknown() sio.NotChecked {
	return sio.NotChecked{Input: "a check of the whole tree", Remedy: "run se check --all"}
}

// Open gives the open findings (C05): a release reads every warning, error and critical one (F16). Known is false
// while no check of the whole tree ran since the hub started: a reader shows "?", never "no findings" (F5). SE's own
// faults, which each command writes, say nothing about the tree.
func Open(x sio.IO) (OpenFindings, error) { return openAt(x, "") }

// checked says whether the open findings are known (OpenFindings.Known). It reads no finding.
func checked(x sio.IO) (bool, error) {
	p, err := portOf(x)
	if p == nil || err != nil {
		return false, err
	}
	v, err := p.Count(FindingsName)
	return known(v), err
}

// SmallTree is the most files of a tree that SE checks unasked: well under a second of work.
const SmallTree = 300

// First checks the whole tree of an SE project when no check of it ran since the hub started, so that the status bar and
// a push know the findings. A tree with more files than most is left to se check --all, which the refusal of a push
// names; most 0 takes any tree.
func First(x sio.IO, most int) error {
	if state.Mode(x) != "SE" {
		return nil
	}
	if ok, err := checked(x); ok || err != nil {
		return err
	}
	ps, err := Tree(x.VCS)
	if err != nil || most > 0 && len(ps) > most {
		return err
	}
	_, err = Whole(x, "", ps)
	return err
}

// known says whether a writer gave the set v.
// known says whether the set v is known: a run over the whole tree wrote it. One checked file does not make it known.
func known(v sio.Value) bool { return v.Provided || !v.Unknown }

// openAt is Open for a reader that needs less: with a rule, it reads the set of that rule only; with paths, the
// findings of these paths only.
func openAt(x sio.IO, rule string, ps ...string) (OpenFindings, error) {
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
// a release reads those of its files. A push does not read them: they can be of a tree before (WrongDocuments).
func Beside(x sio.IO) ([]Finding, error) {
	p, err := portOf(x)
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
	fs, err := critical(x)
	var out []cli.Note
	if err != nil {
		out = append(out, cli.Note{Cause: "nobody knows the critical findings: they do not read (" + err.Error() + ")", Remedy: remedyOf(err)})
	}
	for _, f := range fs {
		out = append(out, cli.Note{Cause: f.Cause, Remedy: f.Remedy})
	}
	return out
}

// critical gives the open critical findings. It reads a set only when the counts of the set have one.
func critical(x sio.IO) ([]Finding, error) {
	p, err := portOf(x)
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

// keepFindings puts found in the open findings in place of the open findings of path p by the rules ids; ids nil stands
// for every rule.
func keepFindings(x sio.IO, p string, ids []string, found []Finding) error {
	shaped, err := ShapeAll(found)
	if err != nil {
		return err
	}
	return keepAll(x, []keptFile{{p: p, ids: ids, shaped: shaped}}, false)
}

// keepAll puts the findings of each entry of ks in place of the entry's earlier ones, with one change per set. whole is
// that of flush.
func keepAll(x sio.IO, ks []keptFile, whole bool) error {
	var ps []string
	for _, k := range ks {
		ps = append(ps, k.p)
	}
	for _, name := range []string{FindingsName, FaultsName} {
		err := change(x, name, ps, whole && name == FindingsName, func(set []msg.Finding) ([]msg.Finding, error) {
			at := map[string][]msg.Finding{} // by path: a run over the tree has thousands of paths
			for _, f := range set {
				at[f.Path] = append(at[f.Path], f)
			}
			for _, k := range ks {
				mine := slices.DeleteFunc(slices.Clone(k.shaped), func(f msg.Finding) bool { return setOf(f.Rule) != name })
				at[k.p] = append(slices.DeleteFunc(at[k.p], func(f msg.Finding) bool {
					return k.ids == nil || slices.Contains(k.ids, f.Rule)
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
