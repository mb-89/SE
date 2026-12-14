package state

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/releases"
	"se/internal/vc"
)

// Version is the SE version that the `SE-Version:` trailer records (F18).
const Version = releases.This

// Checkpoint is `se checkpoint --step <id>` (C02): it commits the changed files, which must all be in the step's
// owned paths or be the element files outside every step (C02 use 3: AGENTS.md, .se/corrections.toml,
// docs/decisions/), and only them, with the `SE-Step:`, `SE-Version:` and `SE-Inputs:` trailers (the hash of the
// step's inputs, C42). Only E2 commits, on the work branch. The checkpoint of a gate is pushed (C26).
func Checkpoint(x sio.IO, args []string) cli.Answer {
	if len(args) != 2 || args[0] != "--step" {
		return cli.Refuse("se checkpoint takes --step <id>", "se checkpoint --step <id>")
	}
	if Mode(x) != "SE" {
		return Foreign(x, "SE does not commit here", "commit with git")
	}
	if cause, fix, ok := onDefault(x.Git); ok {
		return cli.Refuse(cause, fix+", then se checkpoint --step "+args[1])
	}
	model, err := Model(x.Files)
	if err != nil {
		return unreadable(err, "check "+modelPath)
	}
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == args[1] })
	if i < 0 {
		ids := make([]string, len(model))
		for j, s := range model {
			ids[j] = s.ID
		}
		return cli.Refuse("no step "+args[1]+" in the process model", "use "+strings.Join(cli.Closest(args[1], ids), " or "))
	}
	step := model[i]
	changed, err := x.Git.Changed("HEAD")
	if err != nil {
		return cli.Refuse(err.Error(), "run se checkpoint in a Git repository with a commit")
	}
	for _, p := range changed {
		if !step.owned(p) && !elementOnly(model, p) {
			return cli.Refuse(fmt.Sprintf("%s is outside the owned paths of step %s; its owner is %s", p, step.ID, ownerOf(model, p)),
				"checkpoint it with its own step, or move it into "+strings.Join(step.Owns, ", "))
		}
	}
	if len(changed) == 0 {
		fix := "write the step's output in " + strings.Join(step.Owns, ", ")
		if st, err := ReadStatus(x); err == nil && slices.Contains(st.Done, step.ID) { // done before: its output may still hold
			fix += `; if the output still holds after its input changed: se step done ` + step.ID + ` --reason "<why>"`
		}
		return cli.Refuse("step "+step.ID+" has no output; nothing committed", fix)
	}
	_, hash, err := Inputs(x.Files, model, step)
	if err != nil {
		return cli.Fail("cannot read the inputs of step "+step.ID+" ("+err.Error()+")", "run se checkpoint --step "+step.ID+" again")
	}
	id, err := x.Git.Commit("step "+step.ID, trailers(step.ID, hash), changed)
	if err != nil {
		return cli.Fail("checkpoint commit failed ("+err.Error()+")", "run se checkpoint --step "+step.ID+" again")
	}
	n := fmt.Sprintf("%d files", len(changed))
	if len(changed) == 1 {
		n = "1 file"
	}
	a := cli.Result(fmt.Sprintf("committed %.6s: step %s (%s)", id, step.ID, n))
	if step.Gate {
		a = push(x.Git, a)
	}
	return a
}

// push pushes the work branch to its remote, when a remote exists (C26 use 1: at every gate, F5). A refused push
// leaves the checkpoint local, with a warning; se state then says "not pushed" (C26 error 1).
func push(g sio.VersionControl, a cli.Answer) cli.Answer {
	branch, err := g.Branch()
	_, remote, _ := g.DefaultBranch()
	if err != nil || remote == "" {
		return a
	}
	if err := g.Push(remote, branch); err != nil {
		return a.Warn("not pushed: the checkpoint stays local ("+git.Line(err)+")",
			"fix what the remote names, then git push "+remote+" "+branch)
	}
	a.Result += "; pushed to " + remote
	return a
}

// trailers are the trailers of a checkpoint of the step id whose inputs have the hash (C02, C42).
func trailers(id, hash string) sio.Trailers {
	return sio.Trailers{{Key: "SE-Step", Value: id}, {Key: "SE-Version", Value: Version}, {Key: vc.TrailerInputs, Value: hash}}
}

// onDefault gives the cause of the refusal of an E2 commit that is not on a work branch (C02 error 4): only E8
// writes the default branch. A commit with no branch checked out, or with no default branch known, is refused as
// well, as se push dev refuses it. The one exception is the first commit of a new project, in a repository with no
// commits; with no repository the commit answers.
// The fix is the first half of the remedy.
func onDefault(g sio.VersionControl) (cause, fix string, ok bool) {
	const work = "switch to a work branch (git checkout -b <name>)"
	if _, err := g.Log("HEAD"); err != nil {
		return "", "", false // no commit yet, or no repository
	}
	cur, err := g.Branch()
	if err != nil {
		return "no branch is checked out (" + git.Line(err) + ")", work, true
	}
	def, _, err := g.DefaultBranch()
	switch {
	case err != nil:
		return git.Line(err), "name it with git config init.defaultBranch <branch>", true
	case cur == def:
		return def + " is the default branch; only se push dev writes it", work, true
	}
	return "", "", false
}

// elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.toml and docs/decisions/. Any other
// file outside the step's owned paths is refused, also one in a path an element owns (process/, .gitignore): it
// may be the person's own file. The project settings file is never one: only se config commits it (C04).
func elementOnly(model []Step, p string) bool {
	if p != "AGENTS.md" && p != ".se/corrections.toml" && !strings.HasPrefix(p, "docs/decisions/") &&
		!strings.HasPrefix(p, changesDir+"/") { // the change records of se change add (C34)
		return false
	}
	return !slices.ContainsFunc(model, func(s Step) bool { return s.owned(p) })
}

// ownerOf names the step or the element that owns p.
func ownerOf(model []Step, p string) string {
	for _, s := range model {
		if s.owned(p) {
			return "step " + s.ID
		}
	}
	if o := files.Default().Owner(p); o != "" {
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
	if Mode(x) != "SE" {
		return Foreign(x, "SE does not commit here", "commit with git")
	}
	if cause, fix, ok := onDefault(x.Git); ok {
		return cli.Refuse(cause, fix+", then se step done "+id+" --reason <why>")
	}
	model, err := Model(x.Files)
	if err != nil {
		return unreadable(err, "check "+modelPath)
	}
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	if i < 0 {
		ids := make([]string, len(model))
		for j, s := range model {
			ids[j] = s.ID
		}
		return cli.Refuse("no step "+id+" in the process model", "use "+strings.Join(cli.Closest(id, ids), " or "))
	}
	if log, err := x.Git.Log("HEAD"); err != nil || !holds(x.Git, log, model[i]) {
		return cli.Refuse("step "+id+" has no committed output; nothing committed",
			"write the step's output in "+strings.Join(model[i].Owns, ", ")+" and commit it with se checkpoint --step "+id)
	}
	_, hash, err := Inputs(x.Files, model, model[i])
	if err != nil {
		return cli.Fail("cannot read the inputs of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	c, err := x.Git.CommitEmpty("step "+id+" (marked done)", append(trailers(id, hash), sio.Trailer{Key: "SE-Reason", Value: args[3]}))
	if err != nil {
		return cli.Fail("checkpoint commit failed ("+err.Error()+")", "run se step done "+id+" again")
	}
	a := cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id))
	if model[i].Gate {
		a = push(x.Git, a)
	}
	return a
}

// OnDefault is onDefault for the step targets: they name the work branch before the checkpoint is refused.
func OnDefault(g sio.VersionControl) (cause, fix string, ok bool) { return onDefault(g) }
