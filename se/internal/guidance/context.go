package guidance

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

// installed is the guidance of the installation (C01): each note (a skill, a rule, a tool, a template) with the
// tags of its steps. It ships with the se program.
//
//go:embed guidance.json
var installed string

// Context is the guidance of one step (C15): names only; the harness loads the text.
type Context struct {
	Skills   []string `json:"skills"`
	Rules    []string `json:"rules"`
	Tools    []string `json:"tools"`
	Template string   `json:"template"`
}

// StepContext gives the guidance of the step (C15): the notes that carry its tag. The step must be in the process
// model (C42), which E2 reads; E3 keeps no copy of the step graph. In an SE project the notes go into the load
// ledger of the caller's chat (the E3 design: where the harness gives no load event, the ledger comes from C15).
func StepContext(x sio.IO, step string) (Context, error) {
	model, err := state.Model(x.Files)
	if err != nil {
		return Context{}, err
	}
	ids := make([]string, len(model))
	for i, s := range model {
		ids[i] = s.ID
	}
	if !slices.Contains(ids, step) {
		return Context{}, fmt.Errorf("no step %s in the process model; steps: %s", step, strings.Join(cli.Closest(step, ids), ", "))
	}
	var notes []struct {
		Kind, Name string
		Steps      []string
	}
	if err := json.Unmarshal([]byte(installed), &notes); err != nil {
		return Context{}, err
	}
	c := Context{Skills: []string{}, Rules: []string{}, Tools: []string{}}
	var loaded []entry
	for _, n := range notes {
		if !slices.Contains(n.Steps, step) {
			continue
		}
		loaded = append(loaded, entry{step: step, kind: n.Kind, name: n.Name,
			why: "tagged with step " + step, source: "the installed guidance"})
		switch n.Kind {
		case "skill":
			c.Skills = append(c.Skills, n.Name)
		case "rule":
			c.Rules = append(c.Rules, n.Name)
		case "tool":
			c.Tools = append(c.Tools, n.Name)
		case "template":
			c.Template = n.Name
		}
	}
	if i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == step }); model[i].Template != "" {
		c.Template = model[i].Template // the project's model names the step's template (C15)
	}
	if state.Mode(x) == "SE" {
		if err := load(x, step, loaded); err != nil {
			return c, err
		}
	}
	return c, nil
}

// StepContextCall is the call E3.step_context {step} (C15).
func StepContextCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Step string }
	if err := json.Unmarshal(args, &a); err != nil || a.Step == "" {
		return nil, errors.New("step_context needs a step")
	}
	return StepContext(x, a.Step)
}
