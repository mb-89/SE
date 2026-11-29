package template

import (
	"context"
	"strings"
)

// The verbs the command line adds to the bus's fill and check, so a caller in another language
// reads, writes and describes a template's documents through the Go engine and keeps no engine of
// its own (work issue "go-template-engine-only", pieces 2 to 6): parse reads a body into its
// fields, render writes the document of fields, show describes a template.
const (
	ParseShape    = "template.parse"
	ParsedShape   = "template.parsed"
	RenderShape   = "template.render"
	RenderedShape = "template.rendered"
	ShowShape     = "template.show"
	ShownShape    = "template.shown"
)

// Address names one template: a template of the catalog and, where Nested is given, the nested
// template of each field in turn (a fielded field's own template, such as the standing questions
// of a field report).
type Address struct {
	Template string   `json:"template"`
	Nested   []string `json:"nested,omitempty"`
}

// ParseRequest is what the verb parse asks: the body (and the title) read into the template's fields.
type ParseRequest struct {
	Address
	Body  string  `json:"body"`
	Title *string `json:"title,omitempty"`
}

// Parsed is what the verb parse answers: each field the body holds, by name, as the engine read it.
type Parsed struct {
	Template string `json:"template"`
	Fields   Object `json:"fields"`
}

// RenderRequest is what the verb render asks: the document the fields fill, unchecked.
type RenderRequest struct {
	Address
	Fields Object `json:"fields"`
}

// Rendered is what the verb render answers.
type Rendered struct {
	Template string `json:"template"`
	Document string `json:"document"`
}

// ShowRequest is what the verb show asks: a template's description, with its sections at Level
// (2 where none is given).
type ShowRequest struct {
	Address
	Level int `json:"level,omitempty"`
}

// ShownField is one field as the verb show describes it.
type ShownField struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Heading  string `json:"heading"`
	Says     string `json:"says"`
	Required bool   `json:"required"`
	InBody   bool   `json:"in_body"`
	Nested   bool   `json:"nested"`
}

// Shown is what the verb show answers: the template's name, version, marker line, actions, fields,
// and its sections as a document nests them at the level asked, each field's heading and its
// instruction comment (`<!-- <field>: <says> -->`).
type Shown struct {
	Template string       `json:"template"`
	Version  string       `json:"version"`
	Marker   string       `json:"marker"`
	Says     string       `json:"says"`
	Actions  []string     `json:"actions"`
	Fields   []ShownField `json:"fields"`
	Sections string       `json:"sections"`
}

// addressed is the template an address names in the checkout's catalog.
func addressed(a Address) (*Template, error) {
	templates, err := catalog()
	if err != nil {
		return nil, err
	}
	t, err := named(templates, a.Template)
	if err != nil {
		return nil, err
	}
	return nestedOf(t, a.Nested)
}

// nestedOf follows the fields of path, each a field with a nested template of its own.
func nestedOf(t *Template, path []string) (*Template, error) {
	walked := t.Name
	for _, name := range path {
		f := t.Field(name)
		if f == nil || f.nested == nil {
			return nil, fail("templates: %s has no field %s with a nested template", walked, name)
		}
		t, walked = f.nested, walked+"/"+name
	}
	return t, nil
}

func parseVerb(_ context.Context, req ParseRequest) (Parsed, error) {
	t, err := addressed(req.Address)
	if err != nil {
		return Parsed{}, err
	}
	doc := Parse(t, req.Body, req.Title)
	if doc.err != nil {
		return Parsed{}, doc.err
	}
	fields := doc.Fields
	if fields == nil {
		fields = Object{}
	}
	return Parsed{Template: t.Name, Fields: fields}, nil
}

func renderVerb(_ context.Context, req RenderRequest) (Rendered, error) {
	t, err := addressed(req.Address)
	if err != nil {
		return Rendered{}, err
	}
	fields := req.Fields
	if fields == nil {
		fields = Object{}
	}
	document, err := RenderFields(t, fields)
	if err != nil {
		return Rendered{}, err
	}
	return Rendered{Template: t.Name, Document: document}, nil
}

func showVerb(_ context.Context, req ShowRequest) (Shown, error) {
	t, err := addressed(req.Address)
	if err != nil {
		return Shown{}, err
	}
	level := req.Level
	if level <= 0 {
		level = 2
	}
	return Show(t, level), nil
}

// Show describes a template as the verb show answers it, its sections at level.
func Show(t *Template, level int) Shown {
	shown := Shown{Template: t.Name, Version: t.Version, Marker: t.MarkerLine(), Says: t.Says,
		Actions: append([]string{}, t.Actions...), Fields: []ShownField{}}
	hashes := strings.Repeat("#", level)
	var sections strings.Builder
	for _, f := range t.Fields {
		shown.Fields = append(shown.Fields, ShownField{Name: f.Name, Kind: f.Kind, Heading: f.Heading, Says: f.Says,
			Required: f.Required, InBody: f.InBody(), Nested: f.nested != nil})
		if f.InBody() {
			sections.WriteString(hashes + " " + f.Heading + "\n\n<!-- " + f.Name + ": " + f.Says + " -->\n\n")
		}
	}
	shown.Sections = sections.String()
	return shown
}
