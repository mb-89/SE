package app

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/process/guards/line"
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

// setHooks makes SE's hooks of Git in the SE project of x, and gives the line that says what is missing, "" for nothing.
func setHooks(x sio.IO, chat string) string {
	if state.Mode(x) != "SE" {
		return ""
	}
	return state.SetHooks(x, releaseBranch(x, schema(), chat))
}

// gitHook answers a hook of Git (state.SetHooks): it asks the sentinel about the act in args. 1 refuses it, 2 says that nobody
// judged it, and Git goes on.
//
// The act files is the look at what a commit takes: the paths come on stdin, with a NUL after each. This process looks, and the
// sentinel hears only of what no commit takes: it knows the levels of the rules. The act sent is the same look at what a push sends.
func gitHook(x sio.IO, args []string, stdin io.Reader, stderr io.Writer) int {
	if state.Mode(x) != "SE" {
		return 0
	}
	chat := x.Env[harness.SessionVar]
	if len(args) == 4 && args[0] == "sent" { // the remote, the commit, and the one that the branch has there
		no, all, err := checks.PushTakes(x, args[1], args[2], checks.RemoteHas(x, args[1], args[3]), chat)
		if err == nil && !all {
			cause, remedy := checks.Unread()
			fmt.Fprintln(stderr, "se: warning: "+cause+"; remedy: "+remedy)
		}
		return eachTaken(x, no, err, stderr)
	}
	if len(args) == 0 || args[0] != "files" {
		return judged(x, args, stderr)
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "se: the files of the commit do not read ("+err.Error()+")")
		return 2
	}
	files := strings.FieldsFunc(string(b), func(r rune) bool { return r == 0 })
	no, err := checks.CommitTakes(x, files, len(args) > 1 && args[1] == "merge", chat)
	return eachTaken(x, no, err, stderr)
}

// eachTaken asks the sentinel about each entry of a look at files; err: Git did not say which files there are.
func eachTaken(x sio.IO, taken []line.Entry, err error, stderr io.Writer) int {
	if err != nil {
		fmt.Fprintln(stderr, "se: SE did not look at the files ("+vcs.Line(err)+")")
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
		return 2
	case !v.Allow:
		fmt.Fprintln(stderr, "se: "+v.Guard+": "+v.Cause+"; expected: "+v.Expectation+"; remedy: "+v.Remedy)
		return 1
	case v.Guard != "" && v.Cause != "":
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
	ms, err := p.Call(guardCheck, a)
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			return v, nil
		}
	}
	return nil, errors.New(guardCheck + " gave no verdict")
}

// guardCheck is the request that the sentinel answers.
const guardCheck = "guard/check"
