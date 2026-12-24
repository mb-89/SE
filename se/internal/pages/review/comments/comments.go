// Package comments holds SE's side of the comments in a page file (PG3.2): one reader of a saved copy's comment
// island, and one check of obs's comment format. CUE reads obs's own comments.schema.json and checks the shape of a set
// (PG3.2 C2); SE's rules across the entries of a set stand here in Go (C3, C4).
//
// obs.schema.json is a byte copy of obs's src/obs/comments.schema.json, branch claude/se-ui-provisional, commit
// 95cb7c999504dcc8d412b9de6c1b36548181e4aa. TestRealSchemaCopyIsObs compares it with the installed obs (C8).
// The package does no I/O: the caller reads a saved file through the files door.
package comments

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	cuejson "cuelang.org/go/encoding/json"
	"cuelang.org/go/encoding/jsonschema"

	sio "se/internal/io"
)

//go:embed obs.schema.json
var obsSchema string

// Form is the form a comment set is checked as. Its text says what a refusal expected.
type Form string

const (
	// FormIsland is the comment island of a saved copy: every author's entries; names, if any, the reader's.
	FormIsland Form = "obs-html's comment island, version 1"
	// FormReturned is one reader's set, as obs-html extracts or posts it (PG3.1's intake).
	FormReturned Form = "one reader's comments in obs's returned form, version 1"
	// FormOverlay is obs's overlay file of one principal, as SE's store keeps it.
	FormOverlay Form = "obs's overlay file of one principal, version 1"
)

const remedy = "remedy: send the comments as obs-html writes them (obs's comments.schema.json)"

// Island is what a saved copy's comment island holds. Decisions and states are kept as obs writes them.
type Island struct {
	Files, Names      []string
	Comments          []Comment
	Decisions, States []json.RawMessage
}

// Comment is one comment or reply of an island. Target is nil for a reply.
type Comment struct {
	ID, Author, State, InReplyTo string
	Body                         `json:"body"`
	Target                       json.RawMessage
	Raw                          json.RawMessage // the entry as obs wrote it
}

// Body is the text of a comment.
type Body struct{ MediaType, Text string }

// UnmarshalJSON reads the entry, and keeps it whole.
func (c *Comment) UnmarshalJSON(b []byte) error {
	type fields Comment // without this method
	c.Raw = bytes.Clone(b)
	return json.Unmarshal(b, (*fields)(c))
}

// Checker holds obs's schema, compiled by CUE once. Build it with New and keep it: compiling takes longer than a check.
type Checker struct {
	ctx   *cue.Context
	forms map[Form]cue.Value
}

// New reads obs's schema with CUE's JSON Schema import. Its own names are the overlay at the root, and #resolved, which a
// saved copy has.
func New() (*Checker, error) {
	c := &Checker{ctx: cuecontext.New()}
	expr, err := cuejson.Extract("obs.schema.json", []byte(obsSchema))
	if err != nil {
		return nil, fmt.Errorf("obs's comment schema is no JSON: %w", err)
	}
	f, err := jsonschema.Extract(c.ctx.BuildExpr(expr), &jsonschema.Config{})
	if err != nil {
		return nil, fmt.Errorf("CUE cannot read obs's comment schema: %w", err)
	}
	schema := c.ctx.BuildFile(f)
	c.forms = map[Form]cue.Value{
		FormIsland:   c.ctx.CompileString("#resolved", cue.Scope(schema)),
		FormReturned: c.ctx.CompileString("#resolved & {names!: _}", cue.Scope(schema)),
		FormOverlay:  schema,
	}
	for _, v := range c.forms {
		if err := v.Err(); err != nil {
			return nil, fmt.Errorf("obs's comment schema: %w", err)
		}
	}
	return c, nil
}

func refuse(f Form, cause string) error {
	return &sio.Refused{Msg: cause + "; expected " + string(f) + "; " + remedy}
}

// Check checks one comment set as the form f. A set that obs's schema or SE's rules refuse gives *io.Refused with
// its cause, the expectation and the remedy.
func (c *Checker) Check(f Form, b []byte) error {
	var s model
	expr, err := cuejson.Extract("comments.json", b)
	if err != nil {
		return refuse(f, "the comments are not JSON")
	}
	if err := c.forms[f].Unify(c.ctx.BuildExpr(expr)).Validate(cue.Concrete(true)); err != nil {
		return refuse(f, schemaCause(cueerrors.Errors(err)[0]))
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return refuse(f, err.Error())
	}
	if cause := s.breaks(f); cause != "" {
		return refuse(f, cause)
	}
	return nil
}

// CheckSets checks the sets of several authors together, each one checked alone before.
func (c *Checker) CheckSets(sets [][]byte) error {
	var all model
	for _, b := range sets {
		var s model
		if err := json.Unmarshal(b, &s); err != nil {
			return refuse(FormOverlay, "the comments are not JSON")
		}
		all.Comments = append(all.Comments, s.Comments...)
		all.Decisions = append(all.Decisions, s.Decisions...)
		all.States = append(all.States, s.States...)
	}
	if cause := all.breaks(FormIsland); cause != "" {
		return refuse(FormOverlay, "together with the stored comments, "+cause)
	}
	return nil
}

// model is what SE's rules see of a comment set.
type model struct {
	Names                       []string
	Comments, Decisions, States []ruled
}

type ruled struct {
	ID, Author, Reviewer, InReplyTo string
	Target                          any
}

// breaks says which of SE's rules across entries the set breaks, "" for none.
func (s model) breaks(f Form) string {
	used, answers, decided := map[string]bool{}, map[string]string{}, map[string]bool{}
	lists := [][]ruled{s.Comments, s.Decisions, s.States}
	for _, e := range slices.Concat(lists...) {
		if used[e.ID] { // first, for an id that is there twice breaks the other rules too
			return "the id " + e.ID + " is used twice"
		}
		used[e.ID] = true
	}
	for _, e := range s.Comments {
		answers[e.ID] = e.InReplyTo
	}
	for k, list := range lists {
		for i, e := range list {
			if f != FormIsland && !slices.Contains(s.Names, cmp.Or(e.Author, e.Reviewer)) { // an island holds every author's
				return fmt.Sprintf("%s[%d] is by an author not in names", []string{"comments", "decisions", "states"}[k], i)
			}
		}
	}
	for _, e := range s.Decisions {
		target, _ := json.Marshal(e.Target) // it was JSON
		key := e.Reviewer + " " + string(target)
		if decided[key] {
			return e.Reviewer + " decides one target twice"
		}
		decided[key] = true
	}
	if f != FormOverlay { // one author's file can point to a comment of another: CheckSets looks at all of them together
		for _, e := range s.Comments {
			if _, ok := answers[e.InReplyTo]; e.InReplyTo != "" && !ok {
				return "the reply " + e.ID + " answers no comment of the set"
			}
		}
		for _, e := range s.States {
			if _, ok := answers[fmt.Sprint(e.Target)]; !ok {
				return "the state " + e.ID + " names no comment of the set"
			}
		}
	}
	for _, e := range s.Comments {
		seen := map[string]bool{}
		for at := e.ID; at != ""; at = answers[at] {
			if seen[at] {
				return "the reply " + e.ID + " reaches no root: its chain of replies loops"
			}
			seen[at] = true
		}
	}
	return ""
}

// schemaCause says where obs's schema refused the value and why.
func schemaCause(e cueerrors.Error) string {
	format, args := e.Msg()
	msg := fmt.Sprintf(format, args...)
	switch {
	case strings.Contains(msg, "matchN"):
		msg = "does not have obs's shape: a comment has a target or answers a comment, not both; " +
			"a target names the abstract or a chapter, not both"
	case strings.Contains(msg, "empty disjunction"):
		msg = "has a value that obs does not allow"
	case len(msg) > 160:
		msg = msg[:160] + "…"
	}
	if at := place(e.Path()); at != "" {
		return at + ": " + msg
	}
	return msg
}

// place writes a CUE path as comments[2].state, without the form's own name.
func place(p []string) string {
	at := ""
	for _, el := range p {
		if el != "" && strings.Trim(el, "0123456789") == "" {
			at += "[" + el + "]"
		} else if !strings.HasPrefix(el, "#") {
			at += "." + el
		}
	}
	return strings.TrimPrefix(at, ".")
}

// script is one script element with its attributes and its text.
var script = regexp.MustCompile(`(?is)<script([^>]*)>(.*?)</script`)

// Read takes the one comment island out of a saved copy and checks it as FormIsland (C6). It walks the script
// elements only, as SP5's reader does, so the island's tag inside a script's code is never taken for the island.
func (c *Checker) Read(page []byte) (is Island, err error) {
	var found [][]byte
	for _, m := range script.FindAllSubmatch(page, -1) {
		if bytes.Contains(m[1], []byte(`id="obs-comments"`)) && bytes.Contains(m[1], []byte("data-comment-island")) {
			found = append(found, m[2])
		}
	}
	if len(found) != 1 {
		return is, &sio.Refused{Msg: fmt.Sprintf("the file holds %d comment islands; expected one island, as "+
			"obs-html saves it; remedy: send the file as the browser saved it", len(found))}
	}
	if err := c.Check(FormIsland, found[0]); err != nil {
		return is, err
	}
	return is, json.Unmarshal(found[0], &is)
}
