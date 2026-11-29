package template

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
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

// RenderRequest is what the verb render asks: the document the fields fill, unchecked; or, with
// Body, that body read with the template and written again, its unknown sections kept (an
// adapter's body as it stands), as a filing renders the text it was given (templates.py `filled`).
type RenderRequest struct {
	Address
	Fields Object  `json:"fields"`
	Body   *string `json:"body,omitempty"`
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

// Shown is what the verb show answers: the template's name, version, marker line, actions, whether
// it is an adapter (its own check judges a text, no skeleton shapes it), fields,
// and its sections as a document nests them at the level asked, each field's heading and its
// instruction comment (`<!-- <field>: <says> -->`).
type Shown struct {
	Template string       `json:"template"`
	Version  string       `json:"version"`
	Marker   string       `json:"marker"`
	Says     string       `json:"says"`
	Actions  []string     `json:"actions"`
	Adapter  bool         `json:"adapter"`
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
	if req.Body != nil {
		if t.IsAdapter() {
			return Rendered{Template: t.Name, Document: *req.Body}, nil
		}
		doc := Parse(t, *req.Body, nil)
		if doc.err != nil {
			return Rendered{}, doc.err
		}
		document, err := Render(t, doc)
		if err != nil {
			return Rendered{}, err
		}
		return Rendered{Template: t.Name, Document: document}, nil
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
		Actions: append([]string{}, t.Actions...), Adapter: t.IsAdapter(), Fields: []ShownField{}, Example: t.Example}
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

// NotesRequest is what the verb notes asks: the template notes of one folder, each named in a
// refusal as Where followed by its file's name (such as `se:templates/`).
type NotesRequest struct {
	Folder string `json:"folder"`
	Where  string `json:"where"`
}

// NoteRead is one template note of a folder as the verb notes reads it: its file, the name and the
// tags its front matter gives as written (an overlay's beside it added to a list), or why it does
// not read.
type NoteRead struct {
	File  string `json:"file"`
	Name  string `json:"name"`
	Tags  any    `json:"tags"`
	Error string `json:"error,omitempty"`
}

// NotesRead is what the verb notes answers: each note of the folder, by file name.
type NotesRead struct {
	Notes []NoteRead `json:"notes"`
}

// notesVerb reads each `<name>.md` directly in the folder, an overlay read with the template it
// extends, as SE's guidance index reads a source's templates (scripts/se_guidance.py
// `read_templates`); a folder that does not exist holds none.
func notesVerb(_ context.Context, req NotesRequest) (NotesRead, error) {
	answer := NotesRead{Notes: []NoteRead{}}
	entries, err := os.ReadDir(req.Folder)
	if err != nil {
		if os.IsNotExist(err) {
			return answer, nil
		}
		return answer, fail("templates notes: %v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, templateSuffix) || strings.HasSuffix(name, overlaySuffix) {
			continue
		}
		answer.Notes = append(answer.Notes, readNote(req.Folder, name, req.Where))
	}
	return answer, nil
}

func readNote(folder, file, where string) NoteRead {
	read := NoteRead{File: file, Name: strings.TrimSuffix(file, templateSuffix), Tags: []any{}}
	data, err := noteFront(filepath.Join(folder, file), where+file, noteData)
	if err != nil {
		read.Error = err.Error()
		return read
	}
	if name, ok := data.Value("name").(string); ok {
		read.Name = name
	}
	if tags, listed := data.Get("tags"); listed {
		read.Tags = tags
	}
	overlay := strings.TrimSuffix(file, templateSuffix) + overlaySuffix
	if _, err := os.Stat(filepath.Join(folder, overlay)); err != nil {
		return read
	}
	over, err := noteFront(filepath.Join(folder, overlay), where+overlay, func(text, at string) (Object, error) {
		data, _, _, err := noteParts(text, at)
		return data, err
	})
	if err != nil {
		read.Error = err.Error()
		return read
	}
	added, has := over.Get("tags")
	list, ok := added.([]any)
	for _, tag := range list {
		if _, word := tag.(string); !word {
			ok = false
		}
	}
	if has && !ok {
		read.Error = where + overlay + `: tags is a list of words the overlay adds, such as ["meeting"]`
		return read
	}
	if mine, ok := read.Tags.([]any); ok {
		read.Tags = append(append([]any{}, mine...), list...)
	}
	return read
}

// noteFront is the data read reads of the note at path, named where: refused where it is not UTF-8.
func noteFront(path, where string, read func(text, where string) (Object, error)) (Object, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fail("%s: %v", where, err)
	}
	if !utf8.Valid(data) {
		return nil, fail("%s: not UTF-8; fix the template", where)
	}
	return read(string(data), where)
}

// InterfaceFile is one interface template's generated file, scripts/interfaces/<Name>.json, as its
// data (scripts/interfaces.py "The generated files"): `template` (`<repository>/<name>`), `version`,
// `says`, `message` where it has one, a snippet's `rows` and `cases`, and `schema`.
type InterfaceFile struct {
	Name string `json:"name"`
	Data Object `json:"data"`
}

// InterfacesRead is what the verb interfaces answers: the generated file of each interface template
// with fields of the catalog, by name.
type InterfacesRead struct {
	Interfaces []InterfaceFile `json:"interfaces"`
}

func interfacesVerb(_ context.Context) (InterfacesRead, error) {
	templates, err := catalog()
	if err != nil {
		return InterfacesRead{}, err
	}
	answer := InterfacesRead{Interfaces: []InterfaceFile{}}
	for _, name := range sortedKeys(templates) {
		t := templates[name]
		if t.Kind != interfaceKind || t.IsAdapter() {
			continue
		}
		data := Object{}
		data.Set("template", t.Repository+"/"+t.Name)
		data.Set("version", t.Version)
		data.Set("says", t.Says)
		if t.Message != "" {
			data.Set("message", t.Message)
		}
		rows, cases := Object{}, Object{}
		for _, f := range t.Fields {
			switch f.Kind {
			case "rows":
				rows.Set(f.Name, f.Row)
			case "case":
				cases.Set(f.Name, f.Cases)
			}
		}
		if len(rows) > 0 {
			data.Set("rows", rows)
		}
		if len(cases) > 0 {
			data.Set("cases", cases)
		}
		data.Set("schema", Schema(t))
		answer.Interfaces = append(answer.Interfaces, InterfaceFile{Name: t.Name, Data: data})
	}
	return answer, nil
}
