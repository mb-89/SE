// Package widgets draws an SE document as a form (PG2.1): each field of its CUE template gets one native HTML
// control that shows the value and gives it back with its type. It reads the shape of a field from the template
// unified with the document, and checks nothing: the write gate is the only check.
package widgets

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue"
)

// Kind is the widget that a field gets.
type Kind string

// The kinds. Nothing is the kind of a field that has no widget yet: it is shown read-only and keeps its value.
const (
	Text    Kind = "text"
	Whole   Kind = "whole"
	Number  Kind = "number"
	YesNo   Kind = "yesno"
	Choice  Kind = "choice"
	List    Kind = "list"
	Group   Kind = "group"
	Items   Kind = "objects"
	Nothing Kind = "none"
)

// Field is one field of a template as the document shapes it.
type Field struct {
	Name    string
	Pointer string // its JSON Pointer in the document; the item that is not there yet has the index "-"
	Kind    Kind
	Label   string
	Help    string // the comment of the field in the template
	Hint    string // its bounds in words, or its pattern

	Required bool
	Default  any     // the value SE uses when the field has none, or nil
	Options  []any   // the values of a choice; none while they come from an empty part of the document
	Fields   []Field // of a group: its fields; of items: the fields of one item; of a list: one entry, with no name
}

// Problem is one value that the write gate refused: where it is, as a JSON Pointer, and what to say about it.
type Problem struct {
	Pointer string
	Text    string
}

// Drawn is a drawn form: its HTML, and the pointers of the values that have no widget.
type Drawn struct {
	HTML     string
	ReadOnly []string
}

// CSS is the look of the form, on SE's style tokens. The page puts it inline once.
//
//go:embed widgets.css
var CSS string

// Script reads the form back: window.SEForm.read() gives the whole document as edited, and each edit writes it to the
// block se-answers. The page puts it inline once.
//
//go:embed widgets.js
var Script string

// The IDs of the errors.
const (
	BadTemplate = "widgets/bad-template"
	BadInstance = "widgets/bad-instance"
)

// Error is a form that cannot be drawn (DEC-U81).
type Error struct{ ID, Cause, Expectation, Remedy string }

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s; expected: %s; remedy: %s", e.ID, e.Cause, e.Expectation, e.Remedy)
}

// Fields gives the fields of the template schema in its order, as the document inst shapes them; for top see Form.
func Fields(schema cue.Value, inst any, top ...string) ([]Field, error) {
	r, err := read(schema, inst, nil)
	if err != nil {
		return nil, err
	}
	return fieldsOf(arrange(r.root(), top)), nil
}

// Form draws the document inst with the widgets of the template schema. Each problem is shown at its widget, and one
// with no widget at the top. With top, the fields at
// the top stand in this order, and one that is not in it shows only when it holds a value.
func Form(schema cue.Value, inst any, problems []Problem, top ...string) (Drawn, error) {
	r, err := read(schema, inst, problems)
	if err != nil {
		return Drawn{}, err
	}
	return draw(arrange(r.root(), top), r.inst, problems), nil
}

func arrange(ns []*node, top []string) []*node {
	if len(top) == 0 {
		return ns
	}
	at := func(n *node) int {
		if i := slices.Index(top, n.Name); i >= 0 {
			return i
		}
		return len(top)
	}
	ns = slices.DeleteFunc(ns, func(n *node) bool { return at(n) == len(top) && !n.has })
	slices.SortStableFunc(ns, func(a, b *node) int { return at(a) - at(b) })
	return ns
}

// Allowed says in words what the template schema allows at each pointer of at, in the document inst that holds a wrong
// value or none there. A place that the template does not have is not in it.
func Allowed(schema cue.Value, inst any, at []string) (map[string]string, error) {
	var ps []Problem
	for _, p := range at {
		ps = append(ps, Problem{Pointer: p})
	}
	r, err := read(schema, inst, ps)
	if err != nil {
		return nil, err
	}
	root, out := r.root(), map[string]string{}
	for _, p := range at {
		if n := nodeAt(root, p); n != nil {
			out[p] = n.words()
		}
	}
	return out, nil
}

// nodeAt gives the node at the pointer p, or nil.
func nodeAt(ns []*node, p string) *node {
	for _, n := range ns {
		switch {
		case n.Pointer == p && n.kind != gone:
			return n
		case strings.HasPrefix(p, n.Pointer+"/"):
			return nodeAt(n.sub, p)
		}
	}
	return nil
}

// words says what the field n takes.
func (n *node) words() string {
	switch n.Kind {
	case Choice:
		var out []string
		for _, o := range n.Options {
			out = append(out, shown(o))
		}
		switch len(out) {
		case 0:
			return "one of the choices, and there is none yet"
		case 1:
			return out[0]
		}
		return "one of " + strings.Join(out, ", ")
	case YesNo:
		return "yes or no"
	case Whole, Number:
		return n.Hint
	case List, Items:
		if n.Required && !n.bare {
			return "a list with at least one entry"
		}
		return "a list"
	case Group:
		return "an answer in each of its fields"
	}
	for _, s := range []string{n.Hint, n.Help} {
		if n.form && s != "" {
			return inside(strings.TrimSuffix(s, "."))
		}
	}
	return "some text"
}

var starts = regexp.MustCompile(`^(?:[A-Z][a-z]+ |A (?:[^a]|a[^n]))`)

// inside gives the sentence s as it stands inside another one: "The ID of the item" begins small, "F and a number" does not.
func inside(s string) string {
	if starts.MatchString(s) {
		return strings.ToLower(s[:1]) + s[1:]
	}
	return s
}

// read makes the reader of the document inst, whose values at the pointers of the problems are wrong.
func read(schema cue.Value, inst any, problems []Problem) (*reader, error) {
	bad := func(cause string) error {
		return &Error{ID: BadTemplate, Cause: cause, Expectation: "a CUE definition with fields, without an error",
			Remedy: "fix the template, or give the definition of its content"}
	}
	switch err := schema.Err(); {
	case !schema.Exists():
		return nil, bad("the template has no value")
	case err != nil:
		return nil, bad("the template has an error: " + err.Error())
	case schema.IncompleteKind() != cue.StructKind:
		return nil, bad("the template is a " + schema.IncompleteKind().String() + ", not a struct")
	}
	b, err := json.Marshal(inst)
	var doc map[string]any
	if err == nil {
		err = json.Unmarshal(b, &doc)
	}
	if err != nil || doc == nil {
		return nil, &Error{ID: BadInstance, Cause: "the document is no JSON object", Expectation: "one JSON object; {} for a new document",
			Remedy: "give the content of the document as an object"}
	}
	r := &reader{schema: schema, inst: doc}
	r.clean = r.sound(doc, problems)
	r.whole = r.unify(r.clean)
	return r, nil
}

func fieldsOf(ns []*node) []Field {
	var out []Field
	for _, n := range ns {
		if n.kind == gone {
			continue
		}
		f := n.Field
		f.Fields = fieldsOf(n.shape)
		out = append(out, f)
	}
	return out
}
