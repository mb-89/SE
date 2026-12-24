package part

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"se/internal/keep"
	"se/internal/msg"
	"se/internal/sedoc"
)

// Move answers doc/move {paths, write}: the documents among the paths that are not on the template that SE has. With write, each
// one that can move moves, and the answers that it had stay in its history. The text that a person wrote around the answers stays byte for byte. A
// file that is no document is left alone.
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
		m, err := s.move(p, a.Write, r)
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

// versioned is the line of a document that names its template with a version, also where the rest does not read.
var versioned = regexp.MustCompile(`(?m)^\s*template:\s*["']?[\w./-]+@\d`)

// move looks at the document at p, and with write brings it to the template of now. nil: there is nothing to move.
func (s *Service) move(p string, write bool, r *msg.Request) (*sedoc.Move, error) {
	b, err := s.Files.Read(p)
	if err != nil {
		return nil, nil // it went meanwhile
	}
	doc, err := sedoc.ReadHome(b)
	if f, _ := keep.Cut(b); err != nil && versioned.MatchString(f.Head) { // nobody can tell whether it fits, so the project is not on this SE yet
		return &sedoc.Move{Path: p, Result: sedoc.MoveStays, Why: err.Error()}, nil
	}
	if err != nil || !strings.Contains(doc.Template, "@") {
		return nil, nil // no document of a template with versions
	}
	version, now := s.Between(doc.Template)
	if now == "" {
		return nil, nil // SE does not know the template: a check says so
	}
	d := &opened{Doc: doc, path: p, old: b, last: s.last(p)}
	edited := d.last == nil || d.last.Hash != sedoc.Hash(d.Instance) || d.last.State != d.State
	if version == now {
		if edited {
			return nil, nil // a wrong value that a person wrote is a finding, and no change of the template
		}
	} else if s.Standing(d.Template).State == sedoc.VersionCurrent {
		return nil, nil // written by a newer SE, and its template came along: it works as it is
	}
	next := &opened{Doc: doc, path: p, old: b}
	if next.t, err = s.Template(strings.TrimSuffix(d.Template, version) + now); err != nil {
		return nil, err
	}
	next.Template, next.Instance = next.t.Ref(), clone(d.Instance)
	seal(next)
	errs := next.t.Check(next.Instance, next.State)
	if version == now && len(errs) == 0 {
		return nil, nil
	}
	m := &sedoc.Move{Path: p, From: d.Template, To: next.Template, Result: sedoc.MoveWhole}
	if len(errs) > 0 {
		m.Result, m.Why = sedoc.MoveDraft, places(errs)
		if left := next.t.Check(next.Instance, sedoc.Draft); len(left) > 0 {
			m.Result, m.Why = sedoc.MoveStays, places(left)
		}
		next.State = sedoc.Draft
	}
	if m.Result == sedoc.MoveStays {
		return m, nil
	}
	over, err := next.t.Over(b, d.Doc, next.Doc)
	if errors.As(err, &keep.Lost{}) { // what a person wrote around the answers cannot stay
		m.Result, m.Why = sedoc.MoveStays, err.Error()
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if !write {
		return m, nil
	}
	if edited { // the history has the answers before each write
		if err := s.snapshot(d, sedoc.Hash(d.Instance), "person", "edit"); err != nil {
			return nil, err
		}
	}
	if _, err := s.write(r, next, d.Instance, over, "move"); err != nil {
		return nil, err
	}
	m.Why += next.note
	return m, nil
}

// clone gives a copy of an instance, which holds only what JSON holds.
func clone(v any) (out any) {
	b, _ := json.Marshal(v)
	_ = json.Unmarshal(b, &out)
	return out
}

// places names the fields of the errors, each with what is wrong there.
func places(errs []sedoc.Error) string {
	var out []string
	for _, e := range errs {
		field := strings.ReplaceAll(strings.TrimPrefix(e.Path, "/"), "/", ".")
		switch e.Rule {
		case sedoc.RuleMissing:
			out = append(out, field+" is missing (allowed: "+e.Allowed+")")
		case sedoc.RuleUnknown:
			out = append(out, field+" is no field any more")
		default:
			out = append(out, field+" is "+e.Observed+" (allowed: "+e.Allowed+")")
		}
	}
	return strings.Join(out, "; ")
}
