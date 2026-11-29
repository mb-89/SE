// Package render is SE's render component: the pages and decks SE builds, in Go, each behind the
// `se render <lead>` verb and declared once as a command of the core (docs/scripts-become-components.md).
//
//   - docs: the documentation, one HTML file from docs.md (se/components/render/docs);
//   - deck build and deck answers: a deck of decisions and the person's answers (render/deck);
//   - research-report build: a researcher's report as a deck (render/report);
//   - run-deck: a retro's or an overhaul's deck from its run's parts, read as JSON on stdin, and
//     finding-note: a judged finding's decision note (render/report), both asked by SE's Python
//     retro and overhaul through scripts/go_door.py;
//   - story-check: a story deck's arc (render/story);
//   - look: a built page as its reader sees it, in Chromium (render/look);
//   - timeline: the Timeline of se.toml's repositories (render/timeline).
//
// Every lead takes `--se DIR`, SE's checkout, whose templates, host table, lock and module finder
// a build reads; without it, the working directory where it is one. obs, the renderer, is reached
// only through its door, se/components/render/obs.
package render

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kern/v4/cli"
	"kern/v4/index"

	"se/components/render/deck"
	"se/components/render/docs"
	"se/components/render/look"
	"se/components/render/obs"
	"se/components/render/report"
	"se/components/render/story"
	"se/components/render/timeline"
)

// Name is the component's name, which the wiring's instance names.
const Name = "render"

// lead is one command: its usage after `render`, its summary, its help, and its flags (`!` marks a
// required one, `?` an on-or-off one), its positional arguments' names, and the words it takes
// before its flags (its subcommand).
type lead struct {
	words      []string
	usage      string
	summary    string
	help       string
	flags      []string
	positional []string
}

var leads = []lead{
	{[]string{"docs"}, "[--source MANIFEST] [--destination HTML] [--document JSON] [--install-html]",
		"Build the documentation from docs.md with obs.",
		"Builds the manifest MANIFEST (default: docs.md of SE's checkout), its folder the vault, into the HTML file HTML outside the vault, and with --document also writes the obs Document it was built from; any obs warning fails the build. --install-html installs obs's adapter component obs-html with the components it requires, where one is missing, and stops.",
		[]string{"source", "destination", "document", "install-html?"}, nil},
	{[]string{"deck", "build"}, "FOLDER --destination HTML [--host {claude-app,claude-code,copilot,local}] [--state {open,closed}] [--answers ANSWERS]",
		"Build a folder of decision notes into one deck.",
		"Builds FOLDER's decision notes and their manifest into one standalone HTML deck with SE's answers bundle for HOST (default: the host this runs under), in STATE (default: closed with --answers, else open), and writes its obs Document beside it as <deck>.document.json; with ANSWERS it is their record.",
		[]string{"destination!", "host", "state", "answers"}, []string{"FOLDER"}},
	{[]string{"deck", "answers"}, "ANSWERS [--record FOLDER --destination HTML] [--state {open,closed}]",
		"Print what the answers ask the agent to act on.",
		"Prints, per decision, the verdict, the picked option, the comment and what the person changed; with --record also builds FOLDER again with the answers into HTML, the decision's record, closed unless --state says otherwise.",
		[]string{"record", "destination", "state"}, []string{"ANSWERS"}},
	{[]string{"research-report", "build"}, "--fields FILE --destination HTML [--host HOST]",
		"Fill the research-report template and build it into one deck.",
		"Fills templates/research-report.md from FILE, one JSON object of its fields, and builds it into the one HTML file HTML with the answers bundle for HOST.",
		[]string{"fields!", "destination!", "host"}, nil},
	{[]string{"run-deck"}, "--destination HTML [--host HOST] [--answers ANSWERS] < parts.json",
		"Build a retro's or an overhaul's deck from its run's parts.",
		"Reads the run's parts as one JSON object on stdin, `kind` (noun, document_type, anything_else), `title`, `subtitle`, `steps` and `decisions` (each a list of [heading, body]), fills templates/retro-deck.md and builds it into HTML with the answers bundle for HOST; with ANSWERS it is their record.",
		[]string{"destination!", "host", "answers"}, nil},
	{[]string{"finding-note"}, "< finding.json",
		"Write a judged finding's decision note.",
		"Reads `item` (finding, title, body, others), `problem`, `what` and `losses` as one JSON object on stdin and prints {\"body\": <the decision note>}; a finding without others is refused.",
		nil, nil},
	{[]string{"story-check"}, "MANIFEST",
		"Check a story deck's arc and its slides.",
		"Prints the story, its actor, its counts and its problems; exit code 0 whatever it finds, 2 where the manifest cannot be read.",
		nil, []string{"MANIFEST"}},
	{[]string{"look"}, "PAGE [--capabilities NAME,...] [--shots DIR]",
		"Look at a built page at phone and desktop width, light and dark.",
		"Opens PAGE in headless Chromium at each view, visits each chapter and prints one line per finding, then a summary; --shots DIR saves one screenshot per chapter and width. Exit code 0 no findings or no browser, 1 findings, 2 a setup error.",
		[]string{"capabilities", "shots"}, []string{"PAGE"}},
	{[]string{"timeline"}, "--destination HTML [--snapshot SNAPSHOT] [--save-snapshot SAVE_SNAPSHOT] [--config CONFIG]",
		"Build the Timeline from GitHub.",
		"Builds the Timeline: one obs table of the repositories of the work root (se.toml `[work] repositories`), newest first, read from GitHub's GraphQL API with GITHUB_TOKEN, or from --snapshot.",
		[]string{"destination!", "snapshot", "save-snapshot", "config"}, nil},
}

// call is one parsed command: its lead, its flags' values and its positional arguments.
type call struct {
	lead       lead
	values     map[string]string
	on         map[string]bool
	positional []string
	se         string
}

func (c call) value(name string) string { return c.values[name] }

func (l lead) name() string { return "render " + strings.Join(l.words, " ") }

// parse reads args, the words after `render`: the lead, then its flags and positional arguments
// in any order (`--flag value` or `--flag=value`), as argparse reads them.
func parse(args []string) (call, error) {
	var found *lead
	for i := range leads {
		l := &leads[i]
		if len(args) >= len(l.words) && strings.Join(args[:len(l.words)], " ") == strings.Join(l.words, " ") {
			found = l
		}
	}
	if found == nil {
		var names []string
		for _, l := range leads {
			names = append(names, strings.Join(l.words, " "))
		}
		return call{}, fmt.Errorf("render: the commands are %s; not %q", strings.Join(names, ", "), strings.Join(args, " "))
	}
	c := call{lead: *found, values: map[string]string{}, on: map[string]bool{}}
	takes := map[string]string{"se": "se"}
	for _, f := range found.flags {
		takes[strings.TrimRight(f, "!?")] = f
	}
	rest := args[len(found.words):]
	for i := 0; i < len(rest); i++ {
		word := rest[i]
		if !strings.HasPrefix(word, "--") || word == "--" {
			c.positional = append(c.positional, word)
			continue
		}
		name, value, inline := strings.Cut(word[2:], "=")
		spec, ok := takes[name]
		if !ok {
			return call{}, fmt.Errorf("%s: it takes no --%s; usage: %s %s", found.name(), name, found.name(), found.usage)
		}
		if strings.HasSuffix(spec, "?") {
			c.on[name] = true
			continue
		}
		if !inline {
			if i+1 >= len(rest) {
				return call{}, fmt.Errorf("%s: --%s expects one argument; usage: %s %s", found.name(), name, found.name(), found.usage)
			}
			i++
			value = rest[i]
		}
		c.values[name] = value
	}
	var missing []string
	for _, f := range found.flags {
		if strings.HasSuffix(f, "!") && c.values[strings.TrimSuffix(f, "!")] == "" {
			missing = append(missing, "--"+strings.TrimSuffix(f, "!"))
		}
	}
	if len(c.positional) < len(found.positional) {
		missing = append(missing, found.positional[len(c.positional):]...)
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return call{}, fmt.Errorf("%s: the following arguments are required: %s; usage: %s %s", found.name(), strings.Join(missing, ", "), found.name(), found.usage)
	}
	if len(c.positional) > len(found.positional) {
		return call{}, fmt.Errorf("%s: unexpected arguments %q; usage: %s %s", found.name(), c.positional[len(found.positional):], found.name(), found.usage)
	}
	return c, nil
}

// seCheckout is SE's checkout a call names, else the working directory where it is one.
func seCheckout(named string) (string, error) {
	dir := named
	if dir == "" {
		dir, _ = os.Getwd()
	}
	dir, _ = filepath.Abs(dir)
	if info, err := os.Stat(filepath.Join(dir, "scripts", "se_modules.py")); err != nil || info.IsDir() {
		if named != "" {
			return "", fmt.Errorf("render: --se %s is no SE checkout (it holds no scripts/se_modules.py)", named)
		}
		return "", fmt.Errorf("render: name SE's checkout with --se DIR: %s is none", dir)
	}
	return dir, nil
}

// home is the build machine's home folder, which a deck's quoted text writes as `~`.
func home() string { h, _ := os.UserHomeDir(); return h }

// Run runs one command of args, the words after `render`, reading stdin and printing on stdout and
// stderr: its exit code, 2 a usage or setup error.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c, err := parse(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	words := strings.Join(c.lead.words, " ")
	if words == "story-check" {
		return story.Main(c.positional[0], stdout, stderr)
	}
	if words == "look" {
		var declared []string
		for _, name := range strings.Split(c.value("capabilities"), ",") {
			if strings.TrimSpace(name) != "" {
				declared = append(declared, strings.TrimSpace(name))
			}
		}
		return look.Look(ctx, c.positional[0], declared, c.value("shots"), look.Chromium, stdout, stderr)
	}
	se, err := seCheckout(c.value("se"))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	door := obs.New(se, stderr)
	builder := &deck.Builder{SE: se, Door: door, Lookup: os.LookupEnv, Stdout: stdout, Stderr: stderr}
	switch words {
	case "docs":
		return runDocs(ctx, c, se, door, stdout, stderr)
	case "deck build":
		return builder.Build(ctx, deck.Options{Folder: c.positional[0], Destination: c.value("destination"), Answers: c.value("answers"),
			Host: c.value("host"), State: c.value("state"), Asks: true})
	case "deck answers":
		if (c.value("record") == "") != (c.value("destination") == "") {
			fmt.Fprintln(stderr, "render deck answers: --record and --destination go together")
			return 2
		}
		if c.value("state") != "" && c.value("record") == "" {
			fmt.Fprintln(stderr, "render deck answers: --state goes with --record")
			return 2
		}
		return builder.Answers(ctx, c.positional[0], c.value("record"), c.value("destination"), c.value("state"))
	case "timeline":
		config := c.value("config")
		if config == "" {
			config = filepath.Join(se, "se.toml")
		}
		return timeline.Main(ctx, timeline.Options{Destination: c.value("destination"), Snapshot: c.value("snapshot"),
			SaveSnapshot: c.value("save-snapshot"), Config: config}, door, os.Getenv, nil, time.Now(), stdout, stderr)
	}
	engine, err := report.NewEngine(se)
	if err != nil {
		fmt.Fprintf(stderr, "render: %v\n", err)
		return 2
	}
	switch words {
	case "research-report build":
		return engine.Research(ctx, builder, c.value("fields"), c.value("destination"), c.value("host"), home(), stdout)
	case "run-deck":
		return runDeck(ctx, c, engine, builder, stdin, stderr)
	}
	return findingNote(engine, stdin, stdout, stderr)
}

func runDocs(ctx context.Context, c call, se string, door *obs.Door, stdout, stderr io.Writer) int {
	if c.on["install-html"] {
		dir, err := door.Dir(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "render docs: %v\n", err)
			return 2
		}
		return door.InstallHTML(ctx, dir, func(line string) { fmt.Fprint(stdout, line) })
	}
	if c.value("destination") == "" {
		fmt.Fprintln(stderr, "render docs: --destination is required, unless --install-html")
		return 2
	}
	source := c.value("source")
	if source == "" {
		source = filepath.Join(se, docs.Manifest)
	}
	b := &docs.Builder{Door: door, Stdout: stdout, Stderr: stderr}
	return b.Build(ctx, docs.Options{Source: source, Destination: c.value("destination"), Document: c.value("document")})
}

// parts are a run's deck as run-deck reads it on stdin.
type parts struct {
	Kind      report.Kind `json:"kind"`
	Title     string      `json:"title"`
	Subtitle  string      `json:"subtitle"`
	Steps     [][2]string `json:"steps"`
	Decisions [][2]string `json:"decisions"`
}

func toParts(pairs [][2]string) []report.Part {
	var out []report.Part
	for _, p := range pairs {
		out = append(out, report.Part{Heading: p[0], Body: p[1]})
	}
	return out
}

func runDeck(ctx context.Context, c call, engine *report.Engine, b *deck.Builder, stdin io.Reader, stderr io.Writer) int {
	var p parts
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		fmt.Fprintf(stderr, "render run-deck: the parts on stdin are no JSON object of kind, title, subtitle, steps and decisions: %v\n", err)
		return 2
	}
	written, err := engine.Text(p.Kind, p.Title, p.Subtitle, toParts(p.Steps), toParts(p.Decisions))
	if err != nil {
		fmt.Fprintf(stderr, "render run-deck: %v\n", err)
		return 1
	}
	return engine.Build(ctx, b, p.Kind, written, c.value("destination"), c.value("host"), c.value("answers"), home())
}

func findingNote(engine *report.Engine, stdin io.Reader, stdout, stderr io.Writer) int {
	var request struct {
		Item    report.Finding `json:"item"`
		Problem string         `json:"problem"`
		What    string         `json:"what"`
		Losses  string         `json:"losses"`
	}
	if err := json.NewDecoder(stdin).Decode(&request); err != nil {
		fmt.Fprintf(stderr, "render finding-note: the request on stdin is no JSON object of item, problem, what and losses: %v\n", err)
		return 2
	}
	body, err := engine.FindingNote(request.Item, request.Problem, request.What, request.Losses)
	if err != nil {
		fmt.Fprintf(stderr, "render finding-note: %v\n", err)
		return 1
	}
	out, _ := json.Marshal(map[string]string{"body": body})
	fmt.Fprintf(stdout, "%s\n", out)
	return 0
}

// Verb is the command line's door to the component, `se render <lead>`.
var Verb = cli.Verb{
	Name: "render",
	Args: "{docs,deck build,deck answers,research-report build,run-deck,finding-note,story-check,look,timeline} [--se DIR] [flags]",
	Doc:  "SE's pages and decks: the documentation, decision decks and their answers, the retro's and the research report's decks, story checks, a page's look and the Timeline",
	Lead: true,
	Exit: "0 done, 1 refused, failed or found (look: findings), 2 a usage or setup error",
	Flags: func(fs *flag.FlagSet) {
		seen := map[string]bool{"se": true}
		fs.String("se", "", "SE's checkout, whose templates, host table, lock and module finder a build reads")
		for _, l := range leads {
			for _, f := range l.flags {
				name := strings.TrimRight(f, "!?")
				if seen[name] {
					continue
				}
				seen[name] = true
				if strings.HasSuffix(f, "?") {
					fs.Bool(name, false, "")
				} else {
					fs.String(name, "", "")
				}
			}
		}
	},
	Run: func(c *cli.Call) int {
		// The flags kern parsed before the first positional word, handed on with the rest: the
		// component reads flags and positional words in any order.
		var args, flags []string
		if c.Lead != "" {
			args = append(args, c.Lead)
		}
		args = append(args, c.Args()...)
		c.Flags.Visit(func(f *flag.Flag) {
			if getter, ok := f.Value.(flag.Getter); ok {
				if on, isBool := getter.Get().(bool); isBool {
					if on {
						flags = append(flags, "--"+f.Name)
					}
					return
				}
			}
			flags = append(flags, "--"+f.Name+"="+f.Value.String())
		})
		return Run(context.Background(), append(args, flags...), c.Stdin, c.Stdout, c.Stderr)
	},
}

// declaration is one lead's command as the core's catalog declares it.
func declaration(l lead) index.CommandDecl {
	return index.CommandDecl{Name: l.name(), Usage: l.name() + " " + l.usage, Summary: l.summary, Group: "Render", Class: index.Batch, Help: l.help}
}

// Component is the component a binary carries: each lead a command of the core, which runs the
// same call the verb runs.
var Component = index.Declare(Name, "The pages and decks SE renders, in Go: the documentation, decision decks and their answers, the retro's and the research report's decks, story checks, a page's look and the Timeline.",
	commands()...)

func commands() []index.Part {
	parts := []index.Part{index.IO()}
	for _, l := range leads {
		l := l
		parts = append(parts, index.Command(declaration(l), func(_ struct{}, args []string) (index.Result, error) {
			var out, errs strings.Builder
			code := Run(context.Background(), append(append([]string{}, l.words...), args...), strings.NewReader(""), &out, &errs)
			if code != 0 {
				return index.Result{Text: out.String()}, fmt.Errorf("%s", strings.TrimSpace(errs.String()))
			}
			return index.Result{Text: out.String() + errs.String()}, nil
		}))
	}
	return parts
}

func init() { index.Register(Component) }
