package state

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// Version is the SE version that the `SE-Version:` trailer records (F18).
const Version = "7.2.0"

// Step is one step of the process model (C42).
type Step struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Inputs      []string `json:"inputs"`
	Owns        []string `json:"owns"`
	Gate        bool     `json:"gate"`
	Repeatable  bool     `json:"repeatable"`
	RenamedFrom []string `json:"renamed_from"`
}

// owned says whether p is in the step's owned paths. An owned path that ends in "/" is a folder.
func (s Step) owned(p string) bool {
	for _, o := range s.Owns {
		if p == o || (strings.HasSuffix(o, "/") && strings.HasPrefix(p, o)) {
			return true
		}
	}
	return false
}

const modelPath = "process/model.toml"

// defaultModel is the model of the E2 design evidence, used when the project has no process/model.toml.
var defaultModel = []Step{
	{ID: "kickoff", Name: "Kickoff", Owns: []string{"ch6/goals.md"}},
	{ID: "6.1", Name: "Interfaces", Inputs: []string{"kickoff"}, Owns: []string{"ch6/contracts.json"}},
	{ID: "6.2", Name: "Designs", Inputs: []string{"6.1"}, Owns: []string{"ch6/designs/"}},
	{ID: "6.3", Name: "Chapter 6", Inputs: []string{"6.2"}, Owns: []string{"ch6/chapter6.md"}},
	{ID: "notes", Name: "Notes", Owns: []string{"notes/"}, Repeatable: true},
}

// Model is the process model (C42). Reading the project's own process/model.toml is not built yet.
func Model(f sio.Files) ([]Step, error) {
	_, err := f.Read(modelPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return defaultModel, nil
	case err != nil:
		return nil, err
	}
	return nil, fmt.Errorf("%s: %w", modelPath, sio.ErrNotImplemented)
}

// Checkpoint is `se checkpoint --step <id>` (C02): it commits the changed files, which must all be in the step's
// owned paths, and only them, with the `SE-Step:` and `SE-Version:` trailers. Only E2 commits, on the work branch.
func Checkpoint(x sio.IO, args []string) cli.Answer {
	if len(args) != 2 || args[0] != "--step" {
		return cli.Refuse("se checkpoint takes --step <id>", "se checkpoint --step <id>")
	}
	if Mode(x.Files) != "SE" {
		return cli.Refuse("foreign project: SE does not commit here", "commit with git; se new <name> starts an SE project")
	}
	if cause, ok := onDefault(x.Git); ok {
		return cli.Refuse(cause, "switch to a work branch (git checkout -b <name>), then se checkpoint --step "+args[1])
	}
	model, err := Model(x.Files)
	if errors.Is(err, sio.ErrNotImplemented) {
		return cli.Stub
	} else if err != nil {
		return cli.Fail(err.Error(), "check "+modelPath)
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
		if !step.owned(p) {
			return cli.Refuse(fmt.Sprintf("%s is outside the owned paths of step %s; its owner is %s", p, step.ID, ownerOf(model, p)),
				"checkpoint it with its own step, or move it into "+strings.Join(step.Owns, ", "))
		}
	}
	if len(changed) == 0 {
		return cli.Refuse("step "+step.ID+" has no output; nothing committed", "write the step's output in "+strings.Join(step.Owns, ", "))
	}
	id, err := x.Git.Commit("step "+step.ID, sio.Trailers{{Key: "SE-Step", Value: step.ID}, {Key: "SE-Version", Value: Version}}, changed)
	if err != nil {
		return cli.Fail("checkpoint commit failed ("+err.Error()+")", "run se checkpoint --step "+step.ID+" again")
	}
	n := fmt.Sprintf("%d files", len(changed))
	if len(changed) == 1 {
		n = "1 file"
	}
	return cli.Result(fmt.Sprintf("committed %.6s: step %s (%s)", id, step.ID, n))
}

// onDefault gives the cause of the refusal of an E2 commit on the default branch (C02 error 4): only E8 writes it.
// The one exception is the first commit of a new project, in a repository with no commits.
func onDefault(g sio.Git) (string, bool) {
	cur, err := g.Branch()
	if err != nil {
		return "", false // no branch checked out, or no repository: the commit answers
	}
	def, _, err := g.DefaultBranch()
	if err != nil || cur != def {
		return "", false
	}
	if _, err := g.Log("HEAD"); err != nil {
		return "", false // no commit yet
	}
	return def + " is the default branch; only se land writes it", true
}

// ownerOf names the step or the element that owns p.
func ownerOf(model []Step, p string) string {
	for _, s := range model {
		if s.owned(p) {
			return "step " + s.ID
		}
	}
	if o := files.Default.Owner(p); o != "" {
		return o
	}
	return "no step"
}
