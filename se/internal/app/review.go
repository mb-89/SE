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
	"se/internal/learn"
	"se/internal/state"
	"se/internal/testsel"
	"se/internal/vc"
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
		return refuse("the change since the last review of "+g.ID+" cannot be read ("+err.Error()+")", "check the files that the cause names")
	case !ok && !prepares: // the fixes of a review are logged, or it is the first
		return smallReview(x, s, model), nil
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
		return smallReview(x, s, model), nil
	}
	return []state.Late{{Gate: g, Review: r}}, nil
}

// smallReview gives the review of the change alone that the report of the gate g ends, so that an older yes stands; none for another
// report. An error is no reason to refuse the report: then the person is asked again.
func smallReview(x sio.IO, g state.Step, model []state.Step) []state.Late {
	report, err := outputOf(x, g)
	if err != nil {
		return nil
	}
	l, ok, err := state.StandsAfter(x, model, g, checks.Items, report)
	if err != nil || !ok || !hasPart(report, l.Part()) {
		return nil
	}
	return []state.Late{l}
}

// changedAgain gives a line for each change of a passed chapter that a second agent found right since the last yes of the person to any
// gate, for the text of the next one.
func changedAgain(x sio.IO) ([]string, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return nil, err
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return nil, err
	}
	var out []string
	report := func(from []sio.Commit, yes sio.Trailers) bool { // whether the checkpoint of the report that the yes was for is there
		return slices.ContainsFunc(from, func(c sio.Commit) bool {
			return c.Trailers.Get(vc.TrailerStep) == yes.Get(vc.TrailerStep) && c.Trailers.Get(vc.TrailerOutput) == yes.Get(vc.TrailerOutput)
		})
	}
	marks := vc.Marks(cs)
	var yes sio.Trailers // the last yes of the person to a gate, and what it was for
	for i, c := range marks {
		t := c.Trailers
		if b, ok := wstate.BlessIn(c); ok && b.Own() && yes == nil && gateID.MatchString(t.Get(vc.TrailerStep)) {
			if yes = t; !report(marks[i+1:], t) { // a squash holds both in one
				break
			}
			continue
		}
		if yes != nil && t.Get(vc.TrailerStep) == yes.Get(vc.TrailerStep) && t.Get(vc.TrailerOutput) == yes.Get(vc.TrailerOutput) {
			break // what came before this report stood in the text that they read
		}
		if wstate.ReviewedSince(c) == "" || st.Gate[c.Trailers.Get(vc.TrailerStep)] != wstate.GatePassed {
			continue
		}
		_, what, _ := strings.Cut(c.Trailers.Get(wstate.TrailerReview), ", ")
		if what, err = learn.Scrubbed(x, what); err != nil {
			return nil, err
		}
		if l := "After your yes to " + c.Trailers.Get(vc.TrailerStep) + ": " + what; !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out, nil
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
	res, err := checks.Paths(x, x.Harness.Caller(x.Env).Chat, r.Paths)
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
