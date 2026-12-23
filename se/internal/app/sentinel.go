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
	"se/internal/resolve"
	"se/internal/state"
)

// Sentinel gives the sentinel (PS3.1) on port, the one guard of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules come from settings/effective: WithSettings names its owner.
func Sentinel(port sio.HubPort, ms []*resolve.Manifest, at func(cwd string) (sio.IO, func())) (*guard.Element, error) {
	e, err := element(port, ms)
	if err != nil {
		return nil, err
	}
	keys := schemaOf(ms)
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
			Handover: func() string {
				o, err := uncommitted()
				var ps []string
				if err == nil {
					ps, err = checks.Handovers(x, slices.Concat(o.untracked, o.changed), "HEAD")
				}
				if err != nil || len(ps) == 0 {
					return ""
				}
				cause, _ := checks.HandoverRefusal(ps)
				return cause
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

// element gives the sentinel on port with the rules of ms, the manifests built into SE; nil: it reads them. Its log session is its
// instance (LOG1.1).
func element(port sio.HubPort, ms []*resolve.Manifest) (*guard.Element, error) {
	if ms == nil {
		return guard.New(port, guard.Instance)
	}
	return guard.NewFrom(port, guard.Instance, ms), nil
}

// Foreign gives the judge of a call from a folder of no SE project (guard.Foreign), with the I/O parts x: nil when the
// call passes. The folder of the action is the folder of the call.
func Foreign(ms []*resolve.Manifest, x sio.IO) func(a *msg.Action) *msg.Verdict {
	e, err := element(nil, ms)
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
