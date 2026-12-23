// Package comments holds SE's side of the comments in a page file (PG3.2): one reader of a saved copy's comment
// island, and one check of obs's comment format. The check is CUE (PG3.2 C2): CUE reads obs's own
// comments.schema.json, and comments.cue adds SE's forms and its rules across entries. Go only loads the two, maps
// CUE's errors to a refusal, and checks the one rule CUE cannot express: a chain of replies that loops (C4).
//
// obs.schema.json is a byte copy of obs's src/obs/comments.schema.json, branch claude/se-ui-provisional, commit
// 95cb7c999504dcc8d412b9de6c1b36548181e4aa. TestRealSchemaCopyIsObs compares it with the installed obs (C8).
// The package does no I/O: the caller reads a saved file through the files door.
package comments

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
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

//go:embed comments.cue
var rules string

// Form is the form a comment set is checked as.
type Form int

const (
	// FormIsland is the comment island of a saved copy: every author's entries; names, if any, the reader's.
	FormIsland Form = iota
	// FormReturned is one reader's set, as obs-html extracts or posts it (PG3.1's intake).
	FormReturned
	// FormOverlay is obs's overlay file of one principal, as SE's store keeps it.
	FormOverlay
)

func (f Form) expected() string {
	switch f {
	case FormIsland:
		return "obs-html's comment island, version 1"
	case FormReturned:
		return "one reader's comments in obs's returned form, version 1"
	}
	return "obs's overlay file of one principal, version 1"
}

const remedy = "remedy: send the comments as obs-html writes them (obs's comments.schema.json)"

// Island is what a saved copy's comment island holds. Decisions and states are kept as obs writes them.
type Island struct {
	Files, Names      []string
	Comments          []Comment
	Decisions, States []json.RawMessage
}

// Comment is one comment or reply of an island. Target is nil for a reply.
type Comment struct {
	ID, Author, Created, Modified, State, MediaType, Text, InReplyTo string
	Target                                                           json.RawMessage
	Raw                                                              json.RawMessage // the entry as obs wrote it, compact
}

// Checker holds obs's schema and SE's rules, compiled by CUE once. Build it with New and keep it: compiling takes
// longer than a check.
type Checker struct {
	ctx     *cue.Context
	schema  cue.Value
	forms   map[Form]cue.Value
	setForm cue.Value
}

// New reads obs's schema with CUE's JSON Schema import and compiles SE's rules in its scope.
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
	c.schema = c.ctx.BuildFile(f)
	r := c.ctx.CompileString(rules, cue.Filename("comments.cue"), cue.Scope(c.schema))
	if err := r.Err(); err != nil {
		return nil, fmt.Errorf("comments.cue: %w", err)
	}
	def := func(name string) cue.Value { return r.LookupPath(cue.ParsePath(name)) }
	c.setForm = def("#Set")
	c.forms = map[Form]cue.Value{
		FormIsland:   def("#Island"),
		FormReturned: def("#Returned"),
		FormOverlay:  c.schema.Unify(def("#Authored")).Unify(def("#Own")),
	}
	for _, v := range c.forms {
		if err := v.Err(); err != nil {
			return nil, fmt.Errorf("comments.cue: %w", err)
		}
	}
	return c, nil
}

// Defines tells whether CUE gave the definition def (for example "#comment") from obs's schema.
func (c *Checker) Defines(def string) bool {
	v := c.schema.LookupPath(cue.ParsePath(def))
	return v.Exists() && v.Validate() == nil
}

func refuse(f Form, cause string) error {
	return &sio.Refused{Msg: cause + "; expected " + f.expected() + "; " + remedy}
}

// Check checks one comment set as the form f. A set that obs's schema or SE's rules refuse gives *io.Refused with
// its cause, the expectation and the remedy.
func (c *Checker) Check(f Form, b []byte) error {
	if !json.Valid(b) {
		return refuse(f, "the comments are not JSON")
	}
	if err := c.unify(c.forms[f], b); err != nil {
		return refuse(f, err.Error())
	}
	return loops(f, [][]byte{b})
}

// CheckSets checks the sets of several authors together, each one checked alone before: an id is used once, a reply
// answers a comment and a state names a comment of all of them, a reviewer decides a target once, and no reply
// chain loops.
func (c *Checker) CheckSets(sets [][]byte) error {
	var all struct {
		Comments  []json.RawMessage `json:"comments"`
		Decisions []json.RawMessage `json:"decisions"`
		States    []json.RawMessage `json:"states"`
	}
	all.Comments, all.Decisions, all.States = []json.RawMessage{}, []json.RawMessage{}, []json.RawMessage{}
	for _, b := range sets {
		var s struct{ Comments, Decisions, States []json.RawMessage }
		if err := json.Unmarshal(b, &s); err != nil {
			return refuse(FormOverlay, "the comments are not JSON")
		}
		all.Comments = append(all.Comments, s.Comments...)
		all.Decisions = append(all.Decisions, s.Decisions...)
		all.States = append(all.States, s.States...)
	}
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	if err := c.unify(c.setForm, b); err != nil {
		return refuse(FormOverlay, "together with the stored comments, "+err.Error())
	}
	return loops(FormOverlay, sets)
}

// unify checks the JSON b against the form v and gives the first error in plain words.
func (c *Checker) unify(v cue.Value, b []byte) error {
	expr, err := cuejson.Extract("comments.json", b)
	if err != nil {
		return fmt.Errorf("the comments are not JSON")
	}
	err = v.Unify(c.ctx.BuildExpr(expr)).Validate(cue.Concrete(true))
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", plain(cueerrors.Errors(err)))
}

// ruleText gives the text of SE's rule, named by its hidden field in comments.cue, for the key under it.
func ruleText(rule, k string) (string, bool) {
	switch rule {
	case "_unique":
		return "the id " + k + " is used twice", true
	case "_inNames":
		return k + " is by an author not in names", true
	case "_answers":
		return "the reply " + k + " answers no comment of the set", true
	case "_stateOf":
		return "the state " + k + " names no comment of the set", true
	case "_decided":
		if i := strings.Index(k, " ["); i >= 0 {
			k = k[:i]
		}
		return k + " decides one target twice", true
	}
	return "", false
}

// plain gives one error of CUE's list as a cause. obs's schema goes first: a rule of SE's may fail only because
// the schema did. A rule of SE's is given by its text; else the place and CUE's message in plain words.
func plain(errs []cueerrors.Error) string {
	if len(errs) == 0 {
		return "the comments do not match"
	}
	var rule string
	for _, e := range errs {
		if r := ruleOf(e.Path()); r == "" {
			return schemaCause(e)
		} else if rule == "" || strings.HasSuffix(r, " is used twice") && !strings.HasSuffix(rule, " is used twice") {
			rule = r // an id that is there twice breaks the other rules too
		}
	}
	return rule
}

// ruleOf gives the text of SE's rule that the path is under, or "".
func ruleOf(p []string) string {
	for i, el := range p {
		if i+1 < len(p) {
			key, err := strconv.Unquote(p[i+1])
			if err != nil {
				key = p[i+1]
			}
			if text, ok := ruleText(el, key); ok {
				return text
			}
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
	var b strings.Builder
	for _, el := range p {
		switch {
		case strings.HasPrefix(el, "#"):
		case el != "" && strings.Trim(el, "0123456789") == "":
			b.WriteString("[" + el + "]")
		default:
			if b.Len() > 0 {
				b.WriteString(".")
			}
			b.WriteString(el)
		}
	}
	return b.String()
}

// loops refuses a reply chain that never reaches a root (C4): CUE cannot follow a chain of any length.
func loops(f Form, sets [][]byte) error {
	answers := map[string]string{}
	for _, b := range sets {
		var s struct {
			Comments []struct{ ID, InReplyTo string } `json:"comments"`
		}
		if err := json.Unmarshal(b, &s); err != nil {
			return refuse(f, "the comments are not JSON")
		}
		for _, c := range s.Comments {
			answers[c.ID] = c.InReplyTo
		}
	}
	for id := range answers {
		seen := map[string]bool{id: true}
		for at := answers[id]; at != ""; at = answers[at] {
			if seen[at] {
				return refuse(f, "the reply "+id+" reaches no root: its chain of replies loops")
			}
			seen[at] = true
		}
	}
	return nil
}

// Read takes the one comment island out of a saved copy and checks it as FormIsland (C6). It walks the script
// elements only, as SP5's reader does, so the island's tag inside a script's code is never taken for the island.
func (c *Checker) Read(page []byte) (Island, error) {
	var found [][]byte
	lower := bytes.ToLower(page)
	for at := 0; ; {
		start := bytes.Index(lower[at:], []byte("<script"))
		if start < 0 {
			break
		}
		start += at
		end := bytes.IndexByte(page[start:], '>')
		if end < 0 {
			break
		}
		tag, body := page[start:start+end], start+end+1
		stop := bytes.Index(lower[body:], []byte("</script"))
		if stop < 0 {
			break
		}
		if bytes.Contains(tag, []byte(`id="obs-comments"`)) && bytes.Contains(tag, []byte("data-comment-island")) {
			found = append(found, bytes.TrimSpace(page[body:body+stop]))
		}
		at = body + stop
	}
	if len(found) != 1 {
		return Island{}, &sio.Refused{Msg: fmt.Sprintf("the file holds %d comment islands; expected one island, as "+
			"obs-html saves it; remedy: send the file as the browser saved it", len(found))}
	}
	if err := c.Check(FormIsland, found[0]); err != nil {
		return Island{}, err
	}
	var raw struct {
		Files, Names      []string
		Comments          []json.RawMessage
		Decisions, States []json.RawMessage
	}
	if err := json.Unmarshal(found[0], &raw); err != nil {
		return Island{}, err
	}
	is := Island{Files: raw.Files, Names: raw.Names, Decisions: raw.Decisions, States: raw.States}
	for _, entry := range raw.Comments {
		var c struct {
			ID, Author, Created, Modified, State, InReplyTo string
			Body                                            struct{ MediaType, Text string }
			Target                                          json.RawMessage
		}
		if err := json.Unmarshal(entry, &c); err != nil {
			return Island{}, err
		}
		var whole bytes.Buffer
		if err := json.Compact(&whole, entry); err != nil {
			return Island{}, err
		}
		var target json.RawMessage
		if len(c.Target) > 0 {
			var buf bytes.Buffer
			if err := json.Compact(&buf, c.Target); err != nil {
				return Island{}, err
			}
			target = buf.Bytes()
		}
		is.Comments = append(is.Comments, Comment{ID: c.ID, Author: c.Author, Created: c.Created, Modified: c.Modified,
			State: c.State, MediaType: c.Body.MediaType, Text: c.Body.Text, InReplyTo: c.InReplyTo, Target: target,
			Raw: whole.Bytes()})
	}
	return is, nil
}
