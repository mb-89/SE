package review

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/pages/review/comments"
)

// A comment model is checked by the comments package (PG3.2 C7): CUE on obs's own comments.schema.json, with SE's
// rules across entries. This file only decodes what the import and the notes need from a checked model.

// target is the part of a spot on the page that names an item (R10).
type target struct{ Chapter, Node, Quote string }

// entry is one checked entry: its kind (comments, decisions, states), its id, its JSON in one canonical form, and
// what the notes need.
type entry struct {
	kind, id, author, state, text string
	target                        *target // nil for a reply or a state
	about                         string  // the comment that a reply answers, or that a state is of
	raw                           []byte
}

// overlay is one principal's set, which the store keeps as a file.
type overlay struct {
	principal string
	names     []string
	entries   []entry // comments, then decisions, then states, each in the model's order
}

// lists is obs's overlay file: version, principal, names, comments, decisions and states.
type lists struct {
	Version   int               `json:"version"`
	Principal string            `json:"principal"`
	Names     []string          `json:"names"`
	Comments  []json.RawMessage `json:"comments"`
	Decisions []json.RawMessage `json:"decisions"`
	States    []json.RawMessage `json:"states"`
}

// kinds are the kinds of an entry, in the order of a file.
func kinds() []string { return []string{"comments", "decisions", "states"} }

// decode gives the checked entries of a model, in the order of a file.
func decode(comments, decisions, states []json.RawMessage) ([]entry, error) {
	var out []entry
	for k, list := range [][]json.RawMessage{comments, decisions, states} {
		for _, b := range list {
			e, err := decodeEntry(kinds()[k], b)
			if err != nil {
				return nil, err
			}
			out = append(out, e)
		}
	}
	return out, nil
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
	if form := fileNameForm(m.Names[0]); form != m.Principal {
		return nil, fmt.Errorf("the principal %q is not %q, its names' form", m.Principal, form)
	}
	es, err := decode(m.Comments, m.Decisions, m.States)
	return &overlay{m.Principal, m.Names, es}, err
}

// decodeEntry gives one checked entry of kind as an entry. Its JSON gets sorted keys and no spaces, so two equal entries give
// equal bytes.
func decodeEntry(kind string, b []byte) (entry, error) {
	var r struct {
		ID, Author, Reviewer, State, InReplyTo string
		Body                                   struct{ Text string }
		Target                                 json.RawMessage
	}
	var whole any
	if err := json.Unmarshal(b, &r); err != nil {
		return entry{}, err
	}
	if err := json.Unmarshal(b, &whole); err != nil {
		return entry{}, err
	}
	e := entry{kind: kind, id: r.ID, author: cmp.Or(r.Author, r.Reviewer), state: r.State, text: r.Body.Text, about: r.InReplyTo}
	e.raw, _ = json.Marshal(whole) // it was JSON
	switch {
	case kind == "states":
		return e, json.Unmarshal(r.Target, &e.about)
	case len(r.Target) > 0:
		return e, json.Unmarshal(r.Target, &e.target)
	}
	return e, nil
}

// edited gives the checked entry raw with a change.
func edited(raw []byte, change func(m map[string]any)) []byte {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	change(m)
	b, _ := json.Marshal(m)
	return b
}

// file gives the overlay as obs's overlay file.
func (o *overlay) file() []byte {
	of := map[string][]json.RawMessage{"comments": {}, "decisions": {}, "states": {}}
	for _, e := range o.entries {
		of[e.kind] = append(of[e.kind], e.raw)
	}
	b, _ := json.MarshalIndent(lists{1, o.principal, o.names, of["comments"], of["decisions"], of["states"]}, "", "  ") // checked JSON
	return append(b, '\n')
}

// sort keeps comments, then decisions, then states, each in the order it came.
func (o *overlay) sort() {
	slices.SortStableFunc(o.entries, func(a, b entry) int { return strings.Compare(a.kind, b.kind) })
}
