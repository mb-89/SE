package app

import (
	"path"
	"path/filepath"
	"slices"
	"sync"

	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/private"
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
			Private: sync.OnceValues(func() (*private.List, error) { return learn.PrivateList(x) }), Repo: repo(x),
			Lists: func() []string { return learn.PrivateLists(x) },
			Flow:  sync.OnceValue(func() bool { return state.Flow(x.VCS) })}, done
	}), nil
}

// repo gives the Git door of the repository at a folder: that of x for the folder of the call.
func repo(x sio.IO) func(dir string) sio.VersionControl {
	return func(dir string) sio.VersionControl {
		if x.VCS != nil && dir == path.Clean(filepath.ToSlash(x.Dir)) {
			return x.VCS
		}
		return vcs.At(filepath.FromSlash(dir))
	}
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
		return e.Foreign(a, guard.Place{IO: y, Repo: repo(y), Lists: func() []string { return []string{private.Config{}.Where(sio.Home(y.Env))} }, Private: func() (*private.List, error) {
			return private.LoadFrom(y, private.Config{}) // the person's own list: a project that is not SE's names none
		}})
	}
}
