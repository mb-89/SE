package state

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// BlessStep records the bless of the person on the step id in a project without issues: a commit with the lines that the merge
// of a blessed issue has, so that the state of a gate reads one form (wstate.BlessIn). by says how the caller knows that the yes is the person's: vc.ByPerson in a terminal
// of their own, vc.ByWords in the chat. Who is the name that Git commits with, and when is SE's clock.
func BlessStep(x sio.IO, id, by string) cli.Answer { return wordOf(x, id, by, false) }

// FailStep records in the same way that the person says failed.
func FailStep(x sio.IO, id, by string) cli.Answer { return wordOf(x, id, by, true) }

func wordOf(x sio.IO, id, by string, failed bool) cli.Answer {
	model, step, refused := stepFor(x, id, "se "+id)
	if refused != nil {
		return *refused
	}
	name := ""
	if x.Identity != nil {
		var err error
		if name, _, err = x.Identity.Identity(); err != nil {
			return cli.Fail(errid.VcGit, "cannot read Git's identity ("+err.Error()+")", cli.IdentityRemedy)
		}
	}
	if name = strings.Join(strings.Fields(name), " "); name == "" {
		return cli.Refuse(errid.VcGit, "Git has no name of you, so "+id+" cannot say whose verdict it is", cli.IdentityRemedy)
	}
	if by == vc.ByWords { // the chat does not name them, and Git can have the name of the agent there
		name = "the person in the chat"
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se "+id+" again")
	}
	said, err := wstate.SaidOf(step.Holds, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the report of "+id+" ("+err.Error()+")", "run se "+id+" again")
	}
	word, key := said.Word(), vc.TrailerBlessed
	if failed {
		word, key = wstate.Failed, vc.TrailerFailed
	}
	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: key, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)},
		{Key: vc.TrailerBlessedBy, Value: by}}
	for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
		lines = append(lines, sio.Trailer{Key: k, Value: ts.Get(k)})
	}
	if ws := workStep(step); ws.Asked() {
		lines = append(lines, sio.Trailer{Key: vc.TrailerQuestion, Value: ws.Question()})
	}
	c, err := x.VCS.CommitEmpty(id+": "+word, lines)
	if err != nil {
		return cli.Fail(errid.VcGit, "the commit of the verdict failed ("+err.Error()+")", "run se "+id+" again")
	}
	out := []string{fmt.Sprintf("committed %.6s: %s: %s, by %s", c, id, word, name)}
	if !failed {
		for _, f := range said.Fixes {
			out = append(out, "make this fix now, with no second review: "+f)
		}
	}
	return cli.Result(strings.Join(append(out, after(x)...), "\n"))
}

// SaysFailed says whether the person said failed, and no new preparation of the gate came since.
func SaysFailed(x sio.IO, gate Step) (bool, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	for _, c := range vc.Marks(cs) {
		if gate.prepares(c) || gate.isOf(c) && !wstate.Fails(c) {
			return false, err
		}
		if gate.isOf(c) {
			return true, err
		}
	}
	return false, err
}

// Mark names what the step id read and what it wrote, as its checkpoint would.
func Mark(x sio.IO, id string) (string, error) {
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	if i < 0 {
		return "", errors.New("no step " + id)
	}
	ts, err := trailers(x, model, model[i])
	return ts.Get(vc.TrailerInputs) + " " + ts.Get(vc.TrailerOutput), err
}

// OutputAt gives the hash of the output of the step at the commit.
func OutputAt(g sio.VersionControl, commit string, s Step) (string, error) {
	f, err := wstate.AtCommit(g, commit)
	if err != nil {
		return "", err
	}
	return wstate.OutputHash(workStep(s), f)
}

// NoIssue stands in place of the issue in a bless that the person gave in a terminal or in the chat.
const NoIssue = "none"

// FixesLeft gives the listed fixes of the gate, which passed once they are made, whose place in the chapter is still as it was at the yes.
func FixesLeft(x sio.IO, model []Step, gate Step) ([]string, error) {
	said, err := wstate.SaidOf(gate.Holds, x.Files)
	if err != nil || len(said.Fixes) == 0 {
		return nil, err
	}
	yes, ok, err := passedAt(x.VCS, gate)
	if err != nil || !ok {
		return nil, err
	}
	_, es, err := changedSince(x, model, gate, yes)
	return slices.DeleteFunc(said.Fixes, func(f string) bool {
		return slices.ContainsFunc(es, func(e Edit) bool { return namedBy(f, e, ownsOf(model, gate)) })
	}), err
}

// FixesSay names the listed fixes of the gate that are left.
func FixesSay(gate Step, left []string) string {
	return gate.ID + ": " + wstate.WithFixes + "; still to be made, with no second review: " + strings.Join(left, "; ")
}

// Unplaced gives the listed fixes that name no place in the chapter: no file of a step, and no item of the project.
func Unplaced(model []Step, gate Step, fixes []string, all []Item) []string {
	owns := ownsOf(model, gate)
	return slices.DeleteFunc(slices.Clone(fixes), func(f string) bool {
		return slices.ContainsFunc(strings.Fields(f), func(w string) bool { return wstate.OwnerOf(owns, placeForm.FindString(w)) != "" }) ||
			slices.ContainsFunc(all, func(it Item) bool { return it.ID != "" && wordIn(f, it.ID) })
	})
}

// placeForm is a path in a text, without the signs around it and its line.
var placeForm = regexp.MustCompile(`[\w*.-][\w*./-]*[\w/]`)

func ownsOf(model []Step, gate Step) []string {
	var out []string
	for _, s := range ChapterSteps(model, gate) {
		out = append(out, s.Owns...)
	}
	return out
}
