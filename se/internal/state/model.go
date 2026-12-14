package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/process"
)

const (
	modelPath   = "process/model.toml"
	modelFormat = "process/1"
)

// Step is one step of the process model (C42).
type Step struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Inputs      []string `json:"inputs"`
	Owns        []string `json:"owns"`
	Gate        bool     `json:"gate"`
	Repeatable  bool     `json:"repeatable"`
	RenamedFrom []string `json:"renamed_from"`
	Template    string   `json:"template,omitempty"` // the template of its outputs: templates/<template>.md (C15)
	DefHash     string   `json:"-"`                  // the hash of its CUE definition (PS1.1); none in a model.toml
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

// Model is the process model (C42): the project's process/model.toml, else the model of the installation.
func Model(f sio.Files) ([]Step, error) {
	b, err := f.Read(modelPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return installedModel()
	case err != nil:
		return nil, err
	}
	return parseModel(modelPath, b)
}

// installedModel gives the process of the installation (C42, C01): SE's own process in CUE, embedded in the se
// program (PS1.1). It replaces the old embedded model.toml (DEC-U52).
func installedModel() ([]Step, error) {
	m, fs := process.Installed()
	if len(fs) > 0 {
		return nil, api.Unreadable{Path: "the installed process", Format: "cue", Cause: fs[0].Cause}
	}
	var steps []Step
	for _, u := range m.Uses() {
		steps = append(steps, Step{ID: u.ID, Name: u.Name, Inputs: u.Inputs, Owns: u.Owns, Gate: u.Kind == "gate",
			Repeatable: u.Repeatable, RenamedFrom: u.RenamedFrom, Template: u.Template, DefHash: u.DefHash})
	}
	return steps, nil
}

// parseModel reads a model file (process/1): a format line, then one [[step]] table per step with the fields of
// Step, each `key = value` on one line; a value is a string, true or false, or an array of strings.
func parseModel(name string, b []byte) ([]Step, error) {
	var steps []Step
	format := ""
	for i, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if l == "[[step]]" {
			steps = append(steps, Step{Inputs: []string{}, Owns: []string{}, RenamedFrom: []string{}})
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		bad := api.Unreadable{Path: name, Format: modelFormat, Cause: fmt.Sprintf("line %d: %q", i+1, l)}
		if !ok {
			return nil, bad
		}
		if len(steps) == 0 {
			if k != "format" {
				return nil, bad
			}
			f, err := strconv.Unquote(v)
			if err != nil {
				return nil, bad
			}
			if err := api.Format(name, f, modelFormat); err != nil {
				return nil, err
			}
			format = f
			continue
		}
		s := &steps[len(steps)-1]
		var err error
		switch k {
		case "id":
			s.ID, err = strconv.Unquote(v)
		case "name":
			s.Name, err = strconv.Unquote(v)
		case "inputs":
			s.Inputs, err = StringArray(v)
		case "owns":
			s.Owns, err = StringArray(v)
		case "template":
			s.Template, err = strconv.Unquote(v)
		case "renamed_from":
			s.RenamedFrom, err = StringArray(v)
		case "gate":
			s.Gate, err = strconv.ParseBool(v)
		case "repeatable":
			s.Repeatable, err = strconv.ParseBool(v)
		default:
			err = errors.New("unknown key")
		}
		if err != nil {
			return nil, bad
		}
	}
	if format == "" {
		return nil, api.Format(name, "", modelFormat)
	}
	return steps, nil
}

// StringArray reads a one-line TOML array of strings (the process model, modules.toml).
func StringArray(v string) ([]string, error) {
	inner, ok := strings.CutPrefix(v, "[")
	if inner, ok = strings.CutSuffix(inner, "]"); !ok {
		return nil, errors.New("not an array")
	}
	out := []string{}
	for rest := strings.TrimSpace(inner); rest != ""; {
		q, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return nil, err
		}
		s, _ := strconv.Unquote(q)
		out = append(out, s)
		rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest[len(q):]), ","))
	}
	return out, nil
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
	if i := slices.IndexFunc(model, func(s Step) bool { return s.ID == a.ID }); i >= 0 {
		return model[i], nil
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
