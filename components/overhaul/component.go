// se:template se/go-package 1.0.0

package overhaul

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"kern/v4/cli"
	"kern/v4/index"
)

// Name is the component's name, which the wiring's instance names; kern's MCP door serves its
// read-only commands, facts and check, as the tool `overhaul`.
const Name = "overhaul"

// Leads are the verb's commands.
var Leads = []string{"facts", "check", "coverage"}

// The read-only commands' declarations, one each for the core's catalog (and so the MCP door) and
// the command line's verb.
var (
	factsDecl = index.CommandDecl{
		Name:     "overhaul facts",
		Usage:    "overhaul facts [--repo REPO] [--se SE] [--json | --draft]",
		Summary:  "List the pruning facts of a checkout.",
		Group:    "Overhaul",
		Class:    index.Interactive,
		ReadOnly: true,
		Help: "Lists what an overhaul's pruning judgment starts from in the checkout REPO (default: .), its Python scripts read with tree-sitter's " +
			"Python grammar and its Go files with go/ast: the definitions nothing but tests reaches, duplicate and near-duplicate blocks, the lines " +
			"of code and of tests per file, the longest functions, files and parameter lists, the files untouched longest, each script command no " +
			"authored text names, what is slow, the tests that repeat another's lines (from the run `overhaul coverage` kept), every file over the " +
			"bound with its jobs, the doors and the spawn marks, then each question of the overhaul's own with the facts it is answered from. SE " +
			"is SE's checkout, whose Python answers what this component holds no implementation of (default: REPO). --json prints the facts as " +
			"JSON; --draft prints {counts, text}, what an overhaul's draft takes. Exit code 0, 2 where a question names no fact or the checkout " +
			"cannot be read.",
		MCP: "Lists the pruning facts of a checkout, what an overhaul weighs. Use it when drafting or judging an overhaul.",
	}
	checkDecl = index.CommandDecl{
		Name:     "overhaul check",
		Usage:    "overhaul check [--repo REPO]",
		Summary:  "Refuse a duplicate block or dead code in a checkout's code.",
		Group:    "Overhaul",
		Class:    index.Batch,
		ReadOnly: true,
		Help: fmt.Sprintf("Checks the code of the checkout REPO (default: .), scripts/*.py and every Go file, as the commit hook and hygiene.py do: "+
			"each block of %d lines or more written twice (duplicate_blocks; imports and the script entry aside) and each definition nothing "+
			"reaches, not even a test (dead_code), as facts lists them. Each class fails the check at its level error, built in, and warns at "+
			"warn ([overhaul] in se.toml); there is no baseline. It reads the files, not git, so it runs on a commit check's copy of the index. "+
			"Exit code 0 passed, 1 refused, 2 the code or the settings cannot be read.", Window),
		MCP: "Refuses a block written twice or a definition nothing reaches in a checkout's code (its scripts and its Go files). Use it before committing a change to the code, as the commit hook does.",
	}
)

// options are the verb's flags as a command reads them.
type options struct {
	repo, se, source string
	asJSON, draft    bool
}

func declare(fs *flag.FlagSet) *options {
	o := &options{}
	fs.StringVar(&o.repo, "repo", ".", "the checkout (default: .)")
	fs.StringVar(&o.se, "se", "", "SE's checkout, whose Python answers what this component holds no implementation of (default: the checkout)")
	fs.BoolVar(&o.asJSON, "json", false, "facts: print the facts as JSON")
	fs.BoolVar(&o.draft, "draft", false, "facts: print {counts, text}, what an overhaul's draft takes")
	fs.StringVar(&o.source, "source", Source, "coverage: the code coverage measures")
	return o
}

func (o *options) root() string {
	if abs, err := filepath.Abs(o.repo); err == nil {
		return abs
	}
	return o.repo
}

func (o *options) python() Python {
	se := o.se
	if se == "" {
		se = o.root()
	}
	if abs, err := filepath.Abs(se); err == nil {
		se = abs
	}
	return Python{SE: se, Run: Exec}
}

// Exec runs a program on this machine.
func Exec(ctx context.Context, dir string, env, argv []string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout.String(), stderr.String(), exit.ExitCode(), nil
	}
	if err != nil {
		return "", "", -1, err
	}
	return stdout.String(), stderr.String(), 0, nil
}

// FactsText is the facts command's answer: the report, its JSON, or the draft's part.
func FactsText(ctx context.Context, o *options) (string, error) {
	facts, questions, c, err := FindAt(ctx, o.root(), o.python())
	if err != nil {
		return "", err
	}
	switch {
	case o.draft:
		data, err := json.MarshalIndent(map[string]any{"counts": facts.Counts(), "text": Render(facts, c, questions)}, "", "  ")
		return string(data) + "\n", err
	case o.asJSON:
		data, err := json.MarshalIndent(facts, "", "  ")
		return string(data) + "\n", err
	}
	return Render(facts, c, questions), nil
}

// CheckText is the code check's answer: what it prints, where, and its exit code.
func CheckText(ctx context.Context, o *options) (out, errs string, code int) {
	lines, refused, err := CodeCheck(ctx, o.root())
	if err != nil {
		return "", fmt.Sprintf("error: se overhaul check: %v\n", err), 2
	}
	if len(lines) == 0 {
		return fmt.Sprintf("se overhaul check: passed: no duplicate block and no dead code in %s\n", o.root()), "", 0
	}
	text := strings.Join(lines, "\n") + "\n"
	if len(refused) > 0 {
		return "", text, 1
	}
	return text, "", 0
}

// Verb is the command line's door to the overhaul's facts, its code check and its coverage
// measurement, `se overhaul <facts|check|coverage>`. SE's Python asks it through
// scripts/go_door.py: hygiene.py's check `code` and the commit check `code`, and retro.py's
// overhaul-read for the draft's facts.
var Verb = cli.Verb{
	Name: Name,
	Args: "{facts,check,coverage} [--repo REPO] [--se SE] [--json | --draft] [--source SOURCE]",
	Doc:  "the overhaul's pruning facts of a checkout, its code check of duplicate blocks and dead code, and the suite's coverage per test the facts read",
	Lead: true,
	Flags: func(fs *flag.FlagSet) {
		declare(fs)
	},
	Exit: "0 done (check: passed), 1 refused (check: a class at error holds a finding; coverage: one at error holds a test), 2 a usage error or what cannot be read",
	Run: func(c *cli.Call) int {
		o := &options{repo: lookup(c, "repo"), se: lookup(c, "se"), source: lookup(c, "source"),
			asJSON: c.Flags.Lookup("json").Value.String() == "true", draft: c.Flags.Lookup("draft").Value.String() == "true"}
		if len(c.Args()) > 0 {
			fmt.Fprintf(c.Stderr, "%s overhaul: unexpected arguments %q\n", c.Name, c.Args())
			return 2
		}
		return run(context.Background(), c.Lead, o, c.Stdout, c.Stderr)
	},
}

func lookup(c *cli.Call, name string) string { return c.Flags.Lookup(name).Value.String() }

// run runs one command of the verb.
func run(ctx context.Context, lead string, o *options, stdout, stderr io.Writer) int {
	switch lead {
	case "facts":
		if o.asJSON && o.draft {
			fmt.Fprintln(stderr, "se overhaul facts: --json and --draft are one or the other")
			return 2
		}
		text, err := FactsText(ctx, o)
		if err != nil {
			fmt.Fprintf(stderr, "error: se overhaul facts: %v\n", err)
			return 2
		}
		fmt.Fprint(stdout, text)
		return 0
	case "check":
		out, errs, code := CheckText(ctx, o)
		fmt.Fprint(stdout, out)
		fmt.Fprint(stderr, errs)
		return code
	case "coverage":
		root := o.root()
		fmt.Fprintf(stdout, "Measuring the suite's coverage per test into %s (the suite, under coverage)\n",
			filepath.Join(root, filepath.FromSlash(CoverageDir)))
		found, said, failed, err := Coverage(ctx, root, o.source, Exec)
		if err != nil {
			fmt.Fprintf(stderr, "error: se overhaul coverage: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, strings.TrimRight(strings.Join(repeatSections(&found), "\n"), "\n"))
		for _, line := range said {
			fmt.Fprintln(stderr, line)
		}
		if failed {
			return 1
		}
		return 0
	}
	fmt.Fprintf(stderr, "se overhaul: the command is one of %s\n", strings.Join(Leads, ", "))
	return 2
}

// commandOptions reads a core command's arguments as the verb's flags.
func commandOptions(name string, args []string, se string) (*options, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := declare(fs)
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("%s: %v", name, err)
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("%s: unexpected arguments %q", name, fs.Args())
	}
	if o.se == "" {
		o.se = se
	}
	return o, nil
}

type state struct {
	mu sync.Mutex
	se string
}

var s state

func currentSE() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.se
}

// Component is the component a binary carries: the facts and the code check as read-only commands.
var Component = index.Declare(Name, "The overhaul's pruning facts of a checkout and its code check, both languages read: Python with tree-sitter's grammar, Go with go/ast.",
	index.IO(),
	index.Config("se", "", "SE's checkout, whose Python answers what this component holds no implementation of; empty: the checkout a command names."),
	index.Inlet(func(_ string, read index.Reader, _ index.Commit) error {
		se, _ := read(index.ConfigPrefix + "se").(string)
		s.mu.Lock()
		s.se = se
		s.mu.Unlock()
		return nil
	}),
	index.Command(factsDecl, func(_ struct{}, args []string) (index.Result, error) {
		o, err := commandOptions(factsDecl.Name, args, currentSE())
		if err != nil {
			return index.Result{}, err
		}
		text, err := FactsText(context.Background(), o)
		return index.Result{Text: text}, err
	}),
	index.Command(checkDecl, func(_ struct{}, args []string) (index.Result, error) {
		o, err := commandOptions(checkDecl.Name, args, currentSE())
		if err != nil {
			return index.Result{}, err
		}
		out, errs, code := CheckText(context.Background(), o)
		if code == 2 {
			return index.Result{}, errors.New(strings.TrimSpace(errs))
		}
		return index.Result{Text: out + errs}, nil
	}),
)

func init() { index.Register(Component) }
