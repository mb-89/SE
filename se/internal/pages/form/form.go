// Package form makes the form page of each template (PG2.3): SE's own page shell with the fields of the template (PG2.1).
// It is one file with Save: a person fills it, without SE and without a network, and se form reads it back (PG2.2). At their own
// computer the local door shows it, and Save sends it there (IF4.h).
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

	"cuelang.org/go/cue"

	"se/internal/errid"
	"se/internal/io/programs/quote"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/forms/widgets"
	"se/internal/pages/frame"
	"se/internal/sedoc"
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

// Fixed is the values of something that is there already which its form shows and nobody changes in it: SE gave the ID, and
// other files name it. The reader of a returned form keeps the same ones (PG2.2).
func Fixed() []string { return []string{"/id"} }

// Template is one template that gets a form.
type Template struct {
	Name   string // in words: pugh, requirement
	Slug   string // of the page form-<slug>
	Ref    string // with its version
	Schema cue.Value
}

// Input is what the pages are made from.
type Input struct {
	Docs   []*sedoc.Template                 // the templates of documents
	Items  map[string]*sedoc.Template        // the templates of items, those of the project too, by their bare name
	Tokens json.RawMessage                   // the style tokens of se-std
	Find   func(id string) (Existing, error) // a document or an item by its ID, or by its file
	Served bool                              // the local door shows the page: Save sends the answers to SE (IF4.h)
}

// Existing is a document or an item that a form changes.
type Existing struct {
	Home, Template, ID, State string
	Instance                  map[string]any
}

// Templates gives the templates that get a form: the documents, and the items. A template of a part, such as the SIPOC of a
// step, has no ID and is no item. A work item has none, for no widget holds the sections that its body must have.
func Templates(in Input) ([]Template, error) {
	var out []Template
	add := func(name, slug, ref string, v cue.Value) error {
		if i := slices.IndexFunc(out, func(t Template) bool { return t.Slug == slug }); i >= 0 {
			return msg.Refuse(errid.PagesFormTwice, "the templates "+out[i].Ref+" and "+ref+" both give the page form-"+slug, "one page for each template", "rename one of the templates")
		}
		out = append(out, Template{Name: strings.ReplaceAll(name, "-", " "), Slug: slug, Ref: ref, Schema: v})
		return nil
	}
	for _, t := range in.Docs {
		full, _, _ := strings.Cut(t.Ref(), "@")
		if err := add(t.Name[strings.LastIndex(t.Name, "/")+1:], slug(full), t.Ref(), t.Schema()); err != nil {
			return nil, err
		}
	}
	for _, n := range slices.Sorted(maps.Keys(in.Items)) {
		t := in.Items[n]
		body := t.Schema().LookupPath(cue.MakePath(cue.Str(sedoc.BodyField).Required()))
		if !t.Has("id") || body.LookupPath(cue.ParsePath("sections")).Exists() { // one with a mark, as in raid, may be left out
			continue
		}
		if err := add(words(t.Def()), slug(n), t.Ref(), t.Schema()); err != nil {
			return nil, err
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
		out = append(out, data.Page{Name: prefix + t.Slug, Kind: data.Ready, Rule: rule{t.Name},
			Bytes: func(_ data.Ask, choices map[string]string) ([]byte, error) {
				id := choices[Item]
				if id == "" || id == New {
					return Draw(t, nil, in.Tokens, in.Served)
				}
				e, err := in.Find(id)
				if err != nil {
					return nil, msg.Refuse(errid.PagesFormGone, id+": "+err.Error(), "the ID of a document or item, its Markdown file, or "+New, "check the ID; "+New+" gives an empty form")
				}
				if short(e.Template) != short(t.Ref) {
					return nil, msg.Refuse(errid.PagesFormOther, id+" has the template "+e.Template, "a "+t.Name, "make the form of its template: se snapshot "+quote.Word(PageOf(e.Template)))
				}
				return Draw(t, &e, in.Tokens, in.Served)
			}})
	}
	return out, nil
}

// short gives a template reference without its version, and the bare name of the template of an item.
func short(ref string) string {
	if n, ok := sedoc.ItemName(ref); ok {
		return n
	}
	s, _, _ := strings.Cut(ref, "@")
	return s
}

const prefix = "form-"

// PageOf gives the name of the form page of the template ref.
func PageOf(ref string) string { return prefix + slug(short(ref)) }

// slug gives the page name of an ID (V10): lower case, each run of other characters one hyphen.
func slug(id string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(id) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if hyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			hyphen = false
			b.WriteRune(r)
			continue
		}
		hyphen = true
	}
	return b.String()
}

// rule asks for the item of a snapshot; the page draws what it holds.
type rule struct{ name string }

func (rule) Name() string { return "form" }

// Holds is for the pages of obs: a form gives its bytes, with the choice in them.
func (rule) Holds(p frame.Page, _ map[string]string) (frame.Page, error) { return p, nil }

func (r rule) Questions() []data.Question {
	return []data.Question{{Key: Item, Text: "the ID of the " + r.name + " to fill, or " + New}}
}

// Draw gives the finished form of the template t, for e, or for something new. served: Save sends the answers to the local door.
func Draw(t Template, e *Existing, tokens json.RawMessage, served bool) ([]byte, error) {
	s := sedoc.Shell{Doc: sedoc.Doc{Template: t.Ref, ID: New, State: sedoc.Draft, Instance: map[string]any{}}, Title: "New " + t.Name,
		Tokens: tokens, CSS: widgets.CSS + css}
	lead := "Fill each field of a " + t.Name + "."
	var fixed []string
	if e != nil {
		if e.Instance == nil {
			e.Instance = map[string]any{}
		}
		s.Doc, s.Home = sedoc.Doc{Template: t.Ref, ID: e.ID, State: e.State, Instance: e.Instance}, e.Home
		title, _ := e.Instance["title"].(string)
		s.Title, lead = strings.TrimSpace(e.ID+" "+title), "Change the fields of "+e.ID+"."
		fixed = Fixed()
	}
	form, err := widgets.Form(t.Schema, s.Instance, nil, fixed...)
	if err != nil {
		return nil, err
	}
	esc := html.EscapeString
	send, then := "", "Then press Save and give the file back."
	if served {
		send, then = " data-send", "Then press Save: SE writes your answers into the project."
	}
	s.Body = fmt.Appendf(nil, "<main data-page=\"%s\"%s>\n<h1>%s</h1>\n<p class=\"lead\">%s %s<noscript> Open the file in a browser: here it cannot be filled.</noscript></p>\n"+
		"%s<section class=\"se-beside\"><label for=\"se-comment\">A comment on the whole</label><textarea id=\"se-comment\" rows=\"3\"></textarea>\n"+
		"<label for=\"se-who\">Your name</label><input id=\"se-who\" type=\"text\" value=\"\"></section>\n<div class=\"act\"><button type=\"button\" id=\"se-act\">Save</button><span id=\"se-says\" role=\"status\"></span></div>\n</main>\n<script>\n%s%s</script>\n",
		prefix+t.Slug, send, esc(s.Title), esc(lead), then, form.HTML, widgets.Script, script)
	return s.Page()
}
