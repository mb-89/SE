// Command se is the command line of SE. It does nothing itself: it hands the words to the hub, whose modules run the command,
// and writes what comes back (package route). The hub starts when none runs.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"se/internal/cli/route"
	"se/internal/errid"
	"se/internal/hub"
	"se/internal/hub/core"
	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
)

func main() {
	env := environ()
	if slices.Equal(os.Args[1:], []string{"hub"}) {
		os.Exit(serveHub())
	}
	if isLSP(os.Args[1:]) { // the editor starts it, and it stays as long as the editor
		os.Exit(serveLSP(env))
	}
	cut, sig := make(chan struct{}), make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(cut) }()
	args := os.Args[1:]
	run := func(in io.Reader, out io.Writer) (int, error) { return through(args, env, in, out, cut) }
	var code int
	var err error
	if slices.Equal(args, []string{"mcp"}) { // it stays as long as the session
		go guardHub(env)
		err = route.Follow{Every: 2 * time.Second, Clock: clock.Real{}, Start: func(in io.Reader, out io.Writer) (err error) {
			code, err = run(in, out)
			return err
		}}.Serve(os.Stdin, os.Stdout)
	} else {
		code, err = run(os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, resolve.RefusedLine(err))
		code = 1
	}
	os.Exit(code)
}

// serveHub starts se-hub with what this program got, and ends. An SE from before se-hub starts its hub as se hub: after an
// update, its hub hands over to the new one that way.
func serveHub() int {
	p := programs.Process{}
	exe := programs.HubOf(self())
	left, door, ok := p.Left()
	err := error(nil)
	if ok {
		err = p.Successor(exe, nil, os.Environ(), left, door, nil)
	} else {
		err = p.Detached(exe, nil, os.Environ())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "the hub of SE does not start:", err)
		return 1
	}
	return 0
}

// through runs the command args in the module host and gives its exit code.
func through(args []string, env map[string]string, in io.Reader, out io.Writer, cut <-chan struct{}) (int, error) {
	dir, err := os.Getwd()
	if err != nil {
		return 0, err
	}
	m, err := core.Machine(self(), hubDir(env), env)
	if err != nil {
		return 0, err
	}
	way, err := hub.OpenWay(m, clock.Real{}, env, vcs.At(dir).Dir, hookEnd(args, clock.Real{}.Now()))
	if err != nil {
		return 0, err
	}
	defer way.Close()
	for k, v := range way.ChildEnv() { // the programs of the command join the same workspace
		env[k] = v
	}
	c := route.Caller{In: in, Out: out, Err: os.Stderr, Cut: cut,
		Ask: func(r *msg.Request) (*msg.Run, error) {
			step := new(msg.Run)
			err := way.Ask(r, step, route.Limit)
			if errors.Is(err, hub.ErrNoResponders) {
				err = msg.Refuse(errid.CliHostDown, "the hub runs, and its modules do not", "the module host of SE runs as long as the hub",
					"run the command again in a moment; if it fails again, run RUNME setup repair")
			}
			return step, err
		},
		Program: func(name string, args []string, dir string) (int, error) {
			return programs.Real{Dir: dir}.Interactive(name, args, os.Stdin, os.Stdout, os.Stderr)
		}}
	return c.Run(args, dir, env, programs.Real{}.Terminal(in))
}

// environ gives the environment of this process.
func environ() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return env
}

// hookEnd gives when the hook of the agent that args name waits no longer for a hub that starts: one time for all its
// calls. Zero for every other command, which waits as long as a start may take.
func hookEnd(args []string, now time.Time) time.Time {
	if len(args) < 2 || args[0] != "hook" {
		return time.Time{}
	}
	if args[1] == "SessionStart" { // it may be the first call of the day
		return now.Add(localdoor.StartWait)
	}
	return now.Add(localdoor.HookWait)
}

// guardHub keeps a hub on the machine while this program runs (hub.Guard).
func guardHub(env map[string]string) {
	m, err := core.Machine(self(), hubDir(env), env)
	if err != nil {
		return
	}
	g := hub.Guard{Machine: m, Clock: clock.Real{}, Program: m.Program, Gone: m.Gone, Again: func(why string) (hub.Machine, bool) {
		next, ok := hub.AgainEnv(m.Env, why, clock.Real{}.Now())
		m.Env = next
		return m, ok
	}}
	g.Run(nil)
}

// hubDir is the hub's runtime folder on this machine.
func hubDir(env map[string]string) string {
	return statedir.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

// self gives the path of this program's file. On Linux it follows a file that is moved aside, so a program that lives on
// takes it as its first act: later, the new build is at that path, and not where the old one went.
func self() string {
	exe, err := programs.Process{}.Exe()
	if err != nil {
		return os.Args[0]
	}
	return exe
}
