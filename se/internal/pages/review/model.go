package review

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
)

// The check of a comment model follows obs's comments.schema.json (R6): obs owns the format, SE refuses what obs
// would refuse, so a stored overlay file never breaks a build of the page.

var (
	idRE   = regexp.MustCompile(`^\S+$`)
	timeRE = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$`)
	nodeRE = regexp.MustCompile(`^[A-Za-z0-9-]+(:[a-z][a-z0-9-]*)?$`)
)

const remedy = "; remedy: send the comments as obs-html writes them (obs's comments.schema.json)"

// target is a spot on the page.
type target struct {
	Abstract *bool   `json:"abstract"`
	Chapter  string  `json:"chapter"`
	Node     string  `json:"node"`
	Field    string  `json:"field"`
	Quote    *string `json:"quote"`
	Prefix   *string `json:"prefix"`
	Suffix   *string `json:"suffix"`
	Start    *int    `json:"start"`
	End      *int    `json:"end"`
}

func (t *target) check(at string) error {
	bad := func(what string) error { return refuse("%s %s%s", at, what, remedy) }
	switch {
	case t.Abstract != nil && !*t.Abstract:
		return bad("has abstract false; expected true or no abstract")
	case t.Abstract != nil && t.Chapter != "":
		return bad("names both the abstract and a chapter")
	case t.Node != "" && !nodeRE.MatchString(t.Node):
		return bad(fmt.Sprintf("has the node %q, which is no node id", t.Node))
	case t.Node != "" && t.Abstract == nil && t.Chapter == "":
		return bad("names a node but no chapter")
	case t.Field != "" && t.Node == "":
		return bad("names a field but no node")
	case (t.Prefix != nil || t.Suffix != nil) && t.Quote == nil:
		return bad("has a prefix or suffix but no quote")
	case t.Quote != nil && *t.Quote == "":
		return bad("has an empty quote")
	case (t.Start == nil) != (t.End == nil):
		return bad("has start or end alone")
	case t.Start != nil && (*t.Start < 0 || *t.End < 0):
		return bad("has a negative start or end")
	}
	return nil
}

type body struct {
	MediaType string  `json:"mediaType"`
	Text      *string `json:"text"`
}

type batch struct {
	Scope string   `json:"scope"`
	Items []target `json:"items"`
}

// raw is one entry of any kind as JSON gives it; check says what its kind needs.
type raw struct {
	ID        string          `json:"id"`
	Author    *string         `json:"author"`
	Reviewer  *string         `json:"reviewer"`
	Created   string          `json:"created"`
	Modified  *string         `json:"modified"`
	Body      *body           `json:"body"`
	State     string          `json:"state"`
	Target    json.RawMessage `json:"target"`
	InReplyTo string          `json:"inReplyTo"`
	Batch     *batch          `json:"batch"`
}

// entry is one checked entry: its kind (comments, decisions, states), its id, its JSON in one canonical form, and
// what the notes need.
type entry struct {
	kind, id, author, state, text string
	target                        *target // nil for a reply or a state
	inReplyTo, stateOf            string
	decided                       string // a decision: its target as canonical JSON
	raw                           []byte
}

// overlay is one principal's set: the model a reader sends, and the file the store keeps.
type overlay struct {
	principal string
	names     []string
	entries   []entry // comments, then decisions, then states, each in the model's order
}

func kinds() []string { return []string{"comments", "decisions", "states"} }

// strict decodes b into v and refuses unknown fields and trailing data.
func strict(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.More() {
		return fmt.Errorf("data after the JSON value")
	}
	return nil
}

// canonical gives b with sorted keys and no spaces, so two equal payloads give equal bytes.
func canonical(b []byte) ([]byte, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// parse checks a model in obs's returned form, of one author: version 1, files, names, comments, decisions and
// states. Every author and reviewer is one of names; the principal is the first name's file-name form.
func parse(b []byte) (*overlay, error) {
	var m struct {
		Version   *int               `json:"version"`
		Files     *[]string          `json:"files"`
		Names     []string           `json:"names"`
		Comments  *[]json.RawMessage `json:"comments"`
		Decisions *[]json.RawMessage `json:"decisions"`
		States    []json.RawMessage  `json:"states"`
	}
	if err := strict(b, &m); err != nil {
		return nil, refuse("the comments cannot be read: %v; expected obs's comment model as JSON%s", err, remedy)
	}
	switch {
	case m.Version == nil || *m.Version != 1:
		return nil, refuse("the comments have no version 1; expected version 1%s", remedy)
	case m.Files == nil || m.Comments == nil || m.Decisions == nil:
		return nil, refuse("the comments lack files, comments or decisions; expected all three%s", remedy)
	case len(m.Names) == 0:
		return nil, refuse("the comments name no author; expected names with the reader's name%s", remedy)
	}
	return build(m.Names, [][]json.RawMessage{*m.Comments, *m.Decisions, m.States})
}

// parseStored reads an overlay file of the store.
func parseStored(b []byte) (*overlay, error) {
	var m struct {
		Version   int               `json:"version"`
		Principal string            `json:"principal"`
		Names     []string          `json:"names"`
		Comments  []json.RawMessage `json:"comments"`
		Decisions []json.RawMessage `json:"decisions"`
		States    []json.RawMessage `json:"states"`
	}
	if err := strict(b, &m); err != nil {
		return nil, err
	}
	o, err := build(m.Names, [][]json.RawMessage{m.Comments, m.Decisions, m.States})
	if err != nil {
		return nil, err
	}
	if o.principal != m.Principal {
		return nil, fmt.Errorf("the principal %q is not %q, its names' form", m.Principal, o.principal)
	}
	return o, nil
}

func build(names []string, lists [][]json.RawMessage) (*overlay, error) {
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			return nil, refuse("the names %q hold an empty or a repeated name; expected unique names%s", names, remedy)
		}
		seen[n] = true
	}
	o := &overlay{principal: fileNameForm(names[0]), names: names}
	if !principalRE.MatchString(o.principal) {
		return nil, refuse("the name %q gives no file name; expected a name with a letter or digit%s", names[0], remedy)
	}
	ids := map[string]bool{}
	for k, list := range lists {
		for i, b := range list {
			e, err := check(kinds()[k], fmt.Sprintf("%s[%d]", kinds()[k], i), b, names)
			if err != nil {
				return nil, err
			}
			if ids[e.id] {
				return nil, refuse("%s has the id %s twice; expected unique ids%s", kinds()[k], e.id, remedy)
			}
			ids[e.id] = true
			o.entries = append(o.entries, e)
		}
	}
	return o, nil
}

// check checks one entry of kind at its place and gives it as an entry.
func check(kind, at string, b []byte, names []string) (entry, error) {
	var r raw
	if err := strict(b, &r); err != nil {
		return entry{}, refuse("%s cannot be read: %v%s", at, err, remedy)
	}
	bad := func(what string) (entry, error) { return entry{}, refuse("%s %s%s", at, what, remedy) }
	if !idRE.MatchString(r.ID) {
		return bad(fmt.Sprintf("has the id %q; expected an id without spaces", r.ID))
	}
	if !timeRE.MatchString(r.Created) || (r.Modified != nil && !timeRE.MatchString(*r.Modified)) {
		return bad("has a time that is not RFC 3339; expected a time such as 2026-01-31T09:00:00Z")
	}
	who, other := r.Author, r.Reviewer
	if kind == "decisions" {
		who, other = r.Reviewer, r.Author
	}
	if who == nil || other != nil {
		return bad("names no author, or the wrong field for its author")
	}
	if !slices.Contains(names, *who) {
		return bad(fmt.Sprintf("is by %q, who is not in names %q; expected the reader's own entries", *who, names))
	}
	e := entry{kind: kind, id: r.ID, author: *who, state: r.State}
	var err error
	if e.raw, err = canonical(b); err != nil {
		return bad(err.Error())
	}
	switch kind {
	case "comments":
		if r.State != "open" && r.State != "resolved" {
			return bad(fmt.Sprintf("has the state %q; expected open or resolved", r.State))
		}
		if r.Body == nil || r.Body.Text == nil || (r.Body.MediaType != "text/plain" && r.Body.MediaType != "text/markdown") {
			return bad("has no body with text and a media type text/plain or text/markdown")
		}
		e.text = *r.Body.Text
		hasTarget := len(r.Target) > 0
		if hasTarget == (r.InReplyTo != "") {
			return bad("has both or neither of target and inReplyTo; expected one")
		}
		if r.InReplyTo != "" && !idRE.MatchString(r.InReplyTo) {
			return bad("answers no valid id")
		}
		e.inReplyTo = r.InReplyTo
		if hasTarget {
			if e.target, err = parseTarget(at+".target", r.Target); err != nil {
				return entry{}, err
			}
		}
		if r.Batch != nil {
			if !hasTarget {
				return bad("has a batch but no target")
			}
			if !slices.Contains([]string{"section", "chapter", "document"}, r.Batch.Scope) || len(r.Batch.Items) == 0 {
				return bad("has a batch without a known scope or without items")
			}
			for i := range r.Batch.Items {
				if err := r.Batch.Items[i].check(fmt.Sprintf("%s.batch.items[%d]", at, i)); err != nil {
					return entry{}, err
				}
			}
		}
	case "decisions":
		if r.State != "accepted" && r.State != "rejected" {
			return bad(fmt.Sprintf("has the state %q; expected accepted or rejected", r.State))
		}
		if r.Body != nil || r.InReplyTo != "" || r.Batch != nil || r.Modified != nil || len(r.Target) == 0 {
			return bad("is no decision: expected id, reviewer, created, target and state only")
		}
		if e.target, err = parseTarget(at+".target", r.Target); err != nil {
			return entry{}, err
		}
		t, _ := canonical(r.Target)
		e.decided = string(t)
	case "states":
		if r.State != "open" && r.State != "resolved" {
			return bad(fmt.Sprintf("has the state %q; expected open or resolved", r.State))
		}
		if r.Body != nil || r.InReplyTo != "" || r.Batch != nil || r.Modified != nil {
			return bad("is no state entry: expected id, author, created, target and state only")
		}
		if err := json.Unmarshal(r.Target, &e.stateOf); err != nil || !idRE.MatchString(e.stateOf) {
			return bad("has no comment id as its target")
		}
	}
	return e, nil
}

func parseTarget(at string, b json.RawMessage) (*target, error) {
	var t target
	if err := strict(b, &t); err != nil {
		return nil, refuse("%s cannot be read: %v%s", at, err, remedy)
	}
	return &t, t.check(at)
}

// checkUnion checks the sets of all authors together, as obs does at the build: each reply and state names a
// comment, a reply chain reaches a root, and a reviewer decides a target once.
func checkUnion(sets []*overlay) error {
	comments := map[string]entry{}
	decided := map[string]string{}
	for _, o := range sets {
		for _, e := range o.entries {
			switch e.kind {
			case "comments":
				comments[e.id] = e
			case "decisions":
				key := e.author + "\x00" + e.decided
				if first, ok := decided[key]; ok {
					return refuse("the decision %s is a second one of %s on its target, after %s; expected one%s",
						e.id, e.author, first, remedy)
				}
				decided[key] = e.id
			}
		}
	}
	for _, o := range sets {
		for _, e := range o.entries {
			if e.kind == "states" {
				if _, ok := comments[e.stateOf]; !ok {
					return refuse("the state %s names %s, which is no comment; expected a stored comment%s", e.id, e.stateOf, remedy)
				}
			}
			if e.kind != "comments" {
				continue
			}
			seen := map[string]bool{e.id: true}
			for c := e; c.inReplyTo != ""; {
				next, ok := comments[c.inReplyTo]
				if !ok || seen[next.id] {
					return refuse("the reply %s answers %s, which is no comment or reaches no root; expected a reply to a stored comment%s",
						e.id, c.inReplyTo, remedy)
				}
				seen[next.id] = true
				c = next
			}
		}
	}
	return nil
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
