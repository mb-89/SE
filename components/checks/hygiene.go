package checks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"kern/v4/git"
	publiccheck "se/components/public-check"
)

// SE's own checkout's hygiene, `se hygiene`: the checks of the repository, not of its code
// (AGENTS.md "Tests"). They read the checkout through kern's git door, so they are a check of the
// tree (se.toml `[tests.checks.hygiene]`, run before the suite wherever it runs), not tests; their
// logic is tested on fixtures (parity_test.go, hygiene_test.go), and each check lives with its kind
// (tree.go, code.go, registries.go). `se hygiene [--repo DIR] [--se DIR]` runs them all: exit code
// 0 passed, 1 findings, each named with its check, 2 a check could not run.
//
//   - binary: no tracked binary file (a NUL byte in its first BinaryPeek bytes, git's own test)
//     outside BinaryAllowed;
//   - large: no tracked file over MaxBytes outside LargeAllowed and LargeReports;
//   - marker: no marker of unfinished work in `scripts/` or `tests/` that names no issue;
//   - git-door: git runs only through its door (rule book des-004): `scripts/git_door.py` runs every
//     git command and `tests/fake_git.py` is its fake; a git subprocess anywhere else in scripts,
//     tests and the components fails, beyond GitAllowed (kern's Go door is held in kern's own
//     repository);
//   - references: the agents, the skills (the rule book among them), README.md and AGENTS.md name
//     no missing file and no undefined subcommand (`scripts/references.py check`);
//   - public: the checkout passes its public check (pub-001), with its history: SE's own line
//     (components/public-check, `se public-check --own-line`), run in this process;
//   - neutral-home: no tracked text file names the owner of the checkout's origin, nor its
//     `<owner>/<repository>`, which kern's home reads from origin (AGENTS.md "Neutral home"),
//     outside HomeAllowed; a workflow or action (`.github/workflows/`, `.github/actions/`, at any
//     depth) is checked even inside an allowed folder; a checkout whose home cannot be known skips
//     it, naming why;
//   - generated: every file a program writes is marked and declared in `generated.yaml`, and each
//     generator's fresh run reproduces it (`scripts/generated.py check`, the guidance note
//     generated-files-are-marked); the commit hook runs it without the fresh runs;
//   - sections: every tracked text file's `<page>.md "<section>"` and `README "<section>"` name a
//     section of that page (`scripts/references.py sections`, which owns the files it skips);
//   - readme: README.md is one page with its one command first (`scripts/readme.py check`);
//   - long-files: every tracked text file over LongLines lines states why it needs more, in se.toml
//     `[long_files]` (its path or a glob, then the reason; rule book des-007); a generated file is
//     left out, as its source carries the reason. It has no baseline, and an entry naming no such
//     file is refused;
//   - skill-lines: no skill, agent or guidance note (SkillFiles) holds more than SkillLines lines of
//     body, its front matter left out (rule book doc-007);
//   - doors: every reach outside a door the checkout declares (its `scripts/doors/*.toml`) is
//     refused at its door's level (doors.go, `se doors`); a door at `warn` prints one warning line
//     and passes; a checkout that declares none skips it, naming why;
//   - code: no block of six lines or more written twice in the code, `scripts/*.py` and the Go
//     files, and no definition there that nothing reaches (CodeCheck: `se overhaul check`,
//     components/overhaul, which owns what each is and the level of each);
//   - rule-of-five: each surface a person sees holds at most five visible files and five visible
//     folders (rule book doc-006, `scripts/rule_of_five.py check`);
//   - template-engine: an import of a Python template engine (`templates`, `se_templates`, the
//     deprecated forwards to `se templates`), or a load of one by name (TemplateLoaders), in
//     scripts, tests and the components, the forwards' own files included, is a finding, from the
//     first: the Go engine is the only one (work issue go-template-engine-only);
//   - spot: every known fact or decision is computed in one place (rule book gen-002): a call that
//     computes a fact of KnownFacts outside its owner function, in scripts, is a finding naming the
//     owner to call instead, at the fact's level; a fact whose owner function is gone is refused;
//   - fixed-count: a comparison of `len(<registry>)`, an UPPER_CASE name, with a whole-number
//     literal in scripts and tests is a finding (rule book tst-005);
//   - ports: every Go package of the components (a folder under `components/` holding Go, the
//     module's root aside) is declared in Ports with the Python originals its port retires; a
//     package declared nowhere, a declaration of no such package, and one that names no original
//     without saying why are findings;
//   - originals: each Python original Ports names that still stands (its file, or its function or
//     class at the top of that file) is a finding, at OriginalsLevel;
//   - enums: every enum under `templates/enums/` holds its notes in their templates' shape, and
//     every front matter field named like an enum holds one of its entries (`scripts/enums.py check`);
//   - run-form: every tracked text file that tells how to run one of SE's scripts by its path, SE's
//     root or a path computed in code before `/scripts/`, names the run form that runs it in SE's own
//     environment, `uv run --no-project python` (scripts/se_script.py RUN): `uv run python` before
//     such a path (runForm) syncs the project of the working directory and writes its `uv.lock` and
//     `.venv` into that checkout. A script's own entry line and a path relative to SE's root
//     (`scripts/`, `tests/`), which runs in SE's own checkout, are not one; RunFormSkipped leaves out
//     the records that keep the commands as a run gave them. It has no baseline;
//   - scripts: every tracked entry directly under `scripts/` has its row in Inventory, whose last
//     column starts with one of Fates; an entry without a row, a row of no tracked entry and a row of
//     no fate are findings; a checkout without the inventory skips it;
//   - scripts-standing: each tracked script whose fate is one of StandingFates still stands, at
//     ScriptsStandingLevel;
//   - windows-parity: no mistake that passes on Linux and fails on Windows (windows.go, `se
//     windows-parity`): the LF line-endings rule of `.gitattributes`, C-style escapes and stray `$`
//     in PowerShell strings, and test paths joined by text or stripped of CR.
//
// A check at the level "warn" (Levels) prints its findings as warnings and passes; on SE's own
// checkout (Root is SE) one that finds nothing is refused, naming the step to "error" (WarnLeftBehind,
// rule book tst-007), as a warning level is a day-one path, never a resting place. An allow list's
// entry that no longer names such a file is refused, so the lists stay true. A check that SE's
// Python still owns runs as its script's command line: its refusals are its findings, its warning
// lines are printed and pass, and an exit code beyond 1 is a check that could not run.

// MaxBytes is the most bytes a tracked file holds outside LargeAllowed.
const MaxBytes = 200_000

// LongLines is the most lines a tracked text file holds without a stated reason in se.toml's
// LongTable.
const (
	LongLines = 1_000
	LongTable = "long_files"
)

// SkillLines is the most lines of body a skill, an agent or a guidance note holds.
const SkillLines = 500

// SkillFiles are the files skill-lines reads.
var SkillFiles = []string{"src/skills/*/SKILL.md", "src/agents/*.md", "guidance/*.md"}

// BinaryAllowed are the tracked binary files, each with why it is tracked.
var BinaryAllowed = map[string]string{}

// LargeAllowed are the tracked files over MaxBytes, each with why it is tracked.
var LargeAllowed = map[string]string{
	"scripts/work_tickets.py":                                   "the work model's one command; its split is a package of its own",
	"tests/test_work_ticket_issues.py":                          "the issue tests of work_tickets.py, which follow its size",
	"components/delegation/testdata/python-answers/filing.json": "the Python original's answers to the filing commands, recorded once before it went: every open-issue list a filing reads carries each filed body with its template inputs, each value kept once",
}

// LargeReports are dated reports that only list what one run found, kept whole however large (the
// owner's decision, 2026-11-24).
var LargeReports = []string{"docs/retro-*.md"}

// BinaryPeek is how many bytes git reads to tell a binary file.
const BinaryPeek = 8000

// The markers are spelled in two halves, so this file does not break its own rule.
var (
	marker    = regexp.MustCompile(`\b(?:` + "TO" + "DO" + "|" + "FIX" + "ME" + `)\b`)
	issueRef  = regexp.MustCompile(`#\d+|/issues/\d+`)
	markedDir = []string{"scripts/", "tests/"}
)

// GitDoor are git's door and its fake, the files the git-door check reads no git in.
var GitDoor = []string{"scripts/git_door.py", "tests/fake_git.py"}

var goGit = regexp.MustCompile(`exec\.Command(?:Context)?\((?:\w+, )?"git"`)

// GitAllowed are git subprocesses outside the door, each with how many its file holds and why it
// may: none is left. The list may only shrink.
var GitAllowed = map[string]Allowance{}

// Allowance is how many git subprocesses an allowed file holds, and why.
type Allowance struct {
	Count int
	Why   string
}

// HomeAllowed are tracked paths (a folder ends in `/`) that may name the home's owner, each with
// why: none is left. An entry that names no such file is refused.
var HomeAllowed = map[string]string{}

var workflows = regexp.MustCompile(`(?:^|/)\.github/(?:workflows|actions)/`)

// TemplateModules are the Python template engine's modules, now deprecated forwards; and
// TemplateLoaders the calls that load a sibling script by its name, as an import does.
var (
	TemplateModules = []string{"templates", "se_templates"}
	TemplateLoaders = []string{"sibling", "_sibling", "_load", "import_module"}
)

// The levels of the checks that warn while their findings go; the landing that removes the last
// finding sets "error".
const (
	OriginalsLevel       = levelWarn
	ScriptsStandingLevel = levelWarn
)

// Levels are the checks whose level is not "error".
var Levels = map[string]string{"originals": OriginalsLevel,
	"scripts-standing": ScriptsStandingLevel}

// Ports is the registry of the Go packages and the Python originals each retires.
const Ports = "components/ports.toml"

// Inventory is the scripts' inventory, its section InventorySection.
const (
	Inventory        = "docs/scripts-become-components.md"
	InventorySection = "The inventory"
)

// Fates are a script's fates; StandingFates those still work.
var (
	Fates         = []string{"Go", "Python", "ad hoc", "door", "launcher", "data"}
	StandingFates = map[string]bool{"Go": true, "Python": true, "ad hoc": true}
	inventoryRow  = regexp.MustCompile("^\\|\\s*`(scripts/[^`]+)`\\s*\\|(?:[^|]*\\|)*\\s*([^|]*?)\\s*\\|\\s*$")
)

// Fact is a fact or decision computed in one place (rule book gen-002): Owner is
// `<path>:<function>`, Computes the calls that compute it (`<module>.<function>`, a module read
// through `sibling("<module>")` counting as `<module>`), and Level "warn" while a second
// computation still stands, else "error".
type KnownFact struct {
	Owner    string
	Computes []string
	Level    string
	What     string
}

// KnownFacts are the known facts, by name. A fact joins at "warn" where a second computation
// stands, and its landing that removes the last sets "error".
var KnownFacts = map[string]KnownFact{
	"acceptance": {"scripts/work_tickets.py:acceptance", []string{"verdicts.refusal"}, levelError,
		`whether a tree is acceptable on the integration branch (work model "One acceptance")`},
}

var registryName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// Hygiene is one run over a checkout: Root the checkout, SE the checkout whose scripts run the
// checks SE's Python owns, Run how they start, and Facts the KnownFacts it holds.
type Hygiene struct {
	Root, SE string
	Run      Run
	Facts    map[string]KnownFact
	// PublicCheck runs the public check its check `public` reads, the Go component's own Main where
	// nil; a test stands in for it, as it does for the scripts Run starts.
	PublicCheck func(o *publiccheck.Options, out io.Writer) int
	// Warn receives each warning line a check prints while it runs, as `<check>: <line>`.
	Warn func(string)
	// Code runs the check `code`; nil runs CodeCheck.
	Code func(ctx context.Context, root string) (lines, refused []string, err error)

	ctx     context.Context
	tracked []string
	source  *Source
}

// CouldNotRun is a check that could not run, naming why.
type CouldNotRun struct{ Why string }

func (e *CouldNotRun) Error() string { return e.Why }

func couldNot(format string, args ...any) error { return &CouldNotRun{fmt.Sprintf(format, args...)} }

// Check is one check: its name and what it finds.
type Check struct {
	Name string
	Find func(h *Hygiene) ([]string, error)
}

// Checks are the checks by name, in the order the package's documentation names them: the one
// registry a count of them is read from (rule book tst-005).
var Checks = []Check{
	{"binary", func(h *Hygiene) ([]string, error) { return h.binary(BinaryAllowed) }},
	{"large", func(h *Hygiene) ([]string, error) { return h.large(LargeAllowed, MaxBytes) }},
	{"marker", (*Hygiene).markers},
	{"git-door", func(h *Hygiene) ([]string, error) { return h.gitDoor(GitAllowed) }},
	{"references", func(h *Hygiene) ([]string, error) {
		return h.script("references", "references.py", "check", "--root", h.Root)
	}},
	{"public", (*Hygiene).public},
	{"neutral-home", func(h *Hygiene) ([]string, error) { return h.neutralHome(HomeAllowed) }},
	{"generated", func(h *Hygiene) ([]string, error) {
		return h.script("generated", "generated.py", "--root", h.Root, "check")
	}},
	{"sections", func(h *Hygiene) ([]string, error) {
		return h.script("sections", "references.py", "sections", "--root", h.Root)
	}},
	{"readme", (*Hygiene).readme},
	{"long-files", func(h *Hygiene) ([]string, error) { return h.longFiles(LongLines) }},
	{"skill-lines", func(h *Hygiene) ([]string, error) { return h.skillLines(SkillLines) }},
	{"doors", (*Hygiene).doors},
	{"code", (*Hygiene).code},
	{"rule-of-five", func(h *Hygiene) ([]string, error) {
		return h.scriptWarning("rule-of-five", true, "rule_of_five.py", "check", "--root", h.Root)
	}},
	{"template-engine", (*Hygiene).templateEngine},
	{"spot", (*Hygiene).spot},
	{"fixed-count", (*Hygiene).fixedCount},
	{"ports", (*Hygiene).ports},
	{"originals", (*Hygiene).originals},
	{"scripts", (*Hygiene).scripts},
	{"scripts-standing", (*Hygiene).scriptsStanding},
	{"enums", func(h *Hygiene) ([]string, error) { return h.script("enums", "enums.py", "--root", h.Root, "check") }},
	{"run-form", func(h *Hygiene) ([]string, error) { return h.RunForm(RunFormSkipped) }},
	{"windows-parity", (*Hygiene).windowsParity},
}

// CodeCheck is the code check of a checkout, the overhaul's (components/overhaul CodeCheck):
// every line it prints, and those of them that refuse. The overhaul reads this package's facts (the
// long files, the doors), so this package cannot import it: the binary that links both sets it
// (components/cmd/se).
var CodeCheck func(ctx context.Context, root string) (lines, refused []string, err error)

// code is the check `code`: CodeCheck's refusals are its findings, and each line it prints that
// does not refuse, a class at the level warn, is a warning.
func (h *Hygiene) code() ([]string, error) {
	run := h.Code
	if run == nil {
		run = CodeCheck
	}
	if run == nil {
		return nil, couldNot("code: no code check is linked into this binary (checks.CodeCheck)")
	}
	lines, refused, err := run(h.context(), h.Root)
	if err != nil {
		return nil, couldNot("code: %v", err)
	}
	next := 0
	for _, line := range lines {
		if next < len(refused) && line == refused[next] {
			next++
			continue
		}
		h.Warn("code: " + line)
	}
	return refused, nil
}

// Result is one check's findings.
type Result struct {
	Name     string
	Findings []string
}

// Run runs each check on the checkout, in Checks' order, those named only where names are given.
func (h *Hygiene) RunChecks(ctx context.Context, names ...string) ([]Result, error) {
	h.ctx = ctx
	if h.Facts == nil {
		h.Facts = KnownFacts
	}
	if h.Warn == nil {
		h.Warn = func(string) {}
	}
	var results []Result
	for _, check := range Checks {
		if len(names) > 0 && !contains(names, check.Name) {
			continue
		}
		found, err := check.Find(h)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{check.Name, found})
	}
	return results, nil
}

// Tracked is the files git tracks in the checkout that exist in its working tree.
func (h *Hygiene) Tracked() ([]string, error) {
	if h.tracked != nil {
		return h.tracked, nil
	}
	out, err := git.Run(h.context(), h.Root, "ls-files", "-z")
	if err != nil {
		return nil, couldNot("git ls-files in %s: %v", h.Root, err)
	}
	h.tracked = []string{}
	for _, name := range strings.Split(out, "\x00") {
		if name == "" {
			continue
		}
		if info, err := os.Stat(h.file(name)); err == nil && info.Mode().IsRegular() {
			h.tracked = append(h.tracked, name)
		}
	}
	return h.tracked, nil
}

func (h *Hygiene) context() context.Context {
	if h.ctx == nil {
		return context.Background()
	}
	return h.ctx
}

func (h *Hygiene) file(name string) string { return filepath.Join(h.Root, filepath.FromSlash(name)) }

func isBinary(data []byte) bool {
	peek := data
	if len(peek) > BinaryPeek {
		peek = peek[:BinaryPeek]
	}
	return bytes.IndexByte(peek, 0) >= 0
}

// Source is the checkout's ground with the Python files' facts, read once per run.
func (h *Hygiene) Source() (*Source, error) {
	if h.source != nil {
		return h.source, nil
	}
	source, err := ReadSource(h.context(), h.run(), h.se(), h.Root)
	if err != nil {
		return nil, couldNot("%v", err)
	}
	h.source = &source
	return h.source, nil
}

func (h *Hygiene) run() Run {
	if h.Run == nil {
		return Program
	}
	return h.Run
}

func (h *Hygiene) se() string {
	if h.SE == "" {
		return h.Root
	}
	return h.SE
}

// scriptSummary is the count line a Python check closes its refusal with, no finding of its own.
var scriptSummary = regexp.MustCompile(`^\d+ finding\(s\) in `)

// script runs one of SE's Python checks as its command line: its refusal lines (exit code 1),
// each without the script's own name before it, are the findings; any other exit code but 0 could
// not run.
func (h *Hygiene) script(check, script string, args ...string) ([]string, error) {
	return h.scriptWarning(check, false, script, args...)
}

// scriptWarning is script, the lines it prints on a pass, its warnings, printed where warns.
func (h *Hygiene) scriptWarning(check string, warns bool, script string, args ...string) ([]string, error) {
	out, errs, code, err := h.run()(h.context(), h.se(), Python(h.se(), script, args...), "")
	if err != nil {
		return nil, couldNot("%s: %s does not start: %v", check, script, err)
	}
	var said []string
	for _, line := range splitLines(out + errs) {
		line = strings.TrimPrefix(line, script+": ")
		if strings.TrimSpace(line) != "" && !scriptSummary.MatchString(line) {
			said = append(said, line)
		}
	}
	switch code {
	case 0:
		for _, line := range said {
			if warns && !strings.HasPrefix(line, "passed") && !strings.Contains(line, ": passed") {
				h.Warn(check + ": " + line)
			}
		}
		return nil, nil
	case 1:
		if len(said) == 0 {
			said = []string{script + " exited with 1"}
		}
		return said, nil
	}
	return nil, couldNot("%s: %s exited with %d: %s", check, script, code, strings.Join(said, "; "))
}

// public is the checkout's public check over SE's own line, the Go component's: its hit lines and
// summary where it refuses, a check that could not run where it cannot.
func (h *Hygiene) public() ([]string, error) {
	check := h.PublicCheck
	if check == nil {
		check = publiccheck.Main
	}
	var out bytes.Buffer
	code := check(&publiccheck.Options{Repo: h.Root, SE: h.se(), OwnLine: true}, &out)
	var said []string
	for _, line := range splitLines(out.String()) {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "public-check: warning:") &&
			!strings.HasPrefix(line, "public-check: passed") {
			said = append(said, line)
		}
	}
	switch code {
	case 0:
		return nil, nil
	case 1:
		return said, nil
	}
	return nil, couldNot("public: se public-check exited with %d: %s", code, strings.Join(said, "; "))
}

// WarnLeftBehind is each check at the level "warn" in levels that found nothing, with its refusal:
// a warning level is the rule's day-one path while the cases are fixed, never a resting place (rule
// book tst-007), so once none is left the step to "error" is due and named.
func WarnLeftBehind(results []Result, levels map[string]string) map[string]string {
	found := map[string]int{}
	ran := map[string]bool{}
	for _, result := range results {
		found[result.Name], ran[result.Name] = len(result.Findings), true
	}
	behind := map[string]string{}
	for name, level := range levels {
		if level == levelWarn && ran[name] && found[name] == 0 {
			behind[name] = `no finding left at level warn: set its level to "error" in Levels (components/checks/hygiene.go; rule book tst-007)`
		}
	}
	return behind
}
