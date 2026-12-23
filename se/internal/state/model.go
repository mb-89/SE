package state

import (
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
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Inputs      []string   `json:"inputs"`
	Owns        []string   `json:"owns"`
	Gate        bool       `json:"gate"`
	Repeatable  bool       `json:"repeatable"`
	RenamedFrom []string   `json:"renamed_from"`
	Chapter     int        `json:"chapter,omitempty"`  // the chapter that it belongs to; 0 for none
	Template    string     `json:"template,omitempty"` // the template of its outputs: templates/<template>.md (C15)
	Holds       []msg.Hold `json:"holds,omitempty"`    // what its output must say
	End         string     `json:"-"`                  // what ends it: process.EndGreen, EndYes or EndBless
	DefHash     string     `json:"-"`                  // the hash of its CUE definition (PS1.1)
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
	for _, s := range model {
		if s.Owned(p) {
			return s, true
		}
	}
	return Step{}, false
}

// Owned says whether p is in the step's owned paths. The paths have the forms of wstate.OwnerOf.
func (s Step) Owned(p string) bool { return s.ownerOf(p) != "" }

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
		return nil, ProcessFault{Path: at, Cause: findingCause(faults[0]), Remedy: faults[0].Remedy}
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
func steps(f sio.Files, m *process.Model) []Step {
	var out []Step
	with, flow := process.WithPerson(f), wstate.HasFlow(f)
	for _, u := range m.Uses() {
		out = append(out, Step{ID: u.ID, Name: u.Name, Inputs: u.Inputs, Owns: u.Owns, Gate: u.Kind == "gate",
			Repeatable: u.Repeatable, RenamedFrom: u.RenamedFrom, Chapter: u.Chapter, End: u.End(with, flow), Template: u.Template, Holds: u.Holds, DefHash: u.DefHash})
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
	if s, ok := FindStep(model, a.ID); ok {
		return s, nil
	}
	return nil, fmt.Errorf("no step %s in the process model", a.ID)
}

// Gates gives the ids of the gates of the process model, in model order: the steps with `gate: true` (C42).
func Gates(model []Step) []string {
	IDs := []string{}
	for _, s := range model {
		if s.Gate {
			IDs = append(IDs, s.ID)
		}
	}
	return IDs
}

// GatesCall is the call E2.gates: {} -> the gate ids of the process model (C42).
func GatesCall(x sio.IO, _ json.RawMessage) (any, error) {
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	return Gates(model), nil
}

// Judged says whether the person decides on the step by its report: it is a gate.
func (s Step) Judged() bool { return WorkStep(s).Judged() }

// IDs gives the ids of the steps.
func IDs(model []Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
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

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Title, State, Reason string // State is "backlogged" for an item in the backlog, with its Reason
	Traces               []string
}

// FindStep gives the step id of the model, or false.
func FindStep(model []Step, id string) (Step, bool) {
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	if i < 0 {
		return Step{}, false
	}
	return model[i], true
}

// Places names the owned paths of a step for a reader: a long list, as that of the code, by its first path.
func Places(s Step) string {
	if len(s.Owns) <= 3 {
		return strings.Join(s.Owns, ", ")
	}
	return s.Owns[0] + " (and " + s.Owns[1] + " and the programs and project files of your language at the top)"
}
