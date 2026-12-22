// Package view is PG1.4: one content per item of a template, and three modes to show it in a page: a page of its
// own, a part in the flow of another page, and a row of a table that opens in place. The view writes Markdown and
// obs fences only; the frame (PG1.1) and obs-html make the HTML in the one style.
package view

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/pages/frame"
)

// Field is one field of a template, in the schema's order.
type Field struct {
	Name, Title, Help, Type string
	Enum                    []string
	Required                bool
}

// Template is what the view reads from a template's JSON Schema.
type Template struct {
	Name, Title, Help string
	Fields            []Field
}

// Holds says what a snapshot of a page keeps of the item notes a mode gives (DEC-U54, V16).
type Holds int

const (
	// HoldsAll keeps every item note, also the notes of rows that are not open. The default.
	HoldsAll Holds = iota
	// HoldsShown keeps only the notes whose content the part shows open.
	HoldsShown
	// HoldsNone keeps no item note.
	HoldsNone
)

// Part is what mode 2 and mode 3 give a host page: Markdown for the host note, and the item notes for the host
// view's Unlisted.
type Part struct {
	Markdown string
	Notes    []frame.Note
	Holds    Holds
	shown    []string // the slugs whose content the part shows open
}

// ItemPage is mode 1: a page with the item as its one view.
type ItemPage struct {
	Page  frame.Page
	Holds Holds
	View  View // the view the page opens in; the reader can switch it (DEC-U56, V17)
}

// View is a view setting of a page (DEC-U56): both render the same content, and any page can switch between them.
type View int

const (
	// ViewNormal is the page's normal view.
	ViewNormal View = iota
	// ViewDocument lays the same content out like a document ("Show as pages").
	ViewDocument
)

func refuse(format string, a ...any) error { return &sio.Refused{Msg: fmt.Sprintf(format, a...)} }

// MaxColumns is the most fields a table shows beside the title, so a row fits a phone (DEC-U45, V8).
const MaxColumns = 3

// LeadBlock is the block id of an item's bottom line; mode 2 embeds it (V7).
const LeadBlock = "lead"

// Slug gives the note slug of an item ID (V10): lower case, each run of other characters one hyphen.
func Slug(id string) string {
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

var (
	calloutRE = regexp.MustCompile(`(?i)^>\s*\[!bluf\][+-]?`)
	blockIDRE = regexp.MustCompile(`^\^[A-Za-z0-9-]+$`)
	headingRE = regexp.MustCompile(`^(#{1,6})\s`)
)

// title gives the item's title: its front-matter title, else its ID. Characters the frame refuses in a title
// become their nearest allowed ones, so an item is never hidden for its title.
func title(e items.Entry) string {
	s, _ := e.Fields["title"].(string)
	if strings.TrimSpace(s) == "" {
		s = e.ID
	}
	s = strings.NewReplacer("[", "(", "]", ")", "|", "/", "\r", " ", "\n", " ").Replace(s)
	return strings.TrimSpace(s)
}

// lead takes the bottom line out of the item's text (V5): its [!bluf] callout, else its first paragraph. It gives
// the lead lines and the rest of the text; no lead gives nil.
func lead(body string) ([]string, []string) {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(firstText(lines)), "# ") {
		i := indexText(lines)
		lines = append(lines[:i:i], lines[i+1:]...) // the title heading: the frame writes the title
	}
	for i, l := range lines {
		if !calloutRE.MatchString(strings.TrimSpace(l)) {
			continue
		}
		j := i + 1
		var out []string
		for j < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j]), ">") {
			out = append(out, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[j]), ">")))
			j++
		}
		k := j
		for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
			k++
		}
		if k < len(lines) && blockIDRE.MatchString(strings.TrimSpace(lines[k])) {
			j = k + 1
		}
		return out, cut(lines, i, j)
	}
	i := indexText(lines)
	if i < 0 {
		return nil, lines
	}
	l := strings.TrimSpace(lines[i])
	if headingRE.MatchString(l) || strings.HasPrefix(l, "```") || strings.HasPrefix(l, ">") || strings.HasPrefix(l, "|") ||
		strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") {
		return nil, lines
	}
	j := i
	var out []string
	for j < len(lines) && strings.TrimSpace(lines[j]) != "" {
		out = append(out, strings.TrimSpace(lines[j]))
		j++
	}
	return out, cut(lines, i, j)
}

// cut takes lines[i:j] out; where blank lines then meet, it keeps one.
func cut(lines []string, i, j int) []string {
	if i > 0 && strings.TrimSpace(lines[i-1]) == "" {
		for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
			j++
		}
	}
	return append(lines[:i:i], lines[j:]...)
}

func indexText(lines []string) int {
	for i, l := range lines {
		if strings.TrimSpace(l) != "" {
			return i
		}
	}
	return -1
}

func firstText(lines []string) string {
	if i := indexText(lines); i >= 0 {
		return lines[i]
	}
	return ""
}

// text makes a value one line of Markdown text with no HTML in it (V11, V12): a value of any type shows as text.
func text(v any) string {
	var s string
	switch x := v.(type) {
	case nil:
		return "(empty)"
	case string:
		s = x
	case bool:
		s = map[bool]string{true: "yes", false: "no"}[x]
	case []any:
		parts := make([]string, len(x))
		for i, p := range x {
			parts[i] = text(p)
		}
		return strings.Join(parts, ", ")
	case map[string]any:
		b, err := json.Marshal(x)
		if err != nil {
			s = fmt.Sprint(x)
		} else {
			s = string(b)
		}
	default:
		s = fmt.Sprint(x)
	}
	if strings.TrimSpace(s) == "" {
		return "(empty)"
	}
	s = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", " ", "\n", " ").Replace(s)
	return strings.TrimSpace(s)
}

// Content gives the item's note with its one content (V4, V5): the bottom line with the block id ^lead, the
// template's fields in order with their help, the fields the template does not know, then the item's own text.
func Content(t Template, e items.Entry) (frame.Note, error) {
	slug := Slug(e.ID)
	if slug == "" {
		return frame.Note{}, refuse("the item ID %q gives no note name; want letters or digits in the ID; remedy: give the item an ID with letters or digits", e.ID)
	}
	n := frame.Note{Slug: slug, Title: title(e), Fields: map[string]any{}}
	for k, v := range e.Fields {
		if k != "title" {
			n.Fields[k] = v
		}
	}
	if _, ok := n.Fields["template"]; !ok && e.Template != "" {
		n.Fields["template"] = e.Template
	}
	ls, rest := lead(e.Body)
	if len(ls) == 0 {
		ls = []string{n.Title}
	}
	var b strings.Builder
	b.WriteString("> [!bluf]\n")
	for _, l := range ls {
		b.WriteString("> " + l + "\n")
	}
	b.WriteString("\n^" + LeadBlock + "\n\n## Fields\n\n")
	known := map[string]bool{"title": true, "template": true}
	for _, f := range t.Fields {
		known[f.Name] = true
		b.WriteString("- **" + text(f.Title) + ":** " + text(e.Fields[f.Name]) + "\n")
		var help []string
		if f.Help != "" {
			help = append(help, text(f.Help))
		}
		if f.Required {
			help = append(help, "Required.")
		}
		if len(f.Enum) > 0 {
			help = append(help, "One of: "+text(strings.Join(f.Enum, ", "))+".")
		}
		if len(help) > 0 {
			b.WriteString("  - " + strings.Join(help, " ") + "\n")
		}
	}
	var other []string
	for k := range e.Fields {
		if !known[k] {
			other = append(other, k)
		}
	}
	sort.Strings(other)
	if len(other) > 0 {
		b.WriteString("\n## Other fields\n\n")
		for _, k := range other {
			b.WriteString("- **" + text(k) + ":** " + text(e.Fields[k]) + "\n  - Not in the template.\n")
		}
	}
	for i, l := range rest {
		if m := headingRE.FindStringSubmatch(l); m != nil && len(m[1]) == 1 {
			rest[i] = "#" + l // a first-level heading in the text: the title is the only one
		}
	}
	if r := strings.TrimSpace(strings.Join(rest, "\n")); r != "" {
		if !strings.HasPrefix(r, "## ") {
			b.WriteString("\n## Text\n")
		}
		b.WriteString("\n" + r + "\n")
	}
	n.Body = b.String()
	return n, nil
}

// Page is mode 1 (V6): a page with the item as its one view. SE serves it; its snapshot holds all (V16). It opens in
// the document view by default; the reader can switch the view (V17, DEC-U56).
func Page(t Template, e items.Entry) (ItemPage, error) {
	n, err := Content(t, e)
	if err != nil {
		return ItemPage{}, err
	}
	return ItemPage{Page: frame.Page{Title: n.Title, Views: []frame.View{{Note: n}}}, Holds: HoldsAll, View: ViewDocument}, nil
}

// Embed is mode 2 (V7): a block embed of the item's bottom line and a link to its note, which goes into the
// host's Unlisted. The host holds no copy of the content, so a comment lands on the item (V17).
func Embed(t Template, e items.Entry) (Part, error) {
	n, err := Content(t, e)
	if err != nil {
		return Part{}, err
	}
	md := "![[" + n.Slug + "#^" + LeadBlock + "]]\n\n[[" + n.Slug + "|Open the full item]]\n"
	return Part{Markdown: md, Notes: []frame.Note{n}, Holds: HoldsAll, shown: []string{n.Slug}}, nil
}

type baseView struct {
	Type    string         `yaml:"type"`
	Name    string         `yaml:"name"`
	Order   []string       `yaml:"order,flow"`
	ObsHTML map[string]any `yaml:"obsHtml"`
}

type base struct {
	Filters    any                          `yaml:"filters"` // obs's Bases filter grammar: comparisons, combined with and, or and not
	Properties map[string]map[string]string `yaml:"properties"`
	Views      []baseView                   `yaml:"views"`
}

// Table is mode 3 (V8): a base fence with one table view, the title and at most three chosen front-matter fields
// as columns, filtered on the template and the items. An opened row shows the item's note in place: its text holds
// the whole content, so the view lists no detail field (detailFields: []).
func Table(t Template, es []items.Entry, columns []string) (Part, error) {
	if len(columns) > MaxColumns {
		return Part{}, refuse("the table of %q asks for %d columns; want at most %d beside the title, so a row fits a phone; remedy: choose the fields that matter in this list", t.Title, len(columns), MaxColumns)
	}
	fields := map[string]string{}
	for _, f := range t.Fields {
		fields[f.Name] = f.Title
	}
	seenCol := map[string]bool{}
	for _, c := range columns {
		if _, ok := fields[c]; !ok || c == "title" {
			return Part{}, refuse("the column %q is no front-matter field of the template %q; want one of its fields (the title is always the first column); remedy: choose a field of the template", c, t.Name)
		}
		if seenCol[c] {
			return Part{}, refuse("the column %q is asked for twice; want each column once; remedy: name it once", c)
		}
		seenCol[c] = true
	}
	p := Part{Holds: HoldsAll}
	ids := map[string]string{}
	var names []string
	for _, e := range es {
		if e.Template != t.Name {
			return Part{}, refuse("the item %q has the template %q; want %q in this table; remedy: give each template its own table", e.ID, e.Template, t.Name)
		}
		n, err := Content(t, e)
		if err != nil {
			return Part{}, err
		}
		if other, ok := ids[n.Slug]; ok {
			return Part{}, refuse("the items %q and %q have one note name %q; want one name per item; remedy: change one of the IDs", other, e.ID, n.Slug)
		}
		ids[n.Slug] = e.ID
		names = append(names, "file.name == "+strconv.Quote(n.Slug))
		p.Notes = append(p.Notes, n)
	}
	var which any = map[string]any{"or": names}
	if len(names) == 0 {
		which = `file.name == ""` // no item: no row; obs takes no empty or
	}
	spec := base{
		Filters:    map[string]any{"and": []any{"template == " + strconv.Quote(t.Name), which}},
		Properties: map[string]map[string]string{"title": {"displayName": "Title"}},
		Views: []baseView{{Type: "table", Name: t.Title, Order: append([]string{"title"}, columns...),
			ObsHTML: map[string]any{"detailFields": []string{}}}},
	}
	for _, c := range columns {
		spec.Properties[c] = map[string]string{"displayName": fields[c]}
	}
	y, err := yaml.Marshal(spec)
	if err != nil {
		return Part{}, err
	}
	p.Markdown = "```base\n" + string(y) + "```\n"
	return p, nil
}

// Keep gives the item notes that a snapshot of the part holds (V16).
func (h Holds) Keep(p Part) []frame.Note {
	switch h {
	case HoldsAll:
		return p.Notes
	case HoldsShown:
		var out []frame.Note
		for _, n := range p.Notes {
			for _, s := range p.shown {
				if n.Slug == s {
					out = append(out, n)
				}
			}
		}
		return out
	}
	return nil
}
