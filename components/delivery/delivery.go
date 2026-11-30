// se:template se/go-package 1.0.0

// Package delivery is SE's delivery in Go (docs/scripts-become-components.md "The order", item 5):
// a worker's commands from a finished branch to its pull request, and the guards the hooks run on
// the way. Each command is a lead of the se binary's verb `delivery` (`se delivery <command>`),
// its flags and its output those of the `work_tickets.py` command of the same name, which routes
// to it through scripts/go_door.py (components/README.md "The ports").
//
// Every command reads and writes through doors: git through kern's git door (kern/git), the
// programs it runs through Program, so a test answers each in-process. A command that refuses
// answers a Refusal, which the verb prints as `error: <why>` with exit code 1, as work_tickets.py
// printed its QueueError.
package delivery

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"kern/v4/cli"
)

// Refusal is a command's refusal: its reason, printed as `error: <reason>` with exit code 1.
type Refusal struct{ Reason string }

func (r *Refusal) Error() string { return r.Reason }

// refuse is a Refusal of its formatted reason.
func refuse(format string, args ...any) error {
	return &Refusal{Reason: fmt.Sprintf(format, args...)}
}

// command is one lead of the verb: its flags, its usage words after the lead, and what it runs.
type command struct {
	usage string
	doc   string
	says  string // the name its working line says, `work_tickets.py <lead>` where ""
	flags func(fs *flag.FlagSet)
	run   func(ctx context.Context, c *call) error
}

// call is one run of a command: its flags and its streams.
type call struct {
	fs     *flag.FlagSet
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

func (c *call) str(name string) string { return c.fs.Lookup(name).Value.String() }

func (c *call) set(name string) bool {
	found := false
	c.fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func (c *call) boolean(name string) bool {
	return c.fs.Lookup(name).Value.(flag.Getter).Get().(bool)
}

// commands are the verb's leads, by name.
var commands = map[string]command{}

func add(name string, c command) { commands[name] = c }

// names is every lead, sorted.
func names() []string {
	out := make([]string, 0, len(commands))
	for name := range commands {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Verb is the command line's door to delivery, `se delivery <command> [flags]`, as `se help` lists
// it. Its leads take flags of their own, which kern's parse of a verb's flags would refuse, so the
// binary's main hands a call of the verb to Main before kern's dispatch.
var Verb = cli.Verb{
	Name: "delivery",
	Args: "<command> [flags]",
	Doc:  "a worker's delivery, as work_tickets.py's delivery commands route to it: `se delivery <command> --help` names each one's flags",
	Lead: true,
	Exit: "0 done, 1 refused (its reason on stderr), 2 a usage error",
	Flags: func(fs *flag.FlagSet) {
		// The leads' own flags are parsed by Run, so the verb takes every argument after the lead.
	},
	Run: func(c *cli.Call) int { return Run(c.Lead, c.Args(), c.Stdin, c.Stdout, c.Stderr) },
}

// Main runs `se delivery <command> ...` where args (the binary's, after its name) call the verb:
// its exit code, and whether they do.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) (int, bool) {
	if len(args) == 0 || args[0] != Verb.Name {
		return 0, false
	}
	if len(args) == 1 || strings.HasPrefix(args[1], "-") {
		fmt.Fprintf(stderr, "usage: se delivery <command> [flags]; the command is one of %s\n", strings.Join(names(), ", "))
		return 2, true
	}
	return Run(args[1], args[2:], stdin, stdout, stderr), true
}

// Run runs the command `lead` with its arguments: the exit code it answers.
func Run(lead string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd, ok := commands[lead]
	if !ok {
		fmt.Fprintf(stderr, "se delivery: the command is one of %s, not %q\n", strings.Join(names(), ", "), lead)
		return 2
	}
	fs := flag.NewFlagSet("se delivery "+lead, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: se delivery %s %s\n\n%s\n\n", lead, cmd.usage, cmd.doc)
		fs.PrintDefaults()
	}
	if cmd.flags != nil {
		cmd.flags(fs)
	}
	if err := fs.Parse(interspersed(fs, args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	seen := &watched{}
	stdout, stderr = seen.wrap(stdout), seen.wrap(stderr)
	says := cmd.says
	if says == "" {
		says = "work_tickets.py " + lead
	}
	stop := seen.watch(stderr, says)
	err := cmd.run(context.Background(), &call{fs: fs, stdin: stdin, stdout: stdout, stderr: stderr})
	stop()
	var r *Refusal
	switch {
	case err == nil:
		return 0
	case errors.As(err, &r):
		fmt.Fprintf(stderr, "error: %s\n", strings.TrimSpace(r.Reason))
		return 1
	case errors.Is(err, errUsage):
		return 2
	case errors.As(err, new(errExit)):
		var code errExit
		errors.As(err, &code)
		return int(code)
	default:
		fmt.Fprintf(stderr, "error: %s\n", strings.TrimSpace(err.Error()))
		return 1
	}
}

// firstLine is how long a command may show nothing (docs/running.md "Feedback budgets"): where it
// has written nothing by half of it, the command says it is working, as scripts/feedback.py
// `watched` says it of a Python command.
const firstLine = time.Second

// watched notes whether a command wrote anything to its streams.
type watched struct {
	mu   sync.Mutex
	seen bool
}

type seenWriter struct {
	w io.Writer
	s *watched
}

func (s seenWriter) Write(p []byte) (int, error) {
	if len(p) > 0 {
		s.s.mu.Lock()
		s.s.seen = true
		s.s.mu.Unlock()
	}
	return s.w.Write(p)
}

func (s *watched) wrap(w io.Writer) io.Writer { return seenWriter{w, s} }

// watch prints `<command>: working, nothing to show yet` on stderr where nothing was written by
// half of firstLine; the returned stop ends the watch.
func (s *watched) watch(stderr io.Writer, command string) (stop func()) {
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		select {
		case <-done:
		case <-time.After(firstLine / 2):
			s.mu.Lock()
			quiet := !s.seen
			s.mu.Unlock()
			if quiet {
				fmt.Fprintf(stderr, "%s: working, nothing to show yet\n", command)
			}
		}
	}()
	return func() {
		close(done)
		<-finished
	}
}

// errUsage is a usage error a command printed itself.
var errUsage = errors.New("usage")

// usage prints a usage error of lead and answers errUsage.
func usage(c *call, format string, args ...any) error {
	fmt.Fprintf(c.stderr, "se delivery: "+format+"\n", args...)
	return errUsage
}

// interspersed moves the positional arguments after the flags, as argparse reads them anywhere:
// `verified refs/heads/main abc --worktree .` parses as `--worktree . refs/heads/main abc`.
func interspersed(fs *flag.FlagSet, args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			rest = append(rest, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if strings.Contains(name, "=") {
			continue
		}
		if f := fs.Lookup(name); f != nil {
			if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
				continue
			}
			if i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
		}
	}
	if len(rest) == 0 {
		return flags
	}
	return append(append(flags, "--"), rest...)
}

// worktree is the checkout a command's --worktree names, made absolute; refused where it is no
// existing folder (work_tickets.py `worktree_root`).
func worktree(value string) (string, error) {
	if strings.HasPrefix(value, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			value = filepath.Join(home, strings.TrimPrefix(value, "~"))
		}
	}
	abs, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return "", refuse("Worktree is not an existing directory: %s", abs)
	}
	return abs, nil
}

// worktreeFlag declares --worktree; required says whether a command needs it named.
func worktreeFlag(fs *flag.FlagSet, required bool) {
	if required {
		fs.String("worktree", "", "path to the selected worktree")
	} else {
		fs.String("worktree", ".", "path to the selected worktree; default: current checkout")
	}
}

// root is the checkout of the call's --worktree; a usage error where a required one is missing.
func (c *call) root(lead string) (string, error) {
	value := c.str("worktree")
	if value == "" {
		return "", usage(c, "%s: the following arguments are required: --worktree", lead)
	}
	return worktree(value)
}
