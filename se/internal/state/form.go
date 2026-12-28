package state

import (
	"encoding/json"
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/settings"
	wstate "se/internal/work/state"
	"se/std"
)

// This file is the use of a form by its step (TPL1): the step makes its file from the form when it starts, and its end asks
// the gate of the documents whether the form is complete. A step that has a file already goes on with it, form or not.

// ToForm says whether the step s makes its file from a form now: it has a form, and nothing is written in its folder.
func ToForm(f sio.Files, s Step) bool {
	if s.Form == "" || len(s.Holds) == 0 {
		return false
	}
	if in := s.Holds[0].In; !strings.HasSuffix(in, "/") { // the project names one file for the output (process.outputs)
		tp, err := sedoc.Load(std.FS, s.Form)
		if err != nil || tp.IsItem() || path.Ext(in) != ".md" {
			return false
		}
	}
	docs, other, err := wstate.Documents(f, s.Holds[0].In)
	return err == nil && len(docs) == 0 && !other
}

// MakeForm makes the file of the step s from its form, as a draft. It gives the path and what the form asks, a line each.
func MakeForm(x sio.IO, s Step) (file string, asks []string, err error) {
	tp, err := sedoc.Load(std.FS, s.Form)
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
	file = h.In
	if strings.HasSuffix(h.In, "/") {
		file += name + ".md"
	}
	if _, err := askDocs(x, sedoc.CreateName, map[string]any{"template": sedoc.Module + "/" + s.Form, "path": file, "instance": inst}); err != nil {
		return "", nil, err
	}
	for _, q := range tp.Questions() {
		if _, has := inst["title"]; !has || !strings.HasPrefix(q, "title") {
			asks = append(asks, "  "+q)
		}
	}
	asks = append(asks, `fill it: se doc patch `+file+` --patch '[{"op": "add", "path": "/<field>", "value": <JSON>}]', with the whole list or group as the value of its field`)
	if one {
		asks = append(asks, "one file for each: se doc create "+sedoc.Module+"/"+s.Form+" "+h.In+strings.ToLower(h.Items.Prefix)+`2.md --instance '{"id": "`+h.Items.Prefix+`2"}'`)
	}
	if h.Skip {
		asks = append(asks, `to leave the step out: remove `+file+` with its history, and write "Skipped: <why>" in `+h.In+"skipped.md")
	}
	return file, asks, nil
}

// Traces gives what the output of the step must have beside its form, a line each.
func Traces(s Step) []string { return wstate.HoldLines(s.ID, wstate.BesideForm(s.Holds)) }

// fault is what keeps a form open, and what to do about it.
type fault struct{ cause, remedy string }

// lacks finds the fields that the gate of the documents misses.
var lacks = regexp.MustCompile(`/([a-z_0-9]+)\S* is missing`)

// closeForms asks the gate for each form of the step whether it is complete, and closes a draft that is. It gives what is
// wrong with each.
func closeForms(x sio.IO, s Step) (faults []fault, err error) {
	if s.Form == "" || len(s.Holds) == 0 {
		return nil, nil
	}
	in := s.Holds[0].In
	docs, other, err := wstate.Documents(x.Files, in)
	if err != nil {
		return nil, err
	}
	out := func(p string) string { return "remove " + p + " and " + sedoc.HistoryPath(p) }
	skipped := other && s.Holds[0].Skip && wstate.LeftOut(x.Files, in)
	for _, d := range docs {
		ours := d.Template == sedoc.Module+"/"+s.Form
		switch {
		case !ours && strings.HasPrefix(d.Template, wstate.FormPrefix):
			faults = append(faults, fault{d.Path + " is a " + d.Template + ", and the step takes " + sedoc.Module + "/" + s.Form, out(d.Path)})
			continue
		case !ours || other && !strings.HasPrefix(d.Template, wstate.FormPrefix): // a matrix beside a text, from before the forms
			continue
		case skipped && d.Draft:
			faults = append(faults, fault{"the step is left out, and " + d.Path + " is a form with open questions", out(d.Path)})
			continue
		}
		err := closeForm(x, d.Path)
		var no *msg.Refusal
		switch {
		case errors.As(err, &no) && lacks.MatchString(no.Cause):
			faults = append(faults, fault{no.Cause, "answer with se doc patch" + open(s, no.Cause)})
		case errors.As(err, &no):
			faults = append(faults, fault{no.Cause, no.Remedy})
		case err != nil:
			return nil, err
		}
	}
	return faults, nil
}

// open gives the questions of the fields that the cause names as missing.
func open(s Step, cause string) string {
	tp, err := sedoc.Load(std.FS, s.Form)
	if err != nil {
		return ""
	}
	var out []string
	for _, m := range lacks.FindAllStringSubmatch(cause, -1) {
		for _, q := range tp.Questions() {
			if name := strings.FieldsFunc(q, func(r rune) bool { return r == ' ' || r == ',' || r == ':' })[0]; name == m[1] && !slices.Contains(out, q) {
				out = append(out, q)
			}
		}
	}
	return ": " + strings.Join(out, " | ")
}

// closeForm makes the document at p complete, when its gate allows it. The gate reads a form that a person edited by hand.
func closeForm(x sio.IO, p string) error {
	ms, err := askDocs(x, sedoc.GetName, map[string]any{"path": p})
	if err != nil {
		return err
	}
	var d struct {
		State string `json:"state"`
		Hash  string `json:"hash"`
	}
	for _, m := range ms {
		if a, ok := m.(*msg.Answer); ok && len(a.Lines) > 0 {
			if err := json.Unmarshal([]byte(a.Lines[0]), &d); err != nil {
				return err
			}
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
func formFaults(x sio.IO, step Step) *cli.Answer {
	faults, err := closeForms(x, step)
	var a cli.Answer
	switch {
	case err != nil:
		a = cli.Fail(errid.StateRead, "cannot read the form of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
	case len(faults) > 0:
		var causes, remedies []string
		for _, f := range faults {
			causes = append(causes, f.cause)
			if !slices.Contains(remedies, f.remedy) {
				remedies = append(remedies, f.remedy)
			}
		}
		a = cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+strings.Join(causes, "; "),
			strings.Join(remedies, "; ")+"; then se "+step.ID)
	default:
		return nil
	}
	return &a
}

// askDocs sends a request to the documents' part, the one writer of documents, and gives its answers.
func askDocs(x sio.IO, name string, args map[string]any) ([]msg.Message, error) {
	if x.Hub == nil {
		return nil, msg.Refuse(errid.HubNone, "the hub of SE does not run", "the hub makes and checks the forms", "run the command again")
	}
	p, err := x.Hub.Port(settings.ModuleName)
	if err != nil {
		return nil, err
	}
	by := "person"
	if x.Harness != nil {
		by = x.Harness.Caller(x.Env).Said()
	}
	return p.Call(name, &msg.Request{Kind: name, Actor: by, Args: args})
}
