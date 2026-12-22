package review

import (
	"encoding/json"
	"fmt"

	"se/internal/pages/review/comments"
)

// A comment model is checked by the comments package (PG3.2 C7): CUE on obs's own comments.schema.json, with SE's
// rules across entries. This file only decodes what the intake and the notes need from a checked model.

// target is the part of a spot on the page that names an item (R10).
type target struct {
	Chapter string `json:"chapter"`
	Node    string `json:"node"`
	Quote   string `json:"quote"`
}

// raw is one entry of any kind, checked before, as JSON gives it.
type raw struct {
	ID        string                `json:"id"`
	Author    string                `json:"author"`
	Reviewer  string                `json:"reviewer"`
	Body      struct{ Text string } `json:"body"`
	State     string                `json:"state"`
	Target    json.RawMessage       `json:"target"`
	InReplyTo string                `json:"inReplyTo"`
}

// entry is one checked entry: its kind (comments, decisions, states), its id, its JSON in one canonical form, and
// what the notes need.
type entry struct {
	kind, id, author, state, text string
	target                        *target // nil for a reply or a state
	inReplyTo, stateOf            string
	raw                           []byte
}

// overlay is one principal's set: the model a reader sends, and the file the store keeps.
type overlay struct {
	principal string
	names     []string
	entries   []entry // comments, then decisions, then states, each in the model's order
}

func kinds() []string { return []string{"comments", "decisions", "states"} }

// canonical gives b with sorted keys and no spaces, so two equal payloads give equal bytes.
func canonical(b []byte) ([]byte, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// lists is a model's three lists and its names, as decoded after the check.
type lists struct {
	Principal string            `json:"principal"`
	Names     []string          `json:"names"`
	Comments  []json.RawMessage `json:"comments"`
	Decisions []json.RawMessage `json:"decisions"`
	States    []json.RawMessage `json:"states"`
}

// parse checks a model in obs's returned form, of one author, and gives it as an overlay. The principal is the first
// name's file-name form.
func parse(c *comments.Checker, b []byte) (*overlay, error) {
	if err := c.Check(comments.FormReturned, b); err != nil {
		return nil, err
	}
	var m lists
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return build(m)
}

// parseStored reads an overlay file of the store.
func parseStored(c *comments.Checker, b []byte) (*overlay, error) {
	if err := c.Check(comments.FormOverlay, b); err != nil {
		return nil, err
	}
	var m lists
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	o, err := build(m)
	if err != nil {
		return nil, err
	}
	if o.principal != m.Principal {
		return nil, fmt.Errorf("the principal %q is not %q, its names' form", m.Principal, o.principal)
	}
	return o, nil
}

func build(m lists) (*overlay, error) {
	o := &overlay{principal: fileNameForm(m.Names[0]), names: m.Names}
	if !principalRE.MatchString(o.principal) {
		return nil, refuse("the name %q gives no file name; expected a name with a letter or digit%s", m.Names[0], remedy)
	}
	for k, list := range [][]json.RawMessage{m.Comments, m.Decisions, m.States} {
		for _, b := range list {
			e, err := decodeEntry(kinds()[k], b)
			if err != nil {
				return nil, err
			}
			o.entries = append(o.entries, e)
		}
	}
	return o, nil
}

const remedy = "; remedy: send the comments as obs-html writes them (obs's comments.schema.json)"

// decodeEntry gives one checked entry of kind as an entry.
func decodeEntry(kind string, b []byte) (entry, error) {
	var r raw
	if err := json.Unmarshal(b, &r); err != nil {
		return entry{}, err
	}
	e := entry{kind: kind, id: r.ID, author: r.Author, state: r.State, text: r.Body.Text, inReplyTo: r.InReplyTo}
	if kind == "decisions" {
		e.author = r.Reviewer
	}
	var err error
	if e.raw, err = canonical(b); err != nil {
		return entry{}, err
	}
	switch {
	case kind == "states":
		err = json.Unmarshal(r.Target, &e.stateOf)
	case len(r.Target) > 0:
		e.target = &target{}
		err = json.Unmarshal(r.Target, e.target)
	}
	return e, err
}

// checkUnion checks the sets of all authors together, as obs does at the build (comments.CheckSets).
func checkUnion(c *comments.Checker, sets []*overlay) error {
	var files [][]byte
	for _, o := range sets {
		b, err := o.file()
		if err != nil {
			return err
		}
		files = append(files, b)
	}
	return c.CheckSets(files)
}

// file gives the overlay as obs's overlay file: version, principal, names, comments, decisions and states.
func (o *overlay) file() ([]byte, error) {
	lists := map[string][]json.RawMessage{"comments": {}, "decisions": {}, "states": {}}
	for _, e := range o.entries {
		lists[e.kind] = append(lists[e.kind], json.RawMessage(e.raw))
	}
	b, err := json.MarshalIndent(struct {
		Version   int               `json:"version"`
		Principal string            `json:"principal"`
		Names     []string          `json:"names"`
		Comments  []json.RawMessage `json:"comments"`
		Decisions []json.RawMessage `json:"decisions"`
		States    []json.RawMessage `json:"states"`
	}{1, o.principal, o.names, lists["comments"], lists["decisions"], lists["states"]}, "", "  ")
	return append(b, '\n'), err
}
