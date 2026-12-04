package checks

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"kern/v4/cli"
)

// root is the checkout a verb checks: its flag, else the folder it runs in, made absolute.
func root(dir string) string {
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// HygieneVerb is `se hygiene`, the hygiene of SE's own checkout (hygiene.go).
var HygieneVerb = cli.Verb{
	Name: "hygiene",
	Args: "[--repo DIR] [--se DIR] [--check NAME]...",
	Doc:  "SE's own checkout's hygiene: the checks of the repository, not of its code, through git's door; exit code 0 passed, 1 findings, 2 a check could not run",
	Flags: func(fs *flag.FlagSet) {
		fs.String("repo", "", "the checkout checked (default: here)")
		fs.String("se", "", "SE's checkout, whose scripts run the checks SE's Python owns (default: the checkout checked)")
		fs.Var(&names{}, "check", "run only this check; repeated")
	},
	Run: func(c *cli.Call) int {
		h := &Hygiene{Root: root(c.String("repo")), Run: Program}
		h.SE = h.Root
		if se := c.String("se"); se != "" {
			h.SE = root(se)
		}
		return Report(context.Background(), h, c.Flags.Lookup("check").Value.(*names).list, c.Stdout)
	},
}

// Report runs the checks named (all where none is) on h's checkout and prints each finding, and
// each warning a check prints while it runs where h names no Warn: exit code 0 passed, 1 findings,
// 2 a check could not run.
func Report(ctx context.Context, h *Hygiene, only []string, out interface{ Write([]byte) (int, error) }) int {
	print := func(format string, args ...any) { fmt.Fprintf(out, format+"\n", args...) }
	if h.Warn == nil {
		h.Warn = func(line string) { print("hygiene: %s", line) }
	}
	results, err := h.RunChecks(ctx, only...)
	if err != nil {
		print("hygiene: could not run: %v", err)
		return 2
	}
	ran := map[string]bool{}
	for _, result := range results {
		ran[result.Name] = true
	}
	if skipped := h.HomeSkip(); skipped != "" && ran["neutral-home"] {
		print("hygiene: neutral-home: skipped: %s", skipped)
	}
	if skipped := h.DoorsSkip(); skipped != "" && ran["doors"] {
		print("hygiene: doors: skipped: %s", skipped)
	}
	// The levels are SE's own migrations, so only SE's own checkout can have left one behind.
	behind := map[string]string{}
	if filepath.Clean(h.Root) == filepath.Clean(h.se()) {
		behind = WarnLeftBehind(results, Levels)
	}
	var failed []string
	refused, warned := 0, 0
	for _, result := range results {
		level := Levels[result.Name]
		if result.Name == "large" || result.Name == "long-files" || result.Name == "skill-lines" || result.Name == "rule-of-five" {
			for _, finding := range result.Findings {
				print("hygiene: %s: recorded budget advice: %s; not refused (rule tst-003)", result.Name, finding)
			}
			continue
		}
		for _, finding := range result.Findings {
			prefix := ""
			if level == levelWarn {
				prefix = "warning: "
			}
			print("hygiene: %s: %s%s", result.Name, prefix, finding)
		}
		if refusal, ok := behind[result.Name]; ok {
			print("hygiene: %s: %s", result.Name, refusal)
			failed = append(failed, result.Name)
			refused++
			continue
		}
		if len(result.Findings) == 0 {
			continue
		}
		if level == levelWarn {
			warned += len(result.Findings)
		} else {
			failed = append(failed, result.Name)
			refused += len(result.Findings)
		}
	}
	if len(failed) > 0 {
		print("hygiene: refused by %s (%d finding(s)) in %s", strings.Join(failed, ", "), refused, h.Root)
		return 1
	}
	warnings := ""
	if warned > 0 {
		warnings = fmt.Sprintf(", %d warning(s)", warned)
	}
	print("hygiene: passed (%d checks%s) in %s", len(results), warnings, h.Root)
	return 0
}

// DoorsVerb is `se doors`, every reach outside a declared door (doors.go).
var DoorsVerb = cli.Verb{
	Name: "doors",
	Args: "[--root DIR] [--doors DIR] [--se DIR] [--list] [--json]",
	Doc:  "every reach outside a declared door, refused at its door's level; exit code 0 passed, 1 refused, 2 a declaration cannot be read",
	Flags: func(fs *flag.FlagSet) {
		fs.String("root", "", "the checkout to scan (default: here)")
		fs.String("doors", "", "the declarations' folder (default: the checkout's scripts/doors)")
		fs.String("se", "", "SE's checkout, whose Python parser reads the Python files (default: the checkout scanned)")
		fs.Bool("list", false, "also name each reach of a door at level warn")
		fs.Bool("json", false, "print each door with its level, contract tests and reaches as JSON")
	},
	Run: func(c *cli.Call) int {
		checkout := root(c.String("root"))
		se := checkout
		if c.String("se") != "" {
			se = root(c.String("se"))
		}
		folder := c.String("doors")
		if folder == "" {
			folder = filepath.Join(checkout, "scripts", "doors")
		}
		return Doors(context.Background(), Program, se, checkout, folder, c.Bool("list"), c.Bool("json"), c.Stdout, c.Stderr)
	},
}

// Doors runs the doors check of checkout by the declarations in folder and prints its report.
func Doors(ctx context.Context, run Run, se, checkout, folder string, listed, asJSON bool, out, errs interface{ Write([]byte) (int, error) }) int {
	declarations, err := LoadDeclarations(folder)
	if err != nil {
		fmt.Fprintf(errs, "doors: %v\n", err)
		return 2
	}
	source, err := ReadSource(ctx, run, se, checkout)
	if err != nil {
		fmt.Fprintf(errs, "doors: %v\n", err)
		return 2
	}
	if asJSON {
		data, _ := json.Marshal(Rows(Scan(source, declarations)))
		fmt.Fprintln(out, string(data))
		return 0
	}
	lines, refused := CheckDoors(source, declarations, listed)
	for _, line := range lines {
		fmt.Fprintln(out, "doors: "+line)
	}
	if len(refused) > 0 {
		fmt.Fprintf(out, "doors: refused (%d finding(s)) in %s\n", len(refused), checkout)
		return 1
	}
	fmt.Fprintf(out, "doors: passed (%d doors) in %s\n", len(declarations), checkout)
	return 0
}

// LongFilesVerb is `se long-files`, each tracked text file over the bound with its line count and
// the reason se.toml `[long_files]` states for it ("" for none), as JSON: the long-files check's
// facts, which scripts/overhaul.py reads.
var LongFilesVerb = cli.Verb{
	Name: "long-files",
	Args: "[--repo DIR] [--limit N]",
	Doc:  "each tracked text file over the line bound with its line count and its se.toml [long_files] reason, as JSON",
	Flags: func(fs *flag.FlagSet) {
		fs.String("repo", "", "the checkout (default: here)")
		fs.Int("limit", LongLines, "the bound in lines")
	},
	Run: func(c *cli.Call) int {
		h := &Hygiene{Root: root(c.String("repo"))}
		long, err := h.LongFiles(c.Int("limit"))
		var reasons map[string]string
		if err == nil {
			reasons, err = h.LongReasons()
		}
		if err != nil {
			var could *CouldNotRun
			if errors.As(err, &could) {
				fmt.Fprintln(c.Stderr, "long-files: "+could.Why)
			} else {
				fmt.Fprintln(c.Stderr, "long-files: "+err.Error())
			}
			return 1
		}
		type file struct {
			Lines  int    `json:"lines"`
			Reason string `json:"reason"`
		}
		files := map[string]file{}
		for name, lines := range long {
			files[name] = file{lines, longReason(name, reasons)}
		}
		data, _ := json.Marshal(map[string]any{"limit": c.Int("limit"), "files": files})
		fmt.Fprintln(c.Stdout, string(data))
		return 0
	},
}

// names is a repeated flag's values.
type names struct{ list []string }

func (n *names) String() string     { return strings.Join(n.list, ",") }
func (n *names) Set(v string) error { n.list = append(n.list, v); return nil }
func (n *names) Get() any           { return n.list }
