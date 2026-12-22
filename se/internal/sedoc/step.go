package sedoc

// The page of the output of a step (TPL1): every template below se-std/step is drawn by this one renderer, from the
// fields of the template and in their order. A plain value is a line, and a list of objects is a table with a column
// for each field. On a phone each row is a frame of its own, so nothing scrolls to the side.

import (
	"bytes"
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"
)

// drawStep draws the whole document but its title, which the layout has.
func drawStep(b *bytes.Buffer, t *Template, _ Node, inst any) {
	root, _ := inst.(map[string]any)
	b.WriteString("<div class=\"se-step\">\n<dl>\n")
	names := t.order(slices.Sorted(maps.Keys(root)), nil, inst)
	var big []string
	for _, n := range names {
		switch {
		case n == "title":
		case isTable(root[n]):
			big = append(big, n)
		default:
			fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(words(n)), plainHTML(root[n]))
		}
	}
	b.WriteString("</dl>\n")
	for _, n := range big {
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(words(n)))
		t.table(b, root[n], []any{n}, inst)
	}
	b.WriteString("</div>\n")
}

// isTable says whether v is a list of objects, or an object that holds only objects, such as the questions.
func isTable(v any) bool {
	var es []any
	switch x := v.(type) {
	case []any:
		es = x
	case map[string]any:
		es = slices.Collect(maps.Values(x))
	}
	return len(es) > 0 && !slices.ContainsFunc(es, func(e any) bool { _, ok := e.(map[string]any); return !ok })
}

// table draws the value v at the path p as a table: a row for each object. The rows of an object are named by their
// field: by its name and its comment in the template, such as the text of a question.
func (t *Template) table(b *bytes.Buffer, v any, p []any, inst any) {
	var rows []map[string]any
	var heads []string
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			rows = append(rows, e.(map[string]any))
		}
	case map[string]any:
		for _, k := range t.order(slices.Sorted(maps.Keys(x)), p, inst) {
			rows, heads = append(rows, x[k].(map[string]any)), append(heads, t.nameOf(append(slices.Clone(p), k), k))
		}
	}
	has := map[string]any{}
	for _, r := range rows {
		maps.Copy(has, r)
	}
	below := append(slices.Clone(p), any(0))
	if heads != nil {
		below[len(below)-1] = slices.Sorted(maps.Keys(v.(map[string]any)))[0]
	}
	cols := t.order(slices.Sorted(maps.Keys(has)), below, inst)
	b.WriteString("<table>\n<thead><tr>")
	if heads != nil {
		b.WriteString("<th></th>")
	}
	for _, c := range cols {
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(words(c)))
	}
	b.WriteString("</tr></thead>\n<tbody>\n")
	for i, r := range rows {
		b.WriteString("<tr>")
		if heads != nil {
			fmt.Fprintf(b, "<td>%s</td>", html.EscapeString(heads[i]))
		}
		for _, c := range cols {
			if e, ok := r[c]; ok {
				fmt.Fprintf(b, "<td data-label=\"%s\">%s</td>", html.EscapeString(words(c)), plainHTML(e))
			} else {
				b.WriteString("<td></td>")
			}
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n")
}

// nameOf gives the comment of the field at the path p of the template, or its name in words.
func (t *Template) nameOf(p []any, name string) string {
	var s []string
	at := t.schema
	for _, k := range p {
		at = constraint(at, selectors([]any{k}))
	}
	for _, d := range at.Doc() {
		s = append(s, strings.Fields(d.Text())...)
	}
	if len(s) == 0 {
		return words(name)
	}
	return name + ": " + strings.Join(s, " ")
}

// plainHTML gives a value as text: a list with commas, or with a line for each entry that holds a comma itself; an
// object as its fields.
func plainHTML(v any) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "yes"
		}
		return "no"
	case []any:
		sep, parts := ", ", []string{}
		for _, e := range x {
			s := plainHTML(e)
			if strings.ContainsAny(s, ", ") {
				sep = "<br>"
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, sep)
	case map[string]any:
		var parts []string
		for _, k := range slices.Sorted(maps.Keys(x)) {
			parts = append(parts, html.EscapeString(words(k))+": "+plainHTML(x[k]))
		}
		return strings.Join(parts, "<br>")
	case string:
		return html.EscapeString(x)
	}
	return html.EscapeString(fmt.Sprint(v))
}

// words gives the name of a field in words: bottom_line is "Bottom line".
func words(name string) string {
	if name == "id" {
		return "ID"
	}
	s := strings.ReplaceAll(name, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}
