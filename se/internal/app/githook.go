package app

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
	"se/internal/release"
	"se/internal/state"
)

// This file is what the hooks of Git ask of SE (state.SetHooks).

// releaseBranch gives the release branch in the chat, by the settings of x.
func releaseBranch(x sio.IO, keys state.Schema, chat string) string {
	v, _ := state.Read(x, keys, chat).Get(release.BranchKey)
	branch, _ := v.Value.(string)
	return branch
}

// setHooks makes SE's hooks of Git in the SE project of x, and gives the lines that say what moved and what is missing, "" for nothing.
func setHooks(x sio.IO, chat string) string {
	if state.Mode(x) != "SE" {
		return ""
	}
	branch := releaseBranch(x, schema(), chat)
	moved, missing := state.StartHooks(x, branch)
	return strings.Trim(moved+"\n"+missing, "\n")
}

// hooksAtHand makes SE's hooks of Git with a command that a person types in an SE project: they work there with no session of an agent, as
// after a clone. A repository with hooks of its own keeps them; the start of a session and se new say so.
func hooksAtHand(x sio.IO, command string) {
	if _, internal := internalStarts()[command]; internal || command == "pre-push" || x.Install == "" || x.VCS == nil || !state.ByPerson(x) || state.Mode(x) != "SE" {
		return
	}
	x = gate.For("vc", x)
	_ = state.SetHooks(x, releaseBranch(x, schema(), ""))
}

// IsGitHook says whether args are the call of a hook of Git: se hook <name> <act>.
func IsGitHook(args []string) bool {
	return len(args) > 1 && args[0] == "hook" && state.GitHooks()[args[1]] != ""
}

// NoVerdict is the exit code of a hook of Git whose act nobody judged. The program se then judges it by itself, with no hub.
const NoVerdict = 2

// gitHook answers a hook of Git (state.SetHooks): it asks the sentinel about the act in args. 1 refuses it. After NoVerdict
// Git goes on.
//
// The act files is the look at what a commit takes: its files come on stdin, as git diff --cached --raw -z names them, and the commits that a
// merge brings are the further words. This process looks, and the
// sentinel hears only of what no commit takes: it knows the levels of the rules. The act sent is the look at what a push sends.
func gitHook(x sio.IO, args []string, stdin io.Reader, stderr io.Writer) int {
	x.Refused = func(err error) { fmt.Fprintln(stderr, "se: "+err.Error()) }
	x = gate.For("sentinel", x)
	if state.Mode(x) != "SE" {
		return 0
	}
	chat := x.Env[harness.SessionVar]
	if len(args) == 4 && args[0] == "sent" { // the remote, the commit that goes out, and the one that the branch has there
		out, err := checks.PushTakes(x, args[1], args[2], args[3], x.Env[harness.SessionVar])
		if cause, remedy := out.Doubt(); err == nil && cause != "" {
			fmt.Fprintln(stderr, "se: warning: "+cause+"; remedy: "+remedy)
		}
		for _, e := range out.Maybe {
			fmt.Fprintln(stderr, "se: warning: "+e.Cause+"; remedy: "+e.Remedy)
		}
		return eachTaken(x, out.Taken, err, stderr)
	}
	if len(args) > 4 && args[0] == "delete" {
		args = away(x, args)
	} else if len(args) > 2 && args[0] == "push" {
		args = append(slices.Clone(args[:2]), remoteName(x, args[2]))
	}
	if len(args) == 0 || args[0] != "files" {
		return judged(x, args, stderr)
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "se: the files of the commit do not read ("+err.Error()+")")
		return NoVerdict
	}
	files, err := stagedIn(string(b))
	if err != nil {
		fmt.Fprintln(stderr, "se: "+err.Error())
		return 2
	}
	no, err := checks.CommitTakes(x, files, slices.DeleteFunc(slices.Clone(args[1:]), func(a string) bool { return a == "" }), chat)
	return eachTaken(x, no, err, stderr)
}

// remoteName gives the remote of a push by its name, where Git gives the address. The address of no remote loses its sign-in: what the sentinel says
// goes into the log, a note and a line to type.
func remoteName(x sio.IO, remote string) string {
	rs, err := x.VCS.Remotes()
	if i := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.URL == remote }); err == nil && i >= 0 {
		return rs[i].Name
	}
	return sio.NoLogin(remote)
}

// away makes the act of the hook, {"delete", remote, why, ref, commit, ...}, the one that the sentinel judges (sentinel.deletes): this process asks
// the remote for its pull requests, once for all the branches. It has the time for it. A verdict of the sentinel has not, and a late one is none.
func away(x sio.IO, args []string) []string {
	if x.Hub != nil {
		_, _ = x.Hub.Port(cli.ModuleName) // before the remote takes its time: a hook waits for the hub from its start on
	}
	pulls, err := x.VCS.Pulls(args[1])
	silent := ""
	if err != nil {
		silent = sio.NoLogin(gitwords.Line(err))
	}
	out := []string{args[0], remoteName(x, args[1]), args[2], silent}
	for w := args[3:]; len(w) > 1; w = w[2:] {
		out = append(out, w[0], w[1], numbers(pulls[w[1]]))
	}
	return out
}

// numbers gives the pull requests of a branch as the sentinel reads them: "open 12", or "7, 9" where Git does not tell whether one is open.
func numbers(ps []sio.Pull) string {
	var ns []string
	for _, p := range ps {
		if p.Open {
			return fmt.Sprintf("open %d", p.Number)
		}
		ns = append(ns, fmt.Sprint(p.Number))
	}
	return strings.Join(ns, ", ")
}

// stagedIn reads what git diff --cached --raw -z says: ":<mode> <mode> <blob> <blob> <letter>", a NUL, the path and a NUL for each file.
func stagedIn(raw string) (out []checks.Staged, err error) {
	words := strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
	if raw == "" {
		return nil, nil
	}
	for i := 0; i < len(words); i += 2 {
		f := strings.Fields(words[i])
		if len(f) != 5 || f[0][0] != ':' || i+1 == len(words) {
			return nil, fmt.Errorf("git named the files of the commit in a form that SE does not know: %q", words[i])
		}
		is := checks.Staged{Path: words[i+1], Blob: f[3], Was: f[2]}
		if f[0] == ":000000" {
			is.Was = ""
		}
		switch f[1] {
		case "160000": // a submodule
			continue
		case "000000":
			is.Blob = ""
		}
		out = append(out, is)
	}
	return out, nil
}

// eachTaken asks the sentinel about each entry of a look at files; err: Git did not say which files there are.
func eachTaken(x sio.IO, taken []checks.Taken, err error, stderr io.Writer) int {
	if err != nil {
		fmt.Fprintln(stderr, "se: SE did not look at the files ("+gitwords.Line(err)+")")
		return 2
	}
	code := 0
	for _, no := range taken {
		code = worse(code, judged(x, []string{"files", no.Rule, no.Cause, no.Remedy}, stderr))
	}
	return code
}

// worse gives the answer that counts of two of gitHook: a refusal, then an act that nobody judged.
func worse(a, b int) int {
	if a == 1 || b == 1 {
		return 1
	}
	return max(a, b)
}

// judged asks the sentinel about the act in args.
func judged(x sio.IO, args []string, stderr io.Writer) int {
	v, err := askSentinel(x, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: sio.GitHook, Args: args, Paths: []string{}, Cwd: x.Dir, Session: x.Env[harness.SessionVar]})
	switch {
	case err != nil:
		fmt.Fprintln(stderr, "se: "+err.Error())
		return NoVerdict
	case !v.Allow:
		fmt.Fprintln(stderr, "se: "+v.Rule+": "+v.Cause+"; expected: "+v.Expectation+"; remedy: "+v.Remedy)
		return 1
	case v.Rule != "" && v.Cause != "":
		fmt.Fprintln(stderr, "se: warning: "+v.Reason)
	}
	return 0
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
	ms, err := p.Call(sentinelCheck, a)
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			return v, nil
		}
	}
	return nil, errors.New(sentinelCheck + " gave no verdict")
}

// sentinelCheck is the request that the sentinel answers.
const sentinelCheck = "sentinel/check"
