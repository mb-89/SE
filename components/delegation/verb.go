package delegation

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"kern/v4/cli"
)

// The command line's door, `se issues <command> [arguments]`: each command's arguments as
// work_tickets.py's parser declared them, which still routes its words here (work_tickets.py's
// issues commands are routes to these), and its answer on stdout and stderr with its exit code.

// spec declares one command's arguments: each flag as `name:kind` (kind s text, i number, b switch,
// a repeatable text, n repeatable number), `!` after it for a required one; positional names.
type spec struct {
	flags      []string
	positional []string
	usage      string
}

var specs = map[string]spec{
	"intake":        {[]string{"worktree:s!", "issue:i", "issue-body:s", "outside:b", "comments-file:s", "repo:s", "discovery:b", "probe-root:s"}, nil, "--worktree WORKTREE (--issue ISSUE | --issue-body FILE | --outside) [--comments-file FILE] [--repo REPO] [--discovery] [--probe-root PROBE_ROOT]"},
	"refresh":       {[]string{"worktree:s!", "issue:i", "repo:s", "json:b"}, nil, "--worktree WORKTREE [--issue ISSUE] [--repo REPO] [--json]"},
	"comments-read": {[]string{"worktree:s!", "count:i!", "newest:s!"}, nil, "--worktree WORKTREE --count COUNT --newest NEWEST"},
	"body-read":     {[]string{"worktree:s!", "body-file:s"}, nil, "--worktree WORKTREE [--body-file FILE]"},
	"escalate":      {[]string{"worktree:s!", "issue:i!", "file:s!", "option:a!", "recommend:s!", "decides:s", "repo:s"}, nil, "--worktree WORKTREE --issue ISSUE --file FILE --option OPTIONS --recommend RECOMMEND [--decides {person,se}] [--repo REPO]"},
	"mark":          {[]string{"worktree:s!", "issue:i!", "failure:s!", "why:s!", "repo:s"}, nil, "--worktree WORKTREE --issue ISSUE --failure FAILURE --why WHY [--repo REPO]"},
	"file":          {[]string{"worktree:s!", "title:s!", "body-file:s", "fields:s", "hold:b", "blocked-by:n", "finding:s", "label:a", "part:s", "fix:b", "repo:s", "no-gate:b", "not-ready:b"}, nil, "--worktree WORKTREE --title TITLE (--body-file BODY_FILE | --fields FILE) --part PART [--fix] [--hold] [--blocked-by N] [--finding RUN:FINDING] [--label LABEL] [--repo REPO] [--no-gate] [--not-ready]"},
	"file-drafts":   {[]string{"worktree:s!", "repo:s"}, []string{"drafts"}, "--worktree WORKTREE [--repo REPO] drafts"},
	"route":         {[]string{"worktree:s!", "title:s", "type:s", "routing-file:s", "fields:s", "hold:b", "issue-title:s", "issue-body:s", "issue-association:s", "repo:s"}, []string{"issue"}, "--worktree WORKTREE [--title TITLE] [--type TYPE] (--routing-file ROUTING_FILE | --fields FILE) [--hold] [--issue-title ISSUE_TITLE] [--issue-body ISSUE_BODY] [--issue-association ISSUE_ASSOCIATION] [--repo REPO] issue"},
	"backlog file":  {[]string{"worktree:s!", "title:s!", "body-file:s", "fields:s", "hold:b", "repo:s"}, nil, "--worktree WORKTREE --title TITLE (--body-file BODY_FILE | --fields FILE) [--hold] [--repo REPO]"},
	"backlog list":  {[]string{"worktree:s!", "search:s", "repo:s"}, nil, "--worktree WORKTREE [--search SEARCH] [--repo REPO]"},
	"block":         {[]string{"worktree:s!", "by:i!", "repo:s"}, []string{"issue"}, "--worktree WORKTREE --by BLOCKER [--repo REPO] issue"},
	"stamp":         {[]string{"worktree:s!", "template:s", "issue-body:s", "repo:s"}, []string{"issue"}, "--worktree WORKTREE [--template NAME] [--issue-body FILE] [--repo REPO] issue"},
	"unhold":        {[]string{"worktree:s!", "issue-body:s", "repo:s"}, []string{"issue"}, "--worktree WORKTREE [--issue-body FILE] [--repo REPO] issue"},
	"paused":        {[]string{"worktree:s", "repo:s"}, nil, "[--worktree WORKTREE] [--repo REPO]"},
	"beat":          {[]string{"worktree:s!"}, nil, "--worktree WORKTREE"},
	"part add":      {[]string{"worktree:s!", "says:s!", "repo:s"}, []string{"name"}, "--worktree WORKTREE --says TEXT [--repo REPO] name"},
	"part list":     {[]string{"worktree:s!", "repo:s"}, nil, "--worktree WORKTREE [--repo REPO]"},
}

// Commands are the commands in the order the help lists them.
var Commands = []string{"intake", "refresh", "comments-read", "body-read", "escalate", "mark", "file", "file-drafts",
	"route", "backlog file", "backlog list", "block", "stamp", "unhold", "paused", "part add", "part list", "beat"}

// Args is one command's arguments as parsed.
type Args struct {
	Command string
	text    map[string]string
	given   map[string]bool
	many    map[string][]string
	pos     map[string]string
}

// Str is a text flag's value, "" where it was not given.
func (a Args) Str(name string) string { return a.text[name] }

// Given is whether a flag was given.
func (a Args) Given(name string) bool { return a.given[name] }

// On is whether a switch was given.
func (a Args) On(name string) bool { return a.given[name] }

// Int is a number flag's value, 0 where it was not given.
func (a Args) Int(name string) int { n, _ := strconv.Atoi(a.text[name]); return n }

// All is a repeatable flag's values in order.
func (a Args) All(name string) []string { return a.many[name] }

// Ints is a repeatable number flag's values in order.
func (a Args) Ints(name string) []int {
	var out []int
	for _, v := range a.many[name] {
		n, _ := strconv.Atoi(v)
		out = append(out, n)
	}
	return out
}

// Pos is a positional argument's value.
func (a Args) Pos(name string) string { return a.pos[name] }

// usageError is an argument the parser refuses, exit code 2.
type usageError struct{ text string }

func (u usageError) Error() string { return u.text }

// Parse parses an issues command's arguments, flags and positionals in any order as argparse takes
// them.
func Parse(command string, words []string) (Args, error) {
	return parseIn("issues", specs, Commands, command, words)
}

// parseIn parses one command of the group whose commands specs declares and names lists.
func parseIn(group string, specs map[string]spec, names []string, command string, words []string) (Args, error) {
	sp, ok := specs[command]
	if !ok {
		return Args{}, usageError{fmt.Sprintf("%s: the commands are %s; not %q", group, strings.Join(names, ", "), command)}
	}
	kinds := map[string]string{}
	for _, f := range sp.flags {
		name, kind, _ := strings.Cut(strings.TrimSuffix(f, "!"), ":")
		kinds[name] = kind
	}
	usage := "usage: " + group + " " + command + " " + sp.usage
	a := Args{Command: command, text: map[string]string{}, given: map[string]bool{}, many: map[string][]string{}, pos: map[string]string{}}
	var positional []string
	for i := 0; i < len(words); i++ {
		word := words[i]
		if word == "--" {
			positional = append(positional, words[i+1:]...)
			break
		}
		if !strings.HasPrefix(word, "--") || len(word) == 2 {
			if strings.HasPrefix(word, "-") && len(word) > 1 && !isNumber(word) {
				return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: unrecognized arguments: %s", usage, group, command, word)}
			}
			positional = append(positional, word)
			continue
		}
		name, value, inline := strings.Cut(word[2:], "=")
		kind, ok := kinds[name]
		if !ok {
			return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: unrecognized arguments: %s", usage, group, command, word)}
		}
		if kind == "b" {
			if inline {
				return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: argument --%s: ignored explicit argument %q", usage, group, command, name, value)}
			}
			a.given[name] = true
			continue
		}
		if !inline {
			if i+1 >= len(words) {
				return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: argument --%s: expected one argument", usage, group, command, name)}
			}
			i++
			value = words[i]
		}
		if (kind == "i" || kind == "n") && !isNumber(value) {
			return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: argument --%s: invalid int value: %s", usage, group, command, name, pyRepr(value))}
		}
		if kind == "c" {
			if _, ok := issueScope(value); !ok {
				return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: argument --%s: expected issue numbers as <n>[,<n>...], not %s", usage, group, command, name, pyRepr(value))}
			}
		}
		a.given[name] = true
		if kind == "a" || kind == "n" {
			a.many[name] = append(a.many[name], value)
		} else {
			a.text[name] = value
		}
	}
	if n := len(sp.positional); n > 0 && strings.HasSuffix(sp.positional[n-1], "...") {
		// a positional of one or more values, argparse's nargs="+": every value from its place on
		name := strings.TrimSuffix(sp.positional[n-1], "...")
		if len(positional) >= n {
			a.many[name] = append([]string{}, positional[n-1:]...)
			a.given[name] = true
			positional = positional[:n-1]
		}
		for _, v := range a.many[name] {
			if !isNumber(v) {
				return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: argument %s: invalid int value: %s", usage, group, command, name, pyRepr(v))}
			}
		}
		fixed := append([]string{}, sp.positional[:n-1]...)
		if !a.given[name] {
			fixed = append(fixed, name) // missing: named as argparse names it
		}
		sp.positional = fixed
	}
	if len(positional) > len(sp.positional) {
		return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: unrecognized arguments: %s", usage, group, command, strings.Join(positional[len(sp.positional):], " "))}
	}
	var missing []string
	for i, name := range sp.positional {
		if i < len(positional) {
			a.pos[name] = positional[i]
		} else {
			missing = append(missing, name)
		}
	}
	for _, f := range sp.flags {
		if strings.HasSuffix(f, "!") {
			name, _, _ := strings.Cut(strings.TrimSuffix(f, "!"), ":")
			if !a.given[name] {
				missing = append(missing, "--"+name)
			}
		}
	}
	if len(missing) > 0 {
		return Args{}, usageError{fmt.Sprintf("%s\n%s %s: error: the following arguments are required: %s", usage, group, command, strings.Join(missing, ", "))}
	}
	return a, nil
}

// issueScope is an option's issue numbers, `<n>[,<n>...]`, each with or without its `#`, as
// work_tickets.py's issue_scope read them: false for none, or for one that is no number of at
// least 1.
func issueScope(value string) ([]int, bool) {
	var numbers []int
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimLeft(part, "#")))
		if err != nil {
			return nil, false
		}
		numbers = append(numbers, n)
	}
	if len(numbers) == 0 {
		return nil, false
	}
	for _, n := range numbers {
		if n < 1 {
			return nil, false
		}
	}
	return numbers, true
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(strings.TrimSpace(s))
	return err == nil
}

// Env is what a command runs against: its worktree, SE's checkout, GitHub, the time and its output.
type Env struct {
	Root   string
	SE     string
	Door   Door
	Gate   Gate
	Now    func() time.Time
	Stdout io.Writer
	Stderr io.Writer
	// Getenv reads the command's environment, os.Getenv where nil; Cores counts the device's
	// cores, runtime.NumCPU where nil; Memory is the device's memory in MiB, false where unread,
	// physicalMemoryMiB where nil; Fire fires a scheduled task (dispatch), over HTTPS where nil.
	// Tests set each.
	Getenv func(string) string
	Cores  func() int
	Memory func() (int, bool)
	Fire   Fire
}

// Root is the worktree a command names, resolved; refused where it is no directory.
func Root(worktree string) (string, error) {
	path := worktree
	if strings.HasPrefix(path, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			path = home + path[1:]
		}
	}
	abs, err := filepath.Abs(path)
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

// handlers run each command once its arguments parsed: its exit code, or the error that ends it.
var handlers = map[string]func(ctx context.Context, env Env, a Args) (int, error){}

// Run runs one issues command with its arguments: its exit code, its answer and refusal written to
// env's streams as work_tickets.py printed them (`error: <reason>`, exit code 1).
func Run(ctx context.Context, env Env, command string, words []string) int {
	a, err := Parse(command, words)
	if err != nil {
		fmt.Fprintln(env.Stderr, err)
		return 2
	}
	return runParsed(ctx, env, a, handlers[command], command == "paused")
}

// runParsed runs a parsed command in the worktree its --worktree names (where optional, the
// current folder without one): its exit code, a refusal printed as `error: <reason>`, exit code 1.
func runParsed(ctx context.Context, env Env, a Args, handler func(context.Context, Env, Args) (int, error), optional bool) int {
	if env.Now == nil {
		env.Now = time.Now
	}
	worktree := a.Str("worktree")
	if !a.Given("worktree") && optional {
		worktree = "."
	}
	root, err := Root(worktree)
	if err == nil {
		env.Root = root
		if env.Door == nil {
			env.Door = NewGh(root, env.Stderr)
		}
		var code int
		code, err = handler(ctx, env, a)
		if err == nil {
			return code
		}
	}
	var missing *MissingGh
	if errors.As(err, &missing) {
		name := strings.SplitN(a.Command, " ", 2)[0]
		fmt.Fprintf(env.Stderr, "error: work_tickets.py %s %s\n", name, missing.Text)
		return 1
	}
	text := strings.TrimSpace(err.Error())
	if text == "" {
		text = fmt.Sprintf("%T without a message", err)
	}
	fmt.Fprintf(env.Stderr, "error: %s\n", text)
	return 1
}

// Verb is the command line's door: `se issues <command> [arguments]`.
var Verb = cli.Verb{
	Name:  "issues",
	Args:  "<command> [arguments]: " + strings.Join(Commands, ", "),
	Doc:   "read and file work issues: intake, refresh, escalation, filing, routing, the backlog, blockers, the parts and the fleet's pause (work_tickets.py's issues commands route here)",
	Lead:  true,
	Flags: declareWords,
	Exit:  "0 done (paused: not paused), 1 refused or failed (paused: paused), 2 a usage error (paused: printed the plan)",
	Run:   runVerb,
}

// spoken keeps the flags kern's flag set parsed as the words they were, in order, so Parse reads
// them with the positionals as argparse does.
type spoken struct {
	name  string
	words *[]string
	flag  bool
}

func (s spoken) String() string { return "" }
func (s spoken) Set(v string) error {
	if s.flag {
		*s.words = append(*s.words, "--"+s.name)
	} else {
		*s.words = append(*s.words, "--"+s.name, v)
	}
	return nil
}
func (s spoken) IsBoolFlag() bool { return s.flag }

// heard are the flag words of the call being parsed; the command line runs one call per process.
var heard []string

// declareWords declares every command's flags, and SE's checkout --se, on kern's flag set.
func declareWords(fs *flag.FlagSet) {
	seen := map[string]bool{"se": true}
	fs.Var(spoken{"se", &heard, false}, "se", "SE's checkout, whose templates and scripts the commands read")
	for _, command := range Commands {
		for _, f := range specs[command].flags {
			name, kind, _ := strings.Cut(strings.TrimSuffix(f, "!"), ":")
			if seen[name] {
				continue
			}
			seen[name] = true
			fs.Var(spoken{name, &heard, kind == "b"}, name, "")
		}
	}
}

func runVerb(c *cli.Call) int {
	command := c.Lead
	words := append(append([]string{}, heard...), c.Args()...)
	heard = nil
	if (command == "backlog" || command == "part") && len(c.Args()) > 0 {
		command = command + " " + c.Args()[0]
		words = append(append([]string{}, words[:len(words)-len(c.Args())]...), c.Args()[1:]...)
	}
	if _, ok := specs[command]; !ok {
		fmt.Fprintf(c.Stderr, "%s issues: the commands are %s; not %q\n", c.Name, strings.Join(Commands, ", "), command)
		return 2
	}
	se, rest := seFlag(words)
	return Run(context.Background(), Env{SE: se, Stdout: c.Stdout, Stderr: c.Stderr}, command, rest)
}

// seFlag takes `--se DIR`, SE's checkout whose templates the commands read, out of the words.
func seFlag(words []string) (string, []string) {
	var rest []string
	se := ""
	for i := 0; i < len(words); i++ {
		if words[i] == "--se" && i+1 < len(words) {
			se = words[i+1]
			i++
			continue
		}
		rest = append(rest, words[i])
	}
	return se, rest
}

func sortedKeys(m map[string]bool) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
