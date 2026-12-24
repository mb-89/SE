package app

import (
	"errors"
	"fmt"
	"io"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/module/modname"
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

// setHooks makes SE's hooks of Git in the SE project of x, and gives the line that says what is missing, "" for nothing.
func setHooks(x sio.IO, chat string) string {
	if state.Mode(x) != "SE" {
		return ""
	}
	return state.SetHooks(x, releaseBranch(x, schema(), chat))
}

// IsGitHook says whether args are the call of a hook of Git: se hook <name> <act>.
func IsGitHook(args []string) bool {
	return len(args) > 1 && args[0] == "hook" && state.GitHooks()[args[1]] != ""
}

// NoVerdict is the exit code of a hook of Git whose act nobody judged. The program se then judges it by itself, with no hub.
const NoVerdict = 2

// gitHook answers a hook of Git (state.SetHooks): it asks the sentinel about the act in args. 1 refuses it. After NoVerdict Git goes on.
func gitHook(x sio.IO, args []string, stderr io.Writer) int {
	if state.Mode(x) != "SE" {
		return 0
	}
	v, err := askSentinel(x, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: sio.GitHook, Args: args, Paths: []string{}, Cwd: x.Dir, Session: x.Env[harness.SessionVar]})
	switch {
	case err != nil:
		fmt.Fprintln(stderr, "se: "+err.Error())
		return NoVerdict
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
	p, err := x.Hub.Port(modname.Shell)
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
