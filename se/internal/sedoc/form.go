package sedoc

// The page of a form (TPL1). One renderer draws each template below se-std/form from its fields, in their order: a list
// of objects is a table with a column for each field, any other value stands beside its name. On a phone each row is a
// frame of its own, so nothing scrolls to the side.

import (
	"bytes"
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/docpath"
	"se/internal/work/output"
)

// drawForm draws each field of the instance but the title, which the layout has.
func drawForm(b *bytes.Buffer, t *Template, inst any) { t.formFields(b, inst, "title") }

// formFields draws the fields of the instance, in the order of the form, without the ones of done.
func (t *Template) formFields(b *bytes.Buffer, inst any, done ...string) {
	root, _ := inst.(map[string]any)
	list := false
	for _, k := range t.order(slices.Sorted(maps.Keys(root)), nil, inst) {
		rows, table := objects(root[k])
		if slices.Contains(done, k) {
			continue
		}
		if list == table { // a table stands outside the list of the plain values
			b.WriteString(map[bool]string{true: "</dl>\n", false: "<dl class=\"se-form\">\n"}[list])
			list = !list
		}
		if !table {
			fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(output.FieldName(k)), valueHTML(root[k]))
			continue
		}
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(output.FieldName(k)))
		has := map[string]any{}
		for _, r := range rows {
			maps.Copy(has, r)
		}
		cols := t.order(slices.Sorted(maps.Keys(has)), []any{k, 0}, inst)
		formTable(b, cols, rows)
	}
	if list {
		b.WriteString("</dl>\n")
	}
}

// objects gives the objects of a list that holds nothing else.
func objects(v any) ([]map[string]any, bool) {
	es, _ := v.([]any)
	var out []map[string]any
	for _, e := range es {
		m, ok := e.(map[string]any)
		if !ok {
			return nil, false
		}
		out = append(out, m)
	}
	return out, len(out) > 0
}

// formTable draws the fields cols of the rows.
func formTable(b *bytes.Buffer, cols []string, rows []map[string]any) {
	b.WriteString("<table class=\"se-form\">\n<thead><tr>")
	for _, c := range cols {
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(output.FieldName(c)))
	}
	b.WriteString("</tr></thead>\n<tbody>\n")
	for _, r := range rows {
		b.WriteString("<tr>")
		for _, c := range cols {
			if v, ok := r[c]; ok {
				fmt.Fprintf(b, "<td data-label=\"%s\"><div>%s</div></td>", html.EscapeString(output.FieldName(c)), valueHTML(v))
			} else {
				b.WriteString("<td class=\"se-none\"></td>")
			}
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n")
}

// valueHTML gives a value that is no table: names with commas, texts as a list, an object with a
// line for each field.
func valueHTML(v any) string {
	switch x := v.(type) {
	case []any:
		var parts []string
		for _, e := range x {
			parts = append(parts, valueHTML(e))
		}
		if len(parts) == 0 {
			return "none"
		}
		if len(parts) > 1 && slices.ContainsFunc(parts, func(p string) bool { return strings.Contains(p, " ") }) {
			return "<ul><li>" + strings.Join(parts, "</li><li>") + "</li></ul>"
		}
		return strings.Join(parts, ", ")
	case map[string]any:
		var parts []string
		for _, k := range slices.Sorted(maps.Keys(x)) {
			parts = append(parts, html.EscapeString(output.FieldName(k))+": "+valueHTML(x[k]))
		}
		return strings.Join(parts, "<br>")
	}
	return html.EscapeString(fmt.Sprint(v))
}

// IsItem says whether a document of t is one item, such as a spike: it has an ID of its own among its fields.
func (t *Template) IsItem() bool { return slices.Contains(docpath.Names(t.schema), "id") }

// Questions gives what the template asks, a line for each field at the top: its name, its question and what may stand there.
// A step shows them when it makes its file.
func (t *Template) Questions() []string { return t.questions(t.schema, nil) }

// questions gives the question of each field of the struct v at p, with those below it.
func (t *Template) questions(v cue.Value, p []any) []string {
	var out []string
	it, err := v.Fields(cue.Optional(true))
	for err == nil && it.Next() {
		name, field := it.Selector().Unquoted(), it.Value()
		at := append(slices.Clone(p), any(name))
		var notes []string
		if ds := field.Doc(); len(ds) > 0 { // the comment of the template itself stands before one of its base
			notes = append(notes, strings.Join(strings.Fields(ds[0].Text()), " "))
		}
		list := field.IncompleteKind() == cue.ListKind
		if list {
			field, at = field.LookupPath(cue.MakePath(cue.AnyIndex)), append(at, 0)
		}
		may := allowedOf(field)
		if op, _ := field.Eval().Expr(); op == cue.OrOp {
			notes = append(notes, "One of "+may+".")
		} else if x := t.example(at); x != "" && !strings.Contains(strings.Join(notes, " "), strings.Trim(x, `"`)) && (strings.Contains(may, `=~"^`) || strings.HasPrefix(x, "{") && len(docpath.Names(field)) == 0) {
			notes = append(notes, "Such as "+x+".") // a pattern says nothing to a reader: an example does
		}
		if it.Selector().ConstraintType() == cue.OptionalConstraint {
			notes = append(notes, "May be left out.")
		}
		q := name
		if list {
			q += ", a list"
		}
		if len(notes) > 0 {
			q += " (" + strings.Join(notes, " ") + ")"
		}
		if below := t.questions(field, at); len(below) > 0 {
			q += ": " + strings.Join(below, "; ")
		}
		if name == "title" && len(p) == 0 { // it stands first in every document
			out = slices.Insert(out, 0, q)
			continue
		}
		out = append(out, q)
	}
	return out
}

// Next gives the end of the answer to a write of a draft: the first field that a complete document still needs, with what the
// template allows there and an example, so that the one who fills it in tries nothing out. "" for a complete document.
func (t *Template) Next(d Doc) string {
	if d.State != Draft {
		return ""
	}
	all := t.Check(d.Instance, Complete)
	open := slices.DeleteFunc(slices.Clone(all), func(e Error) bool { return e.Rule != RuleMissing })
	if len(open) == 0 && len(all) > 0 { // a rule over several fields: each has its value, and they do not fit together
		return "; every field has a value, but not this yet: " + all[0].Path + ": " + all[0].Allowed + "; " + all[0].Remedy
	}
	if len(open) == 0 {
		return "; nothing is open: doc/patch with the state complete ends it"
	}
	order := docpath.Names(t.schema) // a field can rest on one that the template has before it
	e := slices.MinFunc(open, func(a, b Error) int {
		return slices.Index(order, docpath.Tokens(a.Path)[0]) - slices.Index(order, docpath.Tokens(b.Path)[0])
	})
	text := "; next: " + e.Path + ", which takes " + e.Allowed
	if e.Example != "" {
		text += ", such as " + e.Example
	}
	if n := len(open) - 1; n > 0 {
		text += fmt.Sprintf("; %d more open after it", n)
	}
	return text
}
