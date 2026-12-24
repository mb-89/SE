// Package testsel is E7 Test selection (C19): one adapter per language behind the programs module (C38), and the
// test results of a tree (C10).
package testsel

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"se/internal/sentinel/sentinelname"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/state"
)

// NotRunRule is SE's rule of tests that did not run in the release suite (C05, C32 error 2): a warning, so it stops
// the tag until the tests run or the person switches it off (F16).
const NotRunRule = string(errid.TestNotRun)

// languages maps a file extension to its language.
func languages() map[string]string {
	return map[string]string{
		".go": "go", ".py": "python", ".js": "javascript", ".jsx": "javascript", ".ts": "javascript", ".tsx": "javascript",
		".rs": "rust", ".java": "java", ".kt": "kotlin", ".c": "c", ".h": "c", ".cpp": "c++", ".cs": "c#", ".rb": "ruby",
		".swift": "swift", ".php": "php",
	}
}

// language gives the language of the file p, or "". go.mod and go.sum are Go's. A one-off script that SE keeps has none: it
// is no code of the project.
func language(p string) string {
	if strings.HasPrefix(p, sio.ScriptsDir) {
		return ""
	}
	if b := path.Base(p); b == "go.mod" || b == "go.sum" {
		return "go"
	}
	return languages()[path.Ext(p)]
}

// selection is what a run asks a language's adapter: every test (all), or the tests the changed files affect, the
// changes being against the commit base. passed holds the passes kept before, by id and inputs: fresh leaves out
// each test with one; reuse keeps it as a pass without running it (a release suite, F15). A work run (C6) leaves
// out the suite-only tests. dry runs nothing: the tests are pending. update runs Go tests with the flag -update.
type selection struct {
	all, fresh, reuse, work, dry bool
	update                       bool
	ask                          Ask // the caller's ask (CK3.1 S9); the zero ask is all
	base                         string
	changed                      []string
	open                         []string // the tests with an open finding, which run also when no change affects them
	passed                       map[pass]bool
	walk                         map[string]bool // the test files that walk a folder in which a changed file came or went (treeTests)
	loose, whole                 string          // the hashes of the tree (treeHashes); "" in a dry run
	tree                         map[string]bool // the paths that these hashes hold
	differ                       []string        // the paths that differed from HEAD then
	progress                     io.Writer       // the progress lines of a long run (C43 use 8); nil: none
	kept                         *Kept           // the answers of go list to use again; nil: go is asked
	extra
}

// ran is what one language's adapter gives: the number of tests it knows, the result of each it ran or reused, the
// number reused, the suite-only tests it found, and each known test that was not selected, with its reason. skipped
// holds the reason of each selected test, or case of one, that skipped itself.
type ran struct {
	started       bool               // a test or a build ran
	after         sio.VersionControl // the look of goTests after its tests, for who needs one of then too; nil: none
	total, reused int
	tests         []Result
	suiteOnly     []string
	left, skipped map[string]string
	built         []string  // the folders of the packages that were only compiled, and build
	asked         []string  // what again asked for
	listed        []listing // what go list said of each Go module
	overTime      []string  // each package that go stopped at its time limit, with the tests that had not finished
	printed       string    // all that the runner printed, when the caller wants it (extra.shows)
}

// add adds what another adapter ran.
func (r *ran) add(o ran) {
	r.total, r.reused = r.total+o.total, r.reused+o.reused
	r.suiteOnly, r.tests, r.built = append(r.suiteOnly, o.suiteOnly...), append(r.tests, o.tests...), append(r.built, o.built...)
	r.asked, r.overTime = append(r.asked, o.asked...), append(r.overTime, o.overTime...)
	r.listed = append(r.listed, o.listed...)
	r.printed += o.printed
	if r.left == nil {
		r.left, r.skipped = map[string]string{}, map[string]string{}
	}
	r.started = r.started || o.started
	if o.after != nil {
		r.after = o.after
	}
	maps.Copy(r.left, o.left)
	maps.Copy(r.skipped, o.skipped)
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
// chk-042 for each, and one for each test that measured nothing.
type Outcome struct {
	Results
	Total  int
	Notes  []cli.Note
	Took   time.Duration
	NotRun []string
	// Stopped gives each language whose tool is here and stopped, so that its tests did not run, with the cause.
	Stopped []string
	// OverTime gives each Go package that reached its time limit, with the tests that had not finished. Nobody knows whether
	// they pass, so the run is red, but none of them failed.
	OverTime []string
	Found    []api.Finding
	// Reused counts the tests of Tests that did not run: they passed before on the same inputs (F15).
	Reused int
	// SuiteOnly names the tests that run only in the release suite (C6, Q2).
	SuiteOnly []string
	// Left gives each known test that did not run, with its reason (CK3.1 S10).
	Left map[string]string
	// Output is the file with the full output of the failed tests; "" for none.
	Output string
	// Skips names the tests that skipped themselves, in one line; "" for none.
	Skips string
	// Printed is all that the runners printed, for a run whose caller wants it.
	Printed string
	serves  map[string][]string // the requirements of each test that serves one (sight)
	failed  []skip              // the languages whose tool did not run
	none    []string            // the languages that SE has no runner for
	built   []string            // the folders of the packages that were only compiled, and build
	asked   []string            // the tests and files that ran for their open finding
	listed  []listing           // what go list said of each Go module, when the run asked it
	// skipped holds the reason of each test, or case of one, that skipped itself.
	skipped map[string]string
}

// skip is a language whose tests did not run, and why.
type skip struct{ lang, cause, remedy string }

// Select runs the tests that the changed files affect (C19 tests_for, F29), the changes being against the commit
// base, and keeps the results for the tree (C10), for every test that the change touches. A language with no selector
// affects none of its tests: a note says its tests run in the release suite (R4).
func Select(x sio.IO, base string, changed []string, tree string) (Outcome, error) {
	x.VCS = sio.OneLook(x.VCS)
	return selectTests(x, AskAll(), base, changed, nil, tree, nil, extra{sure: true})
}

// inTree gives the files of HEAD and the changed ones; one of HEAD can be gone.
func inTree(x sio.IO, changed []string) ([]string, error) {
	committed, err := x.VCS.Files("HEAD")
	return slices.Concat(committed, changed), err
}

// selectTests runs the tests of the ask, then the tool's filter, with the progress lines on progress. But for a named test, a
// test that passed before on the same inputs does not run (S4); nor does a user of a module whose contract suite passes (S8). An ask for every test, or by name, does not look at
// the change: it takes the languages of the whole tree. The tests open run too.
func selectTests(x sio.IO, ask Ask, base string, changed, open []string, tree string, progress io.Writer, more extra) (Outcome, error) {
	files, all := changed, ask.Every || ask.named()
	if all {
		var err error
		if files, err = inTree(x, changed); err != nil {
			return Outcome{}, err
		}
	}
	langs, none := split(files)
	if len(ask.Tests) > 0 { // the names are of Go tests: no other runner is asked, so none can speak for a name that no test has
		langs = slices.DeleteFunc(langs, func(l string) bool { return l != "go" })
	}
	walk := map[string]bool{}
	if !all {
		var err error
		if walk, err = walked(x, base, changed); err != nil {
			return Outcome{}, err
		}
	}
	if !slices.Contains(langs, "go") {
		if in, err := goReach(x, files); err != nil {
			return Outcome{}, err
		} else if in || len(walk) > 0 {
			langs = append(langs, "go")
		}
	}
	o, err := run(x, langs, selection{ask: ask, all: all, base: base, changed: changed, open: open, walk: walk, work: true,
		fresh: !ask.named() && more.proves(), progress: progress, extra: more}, tree)
	if !ask.named() {
		o.Notes, o.none = append(o.Notes, noRunner(none)...), none
	}
	return o, err
}

// noRunnerFor is why the tests of a language with no runner did not run, before the name of the language.
const noRunnerFor = "SE has no test runner for "

// noRunner gives the note of each language SE cannot test (C19 error 1, R4).
func noRunner(langs []string) []cli.Note {
	var out []cli.Note
	for _, l := range langs {
		out = append(out, cli.Note{Cause: l + " tests not run: " + noRunnerFor + l, Remedy: "run them by hand, or name the command that runs them: " + SetCommand})
	}
	return out
}

// All runs every test of every language of the files (the release suite, F15) and keeps the results for the tree.
// The tests of a language SE has no runner for, or whose runner did not run, did not run: a note, and a finding
// chk-042 on the language's first file (C32 error 2). A test that measured nothing here gives one too (F10.a).
func All(x sio.IO, files []string, tree string) (Outcome, error) {
	x.VCS = sio.OneLook(x.VCS)
	langs, none := split(files)
	o, err := run(x, langs, selection{all: true, reuse: true, extra: extra{sure: true}}, tree)
	o.Notes, o.none = append(o.Notes, noRunner(none)...), none
	var skipped []skip
	for _, l := range none {
		off := "/se:cfg set rule." + NotRunRule + ".level off --project --why <why>"
		skipped = append(skipped, skip{l, noRunnerFor + l, "run the " + l + " tests by hand, then run " + off})
	}
	for _, s := range append(skipped, o.failed...) {
		i := slices.IndexFunc(files, func(p string) bool { return language(p) == s.lang })
		o.NotRun = append(o.NotRun, s.lang)
		o.Found = append(o.Found, api.Finding{Rule: NotRunRule, Path: files[i], Severity: "warning",
			Cause: "tests not run: " + s.cause, Remedy: s.remedy})
	}
	o.Found = append(o.Found, measuring(o.Tests, o.skipped)...)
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
	touched := langs
	for _, id := range s.open {
		file, _, _ := strings.Cut(id, "::")
		if l, _ := split([]string{file}); len(l) > 0 && !slices.Contains(langs, l[0]) {
			langs = append(slices.Clip(langs), l[0])
		}
	}
	if len(langs) == 0 {
		if !s.proves() { // a run with flags proves nothing, also where no language is left for it
			return o, nil
		}
		return o, keepResults(x, o.Results)
	}
	if slices.ContainsFunc(langs, func(l string) bool { return l != "go" }) { // a Go test has the hash of its inputs instead
		code, err := Code(x)
		if err != nil {
			return o, err
		}
		o.Code = code
	}
	before := runs(x.Files)
	if s.fresh || s.reuse {
		s.passed = passedIn(before)
	}
	start, now := x.Clock.Now(), x.VCS // now: the repository after the last program that ran
	var all ran
	for _, l := range langs {
		var r ran
		err := cli.Slow(x.Clock, s.progress, start, l+" tests", func() (err error) {
			if slices.Contains(touched, l) {
				r, err = adapters()[l](x, s)
			}
			if err != nil {
				return err
			}
			return r.again(x, s, l)
		})
		switch {
		case r.after != nil:
			now = r.after
		case l != "go" && !errors.Is(err, sio.ErrNotInstalled): // its tests can have written files. One look serves them all
			now = sio.OneLook(x.VCS)
		}
		switch {
		case errors.Is(err, sio.ErrNotImplemented):
			return o, err
		case err != nil && !hasTests(x, s, l) && !(s.all && s.ask.All && o.files(x, s.changed, l)):
			continue
		case err != nil:
			cause, remedy, ok := strings.Cut(err.Error(), "; remedy: ") // the form of the programs door
			switch {
			case tools()[l] != "" && errors.Is(err, sio.ErrNotInstalled) && strings.HasPrefix(cause, tools()[l]+" "): // a tool of the project, which SE does not bring
				remedy = "install " + tools()[l] + ", or name the command that runs the project's tests: " + SetCommand
			case !ok:
				remedy = "RUNME setup repair"
			}
			o.Notes = append(o.Notes, cli.Note{Cause: l + " tests not run: " + cause, Remedy: remedy + ", then se test"})
			o.failed = append(o.failed, skip{l, cause, remedy})
			if !errors.Is(err, sio.ErrNotInstalled) {
				o.Stopped = append(o.Stopped, l+" tests not run: "+cause)
			}
			all.add(r) // what it ran before it stopped
			continue
		}
		if s.all && l != "go" && r.total == 0 && len(r.tests) == 0 && hasTests(x, s, l) { // a run of every test that ran none
			none := skip{l, tools()[l] + " found no test in the project's test files", "check the test files and the settings of " + tools()[l]}
			o.Notes = append(o.Notes, cli.Note{Cause: l + " tests not run: " + none.cause, Remedy: none.remedy + ", then se test --all"})
			o.failed = append(o.failed, none)
			continue
		}
		all.add(r)
	}
	o.Total, o.Reused, o.SuiteOnly, o.Left, o.Tests = all.total, all.reused, all.suiteOnly, all.left, all.tests
	o.built, o.asked, o.skipped, o.OverTime, o.listed = all.built, all.asked, all.skipped, all.overTime, all.listed
	o.Selected, o.Printed = len(o.Tests), all.printed
	if slices.Contains(langs, "python") && !s.all && s.ask.All && len(o.failed) == 0 {
		o.Held = held(x, o.Tests)
	}
	for _, t := range o.Tests {
		switch t.Result {
		case "pass":
			o.Passed++
		case "fail":
			o.Failed++
		}
	}
	o.Took, x.VCS = x.Clock.Now().Sub(start), now
	o.SkippedUnaffected = max(o.Total-o.Selected, 0)
	if o.Skips = skipLine(all.skipped); o.Skips != "" {
		o.Notes = append(o.Notes, cli.Note{Cause: o.Skips, Remedy: "give each what its reason names, then se test <test>"})
	}
	if !s.proves() {
		o.Notes = append(o.Notes, s.ask.noCase(o.Tests)...)
		return o, nil
	}
	markFlaky(before, o.Tests)
	var err error
	if o.Output, err = keepOutput(x, o.Results); err != nil {
		return o, err
	}
	for _, cause := range o.OverTime {
		o.Notes = append(o.Notes, cli.Note{Cause: cause, Remedy: o.Read(OverTimeRemedy)})
	}
	if state.Mode(x) != "SE" {
		return o, nil
	}
	seen, err := sees(x, "")
	if err != nil {
		return o, err
	}
	o.serves = seen.serves
	return o, keepSeen(x, o.Results, &seen)
}

// OverTimeRemedy is what helps after a package reached its time limit.
const OverTimeRemedy = "run them again when the machine is less busy; GOFLAGS=-timeout=60m gives them more time, and a test that hangs needs a fix"

// Usage names the forms of se test.
const Usage = "se test, se test --all, se test <test, file or folder>..., each also with --dry-run, or with -v and with -- <flags of the runner>, se test --update <golden test>..., " +
	"se test --mutate [<file, folder or file::Func>...], se test --leg <path>... [--since <commit>], or se test --checks [<name>...]"

// listed is the number of passed tests up to which se test names each.
const listed = 50

// Test is `se test` (C19, CK3.1). With no argument it runs the tests that the files changed since HEAD touch. --all
// asks for every test. Neither runs a test with a pass kept for its inputs, nor a user of a module whose contract
// suite passes (DEC-8g). A name asks for a test id ("<file>::<Test>"), a test file or a folder: its tests run, changed
// or not. With no name, a test with an open finding runs too, changed or not. A suite-only test never runs here (C6). --update renews the golden files of the named tests first. The
// results are kept for the tree they ran on (C10): HEAD's commit, with the hash of the changes when there are any.
// Each test that ran reports to E6 (C05, F27): a failed test is the error finding chk-034; a pass closes it, and chk-003 of a
// test that had none since a change; a test with two results on the same inputs is the note chk-004. The exit
// code is 1 when a test failed. A long run prints a progress line on progress at least once a minute (C43 use 8, Q15). --mutate tries breaks of the code
// in place of that: which of them no test sees (mutaterun.go). --leg runs nothing: it says whether the change since
// --since (HEAD) reaches a platform leg of the named paths (leg.go). --dry-run names the tests that would run, and runs
// none (preview.go). --checks runs the checks of the project beyond the tests (list.go); a run for a change runs the quick ones that it touches,
// and names the others.
func Test(x sio.IO, args []string, progress io.Writer) cli.Answer {
	ask, update, mutate, asLeg, dry, since := AskAll(), false, false, false, false, ""
	args, more := flagsOf(args)
	if len(args) > 0 && args[0] == "--checks" {
		return runList(x, args[1:], progress)
	}
	for i, a := range args {
		switch {
		case i > 0 && args[i-1] == "--since":
			since = a
		case a == "--since" && i+1 < len(args):
		case a == "--leg":
			asLeg = true
		case a == "--all":
			ask.Every = true
		case a == "--update":
			update = true
		case a == "--mutate":
			mutate = true
		case a == "--dry-run":
			dry = true
		case strings.HasPrefix(a, "-"):
			return cli.Refuse(errid.CliUsage, "unknown option "+a, Usage)
		default:
			ask = ask.with(x, strings.ReplaceAll(a, `\`, "/")) // a Windows shell completes a path with backslashes
		}
	}
	switch {
	case (len(more.flags) > 0 || len(ask.Cases) > 0) && (asLeg || dry || update || mutate):
		return cli.Refuse(errid.CliUsage, "flags for the runner and a case of a test go with a run of tests alone", Usage)
	case asLeg && (len(ask.Names) == 0 || ask.Every || update || mutate), !asLeg && since != "":
		return cli.Refuse(errid.CliUsage, "--leg takes the paths of the leg, and --since goes with it", "se test --leg <path>... [--since <commit>]")
	case asLeg:
		return leg(x, ask.Names, cmp.Or(since, "HEAD"))
	case dry && (update || mutate):
		return cli.Refuse(errid.CliUsage, "--dry-run runs nothing, so it does not go with --update or --mutate", Usage)
	}
	if update && !ask.named() {
		return cli.Refuse(errid.CliUsage, "--update with no test named", "se test --update <golden test>...")
	}
	live := x.VCS
	x.VCS = sio.OneLook(live) // until the tests ran
	changed, err := x.VCS.Changed("HEAD")
	if err != nil {
		if _, none := x.VCS.Tip("HEAD"); errors.Is(none, sio.ErrNotFound) && state.InRepo(x.VCS) {
			return cli.Refuse(errid.TestselNoCommit, "the repository has no commit yet, and se test compares with the last one", "make the first commit, then se test")
		}
		return cli.Refuse(errid.VcNoRepository, err.Error(), "run se test in a Git repository with a commit")
	}
	if dry {
		return preview(x, ask, changed)
	}
	if mutate {
		x.VCS = live // it changes files itself
		return mutateAnswer(x, ask, update, changed, progress)
	}
	var lines []string
	if update {
		var renewed []string
		var r Outcome
		if renewed, r, changed, err = renew(x, ask, changed); err != nil {
			return cli.Fail(errid.TestselFailed, "cannot renew the golden files ("+err.Error()+")", Usage)
		}
		if ids := r.FailedIDs(); len(renewed) == 0 && len(ids) > 0 {
			return cli.Refuse(errid.TestselRed, fmt.Sprintf("no golden file renewed: %d %s failed: %s", len(ids), plural(len(ids), "test"), Brief(ids)),
				r.Read("fix them, then se test --update again"))
		}
		if len(renewed) == 0 {
			return cli.Refuse(errid.TestselGoldenNone, "no golden file renewed: "+ask.String()+" wrote no file, or its content is the same",
				"name a golden test: its failure names the command")
		}
		lines = append(lines, "renewed: "+strings.Join(renewed, ", "))
	}
	if update {
		x.VCS = sio.OneLook(live) // it wrote files
	}
	tree, err := treeOf(x, changed)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the changed files ("+err.Error()+")", "se test")
	}
	var again []string
	if ask.All { // no hub, no findings: the end says so
		open, _ := checks.Open(x)
		again = openIDs(open.Findings)
	}
	more.partly = len(ask.Cases) > 0
	if x.Hub != nil && more.proves() { // it starts while the tests run, for what comes after them needs it
		up := make(chan bool)
		go func() { defer close(up); _, _ = x.Hub.Port(sentinelname.ModuleName) }()
		defer func() { <-up }()
	}
	o, err := selectTests(x, ask, "HEAD", changed, again, tree, progress, more)
	x.VCS = live
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return cli.Stub()
	case err != nil:
		return cli.Fail(errid.TestselResultsUnkept, "cannot run the tests, or keep their results ("+err.Error()+")", "se test")
	}
	if !more.proves() {
		// what it says holds for this run alone
	} else if err := KeepFindings(x, o); err != nil { // the report of a long run comes out all the same
		o.Notes = append(o.Notes, cli.Note{Cause: "the findings of these tests are not kept (" + err.Error() + ")",
			Remedy: "se test, when se status answers"})
	} else if err := publish(x, o.Tests); err != nil {
		o.Notes = append(o.Notes, cli.Note{Cause: "the results of these tests are not told to the other parts of SE (" + err.Error() + ")",
			Remedy: "se test, when se status answers"})
	}
	scope := fmt.Sprintf("changed: %d %s", len(changed), plural(len(changed), "file"))
	if !ask.All {
		scope = "asked: " + ask.String() + "; " + scope
	}
	missing := slices.DeleteFunc(slices.Clone(ask.Names), func(n string) bool { return len(o.failed) > 0 || o.knows(n) })
	if len(ask.Tests) > 0 && len(o.failed) == 0 {
		if missing = append(missing, o.lacks(ask.Tests)...); o.Selected == 0 {
			missing = strings.Fields(ask.String())
		}
	}
	if len(missing) > 0 && o.Selected == 0 && o.Printed == "" { // a run of benchmarks alone has no test, and prints
		return cli.Refuse(errid.TestselUnknown, "no test matches "+strings.Join(missing, " "), "name a test, a test file or a folder by its path from the top of the repository")
	}
	head := fmt.Sprintf("%d selected", o.Selected)
	if o.Total > 0 {
		head += fmt.Sprintf(" of %d", o.Total)
	}
	lines = append(lines, o.ranNothing(x, ask, changed)+head+" ("+scope+")"+Line(o)+o.stillPassed()+o.byKept())
	if !more.proves() {
		lines = append(lines, more.says(ask))
	}
	lines = append(lines, testLines(o)...)
	lines = append(lines, slowLine(o)...)
	lines = append(lines, leftLines(o.Left)...)
	if left := o.suiteLeft(); left != "" {
		lines = append(lines, left)
	}
	var listed Checked
	if !ask.named() && more.proves() {
		if listed, err = Checks(x, changed, WithChange); err != nil {
			listed.Red = []cli.Note{{Cause: "cannot run the checks of the project (" + err.Error() + ")", Remedy: "correct " + ListPath}}
		}
		if l := listed.Line(); l != "" {
			lines = append(lines, l)
		}
	}
	var own string // the test command of the project
	var red *cli.Note
	if ask.Every && more.proves() {
		if own, red, err = everyTest(x, o); err != nil {
			return cli.Fail(errid.TestselResultsUnkept, "cannot keep the result of the project's test command ("+err.Error()+")", "se test --all")
		}
		if own != "" {
			lines = append(lines, own)
		}
	}
	var traced []string // last: the test command of the project gives results too
	switch {
	case !more.proves():
	case ask.named() && !ask.Every:
		traced = o.servedLines()
	default:
		if traced, err = traceLines(x); err != nil {
			return cli.Fail(errid.ChecksTraceUnread, "cannot check the requirements ("+err.Error()+")", "se check --trace")
		}
	}
	if more.shows() {
		lines = append(lines, "printed:", strings.TrimRight(o.Printed, "\n"))
	}
	a := Tell(cli.Result(strings.Join(append(lines, traced...), "\n")), o)
	if red != nil {
		a = a.Warn(red.Cause, red.Remedy+", then se test --all")
	}
	for _, n := range listed.Red {
		a = a.Warn(n.Cause, n.Remedy)
	}
	switch {
	case o.Failed > 0 || red != nil || len(listed.Red) > 0 || len(o.OverTime) > 0: // a script and a chain with && stop here
		a.Exit = exitFailed
	case checks.ExitsRed(x):
		a.Exit = o.exit(x, ask, changed)
	}
	if len(missing) > 0 {
		a = a.Warn("not run: no test matches "+strings.Join(missing, " "), "name it by its path from the top of the repository")
	}
	return a
}

// knows says whether the run met a test that the name names.
func (o Outcome) knows(name string) bool {
	a := Ask{Names: []string{name}}
	if slices.ContainsFunc(o.Tests, func(t Result) bool { return a.Wants(t.ID) }) {
		return true
	}
	for id := range o.Left {
		if a.Wants(id) {
			return true
		}
	}
	return false
}

// lacks gives those of the bare names of tests that no test of the run has.
func (o Outcome) lacks(names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(n string) bool {
		return slices.ContainsFunc(o.Tests, func(t Result) bool { return strings.HasSuffix(t.ID, "::"+n) })
	})
}

// renew runs the Go tests of the ask with -update, which write their golden files. It gives the files whose content
// changed (also a file that is as in HEAD again), the run, and the files now changed since HEAD. The run counts only
// when it renewed nothing: the normal run after it judges.
func renew(x sio.IO, ask Ask, changed []string) (renewed []string, o Outcome, now []string, err error) {
	before := map[string]string{}
	for _, p := range changed {
		if before[p], err = filesHash(x.Files, []string{p}); err != nil {
			return nil, o, nil, err
		}
	}
	r, err := goTests(x, selection{ask: ask, all: true, work: true, update: true, changed: changed})
	if err != nil {
		return nil, o, nil, err
	}
	if now, err = sio.OneLook(x.VCS).Changed("HEAD"); err != nil {
		return nil, o, nil, err
	}
	for _, p := range slices.Compact(slices.Sorted(slices.Values(slices.Concat(changed, now)))) {
		sum, err := filesHash(x.Files, []string{p})
		if err != nil {
			return nil, o, nil, err
		}
		if before[p] != sum {
			renewed = append(renewed, p)
		}
	}
	o.Tests = r.tests
	if o.Tree, err = treeOf(x, now); err == nil {
		o.Output, err = keepOutput(x, o.Results)
	}
	return renewed, o, now, err
}

// AfterChange is what E7 says after a tool call changed the file p: the tests it affects with no pass kept, as
// findings (F27), and, when the project allows background runs, the line that they run once their inputs are quiet
// (CK3.3). Nothing starts here: the Background element starts the runs at a turn of the minute.
func (k *Kept) AfterChange(x sio.IO, _, p string) ([]api.Finding, string) {
	found, line, _ := k.afterChange(x, p)
	return found, line
}

// afterChange is AfterChange, with the error of a tree that go cannot list. In the middle of an edit that is no reason to speak.
func (k *Kept) afterChange(x sio.IO, p string) ([]api.Finding, string, error) {
	found, err := k.pending(x, p)
	if no := (noStart{}); errors.As(err, &no) { // the daemon knows the PATH of a session from its start only
		return nil, "warning: SE cannot say which tests the change of " + p + " affects (" + no.Error() +
			"; when go is there: start a new session, which gives SE its PATH)", nil
	}
	return found, effectiveMode(x).Line(len(found)), err
}

// EditWait is how long the answer to an edit waits for the tests that the edit affects. Go says it in tens of
// milliseconds as a rule, but its first list can take half a minute on a machine that looks at each file it opens.
const EditWait = time.Second

// Soon is AfterChange for the daemon, which lives on after the hook. An answer that is not there within EditWait does not
// hold the agent: the line says that it comes, and late gets it then, once. It is looked up anew before that, for the
// agent can have run the tests since.
func (k *Kept) Soon(x sio.IO, p string, late func(found []api.Finding, line string)) ([]api.Finding, string) {
	type said struct {
		found []api.Finding
		line  string
		err   error
	}
	look := func() (s said) {
		if broke := host.Caught(func() { s.found, s.line, s.err = k.afterChange(x, p) }); broke != nil {
			s.err = broke
		}
		return s
	}
	got := make(chan said, 1)
	go func() { got <- look() }()
	select {
	case s := <-got:
		return s.found, s.line
	case <-x.Clock.After(EditWait):
	}
	go func() {
		<-got
		s := look()
		if s.err != nil {
			s.line = "SE cannot say which tests the change of " + p + " affects (" + s.err.Error() + "); remedy: se test, which runs them"
		}
		late(s.found, s.line)
	}()
	return nil, "[SE] not checked yet: which tests the change of " + p + " affects. SE looks on, and says it with one of your next calls"
}

// effectiveMode reads the mode from settings/effective on the hub as the instance checks.
func effectiveMode(x sio.IO) Mode {
	v := sio.Value{Name: SettingsName}
	if x.Hub != nil {
		if port, err := x.Hub.Port(sentinelname.ModuleName); err == nil {
			if got, err := port.Read(SettingsName); err == nil {
				v = got
			}
		}
	}
	return ReadMode(v)
}

// pending gives the findings of the Go tests that the changed file p affects and that have no pass kept for their
// inputs (F27): the PostToolUse hook reports them. None outside an SE project, and with the error when go does not run. A test
// that the work adds has none until it ran once: whoever writes it can have no pass yet. se push runs it in any case.
func (k *Kept) pending(x sio.IO, p string) ([]api.Finding, error) {
	if language(p) != "go" || state.Mode(x) != "SE" {
		return nil, nil
	}
	last := runs(x.Files)
	s := selection{changed: []string{p}, fresh: true, work: true, dry: true, passed: passedIn(last), kept: k}
	y := x
	y.Files = k.view(x, p)
	r, err := goTests(y, s)
	if err != nil {
		return nil, err
	}
	ran, texts := idsOf(last), map[string]string{}
	r.tests = slices.DeleteFunc(r.tests, func(t Result) bool { return !ran[t.ID] && added(x, texts, t.ID) })
	return slices.DeleteFunc(leveled(x, findings(r.tests)), func(f api.Finding) bool { return f.Severity == "" }), nil
}

// idsOf gives the tests that have a result in one of the runs.
func idsOf(kept []Results) map[string]bool {
	out := map[string]bool{}
	for _, r := range kept {
		for _, t := range r.Tests {
			out[t.ID] = true
		}
	}
	return out
}

// added says whether the last commit has no test id. Where Git does not say it, the test counts as an old one. texts holds the files of
// that commit that were asked for, each once: "" for one that it does not have.
func added(x sio.IO, texts map[string]string, id string) bool {
	file, name, _ := strings.Cut(id, "::")
	text, asked := texts[file]
	if !asked {
		b, err := x.VCS.Show("HEAD", file)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			b = []byte(anyTest)
		}
		text = string(b)
		texts[file] = text
	}
	return text != anyTest && !strings.Contains(text, "\nfunc "+name+"(")
}

// anyTest stands for the text of a file of which Git does not say what it holds.
const anyTest = "?"

// Line gives the results of a run that ran tests: "; 34 passed in 9 s", with the failed ones; "" for none.
func Line(o Outcome) string {
	if o.Selected == 0 {
		return o.silent()
	}
	s := fmt.Sprintf("; %d passed", o.Passed)
	if o.Failed > 0 {
		s += fmt.Sprintf(", %d failed", o.Failed)
	}
	late := 0
	for _, t := range o.Tests {
		if t.Result == "stopped" {
			late++
		}
	}
	if late > 0 {
		s += fmt.Sprintf(", %d not finished", late)
	}
	if n := o.Selected - o.Passed - o.Failed - late; n > 0 {
		s += fmt.Sprintf(", %d not run", n)
	}
	return s + fmt.Sprintf(" in %.0f s", o.Took.Seconds()) + o.silent()
}

// byKept says that the tests were chosen by a list of the packages that go gave to an earlier run; "" when go was asked.
func (o Outcome) byKept() string {
	if slices.ContainsFunc(o.listed, func(l listing) bool { return l.kept }) {
		return "; chosen by the list of packages that go gave before"
	}
	return ""
}

// silent names the languages whose tests did not run at all: no count holds them. "" for none.
func (o Outcome) silent() string {
	var ls []string
	for _, f := range o.failed {
		ls = append(ls, f.lang)
	}
	ls = append(ls, o.none...)
	if len(ls) == 0 {
		return ""
	}
	return "; " + strings.Join(ls, " and ") + " tests not run"
}

// Tell adds the notes of a run to the answer as warnings, and one warning that names the failed tests.
func Tell(a cli.Answer, o Outcome) cli.Answer {
	for _, n := range o.Notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if ids := o.FailedIDs(); len(ids) > 0 {
		a = a.Warn(fmt.Sprintf("%d %s failed: %s", len(ids), plural(len(ids), "test"), Brief(ids)), o.Read("fix them, then se test"))
	}
	return a
}

// Read puts the file with the full output of the failed tests, when there is one, before the rest of a remedy.
func (o Outcome) Read(then string) string {
	if o.Output == "" {
		return then
	}
	return "read " + o.Output + ", " + then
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
	head, err := x.VCS.Tip("HEAD")
	if err != nil {
		return "", err
	}
	if len(changed) == 0 {
		return head, nil
	}
	sum, err := filesHash(x.Files, changed)
	if err != nil {
		return "", err
	}
	return head + "-" + sum[:12], nil
}

// filesHash is the hash of the files, each by its path and bytes; a file that is gone counts as empty, and so does a
// repository inside this one (a path that ends in "/").
func filesHash(f sio.Files, paths []string) (string, error) {
	var b strings.Builder
	for _, p := range paths {
		one := hashed{sum: hash(nil)}
		if !strings.HasSuffix(p, "/") {
			if one = sio.Told(f, "hash", p, hashOf); one.err != nil {
				return "", one.err
			}
		}
		fmt.Fprintf(&b, "%s\x00%s\x00", p, one.sum)
	}
	return hash([]byte(b.String())), nil
}

// hashed is the hash of one file, or why it does not read.
type hashed struct {
	sum string
	err error
}

func hashOf(b []byte, err error) hashed {
	if errors.Is(err, sio.ErrNotFound) {
		b, err = nil, nil
	}
	return hashed{hash(b), err}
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
