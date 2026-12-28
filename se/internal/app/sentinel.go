package app

import (
	"slices"
	"sync"

	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/release"
	"se/internal/state"
)

// Sentinel gives the sentinel (PS3.1) on port, the one guard of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules come from settings/effective: WithSettings names its owner.
func Sentinel(port sio.HubPort, at func(cwd string) (sio.IO, func())) (*guard.Element, error) {
	e, err := guard.New(port, guard.Instance) // the log session of the element is its instance (LOG1.1)
	if err != nil {
		return nil, err
	}
	keys := schema()
	return e.In(func(a *msg.Action) (guard.Place, func()) {
		x, done := at(a.Cwd)
		type open struct{ untracked, changed []string }
		uncommitted := sync.OnceValues(func() (open, error) { // asked once for the rules of a commit
			u, c, err := x.VCS.Uncommitted()
			return open{u, c}, err
		})
		return guard.Place{IO: x,
			Release: func() string {
				v, _ := state.Read(x, keys, a.Session).Get(release.BranchKey)
				branch, _ := v.Value.(string)
				return branch
			},
			Landing: func() string {
				to, _ := state.Target(x, "")
				return to.Branch
			},
			Adds: func(rd line.Reading) (out []line.Entry) {
				o, err := uncommitted()
				if err != nil {
					return nil
				}
				all := slices.Concat(o.untracked, o.changed)
				if ps, err := checks.Handovers(x, all, "HEAD"); err == nil && len(ps) > 0 {
					cause, _ := checks.HandoverRefusal(ps)
					out = append(out, line.Entry{Rule: checks.GuardHandover, Cause: cause})
				}
				// a draft that Git does not track counts only when the line adds it: it may be the person's
				taken := slices.Concat(slices.DeleteFunc(slices.Clone(o.untracked), func(p string) bool { return !line.Takes(rd.Adds, p) }), o.changed)
				if ps, err := checks.Retros(x, taken, "HEAD"); err == nil && len(ps) > 0 {
					cause, _ := checks.RetroRefusal(ps)
					out = append(out, line.Entry{Rule: checks.GuardRetro, Cause: cause})
				}
				return out
			},
			Home: func(rd line.Reading) (cause, remedy string) {
				o, err := uncommitted()
				if err != nil {
					return "", ""
				}
				cause, remedy, _ = checks.Views(x, o.untracked, o.changed, rd) // Git that does not answer stops the commit itself
				return cause, remedy
			},
			Flow: sync.OnceValue(func() bool { return state.Flow(x.VCS) })}, done
	}), nil
}

// Foreign gives the judge of a call from a folder of no SE project (guard.Foreign), with the I/O parts x: nil when the
// call passes. The folder of the action is the folder of the call.
func Foreign(x sio.IO) func(a *msg.Action) *msg.Verdict {
	e, err := guard.New(nil, guard.Instance)
	if err != nil {
		// The manifests built into se do not load: then no guard works, and the sentinel says so.
		return func(*msg.Action) *msg.Verdict { return nil }
	}
	return func(a *msg.Action) *msg.Verdict {
		y := x
		y.Dir = a.Cwd
		return e.Foreign(a, guard.Place{IO: y})
	}
}
