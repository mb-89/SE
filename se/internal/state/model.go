package state

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
	wstate "se/internal/work/state"
)

// processDir holds a project's own process: its .cue files, in the form of the installed process (ST1.9, PS1.1).
const (
	processDir = "process"
	// ModelPath is the folder, as findings and remedies name it.
	ModelPath = processDir + "/"
)

// Step is one step of the process model (C42).
type Step struct {
	wstate.Step
	Name     string
	Chapter  int    // the chapter that it belongs to; 0 for none
	Template string // the template of its outputs: templates/<template>.md (C15)
	Form     string // the form that it makes its file from (TPL1)
	End      string // what ends it: process.EndGreen, EndYes or EndBless
}

// Label is the step as the user reads it: "6.1 Interfaces", or "kickoff" when the name is the same word in another letter case.
func (s Step) Label() string {
	if strings.EqualFold(s.Name, s.ID) {
		return s.ID
	}
	return strings.TrimSpace(s.ID + " " + s.Name)
}

// Owner gives the step of the model whose owned paths hold p, or false.
func Owner(model []Step, p string) (Step, bool) {
	return first(model, func(s Step) bool { return s.Owned(p) })
}

// Find gives the step id of the model, or false.
func Find(model []Step, id string) (Step, bool) {
	return first(model, func(s Step) bool { return s.ID == id })
}

func first(model []Step, is func(Step) bool) (Step, bool) {
	i := slices.IndexFunc(model, is)
	if i < 0 {
		return Step{}, false
	}
	return model[i], true
}

// Owned says whether p is in the step's owned paths (wstate.OwnerOf).
func (s Step) Owned(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" }

// Model is the process model (C42): the project's process, the .cue files directly in process/ (ST1.9), else the
// process of the installation. Both are CUE, read by the process element's loader (PS1.1).
func Model(f sio.Files, g wstate.Git) ([]Step, error) {
	project, err := process.ModelFiles(f)
	if err != nil {
		return nil, err
	}
	if len(project) == 0 {
		m, faults := process.Installed(process.SizeOf(f, g)) // SE's own process in CUE, embedded in the se program (PS1.1)
		if len(faults) > 0 {
			return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: faults[0].Cause}
		}
		return steps(f, m), nil
	}
	folder, err := fs.Sub(project, processDir) // the remedy of a fault names the file by its name in the folder
	if err != nil {
		return nil, err
	}
	m, faults := process.Load(folder)
	if len(faults) > 0 {
		at, cause := faults[0].Path, faults[0].Cause
		if at != "." && !strings.HasPrefix(at, processDir+"/") && !strings.HasPrefix(at, "se/process/") {
			at = path.Join(processDir, at)
		}
		if faults[0].Line > 0 {
			cause = fmt.Sprintf("line %d: %s", faults[0].Line, cause)
		}
		return nil, ProcessFault{Path: at, Cause: cause, Remedy: faults[0].Remedy, Line: faults[0].Line}
	}
	return steps(f, m), nil
}

// ProcessFault is a project's process that does not load (ST1.9): the first finding of the loader, with its file,
// line and remedy. The file is the cause, not SE: the command refuses and changes nothing (C43 use 2).
type ProcessFault struct {
	Path, Cause, Remedy string
	Line                int
}

func (e ProcessFault) Error() string { return e.Path + ": " + e.Cause }

// Refusal gives the ID, the cause and the remedy of the refusal (C43).
func (e ProcessFault) Refusal() (id errid.ID, cause, remedy string) {
	return errid.StateProcess, e.Path + " cannot be read (" + e.Cause + ")", e.Remedy + "; then run the command again"
}

// steps gives the uses of a loaded process as steps.
func steps(f sio.Files, m *process.Model) []Step {
	var out []Step
	with, flow := process.WithPerson(f), wstate.HasFlow(f)
	for _, u := range m.Uses() {
		out = append(out, Step{Step: wstate.Step{ID: u.ID, Inputs: u.Inputs, Owns: u.Owns, DefHash: u.DefHash, Repeatable: u.Repeatable,
			Gate: u.Kind == "gate", RenamedFrom: u.RenamedFrom, Holds: u.Holds},
			Name: u.Name, Chapter: u.Chapter, Template: u.Template, Form: u.Form, End: u.End(with, flow)})
	}
	return out
}

// Work gives the steps as the Work queue's derivation takes them.
func Work(model []Step) []wstate.Step {
	out := make([]wstate.Step, len(model))
	for i, s := range model {
		out[i] = s.Step
	}
	return out
}

// States gives the steps of the process, and what the Work queue derives of each from the checkpoints in g and the files now (WQ1.1). g nil
// is a project that is not SE's: it has no checkpoints. With an error the steps are there when they could be read.
func States(x sio.IO, g wstate.Git) ([]Step, wstate.States, error) {
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return nil, wstate.States{}, err
	}
	st, err := wstate.Read(Work(model), g, x.Files)
	if err != nil {
		return model, wstate.States{}, err
	}
	return model, st, nil
}
