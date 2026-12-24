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

	"se/internal/sedoc/value"
)

// drawContext draws the product in the middle, what gives on the left and what gets on the right, with an arrow for each
// flow. The table below has the same flows in full.
func drawContext(b *bytes.Buffer, _ *Template, _ Node, inst any) {
	const lane, gap, textMost = 30, 14, 11 // the height of an arrow, the space between two names, the letters above an arrow
	type flow struct{ Outside, What, Way string }
	type name struct {
		Name    string
		Stories any
		flows   []flow
	}
	var sides [2][]name // left, right
	var high [2]int
	var rows []map[string]any
	for _, n := range as[[]name](inst, "/outside") {
		var ways [2][]any // what it gives, what it gets
		side := 0
		for _, f := range as[[]flow](inst, "/flows") {
			if f.Outside != n.Name {
				continue
			}
			n.flows = append(n.flows, f)
			way := 0
			if f.Way == "out" {
				way, side = 1, 1
			}
			ways[way] = append(ways[way], f.What)
		}
		row := map[string]any{"outside": n.Name}
		for k, v := range map[string]any{"gives": ways[0], "gets": ways[1], "stories": n.Stories} {
			if v = value.Filled(v); v != nil {
				row[k] = v
			}
		}
		rows = append(rows, row)
		if len(n.flows) > 0 { // a draft may lack them
			sides[side] = append(sides[side], n)
			high[side] += lane*len(n.flows) + gap
		}
	}
	h, system := max(high[0], high[1], lane+gap), as[string](inst, "/system")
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
			fmt.Fprintf(b, "<rect x=\"%d\" y=\"%d\" width=\"74\" height=\"%d\" rx=\"5\"/><text x=\"%d\" y=\"%d\">%s</text>\n", x, y, tall, x+37, y+tall/2+5, html.EscapeString(cut(n.Name, textMost)))
			for i, f := range n.flows {
				from, to, at := near, far, y+lane*i+lane-8
				if f.Way == "out" {
					from, to = far, near
				}
				fmt.Fprintf(b, "<path d=\"M%d %dH%d\" marker-end=\"url(#se-tip)\"/><text x=\"%d\" y=\"%d\">%s</text>\n", from, at, to, (near+far)/2, at-5, html.EscapeString(cut(f.What, textMost)))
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
	out := as[[]string](inst, "/left_out")
	var phases, key []string
	if it, err := t.schema.LookupPath(cue.MakePath(cue.Hid("_names", "_"))).Fields(); err == nil {
		for it.Next() {
			p := it.Selector().Unquoted()
			name, _ := it.Value().String()
			phases = append(phases, p)
			if name = p + " " + name; slices.Contains(out, p) {
				name = "<s>" + name + "</s>"
			}
			key = append(key, name)
		}
	}
	b.WriteString("<table class=\"se-grid se-marks\">\n<thead><tr><td></td><th>" + strings.Join(phases, "</th><th>") + "</th></tr></thead>\n<tbody>\n")
	for _, r := range as[[]struct {
		What   string
		Phases []string
	}](inst, "/matrix") {
		fmt.Fprintf(b, "<tr><td>%s</td>", html.EscapeString(r.What))
		for _, p := range phases {
			b.WriteString(map[bool]string{true: "<td>✓</td>", false: "<td></td>"}[slices.Contains(r.Phases, p)])
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n<p class=\"se-key\">" + strings.Join(key, ", ") + "</p>\n")
}

// drawOptions draws the box: a row for each function, with its options and where each comes from. A dropped one is struck
// through, and says why.
func drawOptions(b *bytes.Buffer, t *Template, _ Node, inst any) {
	var functions []string
	cells := map[string]string{}
	for _, o := range as[[]map[string]string](inst, "/box") {
		at := func(k string) string { return html.EscapeString(o[k]) }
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
