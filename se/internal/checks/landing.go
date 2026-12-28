package checks

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/settings"
	"se/internal/state"
)

// Landing is Blocking for a push into the branch that work lands in (F26.a): no error and no critical finding is open anywhere in
// the joined state, whoever pushes. It checks the whole tree. A check that an agent lowered counts at the level before it
// (settings.BeforeAgents); the remedy then names who lowered it. onto is the commit of that branch, "" for none. closed names each check
// that is off and that this run cannot do again, for nobody knows what it would find.
func Landing(x sio.IO, changed []string, onto string) (r Report, closed []cli.Note, err error) {
	if r, err = Blocking(x, changed); err != nil {
		return r, nil, err
	}
	chat := x.Harness.Caller(x.Env).Chat
	tree, err := Tree(x.VCS)
	if err != nil {
		return r, nil, err
	}
	whole, err := Whole(x, chat, tree)
	if err != nil {
		return r, nil, err
	}
	r.add(Result{Missed: whole.Missed})
	o, err := Open(x)
	if err != nil {
		return r, nil, err
	}
	looks := slices.DeleteFunc(slices.Clone(r.Found), func(f Finding) bool { return f.Rule != lookRule })
	open := slices.DeleteFunc(o.Findings, func(f Finding) bool { return f.Rule == lookRule }) // Blocking read the looks
	open, closed, err = AsBefore(x, chat, onto, tree, append(open, looks...), "error")
	if err != nil {
		return r, nil, err
	}
	apart, _, err := x.VCS.Uncommitted()
	if err != nil {
		return r, nil, err
	}
	for _, f := range open {
		if f.Severity != "error" && f.Severity != "critical" || OfTheCommand(f) || slices.Contains(apart, f.Path) { // an untracked file takes no part
			continue
		}
		if !slices.ContainsFunc(r.Blocking, func(b Finding) bool {
			return b.Rule == f.Rule && b.Path == f.Path && b.Line == f.Line && b.Cause == f.Cause
		}) {
			r.Blocking = append(r.Blocking, f)
		}
	}
	return r, closed, nil
}

// OpenErrors says which errors are open in the project now, by what SE knows already: it runs no check, for a caller that cannot wait, such as the
// guard before a merge at GitHub. chat is the chat of the caller. "" says that none is open; a check that an agent lowered, or a tree that nobody
// checked, is no such word.
func OpenErrors(x sio.IO, chat string) string {
	o, err := Open(x)
	switch {
	case err != nil:
		return "SE cannot read the open findings (" + err.Error() + ")"
	case !o.Known:
		return "no check of the whole project ran since SE started, so nobody knows whether an error is open"
	}
	var open []string
	for _, f := range o.Findings {
		if (f.Severity == "error" || f.Severity == "critical") && !OfTheCommand(f) {
			open = append(open, f.Rule+" in "+f.Path)
		}
	}
	if n := len(open); n > 0 {
		few := strings.Join(open[:min(n, 3)], ", ")
		if n > 3 {
			few += fmt.Sprintf(" and %d more", n-3)
		}
		return "open errors stop it: " + few
	}
	held, err := state.Read(x, Settings(), chat).BeforeAgents(x, chat, nil)
	delete(held, settings.TestCommand)
	switch {
	case err != nil:
		return "SE cannot read who changed the checks (" + err.Error() + ")"
	case len(held) > 0:
		return "a check counts for less than before an agent, and only a push judges it as it was: " + strings.Join(slices.Sorted(maps.Keys(held)), ", ")
	}
	return ""
}

// OfTheCommand says whether f tells of a fault of se push itself: it closes when the push answers.
func OfTheCommand(f Finding) bool { return f.Rule == FailRule && f.Path == "se push" }

// AsBefore gives the open findings of the tree at the levels that stood before an agent lowered them, in the chat, "" for a
// release. onto is the commit of the branch that the work goes to; "" for none. The rules about the files run again at these levels, and
// nothing of that is kept. A finding of another part of SE, such as a failed test, is raised; closed names each such check
// that is off and that would find something of the level from or above.
func AsBefore(x sio.IO, chat, onto string, tree []string, open []Finding, from string) (out []Finding, closed []cli.Note, err error) {
	in := state.Read(x, Settings(), chat)
	var base []byte
	if onto != "" {
		if base, err = x.VCS.Show(onto, sio.ProjectFile); errors.Is(err, sio.ErrNotFound) {
			base = nil
		} else if err != nil {
			return nil, nil, err
		}
	}
	held, err := in.BeforeAgents(x, chat, base)
	delete(held, settings.TestCommand) // no check: a landing runs it itself (testsel.CommandBefore)
	if err != nil || len(held) == 0 {
		return open, nil, err
	}
	before := in.With(held)
	rank := func(l string) int { return slices.Index(settings.Levels(), l) }
	up := map[string]string{} // the rules that counted for more, with the level
	for id := range levels() {
		was, on := level(before, id, "")
		now, still := level(in, id, "")
		if on && (!still || rank(now) < rank(was)) {
			up[id] = was
		}
	}
	files := map[string]bool{lookRule: false, string(errid.ToolMissing): false}
	for _, r := range fileRules(newProject().formats) {
		files[r.id] = true
	}
	for _, id := range proseRules() {
		files[id] = true
	}
	t := newRun(x)
	t.in, t.chat = &before, chat
	run, err := t.checkAll(chat, tree, true) // no flush: nothing is kept
	if err != nil {
		return nil, nil, err
	}
	run.fold()
	seen := map[string]bool{}
	for _, f := range append(run.Found, open...) {
		was, lifted := up[f.Rule]
		key := fmt.Sprint(f.Rule, f.Path, f.Line, f.Cause)
		again := seen[key]
		switch {
		case again:
			continue
		case !lifted || files[f.Rule]: // of a rule that ran again its findings of now stand in for the kept ones
			if lifted && !slices.Contains(run.Found, f) {
				continue
			}
		case rank(f.Severity) < rank(was):
			f.Severity = was
		}
		seen[key] = true
		if lifted {
			f.Remedy += "; it counts as " + f.Severity + " here: " + said(held, f.Rule) + "; to change that, " + byPerson(held, f.Rule)
		}
		out = append(out, f)
	}
	var off []string
	for _, id := range slices.Sorted(maps.Keys(up)) {
		if _, still := level(in, id, ""); !still && (!files[id] || slices.ContainsFunc(run.Missed, func(m Missed) bool { return slices.Contains(m.Rules, id) })) && rank(up[id]) >= rank(from) {
			off = append(off, id)
		}
	}
	if len(off) > 0 {
		closed = append(closed, cli.Note{Cause: fmt.Sprintf("off, and it would stop this: %s (%s)", strings.Join(off, ", "), said(held, off...)),
			Remedy: back(held, off...) + "; or " + byPerson(held, off...)})
	}
	return out, closed, nil
}

// said names who lowered the checks ids, and by which settings.
func said(held map[string]settings.Lowered, ids ...string) string {
	var out []string
	for _, k := range keysOf(held, ids) {
		out = append(out, k+" was "+fmt.Sprint(held[k].Was)+", "+held[k].Said())
	}
	return strings.Join(out, "; ")
}

// back gives the commands that bring back what stood before.
func back(held map[string]settings.Lowered, ids ...string) string {
	var out []string
	for _, k := range keysOf(held, ids) {
		out = append(out, fmt.Sprintf("se cfg set %s %v%s --why \"<why>\"", k, held[k].Was, scopeOf(held[k])))
	}
	return strings.Join(out, ", ")
}

// byPerson says how the person makes the lower value count.
func byPerson(held map[string]settings.Lowered, ids ...string) string {
	var out []string
	for _, k := range keysOf(held, ids) {
		out = append(out, fmt.Sprintf("se cfg set %s <value>%s --why \"<why>\"", k, scopeOf(held[k])))
	}
	return "the person types " + strings.Join(out, ", ") + ", also with the value of now"
}

// scopeOf gives the option for the file that holds the change; the chat needs none.
func scopeOf(l settings.Lowered) string {
	if l.In == settings.ProjectFile {
		return " --project"
	}
	return ""
}

// keysOf gives the settings of the checks ids that are in held.
func keysOf(held map[string]settings.Lowered, ids []string) (out []string) {
	keys := []string{"rule.all.on"}
	for _, id := range ids {
		keys = append(keys, "rule."+id+".on", "rule."+id+".level")
	}
	for _, k := range keys {
		if _, ok := held[k]; ok {
			out = append(out, k)
		}
	}
	return out
}
