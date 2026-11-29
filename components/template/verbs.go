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

// Address names one template: a template of the catalog, where Inputs is given as the inputs that
// body records (the template it was started from), and where Nested is given, the nested template
// of each field in turn (a fielded field's own template, such as the standing questions of a field
// report).
type Address struct {
	Template string   `json:"template"`
	Inputs   string   `json:"inputs,omitempty"`
	Nested   []string `json:"nested,omitempty"`
}

// ParseRequest is what the verb parse asks: the body (and the title) read into the template's fields.
type ParseRequest struct {
	Address
	Body  string  `json:"body"`
	Title *string `json:"title,omitempty"`
}

// Parsed is what the verb parse answers: each field the body holds, by name, as the engine read it,
// and the body's sections by line (Spans), so a caller names the field a line of the body is in.
type Parsed struct {
	Template string `json:"template"`
	Fields   Object `json:"fields"`
	Spans    []Span `json:"spans,omitempty"`
}

// Span is one section of a parsed body: the field it holds ("body" for a section of no field),
// its first line (1 the body's first) and how many lines it runs.
type Span struct {
	Field string `json:"field"`
	First int    `json:"first"`
	Lines int    `json:"lines"`
}

// Spans are the sections of a parsed body by line, as templates.py `_field_at` counts them.
func Spans(doc *Document) []Span {
	spans := []Span{}
	count := 1
	for _, part := range doc.Parts {
		switch part.Kind {
		case "prefix", "gap", "suffix":
			continue
		}
		text := part.Raw
		if part.Heading != "" {
			text = part.Heading + "\n" + text
		}
		if part.Kind == "scope" {
			text = part.Heading + "\n"
		}
		size := strings.Count(text, "\n")
		name := "body"
		if part.Kind == "field" {
			name = part.Name
		}
		spans = append(spans, Span{Field: name, First: count, Lines: size})
		count += size
	}
	return spans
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
	NoneOK   bool   `json:"none_ok"`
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
	Example  Object       `json:"example"`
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
	if a.Inputs != "" {
		if t, err = inputsFor(t, a.Inputs); err != nil {
			return nil, err
		}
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
	return Parsed{Template: t.Name, Fields: fields, Spans: Spans(doc)}, nil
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
		Actions: append([]string{}, t.Actions...), Fields: []ShownField{}, Example: t.Example}
	if shown.Example == nil {
		shown.Example = Object{}
	}
	hashes := strings.Repeat("#", level)
	var sections strings.Builder
	for _, f := range t.Fields {
		shown.Fields = append(shown.Fields, ShownField{Name: f.Name, Kind: f.Kind, Heading: f.Heading, Says: f.Says,
			Required: f.Required, NoneOK: f.NoneOK, InBody: f.InBody(), Nested: f.nested != nil})
		if f.InBody() {
			sections.WriteString(hashes + " " + f.Heading + "\n\n<!-- " + f.Name + ": " + f.Says + " -->\n\n")
		}
	}
	shown.Sections = sections.String()
	return shown
}

// Stamp is templates.py `stamped`: body recording that it derives from the template, its marker
// line where Render writes it and its inputs under it, every other byte kept. That is after the
// fleet marker, which goes first where the body has none, or for a scoped template after its
// scope's `after` line, refused where the body lacks that line. A body whose marker names the
// template already, and the text of a template Render never marks (an adapter, a message, a
// file's), is given back with at most its inputs recorded.
func Stamp(t *Template, body string) (string, error) {
	if t.IsAdapter() || t.Message != "" || t.writesFile() {
		return body, nil
	}
	for _, m := range templateMarkerLine.FindAllStringSubmatch(body, -1) {
		if m[1] != t.Name {
			continue
		}
		chosen, err := inputsFor(t, body)
		if err != nil {
			return "", err
		}
		if recorded := markedVersion(t, body); recorded != "" && recorded != chosen.Version {
			return body, nil
		}
		return recordInputs(chosen, body), nil
	}
	after := FleetMarker
	if len(t.Scope) > 0 {
		after = str(t.Scope.Value("after"))
	}
	lines := strings.SplitAfter(body, "\n")
	for i, line := range lines {
		if strip(line) != after {
			continue
		}
		if !strings.HasSuffix(line, "\n") {
			line += "\n"
		}
		out := strings.Join(lines[:i], "") + line + t.MarkerLine() + "\n" + strings.Join(lines[i+1:], "")
		return recordInputs(t, out), nil
	}
	if len(t.Scope) > 0 {
		return "", fail("templates: the body has no `%s` line, which the %s template's marker follows", after, t.Name)
	}
	gap := ""
	if body != "" && !strings.HasPrefix(body, "\n") {
		gap = "\n"
	}
	return recordInputs(t, FleetMarker+"\n"+t.MarkerLine()+"\n"+gap+body), nil
}

// Answers is templates.py `answers`: the fields of text, a document of a fielded template such as
// the standing questions, each answered one as its text without comments; a field left out, empty
// or `None` is not in it.
func Answers(t *Template, text string) (Object, error) {
	doc := Parse(t, text, nil)
	if doc.err != nil {
		return nil, doc.err
	}
	found := Object{}
	for _, f := range t.Fields {
		if !f.InBody() {
			continue
		}
		value, _ := doc.Fields.Get(f.Name)
		said := casefold(strings.TrimRight(strip(uncomment(plain(value), false)), "."))
		if said == "" || said == "none" {
			continue
		}
		found.Set(f.Name, strip(uncomment(str(value), false)))
	}
	return found, nil
}

// StampRequest is what the verb stamp asks; AnswersRequest what the verb answers asks.
type StampRequest struct {
	Address
	Body string `json:"body"`
}

// Stamped is what the verb stamp answers: the body as Stamp records it.
type Stamped struct {
	Template string `json:"template"`
	Document string `json:"document"`
}

func stampVerb(_ context.Context, req StampRequest) (Stamped, error) {
	t, err := addressed(req.Address)
	if err != nil {
		return Stamped{}, err
	}
	document, err := Stamp(t, req.Body)
	if err != nil {
		return Stamped{}, err
	}
	return Stamped{Template: t.Name, Document: document}, nil
}

func answersVerb(_ context.Context, req StampRequest) (Parsed, error) {
	t, err := addressed(req.Address)
	if err != nil {
		return Parsed{}, err
	}
	found, err := Answers(t, req.Body)
	if err != nil {
		return Parsed{}, err
	}
	return Parsed{Template: t.Name, Fields: found}, nil
}

// FrontRequest is what the verb front asks: a text in the YAML subset SE's templates and data files
// are written in (front matter without its `---` lines), where it is from for a refusal, and its
// first line's number there.
type FrontRequest struct {
	Text  string `json:"text"`
	Where string `json:"where"`
	First int    `json:"first,omitempty"`
}

// Fronted is what the verb front answers: the text's data.
type Fronted struct {
	Data Object `json:"data"`
}

func frontVerb(_ context.Context, req FrontRequest) (Fronted, error) {
	first := req.First
	if first <= 0 {
		first = 1
	}
	data, err := FrontData(req.Text, req.Where, first)
	if err != nil {
		return Fronted{}, err
	}
	if data == nil {
		data = Object{}
	}
	return Fronted{Data: data}, nil
}
