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
	ticketCommand("init", "Initialize the ticket queue.", "Makes the queue's folders under WORKTREE/.se/work, keeping those that stand; --discovery also makes the discovery evidence's folder (--probe-root, relative to WORKTREE; default .se/work/probe) and its index."),
	ticketCommand("create", "Create a ticket in todo.", "Writes the ticket ID with TITLE into todo, one acceptance item per --acceptance (none: a placeholder that keeps it from done)."),
	ticketCommand("move", "Move a ticket between states; todo goes to held or straight to done.", "Moves the ticket ID to the state --to, first checking each acceptance item --checked names (the first is 1) and adding each --evidence line to its Evidence section: the one way a ticket's evidence is written. Without gh, the first move out of todo after an intake from files takes --issue-body FILE, the work issue as the GitHub tools read it now; a body changed since intake refuses the move."),
	ticketCommand("review-note", "Append a local note disposition.", "Appends `Disposition: DISPOSITION` (with its --backlog-ref) to the note NOTE in WORKTREE/.se/work/notes, which resolves it."),
	ticketCommand("probe", "Append a command and output path to the discovery evidence index.", "Appends the command and the path of its output to the discovery evidence index; where intake made none, the first probe makes the default one."),
	ticketCommand("close", "Check or close an integrated worktree.", "Judges the worktree against --integration-target as queue status does and, with --remove, removes it once it may be; --json prints the report with `removed`. Exit code 0 where it may be removed, else 1."),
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

// Verb is the command line's door to the queue, `se queue <command>`: status, which the core serves
// over its bus and kern's MCP door as the tool `queue`, and the ticket commands (commands.go), the
// same functions the core's commands run. work_tickets.py's ticket commands, intake and integrate's
// worktree removal ask it through scripts/go_door.py.
var Verb = cli.Verb{
	Name: "queue",
	Args: "{status,init,create,move,review-note,probe,close} --worktree WORKTREE [flags]",
	Doc:  "a worker's local ticket queue: status reports its tickets, notes, completeness and whether its worktree may be removed; init, create, move, review-note, probe and close write it",
	Lead: true,
	Flags: func(fs *flag.FlagSet) {
		declareFlags(fs)
	},
	Exit: "0 done (status: the queue is initialized and has no error; close: the worktree may be removed), 1 refused or not, 2 a usage error",
	Run: func(c *cli.Call) int {
		if c.Lead == "status" {
			return runStatus(c)
		}
		parsed, err := checkCall(c.Lead, c.Flags)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s %v\n", c.Name, err)
			return 2
		}
		text, ok, err := parsed.Run(context.Background())
		fmt.Fprint(c.Stdout, text)
		if err != nil {
			fmt.Fprint(c.Stderr, Refused(err))
			return 1
		}
		if ok {
			return 0
		}
		return 1
	},
}

// runStatus is `se queue status`.
func runStatus(c *cli.Call) int {
	worktree := ""
	if f := c.Flags.Lookup("worktree"); f != nil {
		worktree = f.Value.String()
	}
	var problem string
	c.Flags.Visit(func(f *flag.Flag) {
		if f.Name != "worktree" && f.Name != "integration-target" && f.Name != "json" && problem == "" {
			problem = f.Name
		}
	})
	if worktree == "" || len(c.Args()) > 0 || problem != "" {
		fmt.Fprintf(c.Stderr, "%s queue status: --worktree names the selected worktree, it takes only --integration-target and --json, and nothing follows the flags\n", c.Name)
		return 2
	}
	text, ok, err := Answer(context.Background(), worktree, c.Flags.Lookup("integration-target").Value.String(), c.Bool("json"))
	if err != nil {
		fmt.Fprintf(c.Stderr, "error: %v\n", err)
		return 2
	}
	fmt.Fprint(c.Stdout, text)
	if ok {
		return 0
	}
	return 1
}
