package place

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

// Step is one step of the process model (C42): what the state of the step is derived from, and what a reader and a command need beside it.
type Step struct {
	wstate.Step
	Name     string
	Chapter  int    // the chapter that it belongs to; 0 for none
	Template string // the template of its outputs: templates/<template>.md (C15)
	Form     string // the form that it makes its file from (TPL1)
	End      string // what ends it: process.EndGreen, EndYes or EndBless
}

// Title is the step's name, or "" when the name is the id in another letter case: the user reads that word once.
func (s Step) Title() string {
	if strings.EqualFold(s.Name, s.ID) {
		return ""
	}
	return s.Name
}

// Label is the step as the user reads it: "6.1 Interfaces", or "kickoff" when the name is the same word.
func (s Step) Label() string { return strings.TrimSpace(s.ID + " " + s.Title()) }

// Owner gives the step of the model whose owned paths hold p, or false.
func Owner(model []Step, p string) (Step, bool) {
	return first(model, func(s Step) bool { return s.Owned(p) })
}

// Find gives the step id of the model, or false.
func Find(model []Step, id string) (Step, bool) {
	return first(model, func(s Step) bool { return s.ID == id })
}

func first(model []Step, is func(Step) bool) (Step, bool) {
	if i := slices.IndexFunc(model, is); i >= 0 {
		return model[i], true
	}
	return Step{}, false
}

// Owned says whether p is in the step's owned paths. The paths have the forms of wstate.OwnerOf.
func (s Step) Owned(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" }

// Model is the process model (C42): the project's process, the .cue files directly in process/ (ST1.9), else the
// process of the installation. Both are CUE, read by the process element's loader (PS1.1).
func Model(f sio.Files, g wstate.Git) ([]Step, error) {
	project, err := process.ModelFiles(f)
	if err != nil {
		return nil, err
	}
	if len(project) == 0 {
		return installedModel(f, process.SizeOf(f, g))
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
		cause := faults[0].Cause
		if faults[0].Line > 0 {
			cause = fmt.Sprintf("line %d: %s", faults[0].Line, cause)
		}
		return nil, ProcessFault{Path: at, Cause: cause, Remedy: faults[0].Remedy, Line: faults[0].Line}
	}
	return steps(f, m), nil
}

// installedModel gives the process of the installation of the size (C42, C01): SE's own process in CUE, embedded in the se
// program (PS1.1).
func installedModel(f sio.Files, size string) ([]Step, error) {
	m, fs := process.Installed(size)
	if len(fs) > 0 {
		return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: fs[0].Cause}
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

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Title, State, Reason string // State is "backlogged" for an item in the backlog, with its Reason
	Traces               []string
}

// ChapterSteps gives the steps of the chapter that the gate closes, without the gate and its preparation, whose text is
// written anew each time.
func ChapterSteps(model []Step, gate Step) []Step {
	var out []Step
	for _, s := range model {
		read := slices.ContainsFunc(model, func(p Step) bool { return slices.Contains(gate.Inputs, p.ID) && slices.Contains(p.Inputs, s.ID) })
		if !s.Gate && !slices.Contains(gate.Inputs, s.ID) && (read || gate.Chapter > 0 && s.Chapter == gate.Chapter) {
			out = append(out, s)
		}
	}
	return out
}
