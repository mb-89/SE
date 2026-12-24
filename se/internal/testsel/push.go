package testsel

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
)

// This file is what a push and a release ask of the tests, each in one question.

// Push runs the tests that the merge commit id of the branch work into main at the commit base affects (C19, C10); it is checked out, and changed are
// its files. Then come the test command of the project and its checks, and the code is compared with
// the elements when that is a green point. said and own are for the line of the push: the tests and checks, then the command.
// stop holds what stops the push, and notes what it only tells. no is the answer when the tests do not let it through.
func Push(x sio.IO, main, work, base, id string, changed []string) (said, own string, stop, notes []cli.Note, no *cli.Answer) {
	end := func(a cli.Answer) (string, string, []cli.Note, []cli.Note, *cli.Answer) {
		return said, own, stop, nil, &a
	}
	red := func(cause, remedy string) {
		stop = append(stop, cli.Note{Cause: cause, Remedy: remedy + ", commit, then se push"})
	}
	command, err := Command(x)
	if err != nil {
		return end(cli.Fail(errid.TestselFailed, "cannot read which command runs the project's tests ("+err.Error()+")", "se state says what is wrong with the process; then se push again"))
	}
	code := "" // the code on which the command passed
	if command != "" {
		ran, on, no, err := RunCommand(x, command)
		code = on
		switch {
		case err != nil:
			return end(cli.Fail(errid.TestselResultsUnkept, "cannot keep the result of the project's tests ("+err.Error()+")", "se push again"))
		case no != nil:
			red(no.Cause, no.Remedy)
		case ran:
			own = ", the project's tests pass (" + command + ")"
		default:
			own = ", the project's tests passed on this code before (" + command + ")"
		}
	}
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
		return end(cli.Refuse(errid.TestselRed, fmt.Sprintf("%d of %d selected tests fail on the merged tree (%s)", run.Failed, run.Selected, Brief(ids)),
			run.Read("merge "+main+" into "+work+", make the tests pass, commit, then se push")).Log(fmt.Sprintf("tests_failed=%d", run.Failed)))
	}
	if len(run.OverTime) > 0 {
		return end(cli.Refuse(errid.TestselStopped, strings.Join(run.OverTime, "; ")+" (on the merged tree)", run.Read(OverTimeRemedy+"; then se push")))
	}
	passed := command != "" && len(stop) == 0
	listed, err := Checks(x, changed, WithChange, WithPush)
	if err != nil {
		return end(cli.Refuse(errid.TestselFailed, "cannot run the checks of the project ("+err.Error()+")", "correct "+ListPath+", then se push"))
	}
	if l := listed.Line(); l != "" {
		said += ", " + l
	}
	for _, n := range listed.Red {
		red(n.Cause, n.Remedy)
	}
	green, told, err := GreenPoint(x, run, changed, passed)
	if rule, cause, remedy, ok := api.AsRefusal(err); ok { // as of a process model that does not load
		return end(cli.Refuse(rule, cause, remedy))
	}
	if err != nil {
		return end(cli.Fail(errid.TestselFailed, "cannot compare the code with the elements ("+err.Error()+")", "make go list ./... run in each Go module, then se push"))
	}
	for _, sev := range []string{"critical", "error", "warning"} { // the critical ones first
		for _, f := range green {
			n := cli.Note{Cause: sev + " " + f.Rule + " in " + f.Path + ": " + f.Cause, Remedy: f.Remedy}
			switch {
			case f.Severity != sev:
			case sev == "warning":
				told = append(told, n)
			default:
				stop = append(stop, n)
			}
		}
	}
	notes = run.Notes
	if command != "" { // it ran the tests, whatever SE's own runner of the language says
		if passed {
			moved, err := AllPass(x, code)
			if err != nil {
				return end(cli.Fail(errid.StateWrite, "cannot close the findings of the tests ("+err.Error()+")", "se push again"))
			}
			if moved != nil {
				told = append(told, *moved)
			}
		}
		notes = run.quiet()
	} else if len(run.Stopped) > 0 { // nobody knows whether the tests pass
		return end(cli.Refuse(errid.TestselStopped, strings.Join(run.Stopped, "; ")+" (on the merged tree)",
			"merge "+main+" into "+work+", make se test run them, or name the command that runs them: "+SetCommand+"; commit, then se push"))
	} else if why := run.unproven(changed); why != "" {
		notes = append(run.quiet(), cli.Note{Cause: why, Remedy: SetCommand})
	}
	return said, own, stop, append(notes, told...), nil
}

// Lines is what the report of a release says of its suite: the tests that ran and those that were reused, and what did not pass or run.
func (o Outcome) Lines() (out []string) {
	if o.Selected > 0 {
		out = append(out, fmt.Sprintf("tests: %d run, %d reused (passed on the same files)", o.Selected-o.Reused, o.Reused))
	}
	if only := o.SuiteOnlyFailed(); len(only) > 0 { // the next se retro is an overhaul (F25)
		out = append(out, "suite-only test failed: "+strings.Join(only, ", ")+"; overhaul due: run se retro")
	}
	if len(o.NotRun) > 0 { // only when the person switched chk-042 off
		out = append(out, "tests not run: "+strings.Join(o.NotRun, ", "))
	}
	if o.Skips != "" {
		out = append(out, o.Skips)
	}
	return out
}

// Refuses refuses a release whose suite failed or did not end; else it answers Done.
func (o Outcome) Refuses() cli.Answer {
	ids := o.FailedIDs()
	switch {
	case len(ids) > 0:
		return cli.Refuse(errid.TestselRed, fmt.Sprintf("the release suite failed: %d of %d tests (%s)", len(ids), o.Selected, Brief(ids)),
			"make them pass on a work branch, se push, then se release")
	case len(o.OverTime) > 0:
		return cli.Refuse(errid.TestselStopped, "the release suite did not end: "+strings.Join(o.OverTime, "; "), OverTimeRemedy+"; then se release")
	}
	return cli.Result("")
}

// SuiteOnlyFailed gives the failed tests that run only in the release suite.
func (o Outcome) SuiteOnlyFailed() []string {
	return slices.DeleteFunc(o.FailedIDs(), func(id string) bool { return !slices.Contains(o.SuiteOnly, id) })
}
