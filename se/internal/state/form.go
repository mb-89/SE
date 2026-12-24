package state

import (
	"encoding/json"
	"errors"
	"path"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/state/place"
	wstate "se/internal/work/state"
)

// This file is the use of a form by its step (TPL1): the step makes its file from the form when it starts, and its end asks
// the gate of the documents whether the form is complete. A step that has a file already goes on with it, form or not.

// toForm says whether the step s makes its file from a form now: it has a form, and nothing is written in its folder.
func toForm(f sio.Files, s place.Step) bool {
	if s.Form == "" || len(s.Holds) == 0 {
		return false
	}
	docs, other, err := wstate.Documents(f, s.Holds[0].In)
	return err == nil && len(docs) == 0 && !other
}

// MakeForm makes the file of the step s from its form, as a draft. It gives the path, and what the form and the step ask, a line each. ""
// for a step that takes no form now (toForm).
func MakeForm(x sio.IO, s place.Step) (file string, asks []string, err error) {
	if !toForm(x.Files, s) {
		return "", nil, nil
	}
	tp, err := sedoc.Standard(s.Form)
	if err != nil {
		return "", nil, err
	}
	h := s.Holds[0]
	name, inst := path.Base(h.In), map[string]any{}
	if strings.HasPrefix(s.Form, "form/") { // the title of a matrix is a question that the step does not know
		inst["title"] = s.Name + " (" + s.ID + ")"
	}
	one := tp.IsItem()
	if one { // the file is one item: it has the first ID
		id := h.Items.Prefix + "1"
		name, inst = strings.ToLower(id), map[string]any{"id": id}
	}
	file = h.In + name + ".md"
	if _, err := askDocs(x, sedoc.CreateName, map[string]any{"template": sedoc.Module + "/" + s.Form, "path": file, "instance": inst}); err != nil {
		return "", nil, err
	}
	for _, q := range tp.Questions() {
		asks = append(asks, "  "+q)
	}
	asks = append(asks, `fill it: se doc patch `+file+` --patch '[{"op": "add", "path": "/<field>", "value": <JSON>}]'`)
	if one {
		asks = append(asks, "one file for each: se doc create "+sedoc.Module+"/"+s.Form+" "+h.In+strings.ToLower(h.Items.Prefix)+`2.md --instance '{"id": "`+h.Items.Prefix+`2"}'`)
	}
	if h.Skip {
		asks = append(asks, `to leave the step out: remove `+file+` with its history, and write "Skipped: <why>" in `+h.In+"skipped.md")
	}
	return file, append(asks, traces(s)...), nil
}

// traces gives what the output of the step must have beside its form: the items that it names, and its tests.
func traces(s place.Step) []string {
	var left []msg.Hold
	for i, h := range s.Holds {
		if i == 0 {
			h.Sections, h.Items, h.Skip = nil, nil, false
		}
		if len(h.Names)+len(h.Lines) > 0 || h.Tests != "" {
			left = append(left, h)
		}
	}
	s.Holds = left
	return HoldLines(s)
}

// closeForms asks the gate for each form of the step whether it is complete, and closes a draft that is. It gives what the
// gate refuses, a sentence each.
func closeForms(x sio.IO, s place.Step) (refused []string, err error) {
	if s.Form == "" || len(s.Holds) == 0 {
		return nil, nil
	}
	docs, other, err := wstate.Documents(x.Files, s.Holds[0].In)
	if err != nil {
		return nil, err
	}
	for _, d := range docs {
		ours := d.Template == sedoc.Module+"/"+s.Form
		if !ours && strings.HasPrefix(d.Template, wstate.FormPrefix) {
			refused = append(refused, d.Path+" is a "+d.Template+", and the step takes "+sedoc.Module+"/"+s.Form)
		}
		if !ours || other && !strings.HasPrefix(d.Template, wstate.FormPrefix) { // a matrix beside a text, from before the forms
			continue
		}
		err := closeForm(x, d.Path)
		var no *msg.Refusal
		if errors.As(err, &no) {
			refused = append(refused, no.Cause)
		} else if err != nil {
			return nil, err
		}
	}
	return refused, nil
}

// closeForm makes the document at p complete, when its gate allows it. The gate reads a form that a person edited by hand.
func closeForm(x sio.IO, p string) error {
	lines, err := askDocs(x, sedoc.GetName, map[string]any{"path": p})
	if err != nil {
		return err
	}
	var d struct {
		State string `json:"state"`
		Hash  string `json:"hash"`
	}
	if len(lines) > 0 {
		if err := json.Unmarshal([]byte(lines[0]), &d); err != nil {
			return err
		}
	}
	if d.State == sedoc.Complete {
		return nil
	}
	_, err = askDocs(x, sedoc.PatchName, map[string]any{"path": p, "state": sedoc.Complete,
		"patch": []map[string]any{{"op": "test", "path": sedoc.HashPath, "value": d.Hash}}})
	return err
}

// formFaults refuses the end of a step whose form is not complete, or nil.
func formFaults(x sio.IO, step place.Step) *cli.Answer {
	refused, err := closeForms(x, step)
	switch {
	case err != nil:
		return new(cli.Fail(errid.StateRead, "cannot read the form of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again"))
	case len(refused) > 0:
		return new(cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+strings.Join(refused, "; "),
			"answer these questions of the form with se doc patch, then se "+step.ID))
	}
	return nil
}
