// Package sheet is the look of SE's own pages: one HTML file of folded parts, each with a table of rows that open. The
// colours and the rows are those of the project's cockpit. The page loads nothing, needs no obs, and fits a phone.
package sheet

import (
	"bytes"
	_ "embed"
	"fmt"
	"html"
	"strings"
)

//go:embed sheet.css
var css string

//go:embed sheet.js
var js string

// The tones of a state. The word always stands beside the dot, so no state is a colour alone.
const (
	OK   = "ok"
	Warn = "warn"
	Bad  = "bad"
	Now  = "now"
	None = "none"
)

// Page is one page.
type Page struct {
	Title string
	Under []string // short facts under the title, such as "3 out of date"
	Parts []Part
}

// Part is one part that folds.
type Part struct {
	Slug, Title string
	Count       string // a figure beside the title, such as 19 or 2/7; "" for none
	Open        bool
	Body        string // HTML before the rows
	Rows        []Row
}

// Row is one row of a part's table. A row with a Body opens.
type Row struct {
	Slug        string
	Name, Text  string
	State, Tone string // the state in a word, and the tone of its dot
	Mark        string // a word beside the name, such as "in work"
	Body        string // HTML
}

// HTML gives the page as one file.
func (p Page) HTML() []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n<title>%s</title>\n<style>\n%s</style>\n</head>\n<body>\n<main>\n<h1>%s</h1>\n", Text(p.Title), css, Text(p.Title))
	if len(p.Under) > 0 {
		b.WriteString("<p class=\"under\">")
		for _, u := range p.Under {
			fmt.Fprintf(&b, "<span>%s</span> ", Text(u))
		}
		b.WriteString("</p>\n")
	}
	for _, t := range p.Parts {
		t.write(&b)
	}
	fmt.Fprintf(&b, "</main>\n<script>\n%s</script>\n</body>\n</html>\n", js)
	return b.Bytes()
}

func (t Part) write(b *bytes.Buffer) {
	open, count, state := "", "", ""
	if t.Open {
		open = " open"
	}
	if t.Count != "" {
		count = fmt.Sprintf(" <span class=\"count\">%s</span>", Text(t.Count))
	}
	fmt.Fprintf(b, "<details class=\"part\" id=\"%s\"%s>\n<summary><h2>%s</h2>%s</summary>\n%s", Text(t.Slug), open, Text(t.Title), count, t.Body)
	if len(t.Rows) > 0 {
		for _, r := range t.Rows { // one row with a state gives each row of the part its column
			if r.State != "" {
				state = " state"
			}
		}
		b.WriteString("<div class=\"rows\">\n")
		for _, r := range t.Rows {
			r.write(b, state)
		}
		b.WriteString("</div>\n")
	}
	b.WriteString("</details>\n")
}

func (r Row) write(b *bytes.Buffer, state string) {
	id := ""
	if r.Slug != "" {
		id = fmt.Sprintf(" id=\"%s\"", Text(r.Slug))
	}
	var cells strings.Builder
	fmt.Fprintf(&cells, "<span class=\"name\">%s", Text(r.Name))
	if r.Mark != "" {
		fmt.Fprintf(&cells, " <span class=\"mark\">%s</span>", Text(r.Mark))
	}
	fmt.Fprintf(&cells, "</span><span class=\"text\">%s</span>", Text(r.Text))
	if state != "" {
		fmt.Fprintf(&cells, "<span class=\"is\" data-tone=\"%s\">%s</span>", r.Tone, Text(r.State))
	}
	if r.Body == "" {
		fmt.Fprintf(b, "<div class=\"row%s\"%s>%s</div>\n", state, id, cells.String())
		return
	}
	fmt.Fprintf(b, "<details class=\"item\"%s>\n<summary class=\"row%s\">%s</summary>\n<div class=\"more\">\n%s</div>\n</details>\n", id, state, cells.String(), r.Body)
}

// Text gives s as text of the page: never as markup.
func Text(s string) string { return html.EscapeString(s) }

// Para gives each paragraph of s, split at an empty line, as a paragraph of the page.
func Para(s string) string {
	var b strings.Builder
	for _, p := range strings.Split(s, "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			b.WriteString("<p>" + Text(p) + "</p>\n")
		}
	}
	return b.String()
}
