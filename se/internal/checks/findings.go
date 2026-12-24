package checks

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/checks/finds"
	"se/internal/checks/looks"
	"se/internal/checks/worktree"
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
	Blocking []finds.Finding
	Waits    string // the looks that wait for the yes of the person, with what the agent says of each; "" for none
}

// Count gives the number of findings of the severity.
func Count(fs []finds.Finding, severity string) int {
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
		i := slices.IndexFunc(res.Missed, func(m looks.Missed) bool { return m.Later && slices.ContainsFunc(m.Rules, counts) })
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
	in := state.Read(x, finds.Settings(), "")
	return sure(x, func() (Result, error) { return anew(x, "", files) }, func(id string) bool { l, on := finds.Level(in, id, ""); return on && l != "info" })
}

// Blocking runs the rules on the changed files at the levels in force (the prose rules too: a person may raise
// them to error), and reports. Error findings on other files are not the push's; critical ones are. A deleted
// file has no findings: its open findings are removed. No push passes while the open findings are not known, such as
// after a start of the hub: it then waits for the check of the whole tree.
func Blocking(x sio.IO, changed []string) (Report, error) {
	var r Report
	chat := x.Harness.Caller(x.Env).Chat
	ok, err := finds.Checked(x)
	if err != nil {
		return r, err
	}
	if !ok {
		tree, err := worktree.Tree(x.VCS)
		if err != nil {
			return r, err
		}
		if _, err := Whole(x, chat, tree); err != nil {
			return r, err
		}
	}
	in := state.Read(x, finds.Settings(), chat)
	if r.Result, err = sure(x, func() (Result, error) { return Paths(x, chat, changed) }, func(id string) bool {
		l, on := finds.Level(in, id, "")
		return on && (l == "error" || l == "critical")
	}); err != nil {
		return r, err
	}
	var o finds.OpenFindings
	if len(changed) > 0 { // no path stands for every path
		if o, err = finds.OpenAt(x, "", changed...); err != nil {
			return r, err
		}
		o.Findings = finds.InForce(x, o.Findings) // they were kept at the levels of whoever ran the check: here those of this chat count (F11)
	}
	stop, err := finds.Worst(x)
	if err != nil {
		return r, err
	}
	// Every open look stops a push, also on a file that the push does not hold: it is open because of this push. The kept
	// findings of the rule can be of the tree before the merge.
	o.Findings = slices.DeleteFunc(o.Findings, func(f finds.Finding) bool { return f.Rule == finds.LookRule })
	open, err := looks.Looks(x)
	if err != nil {
		return r, err
	}
	if head, rows := looks.PreparedLines(open); len(rows) > 0 {
		r.Waits = head + ": " + strings.Join(rows, "; ")
	}
	if severity, on := finds.Level(state.Read(x, finds.Settings(), chat), finds.LookRule, ""); on {
		for _, l := range open {
			f := l.Finding()
			if l.Prepared != "" { // it waits for the person, who reads it with the work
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
		if f.Path == looks.CodePath && (f.Severity == "error" || f.Severity == "critical") {
			r.Blocking = append(r.Blocking, f)
		}
	}
	stop = slices.DeleteFunc(stop, func(f finds.Finding) bool { return slices.Contains(changed, f.Path) })
	for _, f := range append(o.Findings, stop...) {
		mine := slices.Contains(changed, f.Path)
		if f.Severity != "critical" && f.Severity != "error" {
			continue
		}
		if _, err := x.Files.Read(f.Path); mine && errors.Is(err, sio.ErrNotFound) {
			if err := finds.KeepFindings(x, f.Path, nil, nil); err != nil {
				return r, err
			}
			continue
		}
		r.Blocking = append(r.Blocking, f)
	}
	return r, nil
}

// Findings is `se findings --open` (C05): the count of the open findings by severity, then one line each.
func Findings(x sio.IO, args []string) cli.Answer {
	if len(args) > 1 || len(args) == 1 && args[0] != "--open" { // the open findings are the only list (C05)
		return cli.Refuse(errid.CliUsage, "se findings lists the open findings; it takes no "+strings.Join(args, " "), "se findings --open")
	}
	o, err := finds.Open(x)
	if err != nil {
		return cli.Fail(errid.ChecksFindings, "cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
	}
	n := unknown()
	lacks := n.Error() + "; " + n.Remedy
	if !o.Known { // the first command after a start of the hub
		begun, why := looks.Begun(x)
		if begun {
			if o, err = finds.Open(x); err != nil {
				return cli.Fail(errid.ChecksFindings, "cannot read the findings ("+err.Error()+")", "run se findings --open again: se starts the hub")
			}
		}
		lacks = cmp.Or(why, lacks)
	}
	in, off := finds.Split(x, o.Findings)
	o.Findings = in
	head := fmt.Sprintf("%d open", len(o.Findings))
	if !o.Known { // SE's own faults are known before any check ran
		head = "? open: " + lacks
	}
	var counts []string
	for _, s := range finds.Severities() {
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

// leftLines gives one line per rule that the check of the whole tree left out.
func leftLines(fs []finds.Finding) []string {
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

// SmallTree is the most files of a tree that SE checks unasked: well under a second of work.
const SmallTree = 300

// First checks the whole tree of an SE project when no check of it ran since the hub started, so that the status bar and
// a push know the findings. A tree with more files than most is left to se check --all, which the refusal of a push
// names; most 0 takes any tree.
func First(x sio.IO, most int) error {
	if state.Mode(x) != "SE" {
		return nil
	}
	if ok, err := finds.Checked(x); ok || err != nil {
		return err
	}
	ps, err := worktree.Tree(x.VCS)
	if err != nil || most > 0 && len(ps) > most {
		return err
	}
	_, err = Whole(x, "", ps)
	return err
}
