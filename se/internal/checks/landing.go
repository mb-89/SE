package checks

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/settings"
	"se/internal/state"
)

// Landing is Blocking for a push into the branch that work lands in (F26.a): no error and no critical finding is open anywhere in
// the joined state, whoever pushes. It checks the whole tree. A check that an agent lowered counts at the level before it;
// closed names each one that is off, for nobody knows what it would find.
func Landing(x sio.IO, changed []string) (r Report, closed []cli.Note, err error) {
	if r, err = Blocking(x, changed); err != nil {
		return r, nil, err
	}
	chat := x.Harness.Caller(x.Env).Chat
	tree, err := Tree(x.VCS)
	if err != nil {
		return r, nil, err
	}
	if _, err := Whole(x, chat, tree); err != nil {
		return r, nil, err
	}
	o, err := Open(x)
	if err != nil {
		return r, nil, err
	}
	apart, _, err := x.VCS.Uncommitted()
	if err != nil {
		return r, nil, err
	}
	o.Findings = slices.DeleteFunc(o.Findings, func(f Finding) bool { // Blocking read the looks, and an untracked file takes no part
		return f.Rule == lookRule || slices.Contains(apart, f.Path)
	})
	raise, closed, err := BeforeAgents(x, chat, "error")
	if err != nil {
		return r, nil, err
	}
	for _, f := range raise(append(slices.Clone(r.Found), o.Findings...)) {
		if (f.Severity == "error" || f.Severity == "critical") && !OfTheCommand(f) && !slices.ContainsFunc(r.Blocking, func(b Finding) bool {
			return b.Rule == f.Rule && b.Path == f.Path && b.Line == f.Line && b.Cause == f.Cause
		}) {
			r.Blocking = append(r.Blocking, f)
		}
	}
	return r, closed, nil
}

// OfTheCommand says whether f tells of a fault of se push itself: it closes when the push answers.
func OfTheCommand(f Finding) bool { return f.Rule == FailRule && f.Path == "se push" }

// BeforeAgents judges the checks at the levels that stood before an agent lowered them, in the chat, "" for a release. raise gives
// findings at those levels. closed names each check that an agent switched off and that would find something of the level from
// or above.
func BeforeAgents(x sio.IO, chat, from string) (raise func([]Finding) []Finding, closed []cli.Note, err error) {
	in := state.Read(x, Settings(), chat)
	held, err := in.BeforeAgents(x, chat)
	if err != nil || len(held) == 0 {
		return func(fs []Finding) []Finding { return fs }, nil, err
	}
	before := in.With(held)
	rank := func(l string) int { return slices.Index(settings.Levels(), l) }
	up := map[string]string{}
	for _, id := range slices.Sorted(maps.Keys(levels())) {
		was, on := level(before, id, "")
		if !on {
			continue
		}
		now, on := level(in, id, "")
		switch {
		case on && rank(now) < rank(was):
			up[id] = was + "|" + said(held, id)
		case !on && rank(was) >= rank(from):
			closed = append(closed, cli.Note{Cause: "the check " + id + " is off, and it was " + was + ": " + said(held, id),
				Remedy: back(held, id) + "; or the person switches it off"})
		}
	}
	return func(fs []Finding) []Finding {
		out := slices.Clone(fs)
		for i, f := range out {
			if to, who, ok := strings.Cut(up[f.Rule], "|"); ok && rank(f.Severity) < rank(to) {
				out[i].Severity = to
				out[i].Cause = fmt.Sprintf("%s (at %s here, and %s counts: %s)", f.Cause, f.Severity, to, who)
			}
		}
		return out
	}, closed, nil
}

// said names who lowered the check id, and by which settings.
func said(held map[string]settings.Lowered, id string) string {
	var out []string
	for _, k := range keysOf(held, id) {
		out = append(out, k+": "+held[k].Said())
	}
	return strings.Join(out, "; ")
}

// back gives the commands that bring back what stood before.
func back(held map[string]settings.Lowered, id string) string {
	var out []string
	for _, k := range keysOf(held, id) {
		if l := held[k]; l.No > 0 {
			out = append(out, fmt.Sprintf("se cfg undo %d", l.No))
		} else {
			out = append(out, fmt.Sprintf("se cfg set %s %v --project --why \"<why>\"", k, l.Was))
		}
	}
	return strings.Join(out, ", ")
}

// keysOf gives the settings of the check id that are in held.
func keysOf(held map[string]settings.Lowered, id string) []string {
	return slices.DeleteFunc([]string{"rule.all.on", "rule." + id + ".on", "rule." + id + ".level"}, func(k string) bool {
		_, ok := held[k]
		return !ok
	})
}
