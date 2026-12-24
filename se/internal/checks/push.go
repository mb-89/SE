package checks

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/state"
)

// Report is what the checks of a push to dev found (C05): the findings of the rules run now on the changed files, and
// the open findings a push to dev reads (F26): the error and critical findings on the changed files, and every critical
// finding wherever it sits, for SE is down (C25, CR-6 E1).
type Report struct {
	Result
	Blocking []store.Finding
	Waits    string // the looks that wait for the yes of the person, with what the agent says of each; "" for none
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
		i := slices.IndexFunc(res.Missed, func(m trace.Missed) bool { return m.Later && slices.ContainsFunc(m.Rules, counts) })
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
	in := state.Read(x, store.Settings(), "")
	return sure(x, func() (Result, error) { return anew(x, "", files) }, func(id string) bool { l, on := store.Level(in, id, ""); return on && l != "info" })
}

// Blocking runs the rules on the changed files at the levels in force (the prose rules too: a person may raise
// them to error), and reports. Error findings on other files are not the push's; critical ones are. A deleted
// file has no findings: its open findings are removed. No push passes while the open findings are not known, such as
// after a start of the hub: it then waits for the check of the whole tree.
func Blocking(x sio.IO, changed []string) (Report, error) {
	var r Report
	chat := x.Harness.Caller(x.Env).Chat
	ok, err := store.Checked(x)
	if err != nil {
		return r, err
	}
	if !ok {
		tree, err := trace.Tree(x.VCS)
		if err != nil {
			return r, err
		}
		if _, err := Whole(x, chat, tree); err != nil {
			return r, err
		}
	}
	in := state.Read(x, store.Settings(), chat)
	if r.Result, err = sure(x, func() (Result, error) { return Paths(x, chat, changed) }, func(id string) bool {
		l, on := store.Level(in, id, "")
		return on && stops(l)
	}); err != nil {
		return r, err
	}
	var o store.OpenFindings
	if len(changed) > 0 { // no path stands for every path
		if o, err = store.OpenAt(x, "", changed...); err != nil {
			return r, err
		}
		o.Findings = store.InForce(x, o.Findings) // they were kept at the levels of whoever ran the check: here those of this chat count (F11)
	}
	stop, err := store.AllCritical(x)
	if err != nil {
		return r, err
	}
	// Every open look stops a push, also on a file that the push does not hold: it is open because of this push. The kept
	// findings of the rule can be of the tree before the merge.
	o.Findings = slices.DeleteFunc(o.Findings, func(f store.Finding) bool { return f.Rule == trace.LookRule })
	open, err := trace.Looks(x)
	if err != nil {
		return r, err
	}
	if head, rows := trace.PreparedLines(open); len(rows) > 0 {
		r.Waits = head + ": " + strings.Join(rows, "; ")
	}
	if severity, on := store.Level(in, trace.LookRule, ""); on {
		for _, l := range open {
			f := l.Finding()
			if l.Prepared != "" { // it waits for the person, who reads it with the work
				r.Found = append(r.Found, f)
				continue
			}
			f.Severity = severity
			if stops(severity) {
				r.Blocking = append(r.Blocking, f)
			}
			r.Found = append(r.Found, f)
		}
	}
	for _, f := range r.Found { // the code of a project with no item, when a person made that an error: it is kept for the whole tree
		if f.Path == trace.CodePath && stops(f.Severity) {
			r.Blocking = append(r.Blocking, f)
		}
	}
	stop = slices.DeleteFunc(stop, func(f store.Finding) bool { return slices.Contains(changed, f.Path) })
	for _, f := range append(o.Findings, stop...) {
		mine := slices.Contains(changed, f.Path)
		if !stops(f.Severity) {
			continue
		}
		if _, err := x.Files.Read(f.Path); mine && errors.Is(err, sio.ErrNotFound) {
			if err := store.KeepAll(x, []store.KeptFile{{Path: f.Path}}, false); err != nil {
				return r, err
			}
			continue
		}
		r.Blocking = append(r.Blocking, f)
	}
	return r, nil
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
	if ok, err := store.Checked(x); ok || err != nil {
		return err
	}
	ps, err := trace.Tree(x.VCS)
	if err != nil || most > 0 && len(ps) > most {
		return err
	}
	_, err = Whole(x, "", ps)
	return err
}

// Findings is `se findings --open` (C05): the count of the open findings by severity, then one line each.
func Findings(x sio.IO, args []string) cli.Answer {
	if len(args) > 1 || len(args) == 1 && args[0] != "--open" { // the open findings are the only list (C05)
		return cli.Refuse(errid.CliUsage, "se findings lists the open findings; it takes no "+strings.Join(args, " "), "se findings --open")
	}
	o, err := store.Open(x)
	if err != nil {
		return cli.Fail(errid.ChecksFindings, "cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
	}
	n := store.Unknown()
	lacks := n.Error() + "; " + n.Remedy
	if !o.Known { // the first command after a start of the hub
		begun, why := Begun(x)
		if begun {
			if o, err = store.Open(x); err != nil {
				return cli.Fail(errid.ChecksFindings, "cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
			}
		}
		lacks = cmp.Or(why, lacks)
	}
	in, off := store.Split(x, o.Findings)
	o.Findings = in
	head := fmt.Sprintf("%d open", len(o.Findings))
	if !o.Known { // SE's own faults are known before any check ran
		head = "? open: " + lacks
	}
	var counts []string
	for _, s := range store.Severities() {
		if n := store.Count(o.Findings, s); n > 0 {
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

// leftLines gives one line per rule that the check of the whole tree left out.
func leftLines(fs []store.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Cause+"; remedy: "+f.Remedy)
	}
	return out
}

// stops says whether a finding of the severity stops a push.
func stops(severity string) bool { return severity == "error" || severity == "critical" }
