package testsel

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
)

// OnPush runs the tests that the merged tree id affects (C19, C10), the test command of the project and its checks, and compares
// the code with the elements when that is a green point. said tells what ran, and own what the test command gave: the line of the
// push begins and ends with them. stop holds each thing that stops the push, and no why the tests themselves do not let it through.
func OnPush(x sio.IO, main, work, base, id string, changed []string) (said, own string, stop, notes []cli.Note, no *cli.Answer) {
	end := func(a cli.Answer) (string, string, []cli.Note, []cli.Note, *cli.Answer) {
		return said, own, stop, nil, &a
	}
	command, err := Command(x)
	if err != nil {
		return end(cli.Fail(errid.TestselFailed, "cannot read which command runs the project's tests ("+err.Error()+")", "se state says what is wrong with the process; then se push again"))
	}
	code := "" // the code on which the command passed
	if command != "" {
		ran, on, red, err := RunCommand(x, command)
		code = on
		switch {
		case err != nil:
			return end(cli.Fail(errid.TestselResultsUnkept, "cannot keep the result of the project's tests ("+err.Error()+")", "se push again"))
		case red != nil:
			stop = []cli.Note{{Cause: red.Cause, Remedy: red.Remedy + ", commit, then se push"}}
		case ran:
			own = ", the project's tests pass (" + command + ")"
		default:
			own = ", the project's tests passed on this code before (" + command + ")"
		}
	}
	passed := command != "" && len(stop) == 0
	run, err := Select(x, base, changed, id)
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return end(cli.Stub())
	case err != nil:
		return end(cli.Fail(errid.TestselFailed, "cannot run the tests of the merged tree ("+err.Error()+")", "se push again"))
	}
	if err := KeepFindings(x, run); err != nil {
		return end(cli.Fail(errid.StateWrite, "cannot keep the findings of the tests ("+err.Error()+")", "se push again"))
	}
	if run.Selected > 0 {
		if run.Results, err = ResultsFor(x.Files, id); err != nil {
			return end(cli.Refuse(errid.TestselResultsNone, err.Error(), "se test, then se push"))
		}
	}
	if command == "" || run.Selected > 0 { // else the line tells of the command alone
		said = ", " + run.Said()
	}
	if ids := run.FailedIDs(); len(ids) > 0 {
		return end(cli.Refuse(errid.TestselRed, fmt.Sprintf("%d of %d selected tests fail on the merged tree (%s)", run.Failed, run.Selected, cli.Brief(ids)),
			run.Read("merge "+main+" into "+work+", make the tests pass, commit, then se push")).Log(fmt.Sprintf("tests_failed=%d", run.Failed)))
	}
	if len(run.OverTime) > 0 {
		return end(cli.Refuse(errid.TestselStopped, strings.Join(run.OverTime, "; ")+" (on the merged tree)", run.Read(overTimeRemedy+"; then se push")))
	}
	listed, err := Checks(x, changed, WithChange, WithPush)
	if err != nil {
		return end(cli.Refuse(errid.TestselFailed, "cannot run the checks of the project ("+err.Error()+")", "correct "+ListPath+", then se push"))
	}
	if l := listed.Line(); l != "" {
		said += ", " + l
	}
	for _, n := range listed.Red {
		stop = append(stop, cli.Note{Cause: n.Cause, Remedy: n.Remedy + ", commit, then se push"})
	}
	green, told, err := GreenPoint(x, run, changed, passed)
	if id, cause, remedy, ok := api.AsRefusal(err); ok { // as of a process model that does not load
		return end(cli.Refuse(id, cause, remedy))
	}
	if err != nil {
		return end(cli.Fail(errid.TestselFailed, "cannot compare the code with the elements ("+err.Error()+")", "make go list ./... run in each Go module, then se push"))
	}
	for _, f := range green {
		n := cli.Note{Cause: f.Severity + " " + f.Rule + " in " + f.Path + ": " + f.Cause, Remedy: f.Remedy}
		switch f.Severity {
		case "critical", "error":
			stop = append(stop, n)
		case "warning":
			told = append(told, n)
		}
	}
	notes = run.Notes
	if why := run.Unproven(changed); command != "" || len(run.Stopped) == 0 && why != "" { // the test command stands for the languages that did not run
		notes = slices.DeleteFunc(slices.Clone(notes), func(n cli.Note) bool { return strings.Contains(n.Cause, " tests not run: ") })
		if command == "" {
			notes = append(notes, cli.Note{Cause: why, Remedy: SetCommand})
		}
	}
	switch {
	case passed:
		switch moved, err := AllPass(x, code); {
		case err != nil:
			return end(cli.Fail(errid.StateWrite, "cannot close the findings of the tests ("+err.Error()+")", "se push again"))
		case moved != nil:
			told = append(told, *moved)
		}
	case command == "" && len(run.Stopped) > 0: // nobody knows whether the tests pass
		return end(cli.Refuse(errid.TestselStopped, strings.Join(run.Stopped, "; ")+" (on the merged tree)",
			"merge "+main+" into "+work+", make se test run them, or name the command that runs them: "+SetCommand+"; commit, then se push"))
	}
	return said, own, stop, append(notes, told...), nil
}

// Refuse refuses a release whose suite failed or did not end; it answers Done for the others. open refuses it before that. Failed suite-only
// tests are logged as suite-only=<ids> on either refusal, so the next se retro is an overhaul (C32 use 5, F25).
func (o Outcome) Refuse(open cli.Answer) cli.Answer {
	a, ids := open, o.FailedIDs()
	switch {
	case a.Kind != cli.Done:
	case len(ids) > 0:
		a = cli.Refuse(errid.TestselRed, fmt.Sprintf("the release suite failed: %d of %d tests (%s)", len(ids), o.Selected, cli.Brief(ids)),
			"make them pass on a work branch, se push, then se release")
	case len(o.OverTime) > 0:
		a = cli.Refuse(errid.TestselStopped, "the release suite did not end: "+strings.Join(o.OverTime, "; "), overTimeRemedy+"; then se release")
	default:
		return a
	}
	if only := o.suiteOnlyFailed(); len(only) > 0 {
		a = a.Log("suite-only=" + strings.Join(only, ","))
	}
	return a
}

// Report gives the lines of a release report on its suite: what ran, and what did not.
func (o Outcome) Report() (lines []string) {
	if o.Selected > 0 {
		lines = append(lines, fmt.Sprintf("tests: %d run, %d reused (passed on the same files)", o.Selected-o.Reused, o.Reused))
	}
	if only := o.suiteOnlyFailed(); len(only) > 0 { // the next se retro is an overhaul (F25)
		lines = append(lines, "suite-only test failed: "+strings.Join(only, ", ")+"; overhaul due: run se retro")
	}
	if len(o.NotRun) > 0 { // only when the person switched chk-042 off
		lines = append(lines, "tests not run: "+strings.Join(o.NotRun, ", "))
	}
	if o.Skips != "" {
		lines = append(lines, o.Skips)
	}
	return lines
}

// suiteOnlyFailed gives the failed tests that run only in the release suite.
func (o Outcome) suiteOnlyFailed() []string {
	return slices.DeleteFunc(o.FailedIDs(), func(id string) bool { return !slices.Contains(o.SuiteOnly, id) })
}

// InPlaceOf gives what the suite of a release says of the tests that did not run: its findings take the place of the open ones (C32 error 2).
func (o Outcome) InPlaceOf(open []checks.Finding) (fs []checks.Finding) {
	for _, f := range open {
		if f.Rule == NotRunRule {
			fs = append(fs, api.Closed(f.Rule, f.Path))
		}
	}
	return append(fs, o.Found...)
}
