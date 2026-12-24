package review

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"time"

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

// entry is one checked entry: its kind (comments, decisions, states), its id, its JSON in one canonical form, and
// what the notes and the merge need.
type entry struct {
	kind, id, author, state, text string
	target                        *target // nil for a reply or a state
	inReplyTo, stateOf            string
	at                            time.Time // of its last version
	raw                           []byte
}

// overlay is one principal's set: the model a reader sends, and the file the store keeps.
type overlay struct {
	principal string
	names     []string
	entries   []entry // comments, then decisions, then states, each in the model's order
}

func kinds() []string { return []string{"comments", "decisions", "states"} }

// lists is obs's overlay file, as it is read after the check, and written.
type lists struct {
	Version   int               `json:"version"`
	Principal string            `json:"principal"`
	Names     []string          `json:"names"`
	Comments  []json.RawMessage `json:"comments"`
	Decisions []json.RawMessage `json:"decisions"`
	States    []json.RawMessage `json:"states"`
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
	if pr := fileNameForm(m.Names[0]); pr != m.Principal {
		return nil, fmt.Errorf("the principal %q is not %q, its names' form", m.Principal, pr)
	}
	es, err := decode(m.Comments, m.Decisions, m.States)
	return &overlay{m.Principal, m.Names, es}, err
}

const remedy = "; remedy: send the comments as obs-html writes them (obs's comments.schema.json)"

// decode gives the checked entries of a model, one list for each of the kinds.
func decode(lists ...[]json.RawMessage) (out []entry, err error) {
	for i, list := range lists {
		for _, b := range list {
			e, err := decodeEntry(kinds()[i], b)
			if err != nil {
				return nil, err
			}
			out = append(out, e)
		}
	}
	return out, nil
}

// decodeEntry gives one checked entry of kind as an entry.
func decodeEntry(kind string, b []byte) (entry, error) {
	var r struct {
		ID, Author, Reviewer, State, InReplyTo, Created, Modified string
		Body                                                      struct{ Text string }
		Target                                                    json.RawMessage
	}
	var whole any
	err := errors.Join(json.Unmarshal(b, &r), json.Unmarshal(b, &whole))
	if err != nil {
		return entry{}, err
	}
	e := entry{kind: kind, id: r.ID, author: cmp.Or(r.Author, r.Reviewer), state: r.State, text: r.Body.Text, inReplyTo: r.InReplyTo}
	e.at, _ = time.Parse(time.RFC3339Nano, cmp.Or(r.Modified, r.Created))
	e.raw, _ = json.Marshal(whole) // sorted keys and no spaces, so two equal payloads give equal bytes
	if kind == "states" {
		err = json.Unmarshal(r.Target, &e.stateOf)
	} else if len(r.Target) > 0 {
		err = json.Unmarshal(r.Target, &e.target)
	}
	return e, err
}

// with gives the entry with its JSON changed. That is checked JSON, so no step can fail.
func (e entry) with(change func(m map[string]any)) entry {
	var m map[string]any
	_ = json.Unmarshal(e.raw, &m)
	change(m)
	b, _ := json.Marshal(m)
	e, _ = decodeEntry(e.kind, b)
	return e
}

// file gives the overlay as obs's overlay file; no overlay gives nothing.
func (o *overlay) file() []byte {
	if o == nil {
		return nil
	}
	of := map[string][]json.RawMessage{"comments": {}, "decisions": {}, "states": {}}
	for _, e := range o.entries {
		of[e.kind] = append(of[e.kind], e.raw)
	}
	b, _ := json.MarshalIndent(lists{1, o.principal, o.names, of["comments"], of["decisions"], of["states"]}, "", "  ") // checked JSON cannot fail
	return append(b, '\n')
}
