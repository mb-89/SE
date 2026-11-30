package queue

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"kern/v4/index"
	"se/components/template"
)

// The ticket commands' arguments, one parse for the core's commands and the command line's verb:
// each lead's flags as work_tickets.py's parser declared them.

// many is a repeatable flag, each value in the order given.
type many []string

func (m *many) String() string     { return strings.Join(*m, ",") }
func (m *many) Set(v string) error { *m = append(*m, v); return nil }
func (m *many) Get() any           { return []string(*m) }

// optional is a flag that knows whether it was given, even empty.
type optional struct {
	value string
	set   bool
}

func (o *optional) String() string     { return o.value }
func (o *optional) Set(v string) error { o.value, o.set = v, true; return nil }
func (o *optional) Get() any           { return o.value }

// leads are the queue's commands, each with its flags (`!` marks a required one, `*` a repeatable
// one) and its usage; status is component.go's.
var leads = map[string]struct {
	flags []string
	usage string
}{
	"init":        {[]string{"worktree!", "discovery?", "probe-root"}, "--worktree WORKTREE [--discovery] [--probe-root DIR]"},
	"create":      {[]string{"worktree!", "id!", "title!", "acceptance*"}, "--worktree WORKTREE --id ID --title TITLE [--acceptance ACCEPTANCE]..."},
	"move":        {[]string{"worktree!", "id!", "to!", "issue-body", "evidence*", "checked*"}, "--worktree WORKTREE --id ID --to {todo,held,done} [--issue-body FILE] [--evidence LINE]... [--checked N]..."},
	"review-note": {[]string{"worktree!", "note!", "disposition!", "backlog-ref"}, "--worktree WORKTREE --note NOTE --disposition DISPOSITION [--backlog-ref BACKLOG_REF]"},
	"probe":       {[]string{"worktree!", "command!", "output!"}, "--worktree WORKTREE --command PROBE_COMMAND --output OUTPUT"},
	"close":       {[]string{"worktree!", "integration-target", "remove?", "json?"}, "--worktree WORKTREE [--integration-target INTEGRATION_TARGET] [--remove] [--json]"},
}

// Leads are the ticket commands in the order the help lists them.
var Leads = []string{"init", "create", "move", "review-note", "probe", "close"}

// declareFlags declares every lead's flags on fs, the union the verb parses before it knows its
// lead; call names which were given.
func declareFlags(fs *flag.FlagSet) {
	seen := map[string]bool{}
	for _, lead := range Leads {
		for _, spec := range leads[lead].flags {
			name := strings.TrimRight(spec, "!*?")
			if seen[name] {
				continue
			}
			seen[name] = true
			switch spec[len(spec)-1] {
			case '*':
				fs.Var(new(many), name, "repeatable")
			case '?':
				fs.Bool(name, false, "")
			default:
				fs.Var(new(optional), name, "")
			}
		}
	}
}

// call is one ticket command's arguments, as parsed.
type call struct {
	lead string
	fs   *flag.FlagSet
}

func (c call) str(name string) string { return c.fs.Lookup(name).Value.(flag.Getter).Get().(string) }
func (c call) given(name string) bool {
	if o, ok := c.fs.Lookup(name).Value.(*optional); ok {
		return o.set
	}
	return false
}
func (c call) all(name string) []string {
	return c.fs.Lookup(name).Value.(flag.Getter).Get().([]string)
}
func (c call) on(name string) bool { return c.fs.Lookup(name).Value.(flag.Getter).Get().(bool) }

// checkCall refuses a flag the lead does not take and a missing required one, as a usage error.
func checkCall(lead string, fs *flag.FlagSet) (call, error) {
	spec, ok := leads[lead]
	if !ok {
		return call{}, fmt.Errorf("queue: the commands are status, %s; not %q", strings.Join(Leads, ", "), lead)
	}
	takes := map[string]string{}
	for _, s := range spec.flags {
		takes[strings.TrimRight(s, "!*?")] = s
	}
	var problem error
	fs.Visit(func(f *flag.Flag) {
		if _, ok := takes[f.Name]; !ok && problem == nil {
			problem = fmt.Errorf("queue %s: it takes no --%s; usage: queue %s %s", lead, f.Name, lead, spec.usage)
		}
	})
	if problem != nil {
		return call{}, problem
	}
	c := call{lead, fs}
	var missing []string
	for name, s := range takes {
		if strings.HasSuffix(s, "!") && !c.given(name) {
			missing = append(missing, "--"+name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return call{}, fmt.Errorf("queue %s: the following arguments are required: %s; usage: queue %s %s", lead, strings.Join(missing, ", "), lead, spec.usage)
	}
	if fs.NArg() > 0 {
		return call{}, fmt.Errorf("queue %s: unexpected arguments %q", lead, fs.Args())
	}
	return c, nil
}

// parseCall parses a ticket command's arguments after its lead.
func parseCall(lead string, args []string) (call, error) {
	fs := flag.NewFlagSet("queue "+lead, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	declareFlags(fs)
	if err := fs.Parse(args); err != nil {
		return call{}, fmt.Errorf("queue %s: %v", lead, err)
	}
	return checkCall(lead, fs)
}

// Run runs one parsed ticket command: what it printed, whether it exits 0, and its refusal.
func (c call) Run(ctx context.Context) (string, bool, error) {
	root, err := Root(c.str("worktree"))
	if err != nil {
		return "", false, &Refusal{err.Error()}
	}
	switch c.lead {
	case "init":
		if c.on("discovery") {
			if _, err := InitDiscovery(root, c.str("probe-root")); err != nil {
				return "", false, err
			}
		} else if c.given("probe-root") {
			return "", false, refuse("init: --probe-root goes with --discovery")
		} else if err := Init(root); err != nil {
			return "", false, err
		}
		return fmt.Sprintf("Initialized ticket queue in %s\n", filepath.Join(root, ".se", "work")), true, nil
	case "create":
		if err := Create(root, c.str("id"), c.str("title"), c.all("acceptance")); err != nil {
			return "", false, err
		}
		return fmt.Sprintf("Created ticket %s in todo\n", c.str("id")), true, nil
	case "move":
		var checked []int
		for _, n := range c.all("checked") {
			item, err := strconv.Atoi(strings.TrimSpace(n))
			if err != nil {
				return "", false, refuse("move: argument --checked: invalid int value: %s", template.ReprString(n))
			}
			checked = append(checked, item)
		}
		said, err := Move(root, c.str("id"), c.str("to"), c.str("issue-body"), c.all("evidence"), checked)
		if err != nil {
			return said, false, err
		}
		return said + fmt.Sprintf("Moved ticket %s to %s\n", c.str("id"), c.str("to")), true, nil
	case "review-note":
		var ref *string
		if c.given("backlog-ref") {
			value := c.str("backlog-ref")
			ref = &value
		}
		if err := ReviewNote(root, c.str("note"), c.str("disposition"), ref); err != nil {
			return "", false, err
		}
		return fmt.Sprintf("Reviewed note %s\n", c.str("note")), true, nil
	case "probe":
		index, err := Probe(root, c.str("command"), c.str("output"))
		if err != nil {
			return "", false, err
		}
		return fmt.Sprintf("Appended discovery evidence to %s\n", index), true, nil
	case "close":
		closing, err := Close(ctx, root, c.str("integration-target"), c.on("remove"))
		if err != nil {
			return "", false, err
		}
		if !c.on("json") {
			return closing.Text(), closing.CleanupEligible, nil
		}
		data, err := json.MarshalIndent(closing, "", "  ")
		if err != nil {
			return "", false, err
		}
		return string(data) + "\n", closing.CleanupEligible, nil
	}
	return "", false, fmt.Errorf("queue: no command %q", c.lead)
}

// Refused is what a ticket command prints to its error stream for err, `error: <reason>`, as
// work_tickets.py printed it; such a command exits 1, a usage error 2.
func Refused(err error) string {
	var refusal *Refusal
	if errors.As(err, &refusal) {
		return "error: " + refusal.Message + "\n"
	}
	return "error: " + err.Error() + "\n"
}

// ticketDecl declares the lead's command for the core's catalog: every one writes the worktree's
// disk itself, neither read-only nor through requests, so kern's MCP door serves none of them.
func ticketDecl(lead, summary, help string) index.CommandDecl {
	return index.CommandDecl{
		Name:    "queue " + lead,
		Usage:   "queue " + lead + " " + leads[lead].usage,
		Summary: summary,
		Group:   "Tickets",
		Class:   index.Batch,
		Help:    help,
	}
}

// ticketCommand is the core's command of one lead: it runs the same call the verb runs.
func ticketCommand(lead, summary, help string) index.Part {
	return index.Command(ticketDecl(lead, summary, help), func(_ struct{}, args []string) (index.Result, error) {
		c, err := parseCall(lead, args)
		if err != nil {
			return index.Result{}, err
		}
		text, _, err := c.Run(context.Background())
		if err != nil {
			return index.Result{Text: text}, err
		}
		return index.Result{Text: text}, nil
	})
}
