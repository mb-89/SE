package app

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel"
	wstate "se/internal/work/state"
)

// This file reviews a late change at a gate that was reviewed before (PS5.4): how big the review is (state.ReviewOf), and that
// what was said stands when the checks are enough.

// reviewOf gives the review of the gate g after a late change; false for a gate that was never reviewed.
func reviewOf(x sio.IO, g state.Step) (state.Review, bool, error) {
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return state.Review{}, false, err
	}
	return state.ReviewOf(x, model, g, checks.Items)
}

// reviewed looks at the end of the step s before its commit. For the preparation of a gate that was passed, it gives the
// review that follows, and refuses the end when only the checks are asked for and they find an error. For the gate itself, it
// refuses a report that says nothing of the change.
func reviewed(x sio.IO, s state.Step, model []state.Step) (late []state.Late, refused *cli.Answer) {
	g, prepares := gateOf(model, s)
	if s.Gate && chapterOf(s) != "" {
		g = s
	} else if !prepares {
		return nil, nil
	}
	refuse := func(cause, remedy string) ([]state.Late, *cli.Answer) {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy+", then se "+s.ID)
		return nil, &a
	}
	r, ok, err := reviewOf(x, g)
	switch {
	case err != nil:
		return refuse("the change of "+g.ID+" cannot be read ("+err.Error()+")", "check the files that the cause names")
	case !ok:
		return nil, nil
	case prepares && r.Size == state.SizeTools:
		if cause, remedy := failing(x, g, model, r); cause != "" {
			return refuse(g.ID+" needs only SE's checks, and they find: "+cause, remedy)
		}
	case !prepares && r.Size == state.SizeDelta:
		report, err := outputOf(x, s)
		if err != nil {
			return refuse("its report cannot be read ("+err.Error()+")", "check "+state.Places(s))
		}
		if !hasPart(report, r.Part()) {
			return refuse(state.Places(s)+" has no part \""+r.Part()+"\" on the change alone: "+r.Why, "the text changed since the reviewer got it, or the heading is missing: give the reviewer the new task, which se "+s.ID+" shows, and let them write it")
		}
	}
	if !prepares {
		return nil, nil
	}
	return []state.Late{{Gate: g, Review: r}}, nil
}

// hasPart says whether the report has the heading with a text below it.
func hasPart(report, heading string) bool {
	at := regexp.MustCompile(`(?m)^#+[ \t]*` + regexp.QuoteMeta(heading) + `\w*[ \t]*$`).FindStringIndex(report)
	if at == nil {
		return false
	}
	body, _, _ := strings.Cut(report[at[1]:], "\n#")
	return len(strings.Fields(body)) >= 3
}

// onlyChecks ends the open gate g without a reviewer when its change needs only the checks; nil when it needs more.
func onlyChecks(x sio.IO, g state.Step, model []state.Step) *cli.Answer {
	r, ok, err := reviewOf(x, g)
	if err != nil || !ok || r.Size != state.SizeTools {
		return nil
	}
	if cause, remedy := failing(x, g, model, r); cause != "" {
		a := cli.Refuse(errid.StateStepIncomplete, g.ID+" needs only SE's checks, and they find: "+cause, remedy+", then se "+g.ID)
		return &a
	}
	line, a := state.Late{Gate: g, Review: r}.Carry(x, model)
	if a == nil {
		done := cli.Result(line)
		a = &done
	}
	return a
}

// failing runs what takes the place of a review: the checks on the changed files, and the test command when a step of the
// chapter names one whose tests pass. It gives the first errors, or "".
func failing(x sio.IO, g state.Step, model []state.Step, r state.Review) (cause, remedy string) {
	if len(r.Paths) == 0 {
		return "", ""
	}
	if cause, remedy = wrong(x, r.Paths); cause != "" {
		return cause, remedy
	}
	for _, s := range state.ChapterSteps(model, g) {
		want, command, err := wstate.TestCommand(s.Holds, x.Files)
		if err != nil || want != "pass" || command == "" {
			continue
		}
		if _, no, err := testsel.RunCommand(x, command); err != nil {
			return "the tests did not run (" + err.Error() + ")", "se test"
		} else if no != nil {
			return no.Cause, no.Remedy
		}
	}
	return "", ""
}

// wrong runs the checks on the files, the trace of what they hold too, and gives the first errors, or "".
func wrong(x sio.IO, files []string) (cause, remedy string) {
	res, err := checks.Paths(x, x.Harness.Caller(x.Env).Chat, files)
	if err != nil {
		return "the checks did not run (" + err.Error() + ")", "se check"
	}
	var causes, remedies []string
	for _, f := range res.Found {
		if f.Severity == "error" || f.Severity == "critical" {
			causes, remedies = append(causes, fmt.Sprintf("%s in %s: %s", f.Rule, f.Path, f.Cause)), append(remedies, f.Remedy)
		}
	}
	if len(causes) > 0 {
		return testsel.Brief(causes), testsel.Brief(slices.Compact(remedies))
	}
	return "", ""
}
