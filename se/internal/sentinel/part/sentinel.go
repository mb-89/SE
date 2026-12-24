package part

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"sync"

	"se/internal/api"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/io/vcs/gitwords"
	"se/internal/learn/privacy"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/release"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/sentinel"
	"se/internal/sentinel/line"
	"se/internal/sentinel/sentinelname"
	"se/internal/sentinel/shell"
	"se/internal/state"
	"se/internal/state/githook"
	wstate "se/internal/work/state"
	"se/std"
)

// Sentinel gives the sentinel (PS3.1) on port, the one judge of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules come from settings/effective: WithSettings names its owner. ms are the manifests with the rules; nil:
// SE's own. breaks and takes are the questions to the checks.
func Sentinel(port sio.HubPort, ms []*resolve.Manifest, breaks Breaks, takes Takes, at func(cwd string) (sio.IO, func())) (*sentinel.Element, error) {
	e, err := element(port, ms)
	if err != nil {
		return nil, err
	}
	keys := state.Schema{release.BranchKey: "release"}
	return e.In(func(a *msg.Action) (sentinel.Place, func()) {
		x, done := at(a.Cwd)
		branch := func() string { return state.Text(x, keys, a.Session, release.BranchKey) }
		var missing []string // the hooks of SE that do not stand
		if a.Tool != sio.GitHook && a.Act != sentinel.After && shell.Shell(a.Tool) && state.Mode(x) == "SE" {
			// at each call: one can work where no session starts, and a tool can have put its own hook there since
			missing = githook.MissingHooks(x, branch())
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
			Release: branch,
			Private: sync.OnceValues(func() (*private.List, error) { return privacy.PrivateList(x) }), Repo: repo(x),
			Document: documents(x),
			Breaks:   func(p, text string, rules []string) []line.Entry { return broken(breaks(x, p, text, rules), p) },
			Flow:     flow,
			Card: func() bool {
				branch, err := x.VCS.Branch()
				return err == nil && state.CardBranch(branch) && flow()
			}}
		none := x.Install == "" // with no SE installed no hook finds one
		if none || slices.Contains(missing, "commit-msg") {
			// Else the hook of a commit looks at its files. A look here walks the whole tree before each commit, and guesses what the line takes.
			p.Adds = func(rd line.Reading) []line.Entry {
				o, err := uncommitted()
				if err != nil {
					return []line.Entry{unseen("commit", err, "git show --stat")}
				}
				return taken(takes, x, o.untracked, o.changed, rd, a.Session)
			}
			p.Home = func(rd line.Reading) (cause, remedy string) {
				o, err := uncommitted()
				if err != nil {
					return "", ""
				}
				cause, remedy, _ = views(x, o.untracked, o.changed, rd) // Git that does not answer stops the commit itself
				return cause, remedy
			}
		}
		return p, done
	}), nil
}

// taken asks takes about the files of the commit of the shell line rd. untracked and changed are the files that are not committed.
func taken(takes Takes, x sio.IO, untracked, changed []string, rd line.Reading, chat string) (out []line.Entry) {
	// a file that Git does not track only when the line adds it; the others are staged or known
	files := slices.Concat(slices.DeleteFunc(slices.Clone(untracked), func(p string) bool { return !line.Takes(rd.Adds, p) }), changed)
	forced := slices.DeleteFunc(slices.Clone(rd.Forced), func(p string) bool { // git add -f takes a file that Git ignores
		return slices.Contains(untracked, p) || slices.Contains(changed, p)
	})
	for _, f := range takes(x, files, forced, chat) {
		out = append(out, line.Entry{Rule: f.Rule, Cause: f.Cause, Remedy: f.Remedy})
	}
	return out
}

// unseen says that nobody looked at the files of the act, for Git did not answer; look is the command that shows them. It warns.
func unseen(act string, err error, look string) line.Entry {
	return line.Entry{Rule: sentinelname.ManyName, Cause: "this " + act + " was not checked for large files, a handover or a retro: Git does not say what it takes (" + gitwords.Line(err) + ")",
		Remedy: "look at what it takes: " + look}
}

// broken gives the breaks fs that an edit brings into p, as sentinel.Place.Breaks says them.
func broken(fs []api.Finding, p string) (out []line.Entry) {
	for _, f := range fs {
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
		return (&sedoc.Service{Files: f, Std: std.FS}).Patches(p) // se doc patch can change its data
	}
}

// Callers are the requests of the block lists that the process of the caller answers itself, so they need no other part.
func Callers() []string { return []string{"push/package", "release/start", "retro/decide"} }

// HandWay says why the act by hand is the way in the project of x now: SE cannot run the command that does it. "" where it
// can, so the rule refuses the act. byHand is the question to the tests, and answered says whether a part of SE answers the request on the hub now.
func HandWay(x sio.IO, s sentinel.Step, at sentinel.Place, byHand ByHand, answered func(request string) bool) string {
	if s.Rule == "tests.direct" {
		return byHand(x, s.Match)
	}
	why := ""
	for _, c := range s.Does {
		switch {
		case c.Request != "" && !slices.Contains(Callers(), c.Request) && !answered(c.Request):
			why = "no part of SE answers " + c.Request + " now, so se " + c.Name + " does not work"
		case c.Request == "push/package":
			why = beyond(at.VCS, s.Line)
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
