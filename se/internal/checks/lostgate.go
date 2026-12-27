package checks

import (
	"fmt"
	"slices"

	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
)

// Only the person takes a gate away. The message of a commit is the word of the agent, so it excuses no loss of a gate, as it does for
// any other thing (LostByDeletion). The yes is the bless of the issue whose merge brings the change, or the push of the person.

// lostGates gives a finding for each gate that the process of the project has at the commit from, and not at the commit to ("": the files as they are now).
// lacks are commits whose loss is told already: a gate that is none there either is left out.
func lostGates(x sio.IO, from, to string, lacks ...string) ([]Finding, error) {
	t := newRun(x)
	if from == "" || !t.se() {
		return nil, nil
	}
	span := from
	if to != "" {
		span += ".." + to
	}
	changed, err := t.since(span)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(changed, process.ModelFile)
	if at < 0 { // nearly each change ends here
		return nil, nil
	}
	model := func(rev string) ([]state.Step, error) {
		r := t
		if rev != "" {
			if r, err = t.asAt(rev); err != nil {
				return nil, err
			}
		}
		return state.Model(r.x.Files, x.VCS)
	}
	was, err := model(from)
	if err != nil { // a process that did not load had no gate that held anything
		return nil, nil
	}
	found := func(cause string) Finding {
		return Finding{Rule: GoneRule, Path: changed[at], Severity: "error", Cause: cause}
	}
	now, err := model(to)
	if err != nil {
		if len(state.Gates(was)) == 0 {
			return nil, nil
		}
		return InForce(x, []Finding{found("the process does not load, so none of its gates holds the work (" + err.Error() + ")")}), nil
	}
	gone := gone(was, now)
	for _, rev := range lacks {
		there, err := model(rev)
		if err != nil {
			continue
		}
		told := goneIDs(was, there)
		gone = slices.DeleteFunc(gone, func(g state.Step) bool { return slices.Contains(told, g.ID) })
	}
	var out []Finding
	for _, g := range gone {
		says := "the gate " + g.Label() + " is gone from the process"
		if i := slices.IndexFunc(now, func(s state.Step) bool { return s.ID == g.ID || slices.Contains(s.RenamedFrom, g.ID) }); i >= 0 {
			says = fmt.Sprintf("the gate %s is no gate any more: %s is a plain step", g.Label(), now[i].ID)
			if now[i].Gate { // it stands for another gate already
				says = fmt.Sprintf("the gate %s is gone from the process: %s stands for another gate too", g.Label(), now[i].ID)
			}
		}
		out = append(out, found(says+", so nothing asks the person there"))
	}
	return InForce(x, out), nil
}

// gone gives the gates of was that now has no more. A gate that has the ID, or names it as an old one, stands for one gate only: two
// that become one are a loss.
func gone(was, now []state.Step) []state.Step {
	gates := slices.DeleteFunc(slices.Clone(was), func(s state.Step) bool { return !s.Gate })
	used := map[string]bool{}
	for _, same := range []func(s state.Step, id string) bool{
		func(s state.Step, id string) bool { return s.ID == id },
		func(s state.Step, id string) bool { return slices.Contains(s.RenamedFrom, id) },
	} {
		gates = slices.DeleteFunc(gates, func(g state.Step) bool {
			i := slices.IndexFunc(now, func(s state.Step) bool { return s.Gate && !used[s.ID] && same(s, g.ID) })
			if i < 0 {
				return false
			}
			used[now[i].ID] = true
			return true
		})
	}
	return gates
}

// goneIDs gives the IDs of gone.
func goneIDs(was, now []state.Step) (out []string) {
	for _, g := range gone(was, now) {
		out = append(out, g.ID)
	}
	return out
}

const (
	gateRenamed = "bring it back, or name its old ID in renamed_from of the gate that takes its place; else "
	// gateWaits is for a branch of work: nothing counts there before the word of the person.
	gateWaits = gateRenamed + "say in the hand-in of the issue that the gate goes, for the bless of that issue is the yes; in a project without the flow tool only the person pushes it to the default branch"
	// gateStops is for the default branch.
	gateStops = gateRenamed + "tell the person that the gate goes: they bless the issue that takes it away, or in a project without the flow tool they type se push in a terminal of their own"
)

// judgedGates gives the lost gates of a push at the level that counts: the push of an agent to the default branch stops. Work that waits for the
// word of the person is warned of, and what the person pushes themselves is told.
func judgedGates(x sio.IO, s Span, fs []Finding) []Finding {
	for i := range fs {
		switch {
		case s.New || s.Waits:
			fs[i].Severity, fs[i].Remedy = "warning", gateWaits
		case state.ByPerson(x):
			fs[i].Severity, fs[i].Remedy = "info", gateRenamed+"nothing: your push is the yes"
		default:
			fs[i].Remedy = gateStops
		}
	}
	return fs
}
