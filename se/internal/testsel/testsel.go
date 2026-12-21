// Package testsel is E7 Test selection (C19): one adapter per language behind the programs module (C38), and the
// test results of a tree (C10).
package testsel

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

// NotRunRule is SE's rule of tests that did not run in the release suite (C05, C32 error 2): a warning, so it stops
// the tag until the tests run or the person switches it off (F16).
const NotRunRule = "se-007"

// languages maps a file extension to its language.
func languages() map[string]string {
	return map[string]string{
		".go": "go", ".py": "python", ".js": "javascript", ".jsx": "javascript", ".ts": "javascript", ".tsx": "javascript",
		".rs": "rust", ".java": "java", ".kt": "kotlin", ".c": "c", ".h": "c", ".cpp": "c++", ".cs": "c#", ".rb": "ruby",
		".swift": "swift", ".php": "php",
	}
}

// language gives the language of the file p, or "". go.mod and go.sum are Go's.
func language(p string) string {
	if b := path.Base(p); b == "go.mod" || b == "go.sum" {
		return "go"
	}
	return languages()[path.Ext(p)]
}

// selection is what a run asks a language's adapter: every test (all), or the tests the changed files affect, the
// changes being against the commit base. passed holds the passes kept before, by id and inputs: fresh leaves out
// each test with one; reuse keeps it as a pass without running it (a release suite, F15). A work run (C6) leaves
// out the suite-only tests. dry runs nothing: the tests are pending.
type selection struct {
	all, fresh, reuse, work, dry bool
	ask                          Ask // the caller's ask (CK3.1 S9); the zero ask is all
	base                         string
	changed                      []string
	passed                       map[Result]bool
	progress                     io.Writer // the progress lines of a long run (C43 use 8); nil: none
}

// ran is what one language's adapter gives: the number of tests it knows, the result of each it ran or reused, the
// number reused, the suite-only tests it found, and each known test that did not run with its reason.
type ran struct {
	total, reused int
	tests         []Result
	suiteOnly     []string
	left          map[string]string
}

// add adds what another adapter ran.
func (r *ran) add(o ran) {
	r.total, r.reused = r.total+o.total, r.reused+o.reused
	r.suiteOnly, r.tests = append(r.suiteOnly, o.suiteOnly...), append(r.tests, o.tests...)
	for id, why := range o.left {
		if r.left == nil {
			r.left = map[string]string{}
		}
		r.left[id] = why
	}
}

// adapter runs the tests of one language (C19 standard). An error is a tool that did not run; an error that wraps
// sio.ErrNotImplemented is a part not built (no answer in the fake world).
type adapter func(x sio.IO, s selection) (ran, error)

// adapters are the languages with a selector and a runner (C19 standard: Go, pytest-testmon, Jest).
func adapters() map[string]adapter {
	return map[string]adapter{"go": goTests, "python": pyTests, "javascript": jestTests}
}

// Outcome is one run of tests: the results kept for the tree (C10), the tests known, what did not run, and the
// time it took. In the release suite, NotRun names the languages whose tests did not run and Found holds a finding
// se-007 for each.
type Outcome struct {
	Results
	Total  int
	Notes  []cli.Note
	Took   time.Duration
	NotRun []string
	Found  []api.Finding
	// Reused counts the tests of Tests that did not run: they passed before on the same inputs (F15).
	Reused int
	// SuiteOnly names the tests that run only in the release suite (C6, Q2).
	SuiteOnly []string
	// Left gives each known test that did not run, with its reason (CK3.1 S10).
	Left   map[string]string
	failed []skip // the languages whose tool did not run
}

// skip is a language whose tests did not run, and why.
type skip struct{ lang, cause, remedy string }

// Select runs the tests that the changed files affect (C19 tests_for, F29), the changes being against the commit
// base, and keeps the results for the tree (C10): SelectAsk with the ask "all". A language with no selector
// affects none of its tests: a note says its tests run in the release suite (R4).
func Select(x sio.IO, base string, changed []string, tree string) (Outcome, error) {
	return selectTests(x, AskAll(), base, changed, tree, nil)
}

// selectTests is SelectAsk with the progress lines on progress.
func selectTests(x sio.IO, ask Ask, base string, changed []string, tree string, progress io.Writer) (Outcome, error) {
	langs, none := split(changed)
	if !slices.Contains(langs, "go") && goReach(x, changed) {
		langs = append(langs, "go")
	}
	o, err := run(x, langs, selection{ask: ask, base: base, changed: changed, work: true, fresh: true,
		progress: progress}, tree)
	o.Notes = append(o.Notes, noSelector(none)...)
	return o, err
}

// noSelector gives the note of each language with no selector (C19 error 1, R4).
func noSelector(langs []string) []cli.Note {
	var out []cli.Note
	for _, l := range langs {
		out = append(out, cli.Note{Cause: "no selector for " + l + ": its tests run in the release suite", Remedy: "run them by hand"})
	}
	return out
}

// All runs every test of every language of the files (the release suite, F15) and keeps the results for the tree.
// The tests of a language SE has no runner for, or whose runner did not run, did not run: a note, and a finding
// se-007 on the language's first file (C32 error 2).
func All(x sio.IO, files []string, tree string) (Outcome, error) {
	langs, none := split(files)
	o, err := run(x, langs, selection{all: true, reuse: true}, tree)
	var skipped []skip
	for _, l := range none {
		o.Notes = append(o.Notes, cli.Note{Cause: "no test runner for " + l + ": its tests did not run", Remedy: "run them by hand"})
		off := "/se-config set rule." + NotRunRule + ".on false --project --reason <why>"
		skipped = append(skipped, skip{l, "SE has no test runner for " + l, "run the " + l + " tests by hand, then type " + off})
	}
	for _, s := range append(skipped, o.failed...) {
		i := slices.IndexFunc(files, func(p string) bool { return language(p) == s.lang })
		o.NotRun = append(o.NotRun, s.lang)
		o.Found = append(o.Found, api.Finding{Rule: NotRunRule, Path: files[i], Severity: "warning",
			Cause: "tests not run: " + s.cause, Remedy: s.remedy})
	}
	return o, err
}

// split gives the languages of the files that have an adapter, and those that have none, each once.
func split(files []string) (langs, none []string) {
	for _, p := range files {
		l := language(p)
		_, ok := adapters()[l]
		switch {
		case l == "" || slices.Contains(langs, l) || slices.Contains(none, l):
		case ok:
			langs = append(langs, l)
		default:
			none = append(none, l)
		}
	}
	return langs, none
}

// run runs the adapters of the languages and keeps the results. A tool that did not run is a note: in doubt, its
// tests are not affected (F29).
func run(x sio.IO, langs []string, s selection, tree string) (Outcome, error) {
	o := Outcome{Results: Results{Tree: tree}}
	if len(langs) == 0 {
		return o, keepResults(x, o.Results)
	}
	if s.fresh || s.reuse {
		s.passed = passed(x.Files)
	}
	start := x.Clock.Now()
	var all ran
	for _, l := range langs {
		var r ran
		err := cli.Slow(x.Clock, s.progress, start, l+" tests", func() (err error) {
			r, err = adapters()[l](x, s)
			return err
		})
		switch {
		case errors.Is(err, sio.ErrNotImplemented):
			return o, err
		case err != nil:
			o.Notes = append(o.Notes, cli.Note{Cause: l + " tests did not run (" + err.Error() + ")",
				Remedy: "RUNME setup repair, then se test"})
			o.failed = append(o.failed, skip{l, err.Error(), "RUNME setup repair"})
			continue
		}
		all.add(r)
	}
	o.Total, o.Reused, o.SuiteOnly, o.Left, o.Tests = all.total, all.reused, all.suiteOnly, all.left, all.tests
	o.Selected = len(o.Tests)
	for _, t := range o.Tests {
		switch t.Result {
		case "pass":
			o.Passed++
		case "fail":
			o.Failed++
		}
	}
	o.Took = x.Clock.Now().Sub(start)
	o.SkippedUnaffected = max(o.Total-o.Selected, 0)
	return o, keepResults(x, o.Results)
}

// whyLines and whyWidth are how much of a failed test's own words se test shows: the lines, and the signs of a line.
const (
	whyLines = 15
	whyWidth = 400
)

// Test is `se test` (C19, CK3.1): the tests the caller asks for AND the files changed since HEAD touch, then the
// tool's filter: a suite-only test does not run (C6), nor a test with a pass kept for its inputs, nor a user of a
// module whose contract suite passes (DEC-8g). No argument and --all ask for all; a name asks for a test id
// ("<file>::<Test>"), a test file or a folder. The results are kept for the tree they ran on (C10): HEAD's commit,
// with the hash of the changes when there are any. Each test that ran reports to E6 (C05, F27): a failed test is
// the error finding tst-001; a pass closes it. A long run prints a progress line on progress at least once a
// minute (C43 use 8, Q15).
func Test(x sio.IO, args []string, progress io.Writer) cli.Answer {
	ask := AskAll()
	for _, a := range args {
		switch {
		case a == "--all":
		case strings.HasPrefix(a, "-"):
			return cli.Refuse("unknown option "+a, "se test, se test --all, or se test <test, file or folder>...")
		default:
			ask = Ask{Names: append(ask.Names, a)}
		}
	}
	changed, err := x.VCS.Changed("HEAD")
	if err != nil {
		return cli.Refuse(err.Error(), "run se test in a Git repository with a commit")
	}
	tree, err := treeOf(x, changed)
	if err != nil {
		return cli.Fail("cannot read the changed files ("+err.Error()+")", "se test")
	}
	o, err := selectTests(x, ask, "HEAD", changed, tree, progress)
	if err == nil {
		err = checks.Apply(x, findings(o.Tests))
	}
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return cli.Stub()
	case err != nil:
		return cli.Fail("cannot keep the test results ("+err.Error()+")", "se test")
	}
	scope := fmt.Sprintf("changed: %d %s", len(changed), plural(len(changed), "file"))
	if !ask.All {
		scope = "asked: " + ask.String() + "; " + scope
	}
	head := fmt.Sprintf("%d selected", o.Selected)
	if o.Total > 0 {
		head += fmt.Sprintf(" of %d", o.Total)
	}
	lines := []string{head + " (" + scope + ")" + Line(o)}
	said := ""
	for _, t := range o.Tests {
		lines = append(lines, t.ID+": "+t.Result)
		if t.Result == "fail" && t.why != "" && t.why != said { // a build error stands for each test of its package
			said = t.why
			ls := strings.Split(strings.TrimSpace(t.why), "\n")
			for i, l := range ls {
				if i == whyLines {
					lines = append(lines, fmt.Sprintf("    ... %d more lines", len(ls)-i))
					break
				}
				if r := []rune(strings.TrimSpace(l)); len(r) > whyWidth {
					l = string(r[:whyWidth]) + " ..."
				}
				lines = append(lines, "    "+strings.TrimSpace(l))
			}
		}
	}
	lines = append(lines, leftLines(o.Left)...)
	if n := len(o.SuiteOnly); n > 0 {
		lines = append(lines, fmt.Sprintf("%d suite-only %s left for the release suite", n, plural(n, "test")))
	}
	return Tell(cli.Result(strings.Join(lines, "\n")), o)
}

// TestRule is E7's rule of a test with no pass for its inputs (C05, F27): it failed, or a change affects it and
// it has not run since.
const TestRule = "tst-001"

// findings gives the findings of the tests that ran: tst-001 closed on each test file, then one error per failed
// test.
func findings(tests []Result) []api.Finding {
	var out []api.Finding
	for _, t := range tests {
		if file, _, _ := strings.Cut(t.ID, "::"); !slices.ContainsFunc(out, func(f api.Finding) bool { return f.Path == file }) {
			out = append(out, api.Closed(TestRule, file))
		}
	}
	for _, t := range tests {
		file, name, _ := strings.Cut(t.ID, "::")
		cause := name + " failed"
		switch {
		case t.Result == "pending":
			cause = name + " has no pass since a change it builds from"
		case t.Result != "fail":
			continue
		}
		out = append(out, api.Finding{Rule: TestRule, Path: file, Line: t.line, Severity: "error", Cause: cause,
			Remedy: "fix it, then se test"})
	}
	return out
}

// AfterChange is what E7 says after a tool call changed the file p: the tests it affects with no pass kept, as
// findings (F27), and, when the project allows background runs, the line that they run once their inputs are quiet
// (CK3.3). Nothing starts here: the Background element starts the runs at a turn of the minute.
func AfterChange(x sio.IO, _, p string) ([]api.Finding, string) {
	found := Pending(x, p)
	return found, effectiveMode(x).Line(len(found))
}

// effectiveMode reads the mode from settings/effective on the hub as the instance checks (modeOf).
func effectiveMode(x sio.IO) Mode {
	var v sio.Value
	if x.Hub != nil {
		if port, err := x.Hub.Port(checks.ModuleName); err == nil {
			v, _ = port.Read(SettingsName)
		}
	}
	return modeOf(x, v)
}

// Pending gives the findings of the Go tests that the changed file p affects and that have no pass kept for their
// inputs (F27): the PostToolUse hook reports them. None outside an SE project or when go does not run.
func Pending(x sio.IO, p string) []api.Finding {
	if language(p) != "go" || state.Mode(x) != "SE" {
		return nil
	}
	r, err := goTests(x, selection{changed: []string{p}, fresh: true, work: true, dry: true, passed: passed(x.Files)})
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(findings(r.tests), func(f api.Finding) bool { return f.Severity == "" })
}

// Line gives the results of a run that ran tests: "; 34 passed in 9 s", with the failed ones; "" for none.
func Line(o Outcome) string {
	if o.Selected == 0 {
		return ""
	}
	s := fmt.Sprintf("; %d passed", o.Passed)
	if o.Failed > 0 {
		s += fmt.Sprintf(", %d failed", o.Failed)
	}
	return s + fmt.Sprintf(" in %.0f s", o.Took.Seconds())
}

// Tell adds the notes of a run to the answer as warnings, and one warning that names the failed tests.
func Tell(a cli.Answer, o Outcome) cli.Answer {
	for _, n := range o.Notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if ids := o.FailedIDs(); len(ids) > 0 {
		a = a.Warn(fmt.Sprintf("%d %s failed: %s", len(ids), plural(len(ids), "test"), Brief(ids)), "fix them, then se test")
	}
	return a
}

// FailedIDs gives the ids of the tests that failed.
func (o Outcome) FailedIDs() []string {
	var ids []string
	for _, t := range o.Tests {
		if t.Result == "fail" {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// treeOf names the tree the tests run on: HEAD's commit, and with changes the hash of the changed paths and their
// bytes.
func treeOf(x sio.IO, changed []string) (string, error) {
	log, err := x.VCS.Log("HEAD")
	if err != nil {
		return "", err
	}
	if len(changed) == 0 {
		return log[0].ID, nil
	}
	sum, err := filesHash(x.Files, changed)
	if err != nil {
		return "", err
	}
	return log[0].ID + "-" + sum[:12], nil
}

// filesHash is the hash of the files, each by its path and bytes; a file that is gone counts as empty.
func filesHash(f sio.Files, paths []string) (string, error) {
	var b strings.Builder
	for _, p := range paths {
		data, err := f.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return "", err
		}
		fmt.Fprintf(&b, "%s\x00%s\x00", p, hash(data))
	}
	return hash([]byte(b.String())), nil
}

// hash is the SHA-256 of the bytes, in hex.
func hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// Brief names the first three and counts the rest, for one line.
func Brief(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}
