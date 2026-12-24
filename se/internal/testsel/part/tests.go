package part

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/testsel"
	"se/internal/testsel/byhand"
	"se/internal/testsel/words"
)

// Tests is what the other modules ask of the tests. Each names what it needs in an interface of its own (land.Tests), and the program
// hands this in: so a change of the test runner reaches the program alone.
type Tests struct{}

// Judged says whether a run of the tests judges the findings of the rule.
func (Tests) Judged(rule string) bool { return testsel.Judged(rule) }

// Merged runs the tests that the merged tree id affects (C19, C10) and the test command of the project, and compares the code with the
// elements when that is a green point. The answer is one of land.Tests.Merged.
func (Tests) Merged(x sio.IO, main, work, base, id string, changed []string) (a cli.Answer, own string) {
	var red []cli.Note // what stops the push, also when the rest cannot run
	var green []checks.Finding
	stop := func(a cli.Answer) (cli.Answer, string) {
		a.Each, a.Findings = red, green
		return a, own
	}
	command, err := testsel.Command(x)
	if err != nil {
		return stop(cli.Fail(errid.TestselFailed, "cannot read which command runs the project's tests ("+err.Error()+")", "se state says what is wrong with the process; then se push again"))
	}
	code := "" // the code on which the command passed
	if command != "" {
		ran, on, no, err := testsel.RunCommand(x, command)
		code = on
		switch {
		case err != nil:
			return stop(cli.Fail(errid.TestselResultsUnkept, "cannot keep the result of the project's tests ("+err.Error()+")", "se push again"))
		case no != nil:
			red = []cli.Note{{Cause: no.Cause, Remedy: no.Remedy + ", commit, then se push"}}
		case ran:
			own = ", the project's tests pass (" + command + ")"
		default:
			own = ", the project's tests passed on this code before (" + command + ")"
		}
	}
	passed := command != "" && len(red) == 0
	run, err := testsel.Select(x, base, changed, id)
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return stop(cli.Stub())
	case err != nil:
		return stop(cli.Fail(errid.TestselFailed, "cannot run the tests of the merged tree ("+err.Error()+")", "se push again"))
	}
	if err := testsel.KeepFindings(x, run); err != nil {
		return stop(cli.Fail(errid.StateWrite, "cannot keep the findings of the tests ("+err.Error()+")", "se push again"))
	}
	if run.Selected > 0 {
		if run.Results, err = testsel.ResultsFor(x.Files, id); err != nil {
			return stop(cli.Refuse(errid.TestselResultsNone, err.Error(), "se test, then se push"))
		}
	}
	if ids := run.FailedIDs(); len(ids) > 0 {
		return stop(cli.Refuse(errid.TestselRed, fmt.Sprintf("%d of %d selected tests fail on the merged tree (%s)", run.Failed, run.Selected, words.Brief(ids)),
			run.Read("merge "+main+" into "+work+", make the tests pass, commit, then se push")).Log(fmt.Sprintf("tests_failed=%d", run.Failed)))
	}
	if len(run.OverTime) > 0 {
		return stop(cli.Refuse(errid.TestselStopped, strings.Join(run.OverTime, "; ")+" (on the merged tree)", run.Read(testsel.OverTimeRemedy+"; then se push")))
	}
	if command == "" || run.Selected > 0 { // else own tells of the command alone
		a.Result = ", " + run.Said()
	}
	listed, err := testsel.Checks(x, changed, testsel.WithChange, testsel.WithPush)
	if err != nil {
		return stop(cli.Refuse(errid.TestselFailed, "cannot run the checks of the project ("+err.Error()+")", "correct "+testsel.ListPath+", then se push"))
	}
	if l := listed.Line(); l != "" {
		a.Result += ", " + l
	}
	for _, n := range listed.Red {
		red = append(red, cli.Note{Cause: n.Cause, Remedy: n.Remedy + ", commit, then se push"})
	}
	var told []cli.Note
	green, told, err = testsel.GreenPoint(x, run, changed, passed)
	if id, cause, remedy, ok := api.AsRefusal(err); ok { // as of a process model that does not load
		return stop(cli.Refuse(id, cause, remedy))
	}
	if err != nil {
		return stop(cli.Fail(errid.TestselFailed, "cannot compare the code with the elements ("+err.Error()+")", "make go list ./... run in each Go module, then se push"))
	}
	a.Warnings = run.Notes
	switch why := run.Unproven(changed); {
	case command != "": // it ran the tests, whatever SE's own runner of the language says
		a.Warnings = run.Quiet()
		if !passed {
			break
		}
		switch moved, err := testsel.AllPass(x, code); {
		case err != nil:
			return stop(cli.Fail(errid.StateWrite, "cannot close the findings of the tests ("+err.Error()+")", "se push again"))
		case moved != nil:
			told = append(told, *moved)
		}
	case len(run.Stopped) > 0: // nobody knows whether the tests pass
		return stop(cli.Refuse(errid.TestselStopped, strings.Join(run.Stopped, "; ")+" (on the merged tree)",
			"merge "+main+" into "+work+", make se test run them, or name the command that runs them: "+testsel.SetCommand+"; commit, then se push"))
	case why != "":
		a.Warnings = append(run.Quiet(), cli.Note{Cause: why, Remedy: testsel.SetCommand})
	}
	a.Warnings = append(a.Warnings, told...)
	return stop(a)
}

// Suite runs every test of the files of the release tree at tip (the release suite, F15). The answer is one of land.Tests.Suite.
func (Tests) Suite(x sio.IO, files []string, tip string) (cli.Answer, error) {
	run, err := testsel.All(x, files, tip)
	if err != nil {
		return cli.Answer{}, err
	}
	open, err := checks.Open(x)
	if err != nil {
		return cli.Answer{}, err
	}
	var found []api.Finding
	for _, f := range open.Findings { // the tests that did not run now: their findings replace the open ones (C32 error 2)
		if f.Rule == testsel.NotRunRule {
			found = append(found, api.Closed(f.Rule, f.Path))
		}
	}
	return Told(run).Report(append(found, run.Found...)...), nil
}

// Told is what a release reads of the run of every test.
func Told(run testsel.Outcome) cli.Answer {
	ids := run.FailedIDs()
	only := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !slices.Contains(run.SuiteOnly, id) })
	var a cli.Answer
	switch {
	case len(ids) > 0:
		a = cli.Refuse(errid.TestselRed, fmt.Sprintf("the release suite failed: %d of %d tests (%s)", len(ids), run.Selected, words.Brief(ids)),
			"make them pass on a work branch, se push, then se release")
	case len(run.OverTime) > 0:
		a = cli.Refuse(errid.TestselStopped, "the release suite did not end: "+strings.Join(run.OverTime, "; "), testsel.OverTimeRemedy+"; then se release")
	}
	var says []string
	if run.Selected > 0 {
		says = append(says, fmt.Sprintf("tests: %d run, %d reused (passed on the same files)", run.Selected-run.Reused, run.Reused))
	}
	if len(only) > 0 { // the next se retro is an overhaul (F25)
		says = append(says, "suite-only test failed: "+strings.Join(only, ", ")+"; overhaul due: run se retro")
		a = a.Log("suite-only=" + strings.Join(only, ","))
	}
	if len(run.NotRun) > 0 { // only when the person switched chk-042 off
		says = append(says, "tests not run: "+strings.Join(run.NotRun, ", "))
	}
	if run.Skips != "" {
		says = append(says, run.Skips)
	}
	a.Result, a.Warnings = strings.Join(says, "\n"), run.Notes
	return a
}

// Test is se test.
func (Tests) Test(x sio.IO, args []string, progress io.Writer) cli.Answer {
	return testsel.Test(x, args, progress)
}

// Code is the hash of the files that a test can depend on.
func (Tests) Code(x sio.IO) (string, error) { return testsel.Code(x) }

// AllPass closes the findings that wait for a pass, for the test command of the project passed on the code with the hash code.
func (Tests) AllPass(x sio.IO, code string) (*cli.Note, error) { return testsel.AllPass(x, code) }

// Edits gives what the tests say to an edit: at once, and for a daemon, which can tell what comes later. Both use again what the edits
// before them read.
func (Tests) Edits() (after func(x sio.IO, chat, p string) ([]api.Finding, string), soon func(x sio.IO, p string, late func([]api.Finding, string)) ([]api.Finding, string)) {
	kept := new(testsel.Kept)
	return kept.AfterChange, kept.Soon
}

// Calls are the calls that the tests offer the other elements (package api).
func Calls() sio.Calls {
	return sio.Calls{"E7.results_for": testsel.ResultsCall, "E7.io_stale": testsel.IOStaleCall, "E7.holds": testsel.HoldsCall, "E7.os_suite": testsel.OSSuiteCall}
}

// ByHand gives why the test command match passes by hand in the project of x now, or "".
func (Tests) ByHand(x sio.IO, match string) string { return byhand.Why(x, match) }

// Instead gives the line of se test that does what the test command words does in the folder dir, or "".
func (Tests) Instead(x sio.IO, dir string, words []string) string {
	return byhand.Instead(x, dir, words)
}
