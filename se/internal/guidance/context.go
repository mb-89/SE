package guidance

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
)

// Context is the guidance of one step (C15): names only; the harness loads the text.
type Context struct {
	Skills   []string `json:"skills"`
	Rules    []string `json:"rules"`
	Tools    []string `json:"tools"`
	Template string   `json:"template"`
}

// StepContext gives the guidance of the step (C15): the installed notes its tags pick (PS1.2), at the use of the
// project's process with the step's id. The step must be in the process model (C42), which E2 reads; E3 keeps no
// copy of the step graph. In an SE project the notes go into the load ledger of the caller's chat (the E3 design:
// where the harness gives no load event, the ledger comes from C15).
func StepContext(x sio.IO, step string) (Context, error) {
	model, err := state.Model(x.Files, x.VCS)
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
	at := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == step })
	loaded, template, err := notes(x, cmp.Or(model[at].Of, step))
	if err != nil {
		return Context{}, err
	}
	c := Context{Template: template, Skills: []string{}, Rules: []string{}, Tools: []string{}}
	for _, n := range loaded {
		switch n.kind {
		case "skill":
			c.Skills = append(c.Skills, n.name)
		case "rule":
			c.Rules = append(c.Rules, n.name)
		case "tool":
			c.Tools = append(c.Tools, n.name)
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

// notes gives the installed notes of the step, as ledger entries with why and source, and the step's template.
func notes(x sio.IO, step string) ([]entry, string, error) {
	r, found := process.ProjectGuidance(x.Files, x.VCS)
	for _, f := range found {
		if f.Severity == "error" {
			return nil, "", fmt.Errorf("the installed guidance does not resolve: %s", f.Cause)
		}
	}
	u, ok := r.Use(step)
	if !ok {
		return nil, "", nil
	}
	var out []entry
	for _, n := range u.Notes {
		out = append(out, entry{step: step, kind: n.Kind, name: n.Name, why: "tags " + strings.Join(n.Tags, " "),
			source: "the installed guidance"})
	}
	return out, u.Template, nil
}

// StepContextCall is the call E3.step_context {step} (C15).
func StepContextCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Step string }
	if err := json.Unmarshal(args, &a); err != nil || a.Step == "" {
		return nil, errors.New("step_context needs a step")
	}
	return StepContext(x, a.Step)
}
