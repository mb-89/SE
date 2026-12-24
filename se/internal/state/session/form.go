package session

import (
	"encoding/json"
	"errors"
	"path"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/state"
	"se/internal/work/output"
	wstate "se/internal/work/state"
)

// This file is the use of a form by its step (TPL1): the step makes its file from the form when it starts, and its end asks
// the gate of the documents whether the form is complete. A step that has a file already goes on with it, form or not.

// ToForm says whether the step s makes its file from a form now: it has a form, and nothing is written in its folder.
func ToForm(f sio.Files, s state.Step) bool {
	if s.Form == "" || len(s.Holds) == 0 {
		return false
	}
	docs, other, err := output.Documents(f, s.Holds[0].In)
	return err == nil && len(docs) == 0 && !other
}

// MakeForm makes the file of the step s from its form, as a draft. It gives the path and what the form asks, a line each.
func MakeForm(x sio.IO, s state.Step) (file string, asks []string, err error) {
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
	asks = append(asks, `fill it: se doc patch `+quote.PathWord(file)+` --patch '[{"op": "add", "path": "/<field>", "value": <JSON>}]'`,
		"what only the person knows, they fill in themselves: se form "+quote.PathWord(file)+" gives them the form (UC21)")
	if one {
		asks = append(asks, "one file for each: se doc create "+sedoc.Module+"/"+s.Form+" "+quote.PathWord(h.In+strings.ToLower(h.Items.Prefix)+"2.md")+` --instance '{"id": "`+h.Items.Prefix+`2"}'`)
	}
	if h.Skip {
		asks = append(asks, `to leave the step out: remove `+file+` with its history, and write "Skipped: <why>" in `+h.In+"skipped.md")
	}
	return file, asks, nil
}

// Traces gives what the output of the step must have beside its form: the items that it names, and its tests.
func Traces(s state.Step) []string {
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

// formFaults asks the gate for each form of the step whether it is complete, and closes a draft that is. It refuses the end of the step
// with all that the gate refuses, a sentence each; nil for nothing.
func formFaults(x sio.IO, s state.Step) *cli.Answer {
	if s.Form == "" || len(s.Holds) == 0 {
		return nil
	}
	docs, other, err := output.Documents(x.Files, s.Holds[0].In)
	var refused []string
	for _, d := range docs {
		var no *msg.Refusal
		switch form := strings.HasPrefix(d.Template, wstate.FormPrefix); {
		case err != nil:
		case d.Template != sedoc.Module+"/"+s.Form && form:
			refused = append(refused, d.Path+" is a "+d.Template+", and the step takes "+sedoc.Module+"/"+s.Form)
		case d.Template != sedoc.Module+"/"+s.Form, other && !form: // a matrix beside a text, from before the forms
		default:
			if err = closeForm(x, d.Path); errors.As(err, &no) {
				refused, err = append(refused, no.Cause), nil
			}
		}
	}
	switch {
	case err != nil:
		a := cannotRead("the form of step "+s.ID, err, "se "+s.ID)
		return &a
	case len(refused) > 0:
		return notDone(errid.StateStepIncomplete, s, strings.Join(refused, "; "), "answer these questions of the form with se doc patch")
	}
	return nil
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
