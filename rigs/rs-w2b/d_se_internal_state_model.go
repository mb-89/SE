diff --git a/se/internal/state/model.go b/se/internal/state/model.go
index 3cad32c51..728656766 100644
--- a/se/internal/state/model.go
+++ b/se/internal/state/model.go

 package state
 
 import (
-	"encoding/json"
-	"errors"
 	"fmt"
 	"io/fs"
 	"path"
+	"slices"
 	"strings"
 
 	"se/internal/api"
 	"se/internal/errid"
 	sio "se/internal/io"
-	"se/internal/msg"
 	"se/internal/process"
 	wstate "se/internal/work/state"
 )

 
 // Step is one step of the process model (C42).
 type Step struct {
-	ID          string     `json:"id"`
-	Name        string     `json:"name"`
-	Inputs      []string   `json:"inputs"`
-	Owns        []string   `json:"owns"`
-	Gate        bool       `json:"gate"`
-	Repeatable  bool       `json:"repeatable"`
-	RenamedFrom []string   `json:"renamed_from"`
-	Chapter     int        `json:"chapter,omitempty"`  // the chapter that it belongs to; 0 for none
-	Template    string     `json:"template,omitempty"` // the template of its outputs: templates/<template>.md (C15)
-	Holds       []msg.Hold `json:"holds,omitempty"`    // what its output must say
-	Form        string     `json:"form,omitempty"`     // the form that it makes its file from (TPL1)
-	End         string     `json:"-"`                  // what ends it: process.EndGreen, EndYes or EndBless
-	DefHash     string     `json:"-"`                  // the hash of its CUE definition (PS1.1)
-}
-
-// Title is the step's name, or "" when the name is the id in another letter case: the user reads that word once.
-func (s Step) Title() string {
+	wstate.Step
+	Name     string
+	Chapter  int    // the chapter that it belongs to; 0 for none
+	Template string // the template of its outputs: templates/<template>.md (C15)
+	Form     string // the form that it makes its file from (TPL1)
+	End      string // what ends it: process.EndGreen, EndYes or EndBless
+}
+
+// Label is the step as the user reads it: "6.1 Interfaces", or "kickoff" when the name is the same word in another letter case.
+func (s Step) Label() string {
 	if strings.EqualFold(s.Name, s.ID) {
-		return ""
+		return s.ID
 	}
-	return s.Name
+	return strings.TrimSpace(s.ID + " " + s.Name)
 }
 
-// Label is the step as the user reads it: "6.1 Interfaces", or "kickoff" when the name is the same word.
-func (s Step) Label() string { return strings.TrimSpace(s.ID + " " + s.Title()) }
-
 // Owner gives the step of the model whose owned paths hold p, or false.
 func Owner(model []Step, p string) (Step, bool) {
-	for _, s := range model {
-		if s.owned(p) {
-			return s, true
+	return first(model, func(s Step) bool { return s.Owned(p) })
 }
+
+// Find gives the step id of the model, or false.
+func Find(model []Step, id string) (Step, bool) {
+	return first(model, func(s Step) bool { return s.ID == id })
 }
+
+func first(model []Step, is func(Step) bool) (Step, bool) {
+	i := slices.IndexFunc(model, is)
+	if i < 0 {
 		return Step{}, false
 	}
+	return model[i], true
+}
 
-// owned says whether p is in the step's owned paths. The paths have the forms of wstate.OwnerOf.
-func (s Step) owned(p string) bool { return s.ownerOf(p) != "" }
-
-// ownerOf gives the owned path of the step that holds p, or "".
-func (s Step) ownerOf(p string) string { return wstate.OwnerOf(s.Owns, p) }
+// Owned says whether p is in the step's owned paths (wstate.OwnerOf).
+func (s Step) Owned(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" }
 
 // Model is the process model (C42): the project's process, the .cue files directly in process/ (ST1.9), else the
 // process of the installation. Both are CUE, read by the process element's loader (PS1.1).

 		return nil, err
 	}
 	if len(project) == 0 {
-		return installedModel(f, process.SizeOf(f, g))
+		m, faults := process.Installed(process.SizeOf(f, g)) // SE's own process in CUE, embedded in the se program (PS1.1)
+		if len(faults) > 0 {
+			return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: faults[0].Cause}
+		}
+		return steps(f, m), nil
 	}
 	folder, err := fs.Sub(project, processDir) // the remedy of a fault names the file by its name in the folder
 	if err != nil {

 	}
 	m, faults := process.Load(folder)
 	if len(faults) > 0 {
-		at := faults[0].Path
+		at, cause := faults[0].Path, faults[0].Cause
 		if at != "." && !strings.HasPrefix(at, processDir+"/") && !strings.HasPrefix(at, "se/process/") {
 			at = path.Join(processDir, at)
 		}
-		return nil, ProcessFault{Path: at, Cause: findingCause(faults[0]), Remedy: faults[0].Remedy, Line: faults[0].Line}
+		if faults[0].Line > 0 {
+			cause = fmt.Sprintf("line %d: %s", faults[0].Line, cause)
 		}
-	return steps(f, m), nil
-}
-
-// installedModel gives the process of the installation of the size (C42, C01): SE's own process in CUE, embedded in the se
-// program (PS1.1).
-func installedModel(f sio.Files, size string) ([]Step, error) {
-	m, fs := process.Installed(size)
-	if len(fs) > 0 {
-		return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: fs[0].Cause}
+		return nil, ProcessFault{Path: at, Cause: cause, Remedy: faults[0].Remedy, Line: faults[0].Line}
 	}
 	return steps(f, m), nil
 }

 	return errid.StateProcess, e.Path + " cannot be read (" + e.Cause + ")", e.Remedy + "; then run the command again"
 }
 
-// findingCause is the cause of a finding of the load, with its line.
-func findingCause(f msg.Finding) string {
-	if f.Line > 0 {
-		return fmt.Sprintf("line %d: %s", f.Line, f.Cause)
-	}
-	return f.Cause
-}
-
 // steps gives the uses of a loaded process as steps.
 func steps(f sio.Files, m *process.Model) []Step {
 	var out []Step
 	with, flow := process.WithPerson(f), wstate.HasFlow(f)
 	for _, u := range m.Uses() {
-		out = append(out, Step{ID: u.ID, Name: u.Name, Inputs: u.Inputs, Owns: u.Owns, Gate: u.Kind == "gate",
-			Repeatable: u.Repeatable, RenamedFrom: u.RenamedFrom, Chapter: u.Chapter, End: u.End(with, flow), Template: u.Template, Holds: u.Holds, Form: u.Form, DefHash: u.DefHash})
+		out = append(out, Step{Step: wstate.Step{ID: u.ID, Inputs: u.Inputs, Owns: u.Owns, DefHash: u.DefHash, Repeatable: u.Repeatable,
+			Gate: u.Kind == "gate", RenamedFrom: u.RenamedFrom, Holds: u.Holds},
+			Name: u.Name, Chapter: u.Chapter, Template: u.Template, Form: u.Form, End: u.End(with, flow)})
 	}
 	return out
 }
 
-// StepCall is the call E2.step: {"id"} -> the step of the process model (C42).
-func StepCall(x sio.IO, args json.RawMessage) (any, error) {
-	var a struct{ ID string }
-	if err := json.Unmarshal(args, &a); err != nil || a.ID == "" {
-		return nil, errors.New("step needs an id")
-	}
-	model, err := Model(x.Files, x.VCS)
-	if err != nil {
-		return nil, err
-	}
-	if s, ok := findStep(model, a.ID); ok {
-		return s, nil
+// Work gives the steps as the Work queue's derivation takes them.
+func Work(model []Step) []wstate.Step {
+	out := make([]wstate.Step, len(model))
+	for i, s := range model {
+		out[i] = s.Step
 	}
-	return nil, fmt.Errorf("no step %s in the process model", a.ID)
-}
-
-// Gates gives the ids of the gates of the process model, in model order: the steps with `gate: true` (C42).
-func Gates(model []Step) []string {
-	ids := []string{}
-	for _, s := range model {
-		if s.Gate {
-			ids = append(ids, s.ID)
-		}
-	}
-	return ids
+	return out
 }
 
-// GatesCall is the call E2.gates: {} -> the gate ids of the process model (C42).
-func GatesCall(x sio.IO, _ json.RawMessage) (any, error) {
+// States gives the steps of the process, and what the Work queue derives of each from the checkpoints in g and the files now (WQ1.1). g nil
+// is a project that is not SE's: it has no checkpoints. With an error the steps are there when they could be read.
+func States(x sio.IO, g wstate.Git) ([]Step, wstate.States, error) {
 	model, err := Model(x.Files, x.VCS)
 	if err != nil {
-		return nil, err
+		return nil, wstate.States{}, err
 	}
-	return Gates(model), nil
+	st, err := wstate.Read(Work(model), g, x.Files)
+	if err != nil {
+		return model, wstate.States{}, err
+	}
+	return model, st, nil
 }
-
-// Judged says whether the person decides on the step by its report: it is a gate.
-func (s Step) Judged() bool { return workStep(s).Judged() }
