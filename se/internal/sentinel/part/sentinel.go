package part

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"sync"

	"se/internal/checks"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/io/vcs/gitwords"
	"se/internal/land"
	"se/internal/learn/privacy"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/release"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/sentinel/line"
	"se/internal/sentinel/shell"
	"se/internal/state"
	"se/internal/testsel"
	wstate "se/internal/work/state"
)

// Sentinel gives the sentinel (PS3.1) on port, the one judge of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules come from settings/effective: WithSettings names its owner. ms are the manifests with the rules; nil:
// SE's own.
func Sentinel(port sio.HubPort, ms []*resolve.Manifest, at func(cwd string) (sio.IO, func())) (*sentinel.Element, error) {
	e, err := element(port, ms)
	if err != nil {
		return nil, err
	}
	keys := state.Schema{release.BranchKey: "release"}
	return e.In(func(a *msg.Action) (sentinel.Place, func()) {
		x, done := at(a.Cwd)
		var missing []string // the hooks of SE that do not stand
		if a.Tool != sio.GitHook && a.Act != sentinel.After && shell.Shell(a.Tool) && state.Mode(x) == "SE" {
			// at each call: one can work where no session starts, and a tool can have put its own hook there since
			v, _ := state.Read(x, keys, a.Session).Get(release.BranchKey)
			branch, _ := v.Value.(string)
			missing = state.MissingHooks(x, branch)
		}
		type open struct{ untracked, changed []string }
		uncommitted := sync.OnceValues(func() (open, error) { // asked once for the rules of a commit
			u, c, err := x.VCS.Uncommitted()
			return open{u, c}, err
		})
		flow := sync.OnceValue(func() bool {
			is, err := state.Flow(x.VCS)
			return is || err != nil && wstate.HasFlow(x.Files) // where Git does not say it, the folder does
		})
		p := sentinel.Place{IO: x, Unhooked: len(missing) > 0,
			Release: func() string {
				v, _ := state.Read(x, keys, a.Session).Get(release.BranchKey)
				branch, _ := v.Value.(string)
				return branch
			},
			Private: sync.OnceValues(func() (*private.List, error) { return privacy.PrivateList(x) }), Repo: repo(x),
			Document: documents(x),
			Breaks:   func(p, text string, rules []string) []line.Entry { return breaks(x, p, text, rules) },
			Flow:     flow,
			Card: func() bool {
				branch, err := x.VCS.Branch()
				return err == nil && state.CardBranch(branch) && flow()
			}}
		none := x.Install == "" // with no SE installed no hook finds one
		if none || slices.Contains(missing, "commit-msg") {
			// Else the hook of a commit looks at its files. A look here walks the whole tree before each commit, and guesses what the line takes.
			p.Adds = func(rd line.Reading) (out []line.Entry) {
				o, err := uncommitted()
				if err != nil {
					return []line.Entry{unseen("commit", err, "git show --stat")}
				}
				// a file that Git does not track only when the line adds it; the others are staged or known
				all := append(only(o.untracked, rd.Takes), o.changed...)
				ignored := only(rd.Forced, func(p string) bool { return !slices.Contains(o.untracked, p) && !slices.Contains(o.changed, p) })
				for _, t := range checks.LineTakes(x, all, ignored, a.Session) {
					out = append(out, line.Entry{Rule: t.Rule, Cause: t.Cause, Remedy: t.Remedy})
				}
				return out
			}
			p.Home = func(rd line.Reading) (cause, remedy string) {
				o, err := uncommitted()
				if err != nil {
					return "", ""
				}
				named := func(p string) bool { return rd.Takes(p) || line.Takes(rd.Updates, p) }
				takes := append(only(o.untracked, rd.Takes), only(o.changed, named)...)
				cause, remedy, _ = checks.Views(x, takes, only(o.changed, func(p string) bool { return !named(p) })) // Git that does not answer stops the commit itself
				return cause, remedy
			}
		}
		return p, done
	}), nil
}

// only gives the paths ps that is says yes to, in a list of their own.
func only(ps []string, is func(string) bool) []string {
	return slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return !is(p) })
}

// unseen says that nobody looked at the files of the act, for Git did not answer; look is the command that shows them. It warns.
func unseen(act string, err error, look string) line.Entry {
	return line.Entry{Rule: checks.ManyName, Cause: "this " + act + " was not checked for large files, a handover or a retro: Git does not say what it takes (" + gitwords.Line(err) + ")",
		Remedy: "look at what it takes: " + look}
}

// breaks gives sentinel.Place.Breaks over the files of x.
func breaks(x sio.IO, p, text string, rules []string) (out []line.Entry) {
	for _, f := range checks.NewIn(x, p, text, rules) {
		out = append(out, line.Entry{Rule: f.Rule, Cause: fmt.Sprintf("the edit brings a new break into %s, line %d: %s", p, f.Line, f.Cause), Remedy: f.Remedy})
	}
	return out
}

// documents gives sentinel.Place.Document over the files of x, and over the disk for another project.
func documents(x sio.IO) func(top, p string) bool {
	return func(top, p string) bool {
		f := x.Files
		if top != "" {
			f = gate.Files(sentinel.ModuleName, x.Env, files.Real{Root: top}, x.Refused)
		}
		return checks.Patched(f, p)
	}
}

// Callers are the requests of the block lists that the process of the caller answers itself, so they need no other part.
func Callers() []string { return []string{"push/package", "release/start", "retro/decide"} }

// HandWay says why the act by hand is the way in the project of x now: SE cannot run the command that does it. "" where it
// can, so the rule refuses the act. answered says whether a part of SE answers the request on the hub now.
func HandWay(x sio.IO, s sentinel.Step, at sentinel.Place, answered func(request string) bool) string {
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
		return gate.For(sentinel.ModuleName, sio.IO{Env: x.Env, Refused: x.Refused, VCS: vcs.At(filepath.FromSlash(dir))}).VCS
	}
}

// element gives the sentinel on port with the rules of ms, or of SE's own manifests. Its log session is its instance (LOG1.1).
func element(port sio.HubPort, ms []*resolve.Manifest) (*sentinel.Element, error) {
	if ms == nil {
		return sentinel.New(port, sentinel.ModuleName)
	}
	return sentinel.NewFrom(port, sentinel.ModuleName, ms), nil
}

// Foreign gives the judge of a call from a folder of no SE project (sentinel.Foreign), with the I/O parts x: nil when the
// call passes. The folder of the action is the folder of the call.
func Foreign(x sio.IO) func(a *msg.Action) *msg.Verdict {
	e, err := sentinel.New(nil, sentinel.ModuleName)
	if err != nil {
		// The manifests built into se do not load: then no rule works, and the sentinel says so.
		return func(*msg.Action) *msg.Verdict { return nil }
	}
	return func(a *msg.Action) *msg.Verdict {
		y := x
		y.Dir = a.Cwd
		return e.Foreign(a, sentinel.Place{IO: y, Repo: repo(y), Document: documents(y), Private: func() (*private.List, error) {
			return private.LoadFrom(y, private.Config{}) // the person's own list: a project that is not SE's names none
		}})
	}
}
