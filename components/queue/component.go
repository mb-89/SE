package queue

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"kern/v4/cli"
	"kern/v4/index"
)

// Name is the component's name, which the wiring's instance names; kern's MCP door serves its
// read-only command as the tool `queue`.
const Name = "queue"

// strings is a repeatable flag: each use adds one value.
type list []string

func (l *list) String() string     { return strings.Join(*l, ", ") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }
func (l *list) Get() any           { return []string(*l) }

// numbers is a repeatable integer flag.
type numbers []int

func (n *numbers) String() string { return fmt.Sprint([]int(*n)) }
func (n *numbers) Set(v string) error {
	i, err := strconv.Atoi(v)
	if err != nil {
		return fmt.Errorf("invalid int value: %q", v)
	}
	*n = append(*n, i)
	return nil
}
func (n *numbers) Get() any { return []int(*n) }

// optional is a string flag that tells whether it was given.
type optional struct {
	value string
	set   bool
}

func (o *optional) String() string     { return o.value }
func (o *optional) Set(v string) error { o.value, o.set = v, true; return nil }
func (o *optional) Get() any           { return o.value }

// args are a command's parsed flags.
type args struct {
	worktree, target, id, title, to, issueBody, note, disposition, command, output string
	backlog                                                                        optional
	acceptance, evidence                                                           list
	checked                                                                        numbers
	asJSON, remove                                                                 bool
}

// command is one command of the queue: its declaration, the flags it takes and what it does,
// answering what it prints and its exit code.
type command struct {
	decl     index.CommandDecl
	required []string
	flags    []string
	run      func(context.Context, string, args) (string, int, error)
}

// define adds the flag name to fs, bound to a.
func define(fs *flag.FlagSet, name string, a *args) {
	switch name {
	case "worktree":
		fs.StringVar(&a.worktree, name, "", "the selected worktree")
	case "integration-target":
		fs.StringVar(&a.target, name, "", "the Git ref that holds the worker's commits")
	case "json":
		fs.BoolVar(&a.asJSON, name, false, "print the report as JSON")
	case "id":
		fs.StringVar(&a.id, name, "", "the ticket's ID")
	case "title":
		fs.StringVar(&a.title, name, "", "the ticket's title")
	case "acceptance":
		fs.Var(&a.acceptance, name, "one acceptance item, repeatable; replaces the placeholder item")
	case "to":
		fs.StringVar(&a.to, name, "", "the state it moves to: todo, held or done")
	case "issue-body":
		fs.StringVar(&a.issueBody, name, "", "without gh, for the first move out of todo after an intake from files: the work issue as your GitHub tools read it now, its JSON saved to FILE")
	case "evidence":
		fs.Var(&a.evidence, name, "one line of evidence, repeatable: added to the ticket's Evidence section before the move's checks")
	case "checked":
		fs.Var(&a.checked, name, "check acceptance item N (the first is 1), repeatable, before the move's checks")
	case "note":
		fs.StringVar(&a.note, name, "", "the note's file name in work/notes")
	case "disposition":
		fs.StringVar(&a.disposition, name, "", "the local review decision")
	case "backlog-ref":
		fs.Var(&a.backlog, name, "an optional authored backlog reference")
	case "command":
		fs.StringVar(&a.command, name, "", "the command that produced the output")
	case "output":
		fs.StringVar(&a.output, name, "", "the path to the command's output")
	case "remove":
		fs.BoolVar(&a.remove, name, false, "remove the worktree where it is eligible")
	default:
		panic("queue: no flag " + name)
	}
}

func decl(name, usage, summary, help string) index.CommandDecl {
	return index.CommandDecl{Name: "queue " + name, Usage: "queue " + name + " " + usage, Summary: summary,
		Group: "Tickets", Class: index.Batch, Help: help}
}

func done(format string, v ...any) (string, int, error) {
	return fmt.Sprintf(format, v...) + "\n", 0, nil
}

// commands are the queue's commands by their word after `queue`.
var commands = map[string]command{
	"init": {
		decl: decl("init", "--worktree WORKTREE", "Initialize the ticket queue.",
			"Creates the ticket queue's folders, todo, held, done and notes, under WORKTREE/.se/work."),
		required: []string{"worktree"}, flags: []string{"worktree"},
		run: func(_ context.Context, root string, _ args) (string, int, error) {
			if err := Init(root); err != nil {
				return "", 1, err
			}
			return done("Initialized ticket queue in %s", filepath.Join(root, ".se", "work"))
		},
	},
	"create": {
		decl: decl("create", "--worktree WORKTREE --id ID --title TITLE [--acceptance ACCEPTANCE]...", "Create a ticket in todo.",
			"Writes the ticket ID with its title into todo, one unchecked item per --acceptance; without one it holds a placeholder item, which done refuses."),
		required: []string{"worktree", "id", "title"}, flags: []string{"worktree", "id", "title", "acceptance"},
		run: func(_ context.Context, root string, a args) (string, int, error) {
			if err := Create(root, a.id, a.title, a.acceptance); err != nil {
				return "", 1, err
			}
			return done("Created ticket %s in todo", a.id)
		},
	},
	"move": {
		decl: decl("move", "--worktree WORKTREE --id ID --to {todo,held,done} [--issue-body FILE] [--evidence LINE]... [--checked N]...",
			"Move a ticket between states.",
			"Moves the ticket ID to the state --to: todo goes to held or straight to done, held to todo or done. Before the move's checks, "+
				"each --checked N checks acceptance item N and each --evidence LINE adds a line to the Evidence section: the one way a ticket's evidence is written. "+
				"Done refuses an unchecked item, an empty Evidence section and the placeholder item."),
		required: []string{"worktree", "id", "to"}, flags: []string{"worktree", "id", "to", "issue-body", "evidence", "checked"},
		run: func(_ context.Context, root string, a args) (string, int, error) {
			if !contains(States, a.to) {
				return "", 2, fmt.Errorf("argument --to: invalid choice: %q (choose from 'todo', 'held', 'done')", a.to)
			}
			said, err := Move(root, a.id, a.to, a.issueBody, a.evidence, a.checked)
			lines := strings.Join(said, "\n")
			if lines != "" {
				lines += "\n"
			}
			if err != nil {
				return lines, 1, err
			}
			return lines + fmt.Sprintf("Moved ticket %s to %s\n", a.id, a.to), 0, nil
		},
	},
	"status": {
		decl: index.CommandDecl{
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
		},
		required: []string{"worktree"}, flags: []string{"worktree", "json", "integration-target"},
		run: func(ctx context.Context, root string, a args) (string, int, error) {
			report := Status(ctx, root, a.target)
			code := 1
			if report.OK() {
				code = 0
			}
			if !a.asJSON {
				return report.Text(), code, nil
			}
			data, err := json.MarshalIndent(report, "", "  ")
			return string(data) + "\n", code, err
		},
	},
	"review-note": {
		decl: decl("review-note", "--worktree WORKTREE --note NOTE --disposition DISPOSITION [--backlog-ref REF]",
			"Append a local note's disposition.", "Appends `Disposition: DISPOSITION` to the note NOTE in work/notes, with its backlog reference where one is given: the note is resolved."),
		required: []string{"worktree", "note", "disposition"}, flags: []string{"worktree", "note", "disposition", "backlog-ref"},
		run: func(_ context.Context, root string, a args) (string, int, error) {
			var backlog *string
			if a.backlog.set {
				backlog = &a.backlog.value
			}
			if err := ReviewNote(root, a.note, a.disposition, backlog); err != nil {
				return "", 1, err
			}
			return done("Reviewed note %s", a.note)
		},
	},
	"probe": {
		decl: decl("probe", "--worktree WORKTREE --command COMMAND --output OUTPUT", "Append a command and its output path to the discovery evidence index.",
			"Appends one row, the command and the path of its output, to the discovery evidence index intake --discovery configured, else to the default one under .se/work/probe, which the first probe creates."),
		required: []string{"worktree", "command", "output"}, flags: []string{"worktree", "command", "output"},
		run: func(_ context.Context, root string, a args) (string, int, error) {
			index, err := Probe(root, a.command, a.output)
			if err != nil {
				return "", 1, err
			}
			return done("Appended discovery evidence to %s", index)
		},
	},
	"close": {
		decl: decl("close", "--worktree WORKTREE [--integration-target REF] [--remove] [--json]", "Check or close an integrated worktree.",
			"Says whether the worktree may be removed, judged as queue status judges it against REF, and with --remove removes an eligible one from its primary checkout. "+
				"Exit code 0 where it is eligible, else 1."),
		required: []string{"worktree"}, flags: []string{"worktree", "integration-target", "remove", "json"},
		run: func(ctx context.Context, root string, a args) (string, int, error) {
			closed, err := Close(ctx, root, a.target, a.remove)
			if err != nil {
				return "", 1, err
			}
			code := 1
			if closed.CleanupEligible {
				code = 0
			}
			if a.asJSON {
				data, err := json.MarshalIndent(closed, "", "  ")
				return string(data) + "\n", code, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Cleanup eligible: %s\n", yesNo(closed.CleanupEligible))
			for _, reason := range closed.CleanupReasons {
				fmt.Fprintf(&b, "reason: %s\n", reason)
			}
			if closed.Removed {
				b.WriteString("removed: yes\n")
			}
			return b.String(), code, nil
		},
	},
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// order is the commands in the order the help lists them.
var order = []string{"init", "create", "move", "status", "review-note", "probe", "close"}

// MarshalJSON keeps close's report one object: the status's keys with removed beside them.
func (c Closed) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(c.Report)
	if err != nil {
		return nil, err
	}
	var keys map[string]any
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, err
	}
	keys["removed"] = c.Removed
	return json.Marshal(keys)
}

// Run runs the queue's command lead with its arguments: what it prints on stdout, its exit code,
// and the error it prints on stderr. A usage error exits 2.
func Run(ctx context.Context, lead string, argv []string) (string, int, error) {
	c, ok := commands[lead]
	if !ok {
		return "", 2, fmt.Errorf("queue: the command is one of %s, not %q", strings.Join(order, ", "), lead)
	}
	var a args
	fs := flag.NewFlagSet("queue "+lead, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, name := range c.flags {
		define(fs, name, &a)
	}
	if err := fs.Parse(argv); err != nil {
		return "", 2, fmt.Errorf("queue %s: %v (usage: %s)", lead, err, c.decl.Usage)
	}
	if fs.NArg() > 0 {
		return "", 2, fmt.Errorf("queue %s: unexpected arguments %q (usage: %s)", lead, fs.Args(), c.decl.Usage)
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	for _, name := range c.required {
		if !given[name] {
			return "", 2, fmt.Errorf("queue %s: --%s is required (usage: %s)", lead, name, c.decl.Usage)
		}
	}
	root, err := Root(a.worktree)
	if err != nil {
		return "", 1, err
	}
	return c.run(ctx, root, a)
}

// Answer runs the status command: the text it prints, and whether it exits 0.
func Answer(ctx context.Context, worktree, target string, asJSON bool) (string, bool, error) {
	argv := []string{"--worktree", worktree}
	if target != "" {
		argv = append(argv, "--integration-target", target)
	}
	if asJSON {
		argv = append(argv, "--json")
	}
	out, code, err := Run(ctx, "status", argv)
	return out, code == 0, err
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

// handler is the core's handler of the command lead: its text, or its refusal.
func handler(lead string) func(struct{}, []string) (index.Result, error) {
	return func(_ struct{}, argv []string) (index.Result, error) {
		out, code, err := Run(context.Background(), lead, argv)
		if err != nil {
			return index.Result{}, err
		}
		if code != 0 && lead != "status" && lead != "close" {
			return index.Result{}, fmt.Errorf("queue %s exited %d", lead, code)
		}
		return index.Result{Text: out}, nil
	}
}

func options() []index.Part {
	opts := []index.Part{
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
	}
	for _, lead := range order {
		opts = append(opts, index.Command(commands[lead].decl, handler(lead)))
	}
	return opts
}

// Component is the component a binary carries: the ticket queue's commands and the guard on
// direct writes to the files a command manages (guard.go).
var Component = index.Declare(Name, "The worker's local ticket queue: its tickets, notes, discovery evidence and the worktree's close, and the door on direct writes to the files a command manages.",
	options()...)

func init() { index.Register(Component) }

// flagNames are every flag a queue command takes, once each and sorted.
func flagNames() []string {
	seen := map[string]bool{}
	var names []string
	for _, c := range commands {
		for _, name := range c.flags {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}

// Verb is the command line's door to the queue, `se queue <command>`: the same commands the core
// serves over its bus, the status kern's MCP door serves as the tool `queue`.
var Verb = cli.Verb{
	Name: "queue",
	Args: strings.Join(order, "|") + " --worktree WORKTREE [<command's flags>]",
	Doc:  "the worker's local ticket queue: init, create and move tickets, review notes, probe, report its status and close its worktree",
	Lead: true,
	Flags: func(fs *flag.FlagSet) {
		var a args
		for _, name := range flagNames() {
			define(fs, name, &a)
		}
	},
	Exit: "0 done (status: the queue is initialized and has no error; close: the worktree is eligible), 1 refused, 2 a usage error",
	Run: func(c *cli.Call) int {
		var argv []string
		c.Flags.Visit(func(f *flag.Flag) {
			switch v := f.Value.(type) {
			case *list:
				for _, item := range *v {
					argv = append(argv, "--"+f.Name, item)
				}
			case *numbers:
				for _, n := range *v {
					argv = append(argv, "--"+f.Name, strconv.Itoa(n))
				}
			default:
				if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
					argv = append(argv, "--"+f.Name+"="+f.Value.String())
				} else {
					argv = append(argv, "--"+f.Name, f.Value.String())
				}
			}
		})
		argv = append(argv, c.Args()...)
		out, code, err := Run(context.Background(), c.Lead, argv)
		fmt.Fprint(c.Stdout, out)
		if err != nil {
			fmt.Fprintf(c.Stderr, "error: %v\n", err)
		}
		return code
	},
}
