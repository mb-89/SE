// Package form makes the form page of each template (PG2.3): SE's own page shell with the fields of the template (PG2.1).
// SE serves it with Send, and a snapshot of it is a file with Save, for somebody without SE.
package form

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/forms/widgets"
	"se/internal/pages/frame"
	"se/internal/pages/view"
	"se/internal/sedoc"
	"se/internal/templates"
)

//go:embed page.css
var css string

//go:embed page.js
var script string

// New is the choice of a form for something that is not there yet, and Item the question that asks for it.
const (
	New  = "new"
	Item = "item"
)

// Template is one template that gets a form.
type Template struct {
	Name   string // in words: pugh, requirement
	Slug   string // of the page form-<slug>
	Ref    string // with its version
	Schema cue.Value
}

// Input is what the pages are made from.
type Input struct {
	Docs   []*sedoc.Template                   // the document templates of se-std
	Items  *templates.Set                      // the item templates of the process
	Tokens json.RawMessage                     // the style tokens of se-std
	Find   func(home string) (Existing, error) // the document or item of a file
}

// Existing is a document or an item that a form changes.
type Existing struct {
	Home, Template, ID, State string
	Instance                  map[string]any
}

// Templates gives the templates that get a form: the documents, and the items that hold all their fields in the front
// matter. A template of a part, such as the SIPOC of a step, is no item, and the body of a work item is no field.
func Templates(in Input) ([]Template, error) {
	var out []Template
	add := func(name, slug, ref string, v cue.Value) error {
		if i := slices.IndexFunc(out, func(t Template) bool { return t.Slug == slug }); i >= 0 {
			return refuse("duplicate-slug", "the templates "+out[i].Ref+" and "+ref+" both give the page form-"+slug, "one page for each template", "rename one of the templates")
		}
		out = append(out, Template{Name: strings.ReplaceAll(name, "-", " "), Slug: slug, Ref: ref, Schema: v})
		return nil
	}
	for _, t := range in.Docs {
		full, _, _ := strings.Cut(t.Ref(), "@")
		if err := add(t.Name[strings.LastIndex(t.Name, "/")+1:], view.Slug(full), t.Ref(), t.Schema()); err != nil {
			return nil, err
		}
	}
	for _, n := range in.Items.Names() {
		t := in.Items.Get(n)
		has := func(f string) bool {
			for _, s := range []cue.Selector{cue.Str(f), cue.Str(f).Required()} {
				if t.Value.LookupPath(cue.MakePath(s)).Exists() {
					return true
				}
			}
			return false
		}
		if has("id") && !has("body") {
			if err := add(strings.ToLower(n), view.Slug(n), t.Version, t.Value); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// Pages gives one page for each template, for the page list.
func Pages(in Input) ([]data.Page, error) {
	ts, err := Templates(in)
	if err != nil {
		return nil, err
	}
	var out []data.Page
	for _, t := range ts {
		out = append(out, data.Page{Name: "form-" + t.Slug, Kind: data.Ready, Rule: rule{t.Name},
			Bytes: func(ask data.Ask, choices map[string]string) ([]byte, error) {
				d := Drawing{Template: t, Served: ask.Served}
				if home := choices[Item]; home != "" && home != New {
					e, err := in.Find(home)
					if err != nil {
						return nil, refuse("no-item", home+": "+err.Error(), "the Markdown file of a document or item, or "+New, "check the file; "+New+" gives an empty form")
					}
					if short(e.Template) != short(t.Ref) {
						return nil, refuse("wrong-template", home+" has the template "+e.Template, "a "+t.Name, "open the form of its template")
					}
					d.Existing = &e
				}
				return Draw(d, in.Tokens)
			}})
	}
	return out, nil
}

// short gives a template reference without its version.
func short(ref string) string { s, _, _ := strings.Cut(ref, "@"); return s }

// rule asks for the item of a snapshot; the page draws what it holds.
type rule struct{ name string }

func (rule) Name() string { return "form" }

// Holds is for the pages of obs: a form gives its bytes, with the choice in them.
func (rule) Holds(p frame.Page, _ map[string]string) (frame.Page, error) { return p, nil }

func (r rule) Questions() []data.Question {
	return []data.Question{{Key: Item, Text: "the Markdown file of the " + r.name + " to fill, or " + New}}
}

func refuse(id, cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{ID: "form/" + id, Cause: cause, Expectation: expectation, Remedy: remedy}
}

// Drawing is what one form page shows.
type Drawing struct {
	Template Template
	Existing *Existing // nil: something new
	Served   bool
	// After a Send: what the person typed, what is wrong with it, what SE says, and the file they named.
	Answers  map[string]any
	Problems []widgets.Problem
	Says     string
	Failed   bool
	To       string
}

// Draw gives the finished page of d.
func Draw(d Drawing, tokens json.RawMessage) ([]byte, error) {
	t := d.Template
	s := sedoc.Shell{Doc: sedoc.Doc{Template: t.Ref, ID: New, State: sedoc.Draft, Instance: map[string]any{}}, Title: "New " + t.Name,
		Tokens: tokens, CSS: widgets.CSS + css}
	lead := "Fill each field of a " + t.Name + "."
	if e := d.Existing; e != nil {
		if e.Instance == nil {
			e.Instance = map[string]any{}
		}
		s.Doc, s.Home = sedoc.Doc{Template: t.Ref, ID: e.ID, State: e.State, Instance: e.Instance}, e.Home
		title, _ := e.Instance["title"].(string)
		s.Title, lead = strings.TrimSpace(e.ID+" "+title), "Change the fields of "+e.ID+"."
	}
	answers := d.Answers
	if answers == nil {
		answers, _ = s.Instance.(map[string]any)
	}
	form, err := widgets.Form(t.Schema, answers, d.Problems)
	if err != nil {
		return nil, err
	}
	mode, act, state := "file", "Save", "Not saved yet."
	if d.Served {
		mode, act, state = "send", "Send", "Nothing sent yet."
	}
	if d.Says != "" {
		state = d.Says
	}
	esc := html.EscapeString
	var b strings.Builder
	fmt.Fprintf(&b, "<main data-mode=\"%s\" data-page=\"form-%s\">\n<h1>%s</h1>\n<p class=\"meta\">Template: %s · item: %s</p>\n", mode, t.Slug, esc(s.Title), esc(t.Name), esc(s.ID))
	fmt.Fprintf(&b, "<div class=\"bluf\"><strong>Bottom line</strong> <span id=\"lead\">%s <span data-for=\"send\">Then press Send: SE checks your answers at once.</span>"+
		"<span data-for=\"file\">Then press Save: your answers stay in this file. Send the file back to the person who sent it.</span></span>"+
		"<noscript>Open the file in a browser: here it cannot be filled.</noscript></div>\n", esc(lead))
	if d.Existing == nil {
		fmt.Fprintf(&b, "<div class=\"file\" data-for=\"send\"><label for=\"se-file\">File in the project <span class=\"req\">required</span></label>"+
			"<input type=\"text\" id=\"se-file\" data-dictate=\"off\" autocomplete=\"off\" placeholder=\"docs/%s.md\" value=\"%s\"></div>\n", esc(strings.ReplaceAll(t.Name, " ", "-")), esc(d.To))
	}
	b.WriteString(form.HTML)
	class := ""
	if d.Failed {
		class = " class=\"bad\""
	}
	fmt.Fprintf(&b, "<div class=\"act\"><button type=\"button\" id=\"se-act\">%s</button><span id=\"se-says\" role=\"status\"%s>%s</span></div>\n</main>\n", act, class, esc(state))
	b.WriteString("<script>\n" + widgets.Script + script + "</script>\n")
	s.Body = []byte(b.String())
	page, err := s.Page()
	if err != nil {
		return nil, err
	}
	return data.Dictate(page), nil
}
