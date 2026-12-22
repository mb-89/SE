package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"testing/fstest"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
)

// processDir holds a project's own process: its .cue files, in the form of the installed process (ST1.9, PS1.1).
const (
	processDir = "process"
	modelPath  = processDir + "/" // the folder, as findings and remedies name it
)

// Hold is one thing that the output of a step must say (#Hold).
type Hold = msg.Hold

// Step is one step of the process model (C42).
type Step struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Inputs      []string   `json:"inputs"`
	Owns        []string   `json:"owns"`
	Gate        bool       `json:"gate"`
	Repeatable  bool       `json:"repeatable"`
	RenamedFrom []string   `json:"renamed_from"`
	Template    string     `json:"template,omitempty"` // the template of its outputs: templates/<template>.md (C15)
	Holds       []msg.Hold `json:"holds,omitempty"`    // what its output must say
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
		if s.owned(p) {
			return s, true
		}
	}
	return Step{}, false
}

// owned says whether p is in the step's owned paths. An owned path that ends in "/" is a folder.
func (s Step) owned(p string) bool { return s.ownerOf(p) != "" }

// ownerOf gives the owned path of the step that holds p, or "".
func (s Step) ownerOf(p string) string {
	for _, o := range s.Owns {
		if p == o || (strings.HasSuffix(o, "/") && strings.HasPrefix(p, o)) {
			return o
		}
	}
	return ""
}

// Model is the process model (C42): the project's process, the .cue files directly in process/ (ST1.9), else the
// process of the installation. Both are CUE, read by the process element's loader (PS1.1).
func Model(f sio.Files) ([]Step, error) {
	names, err := f.List(processDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	project := fstest.MapFS{}
	for _, n := range names {
		if path.Ext(n) != ".cue" {
			continue
		}
		b, err := f.Read(path.Join(processDir, n))
		if err != nil {
			return nil, err
		}
		project[n] = &fstest.MapFile{Data: b}
	}
	if len(project) == 0 {
		return installedModel(process.SizeOf(f))
	}
	m, fs := process.Load(project)
	if len(fs) > 0 {
		at := fs[0].Path
		if at != "." && !strings.HasPrefix(at, processDir+"/") && !strings.HasPrefix(at, "se/process/") {
			at = path.Join(processDir, at)
		}
		return nil, ProcessFault{Path: at, Cause: findingCause(fs[0]), Remedy: fs[0].Remedy}
	}
	return steps(m), nil
}

// installedModel gives the process of the installation of the size (C42, C01): SE's own process in CUE, embedded in the se
// program (PS1.1).
func installedModel(size string) ([]Step, error) {
	m, fs := process.Installed(size)
	if len(fs) > 0 {
		return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: fs[0].Cause}
	}
	return steps(m), nil
}

// ProcessFault is a project's process that does not load (ST1.9): the first finding of the loader, with its file,
// line and remedy. The file is the cause, not SE: the command refuses and changes nothing (C43 use 2).
type ProcessFault struct{ Path, Cause, Remedy string }

func (e ProcessFault) Error() string { return e.Path + ": " + e.Cause }

// Refusal gives the cause and the remedy of the refusal (C43).
func (e ProcessFault) Refusal() (cause, remedy string) {
	return e.Path + " cannot be read (" + e.Cause + ")", e.Remedy + "; then run the command again"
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
			Repeatable: u.Repeatable, RenamedFrom: u.RenamedFrom, Template: u.Template, Holds: u.Holds, DefHash: u.DefHash})
	}
	return out
}

// StepCall is the call E2.step: {"id"} -> the step of the process model (C42).
func StepCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ ID string }
	if err := json.Unmarshal(args, &a); err != nil || a.ID == "" {
		return nil, errors.New("step needs an id")
	}
	model, err := Model(x.Files)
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
	model, err := Model(x.Files)
	if err != nil {
		return nil, err
	}
	return Gates(model), nil
}
