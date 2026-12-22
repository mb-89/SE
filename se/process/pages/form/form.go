// Package form makes the form page of each template (PG2.3): SE's own page shell with the fields of the template (PG2.1).
// SE serves it with Send, and a snapshot of it is a file with Save, for somebody without SE.
package form

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"
	"unicode"

	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/forms/widgets"
	"se/internal/pages/frame"
	"se/internal/pages/view"
	"se/internal/sedoc"
)

// Base is the look of a page that SE draws itself: its title, its bottom line and the bar with its button.
//
//go:embed base.css
var Base string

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
	*sedoc.Template
	Words string // its name in words: pugh, step item
	Slug  string // of the page form-<slug>
	Bare  string // of an item: the name by which an item names it, such as requirement; "" for a document
}

// Is says whether the template reference ref of a document or an item names t, in any version.
func (t Template) Is(ref string) bool {
	name, _, _ := strings.Cut(ref, "@")
	own, _, _ := strings.Cut(t.Ref(), "@")
	return name == own || t.Bare != "" && strings.EqualFold(name, t.Bare)
}

// Top gives the order of the fields of an item, those of the template that it builds on first. The file names the
// template, and no person fills it in. nil: the order of the template.
func (t Template) Top() []string {
	if t.Bare == "" {
		return nil
	}
	return slices.DeleteFunc(t.Fields(), func(n string) bool { return n == "template" })
}

// Input is what the pages are made from.
type Input struct {
	Docs   []*sedoc.Template                   // the document templates of se-std
	Items  map[string]*sedoc.Template          // the item templates of se-std and of the project, by their bare names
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
	for _, t := range in.Docs {
		full, _, _ := strings.Cut(t.Ref(), "@")
		out = append(out, Template{t, strings.ReplaceAll(t.Name[strings.LastIndex(t.Name, "/")+1:], "-", " "), view.Slug(full), ""})
	}
	for _, n := range slices.Sorted(maps.Keys(in.Items)) {
		if t := in.Items[n]; slices.Contains(t.Fields(), "id") && !slices.Contains(t.Fields(), "body") {
			out = append(out, Template{t, words(t.Def()), view.Slug(n), n})
		}
	}
	for i, t := range out {
		if j := slices.IndexFunc(out, func(o Template) bool { return o.Slug == t.Slug }); j < i {
			return nil, refuse("duplicate-slug", "the templates "+out[j].Ref()+" and "+t.Ref()+" both give the page form-"+t.Slug, "one page for each template", "rename one of the templates")
		}
	}
	return out, nil
}

// words gives the name of a definition in words: StepItem is a step item.
func words(def string) string {
	var b strings.Builder
	for i, r := range def {
		if i > 0 && unicode.IsUpper(r) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// Pages gives one page for each template, for the page list.
func Pages(in Input) ([]data.Page, error) {
	ts, err := Templates(in)
	if err != nil {
		return nil, err
	}
	var out []data.Page
	for _, t := range ts {
		out = append(out, data.Page{Name: "form-" + t.Slug, Kind: data.Ready, Rule: rule{t.Words},
			Bytes: func(ask data.Ask, choices map[string]string) ([]byte, error) {
				d := Drawing{Template: t, Served: ask.Served}
				if home := choices[Item]; home != "" && home != New {
					e, err := in.Find(home)
					if err != nil {
						return nil, refuse("no-item", home+": "+err.Error(), "the Markdown file of a document or item, or "+New, "check the file; "+New+" gives an empty form")
					}
					if !t.Is(e.Template) {
						return nil, refuse("wrong-template", home+" has the template "+e.Template, "a "+t.Words, "open the form of its template")
					}
					d.Existing = &e
				}
				return Draw(d, in.Tokens)
			}})
	}
	return out, nil
}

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
	s := sedoc.Shell{Doc: sedoc.Doc{Template: t.Ref(), ID: New, State: sedoc.Draft, Instance: map[string]any{}}, Title: "New " + t.Words,
		Tokens: tokens, CSS: widgets.CSS + Base + css}
	lead := "Fill each field of a " + t.Words + "."
	if e := d.Existing; e != nil {
		if e.Instance == nil {
			e.Instance = map[string]any{}
		}
		s.Doc, s.Home = sedoc.Doc{Template: t.Ref(), ID: e.ID, State: e.State, Instance: e.Instance}, e.Home
		title, _ := e.Instance["title"].(string)
		s.Title, lead = strings.TrimSpace(e.ID+" "+title), "Change the fields of "+e.ID+"."
	}
	answers := d.Answers
	if answers == nil {
		answers, _ = s.Instance.(map[string]any)
	}
	form, err := widgets.Form(t.Value(), answers, d.Problems, t.Top()...)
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
	fmt.Fprintf(&b, "<main data-mode=\"%s\" data-page=\"form-%s\">\n<h1>%s</h1>\n<p class=\"meta\">Template: %s · item: %s</p>\n", mode, t.Slug, esc(s.Title), esc(t.Words), esc(s.ID))
	fmt.Fprintf(&b, "<div class=\"bluf\"><strong>Bottom line</strong> <span id=\"lead\">%s <span data-for=\"send\">Then press Send: SE checks your answers at once.</span>"+
		"<span data-for=\"file\">Then press Save: your answers stay in this file. Send the file back to the person who sent it.</span></span>"+
		"<noscript>Open the file in a browser: here it cannot be filled.</noscript></div>\n", esc(lead))
	if d.Existing == nil {
		fmt.Fprintf(&b, "<div class=\"file\" data-for=\"send\"><label for=\"se-file\">File in the project <span class=\"req\">required</span></label>"+
			"<input type=\"text\" id=\"se-file\" data-dictate=\"off\" autocomplete=\"off\" placeholder=\"docs/%s.md\" value=\"%s\"></div>\n", esc(strings.ReplaceAll(t.Words, " ", "-")), esc(d.To))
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
