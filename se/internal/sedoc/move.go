package sedoc

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"se/internal/errid"
	"se/internal/keep"
	"se/internal/msg"
)

// MoveName is the request that brings documents to the templates that SE has now (IN1.6): after another SE, no person edits a
// document by hand for it. The answers that a person gave stand in the document itself.
const MoveName = "doc/move"

// What happens to a document that moves.
const (
	MoveWhole = "whole" // every answer fits the template of now
	MoveDraft = "draft" // the template asks something that nobody answered: the document becomes a draft
	MoveStays = "stays" // an answer that is there does not fit any more, or a text of a person cannot stay: a person decides
)

// Move is a document whose template SE has in another form now.
type Move struct {
	Path   string `json:"path"`
	From   string `json:"from"` // its template now
	To     string `json:"to"`   // the template that SE has
	Result string `json:"result"`
	Why    string `json:"why,omitempty"` // what is missing, or what does not fit
}

// Move answers doc/move {paths, write}: the documents among the paths that are not on the template that SE has. With write, each
// one that can move moves, and the answers that it had stay in its history. The text that a person wrote around the answers stays byte for byte. A file that is no document is left alone.
func (s *Service) Move(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	out := &msg.Answer{Lines: []string{}}
	for _, given := range a.Paths {
		p, err := s.home(given)
		if err != nil {
			return nil, err
		}
		m, err := s.move(p, a.Write, r.Actor)
		if err != nil {
			return nil, err
		}
		if m != nil {
			b, _ := json.Marshal(m)
			out.Lines = append(out.Lines, string(b))
		}
	}
	out.Text = fmt.Sprintf("%d of %d documents are on another template than SE has", len(out.Lines), len(a.Paths))
	return out, nil
}

// move looks at the document at p, and with write brings it to the template of now. nil: there is nothing to move.
func (s *Service) move(p string, write bool, actor string) (*Move, error) {
	b, err := s.Files.Read(p)
	if err != nil {
		return nil, nil // it went meanwhile
	}
	d, err := ReadHome(b)
	if err != nil || !strings.Contains(d.Template, "@") {
		return nil, nil // no document of a template with versions
	}
	mod, name, version := splitRef(d.Template)
	s.mu.Lock()
	now := s.now(mod, name)
	s.mu.Unlock()
	if now == "" {
		return nil, nil // SE does not know the template: a check says so
	}
	last, _ := s.last(p)
	was := Hash(d.Instance)
	edited := last == nil || last.Hash != was || last.State != d.State
	if version == now {
		if edited {
			return nil, nil // a wrong value that a person wrote is a finding, and no change of the template
		}
	} else if s.Standing(d.Template).State == VersionCurrent {
		return nil, nil // written by a newer SE, and its template came along: it works as it is
	}
	t, err := s.template(ref0(mod, name) + "@" + now)
	if err != nil {
		return nil, err
	}
	next := Doc{Template: t.Ref(), ID: d.ID, State: d.State, Instance: clone(d.Instance)}
	t.seal(&next)
	errs := t.Check(next.Instance, next.State)
	if version == now && len(errs) == 0 {
		return nil, nil
	}
	m := &Move{Path: p, From: d.Template, To: t.Ref(), Result: MoveWhole}
	if len(errs) > 0 {
		m.Result, m.Why = MoveDraft, places(errs)
		if left := t.Check(next.Instance, Draft); len(left) > 0 {
			m.Result, m.Why = MoveStays, places(left)
		}
		next.State = Draft
	}
	if m.Result == MoveStays {
		return m, nil
	}
	over, err := t.Over(b, Doc{Template: d.Template, ID: d.ID, State: d.State, Instance: d.Instance}, next)
	if errors.As(err, &keep.Lost{}) { // what a person wrote around the answers cannot stay
		m.Result, m.Why = MoveStays, err.Error()
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if !write {
		return m, nil
	}
	if edited { // the history has the answers before each write
		parent := ""
		if last != nil {
			parent = last.Hash
		}
		if err := s.snapshot(p, d, was, parent, orPerson(""), "edit"); err != nil {
			return nil, err
		}
	}
	if _, err := s.write(t, p, b, over, &next, was, actor, "move"); err != nil {
		return nil, err
	}
	m.Why += next.note
	return m, nil
}

// places names the fields of the errors, each with what is wrong there.
func places(errs []Error) string {
	var out []string
	for _, e := range errs {
		field := strings.ReplaceAll(strings.TrimPrefix(e.Path, "/"), "/", ".")
		switch e.Rule {
		case RuleMissing:
			out = append(out, field+" is missing (allowed: "+e.Allowed+")")
		case RuleUnknown:
			out = append(out, field+" is no field any more")
		default:
			out = append(out, field+" is "+e.Observed+" (allowed: "+e.Allowed+")")
		}
	}
	return strings.Join(out, "; ")
}

// otherVersion refuses a document of the template ref, when SE has the version now: the way out is another one for a document
// of an older SE than for one of a newer.
func otherVersion(ref, now, newer string) error {
	mod, name, version := splitRef(ref)
	remedy := "run se new: it brings the documents of the project to the templates that SE has"
	if newerThan(version, now) {
		remedy = newer
	}
	return refuse(errid.DocTemplate, "the document needs "+ref+"; SE has "+ref0(mod, name)+"@"+now,
		"a document names a version of its template that SE has", remedy)
}
