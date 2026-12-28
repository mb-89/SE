package state

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/settings"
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
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Inputs      []string            `json:"inputs"`
	Owns        []string            `json:"owns"`
	Gate        bool                `json:"gate"`
	Repeatable  bool                `json:"repeatable"`
	RenamedFrom []string            `json:"renamed_from"`
	Chapter     int                 `json:"chapter,omitempty"`  // the chapter that it belongs to; 0 for none
	Template    string              `json:"template,omitempty"` // the template of its outputs: templates/<template>.md (C15)
	Holds       []msg.Hold          `json:"holds,omitempty"`    // what its output must say
	DefHash     string              `json:"-"`                  // the hash of its CUE definition (PS1.1)
	Model       map[string][]string `json:"-"`                  // how it is done: the rows of its step model (PS1.3)
	Each        *msg.Each           `json:"-"`                  // it is done once for each item of a plan
	Of          string              `json:"of,omitempty"`       // of such a step: the step of the process, as 7.1
	Item        string              `json:"item,omitempty"`     // and the item, as W3
	Parked      string              `json:"parked,omitempty"`
	Card        string              `json:"-"`
	FindsIn     []string            `json:"-"`
}

// Label is the step as the user reads it: "6.1 Interfaces", or "kickoff" when the name is the same word.
func (s Step) Label() string { return wstate.Label(s.ID, s.Name) }

// Owner gives the step of the model whose owned paths hold p, or false.
func Owner(model []Step, p string) (Step, bool) {
	for _, s := range model {
		if s.owned(p) {
			return s, true
		}
	}
	return Step{}, false
}

// owned says whether p is in the step's owned paths. The paths have the forms of wstate.OwnerOf.
func (s Step) owned(p string) bool { return s.ownerOf(p) != "" }

// ownerOf gives the owned path of the step that holds p, or "".
func (s Step) ownerOf(p string) string { return wstate.OwnerOf(s.Owns, p) }

// Model is the process model (C42): the project's process, the .cue files directly in process/ (ST1.9), else the
// process of the installation. Both are CUE, read by the process element's loader (PS1.1).
func Model(f sio.Files, g wstate.Git) ([]Step, error) {
	project, err := process.ModelFiles(f)
	if err != nil {
		return nil, err
	}
	if len(project) == 0 {
		return installedModel(f, g)
	}
	folder, err := fs.Sub(project, processDir) // the remedy of a fault names the file by its name in the folder
	if err != nil {
		return nil, err
	}
	m, faults := process.Load(folder)
	if len(faults) > 0 {
		at := faults[0].Path
		if at != "." && !strings.HasPrefix(at, processDir+"/") && !strings.HasPrefix(at, "se/process/") {
			at = path.Join(processDir, at)
		}
		return nil, ProcessFault{Path: at, Cause: findingCause(faults[0]), Remedy: faults[0].Remedy}
	}
	return perPackage(steps(m), f)
}

// perPackage gives the steps with those of each package of the plan (wstate.Packages).
func perPackage(model []Step, f sio.Files) ([]Step, error) {
	ws, err := wstate.Packages(workSteps(model), f)
	if err != nil {
		return nil, err
	}
	out := make([]Step, 0, len(ws))
	for _, w := range ws {
		s, _ := findStep(model, cmp.Or(w.Of, w.ID))
		s.ID, s.Name, s.Inputs, s.Owns, s.RenamedFrom, s.Holds = w.ID, w.Name, w.Inputs, w.Owns, w.RenamedFrom, w.Holds
		s.Of, s.Item, s.Parked, s.Card, s.FindsIn = w.Of, w.Item, w.Parked, w.Card, w.FindsIn
		out = append(out, s)
	}
	return out, nil
}

// installedModel gives the process of the installation (C42, C01) as the project of f and g has it, of its size and with its
// places for the outputs: SE's own process in CUE, embedded in the se program (PS1.1).
func installedModel(f sio.Files, g wstate.Git) ([]Step, error) {
	m, fs := process.InstalledFor(f, g)
	fs = slices.DeleteFunc(fs, func(x msg.Finding) bool { return x.Path == settings.ProjectFile }) // a place: the answer of each step warns
	if len(fs) > 0 {
		return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: fs[0].Cause}
	}
	return perPackage(steps(m), f)
}

// ProcessFault is a project's process that does not load (ST1.9): the first finding of the loader, with its file,
// line and remedy. The file is the cause, not SE: the command refuses and changes nothing (C43 use 2).
type ProcessFault struct{ Path, Cause, Remedy string }

func (e ProcessFault) Error() string { return e.Path + ": " + e.Cause }

// Refusal gives the ID, the cause and the remedy of the refusal (C43).
func (e ProcessFault) Refusal() (id errid.ID, cause, remedy string) {
	return errid.StateProcess, e.Path + " cannot be read (" + e.Cause + ")", e.Remedy + "; then run the command again"
}

// findingCause is the cause of a finding of the load, with its line.
func findingCause(f msg.Finding) string {
	if f.Line > 0 {
		return fmt.Sprintf("line %d: %s", f.Line, f.Cause)
	}
	return f.Cause
}

// steps gives the uses of a loaded process as steps.
func steps(m *process.Model) []Step {
	var out []Step
	for _, u := range m.Uses() {
		out = append(out, Step{ID: u.ID, Name: u.Name, Inputs: u.Inputs, Owns: u.Owns, Gate: u.Kind == "gate",
			Repeatable: u.Repeatable, RenamedFrom: u.RenamedFrom, Chapter: u.Chapter, Template: u.Template, Holds: u.Holds, Each: u.Each, DefHash: u.DefHash, Model: u.Model.Rows()})
	}
	return out
}

// StepCall is the call E2.step: {"id"} -> the step of the process model (C42).
func StepCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ ID string }
	if err := json.Unmarshal(args, &a); err != nil || a.ID == "" {
		return nil, errors.New("step needs an id")
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	if s, ok := findStep(model, a.ID); ok {
		return s, nil
	}
	return nil, fmt.Errorf("no step %s in the process model", a.ID)
}

// Gates gives the ids of the gates of the process model, in model order: the steps with `gate: true` (C42).
func Gates(model []Step) []string {
	ids := []string{}
	for _, s := range model {
		if s.Gate {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

// GatesCall is the call E2.gates: {} -> the gate ids of the process model (C42).
func GatesCall(x sio.IO, _ json.RawMessage) (any, error) {
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	return Gates(model), nil
}
