package sedoc

// The forms that show more than their fields (TPL1): the picture of a context, the marks of an applicability matrix and
// the box of the options.

import (
	"bytes"
	"fmt"
	"html"
	"slices"
	"strings"

	"cuelang.org/go/cue"
)

// drawContext draws the product in the middle, what gives on the left and what gets on the right, with an arrow for each
// flow. The table below has the same flows in full.
func drawContext(b *bytes.Buffer, _ *Template, _ Node, inst any) {
	const lane, gap, textMost = 30, 14, 11 // the height of an arrow, the space between two names, the letters above an arrow
	outside, _ := getAs[[]any](inst, "/outside")
	flows, _ := getAs[[]any](inst, "/flows")
	system, _ := getAs[string](inst, "/system")
	type name struct {
		text  string
		flows []any
	}
	var sides [2][]name // left, right
	var high [2]int
	var rows []map[string]any
	for _, o := range outside {
		n := name{}
		n.text, _ = getAs[string](o, "/name")
		side, row := 0, map[string]any{"outside": n.text}
		row["stories"], _ = get(o, "/stories")
		for _, f := range flows {
			if to, _ := getAs[string](f, "/outside"); to != n.text {
				continue
			}
			n.flows = append(n.flows, f)
			what, _ := getAs[string](f, "/what")
			col := "gives"
			if way, _ := getAs[string](f, "/way"); way == "out" {
				side, col = 1, "gets"
			}
			had, _ := row[col].([]any)
			row[col] = append(had, what)
		}
		rows = append(rows, row)
		if len(n.flows) > 0 { // a draft may lack them
			sides[side] = append(sides[side], n)
			high[side] += lane*len(n.flows) + gap
		}
	}
	h := max(high[0], high[1], lane+gap)
	fmt.Fprintf(b, "<svg class=\"se-picture\" viewBox=\"0 0 360 %d\" role=\"img\" aria-label=\"%s and what it touches\">\n", h, html.EscapeString(system))
	b.WriteString("<defs><marker id=\"se-tip\" viewBox=\"0 0 8 8\" refX=\"7\" refY=\"4\" markerWidth=\"7\" markerHeight=\"7\" orient=\"auto\"><path d=\"M0 0 8 4 0 8z\"/></marker></defs>\n")
	fmt.Fprintf(b, "<rect class=\"se-us\" x=\"152\" y=\"4\" width=\"56\" height=\"%d\" rx=\"6\"/>\n", h-8)
	words := strings.Fields(system)
	for i, w := range words {
		fmt.Fprintf(b, "<text x=\"180\" y=\"%d\">%s</text>\n", h/2+5+16*i-8*(len(words)-1), html.EscapeString(cut(w, 7)))
	}
	for side, names := range sides {
		x, near, far := 2, 76, 150 // the box, and the ends of its arrows
		if side == 1 {
			x, near, far = 284, 284, 210
		}
		y := (h-high[side])/2 + gap/2
		for _, n := range names {
			tall := lane * len(n.flows)
			fmt.Fprintf(b, "<rect x=\"%d\" y=\"%d\" width=\"74\" height=\"%d\" rx=\"5\"/><text x=\"%d\" y=\"%d\">%s</text>\n", x, y, tall, x+37, y+tall/2+5, html.EscapeString(cut(n.text, textMost)))
			for i, f := range n.flows {
				from, to, at := near, far, y+lane*i+lane-8
				if way, _ := getAs[string](f, "/way"); way == "out" {
					from, to = far, near
				}
				what, _ := getAs[string](f, "/what")
				fmt.Fprintf(b, "<path d=\"M%d %dH%d\" marker-end=\"url(#se-tip)\"/><text x=\"%d\" y=\"%d\">%s</text>\n", from, at, to, (near+far)/2, at-5, html.EscapeString(cut(what, textMost)))
			}
			y += tall + gap
		}
	}
	b.WriteString("</svg>\n")
	formTable(b, []string{"outside", "gives", "gets", "stories"}, rows)
}

// cut gives the first most letters of s, with a sign that there are more.
func cut(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most-1]) + "…"
	}
	return s
}

// drawApplies draws a mark where a use case or a quality matters in a phase. The template has the names of the phases.
func drawApplies(b *bytes.Buffer, t *Template, _ Node, inst any) {
	rows, _ := getAs[[]any](inst, "/matrix")
	out, _ := getAs[[]any](inst, "/left_out")
	var phases, key []string
	if it, err := t.schema.LookupPath(cue.MakePath(cue.Hid("_names", "_"))).Fields(); err == nil {
		for it.Next() {
			p := it.Selector().Unquoted()
			name, _ := it.Value().String()
			phases = append(phases, p)
			if name = p + " " + name; slices.Contains(out, any(p)) {
				name = "<s>" + name + "</s>"
			}
			key = append(key, name)
		}
	}
	b.WriteString("<table class=\"se-grid se-marks\">\n<thead><tr><td></td><th>" + strings.Join(phases, "</th><th>") + "</th></tr></thead>\n<tbody>\n")
	for _, r := range rows {
		what, _ := getAs[string](r, "/what")
		in, _ := getAs[[]any](r, "/phases")
		fmt.Fprintf(b, "<tr><td>%s</td>", html.EscapeString(what))
		for _, p := range phases {
			b.WriteString(map[bool]string{true: "<td>✓</td>", false: "<td></td>"}[slices.Contains(in, any(p))])
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n<p class=\"se-key\">" + strings.Join(key, ", ") + "</p>\n")
}

// drawOptions draws the box: a row for each function, with its options and where each comes from. A dropped one is struck
// through, and says why.
func drawOptions(b *bytes.Buffer, t *Template, _ Node, inst any) {
	box, _ := getAs[[]any](inst, "/box")
	var functions []string
	cells := map[string]string{}
	for _, o := range box {
		at := func(k string) string { s, _ := getAs[string](o, "/"+k); return html.EscapeString(s) }
		f, option, source := at("function"), at("option"), at("source")
		if _, ok := cells[f]; !ok {
			functions = append(functions, f)
		}
		if why := at("dropped"); why != "" {
			option, source = "<s>"+option+"</s>", source+"<br>"+why
		}
		cells[f] += "<td><b>" + at("id") + "</b> " + option + "<br><small>" + source + "</small></td>"
	}
	b.WriteString("<h2>Box</h2>\n<table class=\"se-grid\">\n<tbody>\n")
	for _, f := range functions {
		b.WriteString("<tr><th>" + f + "</th>" + cells[f] + "</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n")
	t.formFields(b, inst, "title", "box")
}
