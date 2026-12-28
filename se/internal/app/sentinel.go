package app

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/harness"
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
	var marked sync.Map // the chats whose version sets a mark: a chat keeps its version, and its transcript is read once
	unmarked := func(x sio.IO, chat string) bool {
		if old, known := marked.Load(chat); known {
			return old.(bool)
		}
		v := x.Harness.Version(x.Env, chat, "")
		if v != "" {
			marked.Store(chat, harness.Unmarked(v))
		}
		return harness.Unmarked(v)
	}
	return e.In(func(a *msg.Action) (guard.Place, func()) {
		x, done := at(a.Cwd)
		unhooked := false
		if guard.Line(a) && state.Mode(x) == "SE" {
			// at each call: one can work where no session starts, and a tool can have put its own hook there since
			unhooked = x.Install == "" || setHooks(x, a.Session) != "" || unmarked(x, a.Session)
		}
		type open struct{ untracked, changed []string }
		uncommitted := sync.OnceValues(func() (open, error) { // asked once for the rules of a commit
			u, c, err := x.VCS.Uncommitted()
			return open{u, c}, err
		})
		return guard.Place{IO: x, Unhooked: unhooked,
			Release: func() string { return releaseBranch(x, keys, a.Session) },
			Landing: func() string { return landingBranch(x) },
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
			Open:    func() string { return checks.OpenErrors(x, a.Session) },
			Changed: func(ps []string) { checks.SettingsChanged(x, ps) },
			Flow:    sync.OnceValue(func() bool { return state.Flow(x.VCS) })}, done
	}), nil
}

// releaseBranch gives the release branch in the chat, by the settings of x.
func releaseBranch(x sio.IO, keys state.Schema, chat string) string {
	v, _ := state.Read(x, keys, chat).Get(release.BranchKey)
	branch, _ := v.Value.(string)
	return branch
}

// landingBranch gives the branch that work lands in, by the settings of the project of x; "" when no branch is known.
func landingBranch(x sio.IO) string {
	to, _ := state.Target(x, "")
	return to.Branch
}

// setHooks makes SE's hooks of Git in the SE project of x, and gives the line that says what is missing, "" for nothing.
func setHooks(x sio.IO, chat string) string {
	if state.Mode(x) != "SE" {
		return ""
	}
	return guard.SetHooks(x, releaseBranch(x, schema(), chat), landingBranch(x))
}

// gitHook answers a hook of Git (guard.SetHooks): it asks the sentinel about the act in args. 1 refuses it, 2 says that nobody
// judged it, and Git goes on.
func gitHook(x sio.IO, args []string, stderr io.Writer) int {
	if state.Mode(x) != "SE" {
		return 0
	}
	v, err := askSentinel(x, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: guard.GitTool, Args: args, Paths: []string{}, Cwd: x.Dir, Session: x.Env[harness.SessionVar]})
	switch {
	case err != nil:
		fmt.Fprintln(stderr, "se: "+err.Error())
		return 2
	case !v.Allow:
		fmt.Fprintln(stderr, "se: "+v.Guard+": "+v.Cause+"; expected: "+v.Expectation+"; remedy: "+v.Remedy)
		return 1
	case v.Guard != "" && v.Cause != "":
		fmt.Fprintln(stderr, "se: warning: "+v.Reason)
	}
	if len(args) == 4 && args[0] == "push" && guard.Lands(x, landingBranch(x), args[1]) {
		if no := lands(x, args[2], args[3]); len(no) > 0 {
			fmt.Fprintln(stderr, "se: the push into "+strings.TrimPrefix(args[1], "refs/heads/")+" is refused: "+strings.Join(no, "\n  "))
			return 1
		}
	}
	return 0
}

// lands says what stops a push of the commit tip into the branch that work lands in, whose commit is was: an open error or critical finding of the
// state that the branch gets, as with se push (checks.Landing). SE judges the files that are here, so tip has to be here with no change.
func lands(x sio.IO, tip, was string) (no []string) {
	const by = "; or se push --into lands the work"
	if chat := x.Env[harness.SessionVar]; chat != "" { // the settings of the chat hold for its push
		x.Env = harness.WithChat(x.Env, chat)
	}
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		return []string{"SE cannot read the commit that is here (" + err.Error() + "); remedy: check out the commit to push" + by}
	}
	if head.ID != tip {
		return []string{"SE judges only the commit that is checked out, and the push sends another one; remedy: git checkout the branch, then push" + by}
	}
	_, dirty, err := x.VCS.Uncommitted()
	if err != nil || len(dirty) > 0 {
		return []string{"files differ from the commit that the push sends, so SE cannot judge it: " + strings.Join(dirty, ", ") + "; remedy: commit them or put them aside, then push" + by}
	}
	onto := ""
	changed, err := x.VCS.Files("HEAD")
	if strings.Trim(was, "0") != "" { // the branch is there
		onto = was
		changed, err = x.VCS.Changed(was + ".." + tip)
	}
	if err != nil {
		return []string{"SE cannot read what the push changes (" + err.Error() + "); remedy: git fetch, then push" + by}
	}
	r, closed, err := checks.Landing(x, changed, onto)
	if err != nil {
		return []string{"SE cannot check the work (" + err.Error() + "); remedy: se check --all, then push" + by}
	}
	for _, n := range closed {
		no = append(no, n.Cause+"; remedy: "+n.Remedy)
	}
	for _, f := range r.Blocking {
		no = append(no, f.Severity+" "+f.Rule+" in "+f.Path+": "+f.Cause+"; remedy: "+f.Remedy)
	}
	return no
}

// askSentinel asks the sentinel of x for its verdict on a.
func askSentinel(x sio.IO, a *msg.Action) (*msg.Verdict, error) {
	if x.Hub == nil {
		return nil, errors.New("no hub in this run")
	}
	p, err := x.Hub.Port(cli.ModuleName)
	if err != nil {
		return nil, err
	}
	ms, err := p.Call(guard.Name, a)
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			return v, nil
		}
	}
	return nil, errors.New(guard.Name + " gave no verdict")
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
