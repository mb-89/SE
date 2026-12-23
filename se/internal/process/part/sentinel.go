package part

import (
	"path"
	"path/filepath"
	"slices"
	"sync"

	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process/guards/line"
	"se/internal/release"
	"se/internal/state"
	"se/internal/testsel"
)

// Sentinel gives the sentinel (PS3.1) on port, the one guard of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules come from settings/effective: WithSettings names its owner.
func Sentinel(port sio.HubPort, at func(cwd string) (sio.IO, func())) (*guard.Element, error) {
	e, err := guard.New(port, guard.Instance) // the log session of the element is its instance (LOG1.1)
	if err != nil {
		return nil, err
	}
	keys := state.NewSchema(land.Settings(), map[string]any{checks.LimitKey: 1024})
	return e.In(func(a *msg.Action) (guard.Place, func()) {
		x, done := at(a.Cwd)
		type open struct{ untracked, changed []string }
		uncommitted := sync.OnceValues(func() (open, error) { // asked once for the rules of a commit
			u, c, err := x.VCS.Uncommitted()
			return open{u, c}, err
		})
		flow := sync.OnceValue(func() bool { return state.Flow(x.VCS) })
		return guard.Place{IO: x,
			Release: func() string {
				v, _ := state.Read(x, keys, a.Session).Get(release.BranchKey)
				branch, _ := v.Value.(string)
				return branch
			},
			Adds: func(rd line.Reading) (out []line.Entry) {
				o, err := uncommitted()
				if err != nil {
					return nil
				}
				// what the commit can take: a file that Git does not track only when the line adds it; the others are staged or known
				all := slices.Concat(slices.DeleteFunc(slices.Clone(o.untracked), func(p string) bool { return !line.Takes(rd.Adds, p) }), o.changed)
				if ps, err := checks.Handovers(x, all, "HEAD"); err == nil && len(ps) > 0 {
					cause, _ := checks.HandoverRefusal(ps)
					out = append(out, line.Entry{Rule: checks.GuardHandover, Cause: cause})
				}
				if ps, err := checks.Retros(x, all, "HEAD"); err == nil && len(ps) > 0 {
					cause, _ := checks.RetroRefusal(ps)
					out = append(out, line.Entry{Rule: checks.GuardRetro, Cause: cause})
				}
				if cause, remedy := checks.Big(x, o.untracked, o.changed, rd, limit(state.Read(x, keys, a.Session))); cause != "" {
					out = append(out, line.Entry{Rule: checks.GuardBig, Cause: cause, Remedy: remedy})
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
			Private: sync.OnceValues(func() (*private.List, error) { return learn.PrivateList(x) }), Repo: repo(x),
			Document: documents(x),
			Flow:     flow,
			Card: func() bool {
				branch, err := x.VCS.Branch()
				return err == nil && state.CardBranch(branch) && flow()
			}}, done
	}), nil
}

// limit gives the bytes from which a new file in a commit is large (checks.Big).
func limit(ls state.Layers) int64 {
	v, _ := ls.Get(checks.LimitKey)
	kb, _ := v.Value.(int)
	return int64(kb) << 10
}

// documents gives guard.Place.Document over the files of x, and over the disk for another project.
func documents(x sio.IO) func(top, p string) bool {
	return func(top, p string) bool {
		f := x.Files
		if top != "" {
			f = files.Real{Root: top}
		}
		return checks.Patched(f, p)
	}
}

// Callers are the requests of the block lists that the process of the caller answers itself, so they need no other part.
func Callers() []string { return []string{"push/package", "release/start", "retro/decide"} }

// HandWay says why the act by hand is the way in the project of x now: SE cannot run the command that does it. "" where it
// can, so the rule refuses the act. answered says whether a part of SE answers the request on the hub now.
func HandWay(x sio.IO, s guard.Step, at guard.Place, answered func(request string) bool) string {
	if s.Rule == "tests.direct" {
		return testsel.ByHand(x, s.Match)
	}
	why := ""
	for _, c := range s.Does {
		switch {
		case c.Request != "" && !slices.Contains(Callers(), c.Request) && !answered(c.Request):
			why = "no part of SE answers " + c.Request + " now, so se " + c.Name + " does not work"
		case c.Request == "push/package":
			why = land.Beyond(at.VCS, s.Line)
		default:
			return ""
		}
		if why == "" { // one that works is enough
			return ""
		}
	}
	return why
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
		return e.Foreign(a, guard.Place{IO: y, Repo: repo(y), Document: documents(y), Private: func() (*private.List, error) {
			return private.LoadFrom(y, private.Config{}) // the person's own list: a project that is not SE's names none
		}})
	}
}
