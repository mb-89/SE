package queue

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sync"

	"kern/v4/cli"
	"kern/v4/index"
)

// Name is the component's name, which the wiring's instance names; kern's MCP door serves its
// read-only command as the tool `queue`.
const Name = "queue"

// The status command's declaration, one for the core's catalog (and so the MCP door) and the
// command line's verb.
var statusDecl = index.CommandDecl{
	Name:     "queue status",
	Usage:    "queue status --worktree WORKTREE [--json] [--integration-target REF]",
	Summary:  "Report the ticket queue's status.",
	Group:    "Tickets",
	Class:    index.Interactive,
	ReadOnly: true,
	Help: "Reports the local ticket queue of the worktree WORKTREE: the tickets in todo, held and done, the notes and how many are resolved, " +
		"whether the queue is complete, and whether the worktree may be removed, judged against the integration target REF; --json prints the report as JSON. " +
		"Exit code 0 where the queue is initialized and has no error, else 1.",
	MCP: "Reports the local ticket queue of a worker's worktree (--worktree): the tickets todo, held and done. Use it before and after each ticket to see what remains.",
}

type state struct {
	mu          sync.Mutex
	level, root string
}

var s = state{level: Warn, root: "."}

func current() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.level, s.root
}

// statusFlags reads the status command's arguments.
func statusFlags(args []string) (worktree, target string, asJSON bool, err error) {
	fs := flag.NewFlagSet("queue status", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	w := fs.String("worktree", "", "the selected worktree")
	t := fs.String("integration-target", "", "the Git ref that holds the worker's commits")
	j := fs.Bool("json", false, "print the report as JSON")
	if err := fs.Parse(args); err != nil {
		return "", "", false, fmt.Errorf("queue status: %v", err)
	}
	if fs.NArg() > 0 {
		return "", "", false, fmt.Errorf("queue status: unexpected arguments %q", fs.Args())
	}
	if *w == "" {
		return "", "", false, fmt.Errorf("queue status: --worktree names the selected worktree")
	}
	return *w, *t, *j, nil
}

// Answer runs the status command: the text it prints, and whether it exits 0.
func Answer(ctx context.Context, worktree, target string, asJSON bool) (string, bool, error) {
	root, err := Root(worktree)
	if err != nil {
		return "", false, err
	}
	report := Status(ctx, root, target)
	if !asJSON {
		return report.Text(), report.OK(), nil
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", false, err
	}
	return string(data) + "\n", report.OK(), nil
}

// Component is the component a binary carries: the ticket queue's status command and the guard on
// direct writes to the files a command manages (guard.go).
var Component = index.Declare(Name, "The worker's local ticket queue: its status, and the door on direct writes to the files a command manages.",
	index.IO(),
	index.Config("level", Warn, "The guard's level on a direct write to a file a command manages: warn tells the agent after the write, error refuses it."),
	index.Config("root", ".", "The checkout a relative path of a tool call resolves against; a detached core runs in its root."),
	index.Inlet(func(_ string, read index.Reader, _ index.Commit) error {
		level, _ := read(index.ConfigPrefix + "level").(string)
		root, _ := read(index.ConfigPrefix + "root").(string)
		if level != Warn && level != Error {
			return fmt.Errorf("queue: level is %q; it is %s or %s", level, Warn, Error)
		}
		if abs, err := filepath.Abs(root); err == nil {
			root = abs
		}
		s.mu.Lock()
		s.level, s.root = level, root
		s.mu.Unlock()
		return nil
	}),
	index.Guards(func(_, event string, payload []byte) string {
		level, root := current()
		deny, _ := Judge(level, event, payload, root)
		return deny
	}),
	index.Tells(func(_, event string, payload []byte) string {
		level, root := current()
		_, tell := Judge(level, event, payload, root)
		return tell
	}),
	index.Command(statusDecl, func(_ struct{}, args []string) (index.Result, error) {
		worktree, target, asJSON, err := statusFlags(args)
		if err != nil {
			return index.Result{}, err
		}
		text, _, err := Answer(context.Background(), worktree, target, asJSON)
		if err != nil {
			return index.Result{}, err
		}
		return index.Result{Text: text}, nil
	}),
)

func init() { index.Register(Component) }

// Verb is the command line's door to the queue, `se queue status`: the same command the core serves
// over its bus and kern's MCP door serves as the tool `queue`. work_tickets.py status, close and
// integrate's worktree removal ask it through scripts/go_door.py.
var Verb = cli.Verb{
	Name: "queue",
	Args: "status --worktree WORKTREE [--json] [--integration-target REF]",
	Doc:  "report a worker's local ticket queue: its tickets, notes, completeness and whether its worktree may be removed",
	Lead: true,
	Flags: func(fs *flag.FlagSet) {
		fs.String("worktree", "", "the selected worktree")
		fs.String("integration-target", "", "the Git ref that holds the worker's commits")
		fs.Bool("json", false, "print the report as JSON")
	},
	Exit: "0 the queue is initialized and has no error, 1 it is not or has one, 2 a usage error",
	Run: func(c *cli.Call) int {
		if c.Lead != "status" {
			fmt.Fprintf(c.Stderr, "%s queue: the verb is status, not %q\n", c.Name, c.Lead)
			return 2
		}
		if c.String("worktree") == "" || len(c.Args()) > 0 {
			fmt.Fprintf(c.Stderr, "%s queue status: --worktree names the selected worktree, and nothing follows the flags\n", c.Name)
			return 2
		}
		text, ok, err := Answer(context.Background(), c.String("worktree"), c.String("integration-target"), c.Bool("json"))
		if err != nil {
			fmt.Fprintf(c.Stderr, "error: %v\n", err)
			return 2
		}
		fmt.Fprint(c.Stdout, text)
		if ok {
			return 0
		}
		return 1
	},
}
