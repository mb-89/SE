package app

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/harness"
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

// IsGitHook says whether args are the call of a hook of Git: se hook <name> <act>.
func IsGitHook(args []string) bool {
	return len(args) > 1 && args[0] == "hook" && state.GitHooks()[args[1]] != ""
}

// NoVerdict is the exit code of a hook of Git whose act nobody judged. The program se then judges it by itself, with no hub.
const NoVerdict = 2

// gitHook answers a hook of Git (state.SetHooks): it asks the sentinel about the act in args. 1 refuses it. After NoVerdict
// Git goes on.
//
// The act files is the look at what a commit takes: the paths come on stdin, with a NUL after each. This process looks, and the
// sentinel hears only of what no commit takes: it knows the levels of the rules.
func gitHook(x sio.IO, args []string, stdin io.Reader, stderr io.Writer) int {
	x.Refused = func(err error) { fmt.Fprintln(stderr, "se: "+err.Error()) }
	x = gate.For(sentinelName, x)
	if state.Mode(x) != "SE" {
		return 0
	}
	if len(args) == 0 || args[0] != "files" {
		return judged(x, args, stderr)
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "se: the files of the commit do not read ("+err.Error()+")")
		return NoVerdict
	}
	files := strings.FieldsFunc(string(b), func(r rune) bool { return r == 0 })
	code := 0
	for _, no := range checks.CommitTakes(x, files, len(args) > 1 && args[1] == "merge", x.Env[harness.SessionVar]) {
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

// sentinelName is the module whose checks and judge this process runs too.
const sentinelName = "sentinel"

// sentinelCheck is the request that the sentinel answers.
const sentinelCheck = "sentinel/check"
