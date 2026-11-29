package checks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	toml "github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"

	"kern/v4/git"
	"kern/v4/home"
)

// SE's own checkout's hygiene, `se hygiene`: the checks of the repository, not of its code
// (AGENTS.md "Tests"). They read the checkout through kern's git door, so they are a check of the
// tree (se.toml `[tests.checks.hygiene]`, run before the suite wherever it runs), not tests; their
// logic is tested on fixtures (hygiene_test.go). `se hygiene [--repo DIR] [--se DIR]` runs them all:
// exit code 0 passed, 1 findings, each named with its check, 2 a check could not run.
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
//     (`scripts/public_check.py --own-line`);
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
//   - code: no block of six lines or more written twice in `scripts/` and no definition there that
//     nothing reaches (`scripts/overhaul.py check`, which owns what each is);
//   - rule-of-five: each surface a person sees holds at most five visible files and five visible
//     folders (rule book doc-006, `scripts/rule_of_five.py check`);
//   - template-engine: an import of the Python template engine (`templates`, `se_templates`), or a
//     load of it by name (TemplateLoaders), in scripts, tests and the components, outside the
//     engine's own files, is a finding, at TemplateEngineLevel;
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
//   - scripts: every tracked entry directly under `scripts/` has its row in Inventory, whose last
//     column starts with one of Fates; an entry without a row, a row of no tracked entry and a row of
//     no fate are findings; a checkout without the inventory skips it;
//   - scripts-standing: each tracked script whose fate is one of StandingFates still stands, at
//     ScriptsStandingLevel.
//
// A check at the level "warn" (Levels) prints its findings as warnings and passes. An allow list's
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
	"scripts/templates.py":             "the template engine, its two source forms one code path; its split is a package of its own",
	"scripts/work_tickets.py":          "the work model's one command; its split is a package of its own",
	"tests/test_work_ticket_issues.py": "the issue tests of work_tickets.py, which follow its size",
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

// TemplateEngine are the Python template engine's own files; TemplateModules its modules; and
// TemplateLoaders the calls that load a sibling script by its name, as an import does.
var (
	TemplateEngine  = []string{"scripts/templates.py", "scripts/se_templates.py"}
	TemplateModules = []string{"templates", "se_templates"}
	TemplateLoaders = []string{"sibling", "_sibling", "_load", "import_module"}
)

// The levels of the checks that warn while their findings go; the landing that removes the last
// finding sets "error".
const (
	TemplateEngineLevel  = levelWarn
	OriginalsLevel       = levelWarn
	ScriptsStandingLevel = levelWarn
)

// Levels are the checks whose level is not "error".
var Levels = map[string]string{"template-engine": TemplateEngineLevel, "originals": OriginalsLevel,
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
	// Warn receives each warning line a check prints while it runs, as `<check>: <line>`.
	Warn func(string)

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
	{"public", func(h *Hygiene) ([]string, error) {
		return h.script("public", "public_check.py", "--repo", h.Root, "--own-line")
	}},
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
	{"code", func(h *Hygiene) ([]string, error) {
		return h.scriptWarning("code", true, "overhaul.py", "check", "--repo", h.Root)
	}},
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

func (h *Hygiene) binary(allowed map[string]string) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	binaries := map[string]bool{}
	for _, name := range files {
		data, err := os.ReadFile(h.file(name))
		if err == nil && isBinary(data) {
			binaries[name] = true
		}
	}
	var found []string
	for _, name := range sortedKeys(binaries) {
		if _, ok := allowed[name]; !ok {
			found = append(found, name+": a tracked binary file; git rm --cached it and ignore it, or allow it with a reason")
		}
	}
	for _, name := range sortedKeys(allowed) {
		if !binaries[name] {
			found = append(found, name+": allowed as binary but no tracked binary file; remove the entry")
		}
	}
	return found, nil
}

// fnmatch is Python's fnmatch.fnmatchcase: `*` matches across `/` too.
func fnmatch(pattern, name string) bool {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		case '[':
			end := strings.IndexByte(pattern[i+1:], ']')
			if end < 0 {
				b.WriteString(`\[`)
				continue
			}
			class := pattern[i+1 : i+1+end]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i += end + 1
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	return err == nil && re.MatchString(name)
}

func anyMatch(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if fnmatch(pattern, name) {
			return true
		}
	}
	return false
}

func (h *Hygiene) large(allowed map[string]string, limit int64) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	sizes, large := map[string]int64{}, map[string]bool{}
	for _, name := range files {
		if anyMatch(LargeReports, name) {
			continue
		}
		if info, err := os.Stat(h.file(name)); err == nil {
			sizes[name] = info.Size()
			if info.Size() > limit {
				large[name] = true
			}
		}
	}
	var found []string
	for _, name := range sortedKeys(large) {
		if _, ok := allowed[name]; !ok {
			found = append(found, fmt.Sprintf("%s: %d bytes, over %d; git rm --cached it and ignore it, split it, or allow it with a reason", name, sizes[name], limit))
		}
	}
	for _, name := range sortedKeys(allowed) {
		if !large[name] {
			found = append(found, fmt.Sprintf("%s: allowed as large but no tracked file over %d bytes; remove the entry", name, limit))
		}
	}
	return found, nil
}

func hasPrefix(name string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// text is a tracked file's text as Python reads it with errors replaced; ok is false for a binary
// file or one that cannot be read.
func (h *Hygiene) text(name string) (string, bool) {
	data, err := os.ReadFile(h.file(name))
	if err != nil || isBinary(data) {
		return "", false
	}
	return strings.ToValidUTF8(string(data), "�"), true
}

func (h *Hygiene) markers() ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range files {
		if !hasPrefix(name, markedDir) {
			continue
		}
		text, ok := h.text(name)
		if !ok {
			continue
		}
		for i, line := range splitLines(text) {
			if marker.MatchString(line) && !issueRef.MatchString(line) {
				found = append(found, fmt.Sprintf("%s:%d: names no issue; write the issue that owns it, #<n>", name, i+1))
			}
		}
	}
	return found, nil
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

// GitLines are the lines of the file name that start a git subprocess: a command list that starts
// with "git" (not one announced with `reading`), a command string that does, or Go's exec.Command
// of "git".
func GitLines(source *Source, name string) []int {
	var lines []int
	if strings.HasSuffix(name, ".go") {
		for i, line := range splitLines(source.Texts[name]) {
			if goGit.MatchString(line) {
				lines = append(lines, i+1)
			}
		}
		return lines
	}
	for _, f := range source.Facts[name] {
		if (f.Kind == "head" && f.Value == "git") || (f.Kind == "run" && strings.HasPrefix(f.Value, "git ")) {
			lines = append(lines, f.Line)
		}
	}
	sort.Ints(lines)
	return lines
}

func (h *Hygiene) gitDoor(allowed map[string]Allowance) ([]string, error) {
	source, err := h.Source()
	if err != nil {
		return nil, err
	}
	counts := map[string][]int{}
	var order []string
	for _, name := range source.Paths {
		if _, read := source.Texts[name]; !read || contains(GitDoor, name) {
			continue
		}
		if lines := GitLines(source, name); len(lines) > 0 {
			counts[name] = lines
			order = append(order, name)
		}
	}
	var found []string
	for _, name := range order {
		lines, limit := counts[name], allowed[name].Count
		if len(lines) > limit {
			found = append(found, fmt.Sprintf("%s:%d: %d git subprocess(es) outside the door, %d allowed; run git through scripts/git_door.py (tests: the fake_git_door fixture)", name, lines[0], len(lines), limit))
		}
	}
	for _, name := range sortedKeys(allowed) {
		if len(counts[name]) < allowed[name].Count {
			found = append(found, fmt.Sprintf("%s: %d git subprocess(es) outside the door, the allow list says %d; lower its entry (it may only shrink)", name, len(counts[name]), allowed[name].Count))
		}
	}
	return found, nil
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

// HomeSkip is why the neutral-home check cannot run on the checkout, or "" where it can.
func (h *Hygiene) HomeSkip() string {
	if _, err := home.Of(h.context(), h.Root); err != nil {
		return err.Error()
	}
	return ""
}

func homeAllowed(name string, allowed map[string]string) (string, bool) {
	for _, entry := range sortedKeys(allowed) {
		if name == entry || (strings.HasSuffix(entry, "/") && strings.HasPrefix(name, entry)) {
			return entry, true
		}
	}
	return "", false
}

func (h *Hygiene) neutralHome(allowed map[string]string) ([]string, error) {
	where, err := home.Of(h.context(), h.Root)
	if err != nil {
		var none *home.NoHome
		if errors.As(err, &none) {
			return nil, nil
		}
		return nil, couldNot("neutral-home: %v", err)
	}
	return h.HomeFindings(allowed, where.Owner)
}

// HomeFindings are each line of a tracked text file outside allowed that names owner, by file and
// line, never the matched text; an entry of allowed that names no such file is refused.
func (h *Hygiene) HomeFindings(allowed map[string]string, owner string) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	pattern := regexp.MustCompile(`(?i)(?:^|[^\w.-])` + regexp.QuoteMeta(owner) + `(?:$|[^\w-])`)
	var found []string
	used := map[string]bool{}
	for _, name := range files {
		text, ok := h.text(name)
		if !ok {
			continue
		}
		var hits []int
		for i, line := range splitLines(text) {
			if pattern.MatchString(line) {
				hits = append(hits, i+1)
			}
		}
		if len(hits) == 0 {
			continue
		}
		workflow := workflows.MatchString(name)
		if entry, ok := homeAllowed(name, allowed); ok && !workflow {
			used[entry] = true
			continue
		}
		remedy := "derive it from origin (scripts/se_home.py) or write a placeholder"
		if workflow {
			remedy = "call SE's workflows and actions as local copies, uses: ./.github/... (scripts/se_workflows.py)"
		}
		for _, number := range hits {
			found = append(found, fmt.Sprintf("%s:%d: names the origin's owner; %s", name, number, remedy))
		}
	}
	for _, entry := range sortedKeys(allowed) {
		if !used[entry] {
			found = append(found, entry+": allowed to name the origin's owner but names it nowhere; remove the entry")
		}
	}
	return found, nil
}

func (h *Hygiene) readme() ([]string, error) {
	if _, err := os.Stat(h.file("README.md")); err != nil {
		return []string{"README.md: missing; every project opens with its one-page README"}, nil
	}
	return h.script("readme", "readme.py", "check", "--root", h.Root)
}

// generatedGlob is a path glob of generated.yaml as a regular expression: `**` across folders, `*`
// and `?` within one (scripts/generated.py `glob`).
func generatedGlob(pattern string) *regexp.Regexp {
	var b strings.Builder
	for i := 0; i < len(pattern); {
		switch {
		case strings.HasPrefix(pattern[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 3
		case strings.HasPrefix(pattern[i:], "**"):
			b.WriteString(".*")
			i += 2
		case pattern[i] == '*':
			b.WriteString("[^/]*")
			i++
		case pattern[i] == '?':
			b.WriteString("[^/]")
			i++
		default:
			b.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
			i++
		}
	}
	return regexp.MustCompile("^" + b.String() + "$")
}

// generatedOutputs are the outputs generated.yaml declares, as patterns; none without it.
func (h *Hygiene) generatedOutputs() ([]*regexp.Regexp, error) {
	data, err := os.ReadFile(h.file("generated.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, couldNot("generated.yaml: %v", err)
	}
	var declared struct {
		Generators []struct {
			Outputs []string `yaml:"outputs"`
		} `yaml:"generators"`
	}
	if err := yaml.Unmarshal(data, &declared); err != nil {
		return nil, couldNot("generated.yaml: %v", err)
	}
	var patterns []*regexp.Regexp
	for _, generator := range declared.Generators {
		for _, output := range generator.Outputs {
			patterns = append(patterns, generatedGlob(output))
		}
	}
	return patterns, nil
}

// LongFiles are each tracked text file over limit lines with its line count; the outputs
// generated.yaml declares are left out, as their source states the reason.
func (h *Hygiene) LongFiles(limit int) (map[string]int, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	outputs, err := h.generatedOutputs()
	if err != nil {
		return nil, err
	}
	found := map[string]int{}
	for _, name := range files {
		generated := false
		for _, pattern := range outputs {
			if pattern.MatchString(name) {
				generated = true
				break
			}
		}
		if generated {
			continue
		}
		data, err := os.ReadFile(h.file(name))
		if err != nil || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		if count := len(splitLines(string(data))); count > limit {
			found[name] = count
		}
	}
	return found, nil
}

// LongReasons are se.toml's LongTable: each path or glob with the reason its files need more than
// LongLines lines.
func (h *Hygiene) LongReasons() (map[string]string, error) {
	data, err := os.ReadFile(h.file("se.toml"))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, couldNot("se.toml: %v", err)
	}
	var settings map[string]any
	if err := toml.Unmarshal(data, &settings); err != nil {
		return nil, couldNot("%s: %v", h.file("se.toml"), err)
	}
	table, ok := settings[LongTable]
	if !ok {
		return map[string]string{}, nil
	}
	entries, ok := table.(map[string]any)
	reasons := map[string]string{}
	for key, value := range entries {
		text, isText := value.(string)
		if !isText {
			ok = false
			break
		}
		reasons[key] = text
	}
	if !ok {
		return nil, couldNot("%s [%s]: each entry is a path or glob and its reason, a string", h.file("se.toml"), LongTable)
	}
	return reasons, nil
}

func longReason(name string, reasons map[string]string) string {
	if reason, ok := reasons[name]; ok {
		return strings.TrimSpace(reason)
	}
	for _, key := range sortedKeys(reasons) {
		if fnmatch(key, name) {
			return strings.TrimSpace(reasons[key])
		}
	}
	return ""
}

func (h *Hygiene) longFiles(limit int) ([]string, error) {
	long, err := h.LongFiles(limit)
	if err != nil {
		return nil, err
	}
	reasons, err := h.LongReasons()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range sortedKeys(long) {
		if longReason(name, reasons) == "" {
			found = append(found, fmt.Sprintf(`%s: %d lines, over %d; split it by job, or state in se.toml [%s] why it needs more ("%s" = "<its jobs and why they stay together>")`, name, long[name], limit, LongTable, name))
		}
	}
	for _, key := range sortedKeys(reasons) {
		named := false
		for name := range long {
			if key == name || fnmatch(key, name) {
				named = true
				break
			}
		}
		if !named {
			found = append(found, fmt.Sprintf("se.toml [%s] %s: names no tracked file over %d lines; remove the entry", LongTable, key, limit))
		}
	}
	return found, nil
}

// BodyLines are the lines of a Markdown file's body: its text after a leading `---` front matter
// block.
func BodyLines(text string) int {
	lines := splitLines(text)
	if len(lines) > 0 && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				return len(lines) - i - 1
			}
		}
	}
	return len(lines)
}

func (h *Hygiene) skillLines(limit int) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range files {
		if !anyMatch(SkillFiles, name) {
			continue
		}
		data, err := os.ReadFile(h.file(name))
		if err != nil {
			continue
		}
		if count := BodyLines(string(data)); count > limit {
			found = append(found, fmt.Sprintf("%s: %d lines of body, over %d; keep the core every role reads and move each part read at one moment to a reference file one level below it (the guidance note discover-cheap-load-late)", name, count, limit))
		}
	}
	return found, nil
}

// DoorsSkip is why the doors check cannot run on the checkout, or "" where it can.
func (h *Hygiene) DoorsSkip() string {
	paths, _ := filepath.Glob(filepath.Join(h.Root, "scripts", "doors", "*.toml"))
	if len(paths) == 0 {
		return "the checkout declares no door in scripts/doors"
	}
	return ""
}

func (h *Hygiene) doors() ([]string, error) {
	if h.DoorsSkip() != "" {
		return nil, nil
	}
	declarations, err := LoadDeclarations(filepath.Join(h.Root, "scripts", "doors"))
	if err != nil {
		return nil, couldNot("doors: %v", err)
	}
	source, err := h.Source()
	if err != nil {
		return nil, err
	}
	lines, refused := CheckDoors(*source, declarations, false)
	for _, line := range lines {
		if strings.HasPrefix(line, "warning: ") {
			h.Warn("doors: " + line)
		}
	}
	return refused, nil
}

func (h *Hygiene) pythonFiles(folders ...string) ([]string, *Source, error) {
	source, err := h.Source()
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for _, folder := range folders {
		for _, name := range source.Paths {
			first, _, _ := strings.Cut(name, "/")
			if _, parsed := source.Facts[name]; parsed && first == folder {
				names = append(names, name)
			}
		}
	}
	return names, source, nil
}

// TemplateEngineLines are the lines of the Python file name that import the Python template engine.
func TemplateEngineLines(facts []Fact) []int {
	seen := map[int]bool{}
	for _, f := range facts {
		if (f.Kind == "import" && f.Extra == "0" && contains(TemplateModules, f.Value)) ||
			(f.Kind == "arg0" && contains(TemplateLoaders, f.Value) && contains(TemplateModules, f.Extra)) {
			seen[f.Line] = true
		}
	}
	return sortedLines(seen)
}

func sortedLines(seen map[int]bool) []int {
	lines := make([]int, 0, len(seen))
	for line := range seen {
		lines = append(lines, line)
	}
	sort.Ints(lines)
	return lines
}

func (h *Hygiene) templateEngine() ([]string, error) {
	names, source, err := h.pythonFiles(Scanned...)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range names {
		if contains(TemplateEngine, name) {
			continue
		}
		for _, line := range TemplateEngineLines(source.Facts[name]) {
			found = append(found, fmt.Sprintf("%s:%d: imports the Python template engine; ask the Go engine through scripts/template_door.py", name, line))
		}
	}
	return found, nil
}

func (h *Hygiene) spot() ([]string, error) {
	names, source, err := h.pythonFiles("scripts")
	if err != nil {
		return nil, err
	}
	byCall := map[string]string{}
	for _, name := range sortedKeys(h.Facts) {
		for _, call := range h.Facts[name].Computes {
			byCall[call] = name
		}
	}
	var refused []string
	owners := map[string]bool{}
	for _, name := range names {
		for _, f := range source.Facts[name] {
			if f.Kind == "def" && (f.Extra == "function" || f.Extra == "top-function") {
				owners[name+":"+f.Value] = true
			}
		}
		for _, f := range source.Facts[name] {
			factName, ok := byCall[f.Value]
			if f.Kind != "dcall" || !ok || name+":"+f.Extra == h.Facts[factName].Owner {
				continue
			}
			fact := h.Facts[factName]
			finding := fmt.Sprintf("%s:%d: computes %s, %s, a second time (%s); call its owner %s instead (rule book gen-002)", name, f.Line, factName, fact.What, f.Value, fact.Owner)
			if fact.Level == levelWarn {
				h.Warn("spot: warning: " + finding)
			} else {
				refused = append(refused, finding)
			}
		}
	}
	for _, factName := range sortedKeys(h.Facts) {
		if fact := h.Facts[factName]; !owners[fact.Owner] {
			refused = append(refused, fmt.Sprintf("%s: its owner %s is gone; name the function that computes it now in KnownFacts (components/checks/hygiene.go)", factName, fact.Owner))
		}
	}
	return refused, nil
}

// RegistryCountLines are the lines whose facts compare `len(<registry>)` with a whole-number
// literal: a registry is an UPPER_CASE name or attribute.
func RegistryCountLines(facts []Fact) []int {
	seen := map[int]bool{}
	for _, f := range facts {
		if f.Kind == "len" && registryName.MatchString(f.Value) {
			seen[f.Line] = true
		}
	}
	return sortedLines(seen)
}

func (h *Hygiene) fixedCount() ([]string, error) {
	names, source, err := h.pythonFiles("scripts", "tests")
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range names {
		for _, line := range RegistryCountLines(source.Facts[name]) {
			found = append(found, fmt.Sprintf("%s:%d: compares the length of a registry with a fixed number; derive the count from the registry itself (rule book tst-005)", name, line))
		}
	}
	return found, nil
}

// DeclaredPorts are Ports of the checkout by package, none where it declares none.
func (h *Hygiene) DeclaredPorts() (map[string]any, error) {
	data, err := os.ReadFile(h.file(Ports))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, couldNot("ports: %s: %v", Ports, err)
	}
	var registry map[string]any
	if err := toml.Unmarshal(data, &registry); err != nil {
		return nil, couldNot("ports: %s: %v", Ports, err)
	}
	ports, _ := registry["ports"].(map[string]any)
	if ports == nil {
		ports = map[string]any{}
	}
	return ports, nil
}

// GoPackages are every folder under `components/` that holds Go, relative to it, the module's
// root aside.
func (h *Hygiene) GoPackages() []string {
	folder := filepath.Join(h.Root, "components")
	found := map[string]bool{}
	_ = filepath.WalkDir(folder, func(file string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() && entry.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(file, ".go") {
			parent, _ := filepath.Rel(folder, filepath.Dir(file))
			if parent != "." {
				found[filepath.ToSlash(parent)] = true
			}
		}
		return nil
	})
	return sortedKeys(found)
}

func (h *Hygiene) ports() ([]string, error) {
	if _, err := os.Stat(h.file("components/go.mod")); err != nil {
		return nil, nil
	}
	declared, err := h.DeclaredPorts()
	if err != nil {
		return nil, err
	}
	packages := h.GoPackages()
	var found []string
	for _, name := range packages {
		if _, ok := declared[name]; !ok {
			found = append(found, fmt.Sprintf(`components/%s: a Go package %s does not declare; add [ports."%s"] with the Python originals its port retires, or original = [] and why`, name, Ports, name))
		}
	}
	for _, name := range sortedKeys(declared) {
		entry, isTable := declared[name].(map[string]any)
		originals, isList := entry["original"].([]any)
		why, _ := entry["why"].(string)
		switch {
		case !contains(packages, name):
			found = append(found, fmt.Sprintf(`%s [ports."%s"]: components/%s holds no Go package; remove it`, Ports, name, name))
		case !isTable || !isList:
			found = append(found, fmt.Sprintf(`%s [ports."%s"]: original is no list of Python originals`, Ports, name))
		case len(originals) == 0 && strings.TrimSpace(why) == "":
			found = append(found, fmt.Sprintf(`%s [ports."%s"]: names no original and says not why`, Ports, name))
		}
	}
	return found, nil
}

// standing is whether the Python original `<path>` or `<path>:<name>` still stands.
func (h *Hygiene) standing(original string) (bool, error) {
	file, name, _ := strings.Cut(original, ":")
	if info, err := os.Stat(h.file(file)); err != nil || !info.Mode().IsRegular() {
		return false, nil
	}
	if name == "" {
		return true, nil
	}
	source, err := h.Source()
	if err != nil {
		return false, err
	}
	facts, ok := source.Facts[file]
	if !ok {
		asked, unread, err := AskFacts(h.context(), h.run(), h.se(), h.Root, []string{file})
		if err != nil {
			return false, couldNot("originals: %v", err)
		}
		if why, bad := unread[file]; bad {
			return false, couldNot("originals: %s: %s", file, why)
		}
		facts = asked[file]
	}
	for _, f := range facts {
		if f.Kind == "def" && strings.HasPrefix(f.Extra, "top-") && f.Value == name {
			return true, nil
		}
	}
	return false, nil
}

func (h *Hygiene) originals() ([]string, error) {
	declared, err := h.DeclaredPorts()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range sortedKeys(declared) {
		entry, _ := declared[name].(map[string]any)
		originals, _ := entry["original"].([]any)
		for _, item := range originals {
			original, ok := item.(string)
			if !ok {
				continue
			}
			stands, err := h.standing(original)
			if err != nil {
				return nil, err
			}
			if stands {
				found = append(found, fmt.Sprintf("%s: the Python original of components/%s; route its callers through the Go port (scripts/go_door.py) and delete it, with no fallback", original, name))
			}
		}
	}
	return found, nil
}

// InventoryRows are Inventory's rows, each entry with its fate column; ok is false without one.
func (h *Hygiene) InventoryRows() (map[string]string, bool) {
	data, err := os.ReadFile(h.file(Inventory))
	if err != nil {
		return nil, false
	}
	rows, inside := map[string]string{}, false
	for _, line := range splitLines(string(data)) {
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			inside = strings.TrimSpace(heading) == InventorySection
		} else if row := inventoryRow.FindStringSubmatch(line); inside && row != nil {
			rows[row[1]] = row[2]
		}
	}
	return rows, true
}

// fate is the fate a row's last column starts with, "" for none of Fates.
func fate(column string) string {
	for _, name := range Fates {
		if column == name || strings.HasPrefix(column, name+" ") || strings.HasPrefix(column, name+":") {
			return name
		}
	}
	return ""
}

// ScriptEntries are each tracked entry directly under `scripts/`: a file, or a folder as
// `scripts/<name>/`.
func (h *Hygiene) ScriptEntries() (map[string]bool, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	entries := map[string]bool{}
	for _, name := range files {
		parts := strings.Split(name, "/")
		if parts[0] == "scripts" && len(parts) > 1 {
			if len(parts) == 2 {
				entries[name] = true
			} else {
				entries["scripts/"+parts[1]+"/"] = true
			}
		}
	}
	return entries, nil
}

func (h *Hygiene) scripts() ([]string, error) {
	rows, ok := h.InventoryRows()
	if !ok {
		return nil, nil
	}
	entries, err := h.ScriptEntries()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, entry := range sortedKeys(entries) {
		if _, ok := rows[entry]; !ok {
			found = append(found, fmt.Sprintf(`%s: a tracked script %s "%s" does not list; add its row with what it reads and writes and what it becomes (%s), or keep an ad hoc script untracked`, entry, Inventory, InventorySection, strings.Join(Fates, ", ")))
		}
	}
	for _, entry := range sortedKeys(rows) {
		if !entries[entry] {
			found = append(found, fmt.Sprintf("%s: the row of %s names no tracked entry; remove it", Inventory, entry))
		}
	}
	for _, entry := range sortedKeys(rows) {
		if entries[entry] && fate(rows[entry]) == "" {
			found = append(found, fmt.Sprintf("%s: the row of %s names no fate; start its last column with one of %s", Inventory, entry, strings.Join(Fates, ", ")))
		}
	}
	return found, nil
}

func (h *Hygiene) scriptsStanding() ([]string, error) {
	rows, _ := h.InventoryRows()
	entries, err := h.ScriptEntries()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, entry := range sortedKeys(rows) {
		if entries[entry] && StandingFates[fate(rows[entry])] {
			becomes, _, _ := strings.Cut(rows[entry], ":")
			found = append(found, fmt.Sprintf("%s: still a script; it becomes %s (%s)", entry, becomes, Inventory))
		}
	}
	return found, nil
}
