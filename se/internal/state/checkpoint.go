package state

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// Version is the SE version that the `SE-Version:` trailer records (F18).
const Version = releases.This

// CommitStep is the end of a step, run by its step target `se <id>` (C02): it commits the changed files, which must all be in the step's
// owned paths or be the element files outside every step (C02 use 3: AGENTS.md, .se/corrections.yaml,
// docs/decisions/), and only them, with the `SE-Step:`, `SE-Version:` and `SE-Inputs:` trailers (the hash of the
// step's inputs, C42). Only E2 commits, on the work branch. A step commits and never pushes, a gate step neither:
// the gate's bless pushes (DEC-U82, VC2.3).
func CommitStep(x sio.IO, stepID string) cli.Answer {
	model, step, refused := stepFor(x, stepID, "se "+stepID)
	if refused != nil {
		return *refused
	}
	changed, err := changes(x.VCS)
	if err != nil {
		return cli.Refuse(err.Error(), "run se "+stepID+" in a Git repository")
	}
	for _, p := range changed {
		if step.owned(p) || elementOnly(model, p) {
			continue
		}
		owner, fix := ownerOf(x.Files, p), "commit it with git (git add "+word(p)+", then git commit)"
		if gone(x.Files, p) {
			fix = "commit its removal with git (git commit -- " + word(p) + ")"
		}
		fix += ", then se " + step.ID
		if other := theOther(model, p); other != nil { // its step would refuse this one's files
			owner = "step " + other.ID
			fix = "git stash push -u -- " + strings.Join(ofOthers(x.Files, model, step, changed), " ") + ", se " + step.ID + ", git stash pop, then se " + other.ID
		}
		return cli.Refuse(fmt.Sprintf("%s is outside the owned paths of step %s; its owner is %s", p, step.ID, owner), fix)
	}
	if len(changed) == 0 {
		held, err := held(x.VCS, step)
		switch {
		case err != nil:
			return cli.Fail("cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		case held:
			return cli.Refuse("nothing to commit: the output of step "+step.ID+" is committed already",
				`if it holds: se step done `+step.ID+` --reason "<why>"`)
		}
		return cli.Refuse("step "+step.ID+" has no output; nothing committed", "write the step's output in "+strings.Join(step.Owns, ", "))
	}
	_, hash, err := Inputs(wstate.InGit(x.VCS, x.Files), model, step)
	if err != nil {
		return cli.Fail("cannot read the inputs of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
	}
	id, err := x.VCS.Commit("step "+step.ID, trailers(step.ID, hash), changed)
	if err != nil {
		return cli.Fail("checkpoint commit failed ("+err.Error()+")", "run se "+step.ID+" again")
	}
	n := fmt.Sprintf("%d files", len(changed))
	if len(changed) == 1 {
		n = "1 file"
	}
	return cli.Result(fmt.Sprintf("committed %.6s: step %s (%s)", id, step.ID, n))
}

// theOther gives the step that owns p, nil for none.
func theOther(model []Step, p string) *Step {
	if i := slices.IndexFunc(model, func(s Step) bool { return s.owned(p) }); i >= 0 {
		return &model[i]
	}
	return nil
}

// ofOthers gives the changed files of the other steps as the words of a command. git stash takes no name of a file that is
// gone from the index too, so such a file goes with the owned folder that held it.
func ofOthers(f sio.Files, model []Step, step Step, changed []string) []string {
	var out []string
	for _, p := range changed {
		other := theOther(model, p)
		if other == nil || step.owned(p) {
			continue
		}
		if gone(f, p) {
			p = other.ownerOf(p)
		}
		out = append(out, word(p))
	}
	folders := slices.DeleteFunc(slices.Clone(out), func(p string) bool { return !strings.HasSuffix(p, "/") })
	return slices.Compact(slices.DeleteFunc(out, func(p string) bool { // the folder takes it already
		return slices.ContainsFunc(folders, func(d string) bool { return p != d && strings.HasPrefix(p, d) })
	}))
}

func gone(f sio.Files, p string) bool {
	_, err := f.Read(p)
	return errors.Is(err, sio.ErrNotFound)
}

// word gives a path as one word of a command that a person types.
func word(p string) string {
	if strings.ContainsAny(p, " '&;()$`") {
		return strconv.Quote(p)
	}
	return p
}

// changes gives the changed files since HEAD, every file before the first commit. Git names a repository inside this one, or
// a linked working tree, by its folder: it is no file of this project.
func changes(g sio.VersionControl) ([]string, error) {
	read := func() ([]string, error) { return g.Changed("HEAD") }
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		read = g.Untracked
	}
	ps, err := read()
	return slices.DeleteFunc(ps, func(p string) bool { return strings.HasSuffix(p, "/") }), err
}

// trailers are the trailers of a checkpoint of the step id whose inputs have the hash (C02, C42).
func trailers(id, hash string) sio.Trailers {
	return sio.Trailers{{Key: "SE-Step", Value: id}, {Key: "SE-Version", Value: Version}, {Key: vc.TrailerInputs, Value: hash}}
}

// stepFor is the start of a checkpoint of the step id (C02): in an SE project, on a work branch, a step of the
// process model. It gives the model and the step, or the answer to return; again names the command to type again.
func stepFor(x sio.IO, id, again string) ([]Step, Step, *cli.Answer) {
	refuse := func(a cli.Answer) ([]Step, Step, *cli.Answer) { return nil, Step{}, &a }
	if Mode(x) != "SE" {
		return refuse(Foreign(x, "SE does not commit here", "commit with git"))
	}
	if u, ok := ReadUnderWay(x.Files); ok {
		cause, fix := u.Said()
		return refuse(cli.Refuse(cause, fix+", then "+again))
	}
	if cause, fix, ok := OnDefault(x.VCS); ok {
		return refuse(cli.Refuse(cause, fix+", then "+again))
	}
	model, err := Model(x.Files)
	if err != nil {
		return refuse(unreadable(err, "check "+ModelPath))
	}
	step, ok := findStep(model, id)
	if !ok {
		return refuse(noStep(model, id))
	}
	return model, step, nil
}

// findStep gives the step id of the model, or false.
func findStep(model []Step, id string) (Step, bool) {
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	if i < 0 {
		return Step{}, false
	}
	return model[i], true
}

// noStep is the refusal of a step id the process model does not have, with the closest ids.
func noStep(model []Step, id string) cli.Answer {
	return cli.Refuse("no step "+id+" in the process model", "use "+strings.Join(cli.Closest(id, ids(model)), " or "))
}

// NameDefault is the first half of the remedy where no default branch is known. Git's setting counts for a branch that is
// here.
const NameDefault = "name a branch that is here with git config init.defaultBranch <branch> (git fetch origin <branch>:<branch> brings one)"

// OnDefault gives the cause of the refusal of an E2 commit that is not on a work branch (C02 error 4): only E8
// writes the default branch. A commit with no branch checked out, or with no default branch known, is refused as
// well, as se push refuses it. The one exception is the first commit of a new project, in a repository with no
// commits; with no repository the commit answers.
// The fix is the first half of the remedy.
func OnDefault(g sio.VersionControl) (cause, fix string, ok bool) {
	const work = "switch to a work branch (git checkout -b <name>)"
	if _, err := g.Head("HEAD"); err != nil {
		return "", "", false // no commit yet, or no repository
	}
	cur, err := g.Branch()
	if err != nil {
		return "no branch is checked out (" + vcs.Line(err) + ")", work, true
	}
	def, _, err := g.DefaultBranch()
	switch {
	case err != nil:
		return vcs.Line(err), NameDefault, true
	case cur == def:
		return def + " is the default branch; only se push writes it", work, true
	}
	return "", "", false
}

// elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml and docs/decisions/. Any other
// file outside the step's owned paths is refused, also one in a path an element owns (process/, .gitignore): it
// may be the person's own file. The project settings file is never one: only se config commits it (C04).
func elementOnly(model []Step, p string) bool {
	if p != "AGENTS.md" && p != ".se/corrections.yaml" && !strings.HasPrefix(p, "docs/decisions/") &&
		!strings.HasPrefix(p, changesDir+"/") { // the change records of se change add (C34)
		return false
	}
	return !slices.ContainsFunc(model, func(s Step) bool { return s.owned(p) })
}

// ownerOf names the element that owns p, a file of no step.
func ownerOf(f sio.Files, p string) string {
	if o := f.Owner(p); o != "" { // the module that owns it (MOD1.5)
		return o
	}
	return "no step"
}

// Step is `se step done <id> --reason <why>` (C42 error 4): it marks a step done whose trailer a squash or a rebase
// removed, with an empty checkpoint that carries the trailers and the reason. The step's output must be there.
func StepCmd(x sio.IO, args []string) cli.Answer {
	if len(args) != 4 || args[0] != "done" || args[2] != "--reason" || strings.TrimSpace(args[3]) == "" {
		return cli.Refuse("se step takes done <id> --reason <why>", `se step done <id> --reason "<why>"`)
	}
	id := args[1]
	model, step, refused := stepFor(x, id, "se step done "+id+" --reason <why>")
	if refused != nil {
		return *refused
	}
	held, err := held(x.VCS, step)
	if err != nil {
		return cli.Fail("cannot read the output of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	if !held {
		return cli.Refuse("step "+id+" has no committed output; nothing committed",
			"write the step's output in "+strings.Join(step.Owns, ", ")+" and commit it with se "+id)
	}
	_, hash, err := Inputs(wstate.InGit(x.VCS, x.Files), model, step)
	if err != nil {
		return cli.Fail("cannot read the inputs of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	c, err := x.VCS.CommitEmpty("step "+id+" (marked done)", append(trailers(id, hash), sio.Trailer{Key: "SE-Reason", Value: args[3]}))
	if err != nil {
		return cli.Fail("checkpoint commit failed ("+err.Error()+")", "run se step done "+id+" again")
	}
	return cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id))
}
