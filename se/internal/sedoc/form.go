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

	"se/internal/work/state"
	"se/std"
)

// formHome is how the name of the template of a form starts.
const formHome = Module + "/form/"

// FormFaults gives what the document in the text of a file lacks as a complete one, when it is made from a form of se-std: a draft may
// lack fields, and the end of a step takes none. nil for any other text.
func FormFaults(text []byte) ([]Error, error) {
	d, err := ReadHome(text)
	if err != nil || !strings.HasPrefix(d.Template, formHome) {
		return nil, nil
	}
	t, err := Load(std.FS, TemplateName(d.Template))
	if err != nil {
		return nil, err
	}
	return t.Check(d.Instance, Complete), nil
}

// drawForm draws each field of the instance but the title, which the layout has.
func drawForm(b *bytes.Buffer, t *Template, _ Node, inst any) { t.formFields(b, inst, "title") }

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
			fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(state.FieldName(k)), valueHTML(root[k]))
			continue
		}
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(state.FieldName(k)))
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
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(state.FieldName(c)))
	}
	b.WriteString("</tr></thead>\n<tbody>\n")
	for _, r := range rows {
		b.WriteString("<tr>")
		for _, c := range cols {
			if v, ok := r[c]; ok {
				fmt.Fprintf(b, "<td data-label=\"%s\"><div>%s</div></td>", html.EscapeString(state.FieldName(c)), valueHTML(v))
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
			parts = append(parts, html.EscapeString(state.FieldName(k))+": "+valueHTML(x[k]))
		}
		return strings.Join(parts, "<br>")
	}
	return html.EscapeString(fmt.Sprint(v))
}
