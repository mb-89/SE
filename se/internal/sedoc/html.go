package sedoc

// The page of a document (SET1.1, SET1.2, D9, D10): one standalone file. Its own CSS is inline, with the style tokens as CSS
// custom properties. The document is in the data block <script type="application/json" id="se-instance">, so the
// page reads back to the exact document; metas name the template, the ID, the state and the hash.
//
// The layout of the template says what stands on the page. A widget of it is drawn by the function of its template, else by that of
// its nearest ancestor, else as a table of its fields. The page names each one that has no function of its own, so nothing
// disappears silently.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/docpath"
)

// The adapters that write a document: the HTML page, which reads back, and an export of its Markdown home.
const (
	HTML     = "html"
	Markdown = "markdown"
)

// FieldTable names the field table in a coverage report: the drawing that every widget can have (A4).
const FieldTable = "field-table"

// drawing draws the instance of a document.
type drawing func(b *bytes.Buffer, t *Template, inst any)

// drawings gives the function of each template that has one.
func drawings() map[string]drawing {
	return map[string]drawing{"se-std/form": drawForm, "se-std/form/context": drawContext,
		"se-std/form/applicability-matrix": drawApplies, "se-std/form/options": drawOptions}
}

// Coverage is a widget that is drawn by the function of an ancestor of its template, or as the field table (A5).
type Coverage struct{ Pointer, Template, By string }

// String gives the line as the answer and the page show it.
func (c Coverage) String() string {
	by := "by " + c.By
	if c.By == FieldTable {
		by = "as a field table"
	}
	if c.Pointer == "" {
		c.Pointer = "/"
	}
	return c.Pointer + " (" + c.Template + "): drawn " + by
}

// Render gives the HTML page of the document d and its coverage report (SET1.2).
func (t *Template) Render(d Doc) ([]byte, []Coverage, error) {
	report := []Coverage{}
	var b bytes.Buffer
	t.draw(&b, t.Layout, d.Instance, &report)
	if len(report) > 0 {
		b.WriteString("<footer class=\"se-coverage\">\n")
		for _, c := range report {
			fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(c.String()))
		}
		b.WriteString("</footer>\n")
	}
	page, err := Shell{Doc: d, Title: in[string](d.Instance, t.Layout.Title), Tokens: t.Tokens, CSS: css, Body: b.Bytes()}.Page()
	return page, report, err
}

// draw draws the node n of the layout, and its children.
func (t *Template) draw(b *bytes.Buffer, n Node, inst any, report *[]Coverage) {
	switch n.Node {
	case "document":
		fmt.Fprintf(b, "<h1>%s</h1>\n", html.EscapeString(in[string](inst, n.Title)))
	case "section":
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(n.Heading))
	case "field":
		drawField(b, n, inst)
	case "matrix":
		drawMatrix(b, n, inst)
	case "widget":
		t.widget(b, n, inst, report)
	}
	for _, c := range n.Children {
		t.draw(b, c, inst, report)
	}
}

// widget draws the widget n: by the first of its template and that one's ancestors that has a function.
func (t *Template) widget(b *bytes.Buffer, n Node, inst any, report *[]Coverage) {
	c := Coverage{Pointer: n.At, Template: n.Template, By: FieldTable}
	for _, id := range append([]string{n.Template}, t.ancestry(n.Template)...) {
		if t.draws[id] != nil {
			c.By = id
			break
		}
	}
	if c.By == FieldTable {
		label := n.Label
		if label == "" {
			label = n.Template
		}
		fmt.Fprintf(b, "<table class=\"se-fields\">\n<caption>%s</caption>\n<thead><tr><th>Field</th><th>Value</th></tr></thead>\n<tbody>\n", html.EscapeString(label))
		v, _ := docpath.Under(inst, n.At)
		for _, r := range Rows(v, n.At) {
			fmt.Fprintf(b, "<tr data-pointer=\"%s\"><td>%s</td><td>%s</td></tr>\n", html.EscapeString(r.Pointer), html.EscapeString(r.Label), html.EscapeString(r.Value))
		}
		b.WriteString("</tbody>\n</table>\n")
	} else {
		t.draws[c.By](b, t, inst)
	}
	if c.By != n.Template {
		*report = append(*report, c)
	}
}

// ancestry gives the ancestry of the template ID id, nearest first (A3): the ancestry field of its package in the
// template's data module, found by the ID without its module part.
func (t *Template) ancestry(id string) (out []string) {
	_, dir, ok := strings.Cut(id, "/")
	if !ok || t.std == nil {
		return nil
	}
	if b, err := fs.ReadFile(t.std, dir+"/content.cue"); err == nil {
		_ = t.ctx.CompileBytes(b).LookupPath(cue.ParsePath("template.ancestry")).Decode(&out)
	}
	return out
}

// Row is one row of the field table: a leaf of the instance below the node, with its label and value.
type Row struct{ Pointer, Label, Value string }

// Rows gives the field table of v, the value at the pointer at (A4): one row per leaf, with its pointer, its path
// below at as the label, and its value.
func Rows(v any, at string) []Row {
	var out []Row
	var visit func(v any, p string, label []string)
	visit = func(v any, p string, label []string) {
		switch x := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				visit(x[k], p+"/"+docpath.Escape(k), append(slices.Clone(label), k))
			}
		case []any:
			for i, e := range x {
				visit(e, p+"/"+strconv.Itoa(i), append(slices.Clone(label), strconv.Itoa(i+1)))
			}
		default:
			val, ok := x.(string)
			if !ok && x != nil {
				b, _ := json.Marshal(x)
				val = string(b)
			}
			out = append(out, Row{Pointer: p, Label: strings.Join(label, " / "), Value: val})
		}
	}
	visit(v, at, nil)
	return out
}

// Shell is the one shell of SE's own pages: a standalone file with its CSS inline and its document in the data block
// se-instance, which Pull reads back.
type Shell struct {
	Doc
	Home   string // the file of the document, for a form that comes back; "" for none
	Title  string
	Tokens json.RawMessage // the style tokens of se-std
	CSS    string
	Body   []byte
}

// Page writes the page: the metas, the CSS with the tokens, the body and the data block.
func (s Shell) Page() ([]byte, error) {
	data, err := json.Marshal(s.Instance) // Marshal escapes <, > and &: no <!--, <script or </script in the block
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	metas := [][2]string{{"se-template", s.Template}, {"se-id", s.ID}, {"se-state", s.State}, {"se-hash", Hash(s.Instance)}}
	if s.Home != "" {
		metas = append(metas, [2]string{HomeMeta, s.Home})
	}
	for _, m := range metas {
		fmt.Fprintf(&b, "<meta name=%q content=\"%s\">\n", m[0], html.EscapeString(m[1]))
	}
	fmt.Fprintf(&b, "<title>%s</title>\n<style>\n%s%s</style>\n</head>\n<body>\n", html.EscapeString(s.Title), cssTokens(s.Tokens), s.CSS)
	b.Write(s.Body)
	fmt.Fprintf(&b, "<script type=\"application/json\" id=\"se-instance\">%s</script>\n</body>\n</html>\n", data)
	return b.Bytes(), nil
}

// HomeMeta names the head entry of a form page with the file of its document or item.
const HomeMeta = "se-home"

const css = `body { font-family: var(--font-body); color: var(--color-text); background: var(--color-background); max-width: 60rem; margin: 2rem auto; padding: 0 1rem; overflow-wrap: break-word; }
table { display: block; max-width: 100%; overflow-x: auto; }
table.pugh-matrix { border-collapse: collapse; }
table.pugh-matrix th, table.pugh-matrix td { border: 1px solid var(--color-border); padding: 0.25rem 0.5rem; text-align: center; }
table.pugh-matrix th:first-child, table.pugh-matrix td:first-child { text-align: left; }
.pugh-better { color: var(--color-better); } .pugh-worse { color: var(--color-worse); }
.pugh-suggestion { font-weight: 600; }
table.se-fields { border-collapse: collapse; margin: var(--size-space) 0; }
table.se-fields td, table.se-fields th { border: 1px solid var(--color-border); padding: 0.25rem 0.5rem; text-align: left; }
footer.se-coverage { margin-top: 2rem; color: var(--color-muted); font-size: 0.875rem; }
dl.se-form { display: grid; grid-template-columns: minmax(6rem, max-content) minmax(0, 1fr); gap: 0.375rem 1.25rem; }
dl.se-form dd { margin: 0; color: var(--color-text); overflow-wrap: anywhere; }
table.se-form { border-collapse: collapse; margin: var(--size-space) auto; overflow-wrap: break-word; }
.se-form ul { margin: 0; padding-left: 1.125rem; }
.se-form th, .se-form td { border: 1px solid var(--color-border); padding: 0.375rem 0.625rem; text-align: left; vertical-align: top; }
.se-form th { background: var(--color-surface); }
table.se-grid { border-collapse: collapse; margin: var(--size-space) auto; }
.se-grid th, .se-grid td { border: 1px solid var(--color-border); padding: 0.25rem 0.375rem; vertical-align: top; }
.se-marks td + td { text-align: center; color: var(--color-accent); }
.se-key { text-align: center; color: var(--color-muted); font-size: 0.875rem; } .se-grid small { color: var(--color-muted); font-size: 0.875rem; }
svg.se-picture { display: block; width: 100%; max-width: 30rem; margin: var(--size-space) auto; }
.se-picture rect { fill: var(--color-background); stroke: var(--color-muted); } .se-picture .se-us { fill: var(--color-surface); stroke: var(--color-accent); }
.se-picture path { stroke: var(--color-muted); fill: none; } .se-picture marker path { fill: var(--color-muted); }
.se-picture text { font: 14px var(--font-body); text-anchor: middle; fill: var(--color-text); }
.pugh-scroll { overflow-x: auto; }
@media (max-width: 45rem) {
  table.pugh-matrix th, table.pugh-matrix td { padding: 0.25rem; font-size: 0.875rem; }
  .se-form thead, .se-form .se-none { display: none; }
  table.se-form, .se-form tbody, .se-form tr { display: block; }
  .se-form tr { border: 1px solid var(--color-border); border-radius: var(--size-radius); padding: var(--size-space); margin: 0 0 var(--size-space); }
  .se-form td { display: grid; grid-template-columns: 6rem minmax(0, 1fr); gap: 0.5rem; border: 0; overflow-wrap: anywhere; padding: 0.125rem 0; }
  .se-form td::before { content: attr(data-label); color: var(--color-muted); }
}
dt { font-weight: 600; } dd { margin: 0 0 var(--size-space) 1rem; color: var(--color-muted); }
`

// cssTokens gives the style tokens as CSS custom properties: --<group>-<name>.
func cssTokens(tokens json.RawMessage) string {
	var groups map[string]map[string]any
	_ = json.Unmarshal(tokens, &groups) // of se-std
	var lines []string
	for g, toks := range groups {
		for n, raw := range toks {
			tok, _ := raw.(map[string]any)
			s := ""
			switch v := tok["$value"].(type) {
			case string:
				s = v
			case []any: // fonts: the first that is there counts
				s = strings.Join(as[[]string](v), ", ")
			case map[string]any:
				s = fmt.Sprint(v["value"], v["unit"])
			default:
				continue
			}
			lines = append(lines, "  --"+g+"-"+n+": "+s+";")
		}
	}
	slices.Sort(lines)
	return ":root {\n" + strings.Join(lines, "\n") + "\n}\n"
}

// drawField writes a labelled value; with each, one for each item of a list, named by its label.
func drawField(b *bytes.Buffer, n Node, inst any) {
	const term = "<dt>%s</dt><dd>%s</dd>"
	if n.Each == "" {
		if v, ok := docpath.Under(inst, n.At); ok {
			fmt.Fprintf(b, "<dl>"+term+"</dl>\n", html.EscapeString(n.Label), html.EscapeString(fmt.Sprint(v)))
		}
		return
	}
	b.WriteString("<dl>\n")
	for _, it := range in[[]any](inst, n.Each) {
		if v, ok := docpath.Under(it, n.At); ok {
			fmt.Fprintf(b, term+"\n", html.EscapeString(in[string](it, "/label")), html.EscapeString(fmt.Sprint(v)))
		}
	}
	b.WriteString("</dl>\n")
}

// as gives v, the value of a field, as the type that its template says; a draft that lacks it gives none.
func as[T any](v any) (out T) {
	b, _ := json.Marshal(v)
	_ = json.Unmarshal(b, &out)
	return out
}

// in gives the value at the pointer p of v as a T, or none.
func in[T any](v any, p string) T {
	x, _ := docpath.Under(v, p)
	return as[T](x)
}

// criterion and candidate are a row and a column of a decision matrix, as the layout vocabulary says (#Matrix).
type criterion struct {
	Key, Label string
	Weight     float64
}

type candidate struct {
	Key, Label, Short string
	Combines          []string
	Marks             map[string]struct {
		Mark    *float64
		Because *string
	}
}

// drawMatrix writes a decision matrix. Below its table stand the choice of the person and the reasons of the marks, for a
// phone shows no title of a cell.
func drawMatrix(b *bytes.Buffer, n Node, inst any) {
	rows, cols := in[[]criterion](inst, n.Rows), in[[]candidate](inst, n.Columns)
	drawMarks(b, rows, cols, in[string](inst, n.Datum))
	labels := map[string]string{}
	for _, c := range cols {
		labels[c.Key] = c.Label
	}
	if w, ok := docpath.Under(inst, "/winner"); ok {
		w := as[map[string]string](w)
		formTable(b, []string{"winner", "because", "changes_if"}, []map[string]any{{"winner": labels[w["candidate"]], "because": w["because"], "changes_if": w["changes_if"]}})
	}
	var reasons, judged []map[string]any
	for _, c := range cols {
		var of, why []any
		for _, k := range c.Combines {
			of = append(of, labels[k])
		}
		for _, r := range rows {
			if m := c.Marks[r.Key]; m.Because != nil {
				mark := 0.0
				if m.Mark != nil {
					mark = *m.Mark
				}
				why = append(why, signed(mark)+" "+r.Label+": "+*m.Because)
			}
		}
		row := map[string]any{"candidate": c.Label}
		if len(of) > 0 {
			row["combines"] = of
		}
		if len(why) > 0 {
			row["reasons"] = why
		}
		if len(row) > 1 {
			reasons = append(reasons, row)
		}
	}
	for _, r := range in[[]map[string]any](inst, n.Rows) {
		row := map[string]any{}
		for k, from := range map[string]string{"criterion": "label", "judged_by": "judged_by", "from": "from"} {
			if v, ok := r[from]; ok {
				row[k] = v
			}
		}
		if len(row) > 1 {
			judged = append(judged, row)
		}
	}
	if len(reasons) > 0 {
		formTable(b, []string{"candidate", "combines", "reasons"}, reasons)
	}
	if len(judged) > 0 {
		formTable(b, []string{"criterion", "judged_by", "from"}, judged)
	}
}

// drawMarks writes the table of the matrix: a row per criterion with its weight, a column per candidate with its marks, the
// totals (weight times mark), and the suggestion: the candidate with the highest total.
func drawMarks(b *bytes.Buffer, rows []criterion, cols []candidate, datum string) {
	esc := html.EscapeString
	b.WriteString("<div class=\"pugh-scroll\" role=\"region\" aria-label=\"Decision matrix\">\n<table class=\"pugh-matrix\">\n<thead>\n<tr><th>Criterion</th><th>Weight</th>")
	for _, c := range cols {
		if c.Short != "" {
			c.Label += " · " + c.Short
		}
		fmt.Fprintf(b, "<th>%s</th>", esc(c.Label))
	}
	b.WriteString("</tr>\n</thead>\n<tbody>\n")
	totals := make([]float64, len(cols))
	for _, r := range rows {
		fmt.Fprintf(b, "<tr><td>%s</td><td>%v</td>", esc(r.Label), r.Weight)
		for j, c := range cols {
			m := c.Marks[r.Key]
			if m.Mark == nil {
				b.WriteString("<td></td>")
				continue
			}
			totals[j] += r.Weight * *m.Mark
			class, title := "", ""
			if *m.Mark > 0 {
				class = " class=\"pugh-better\""
			} else if *m.Mark < 0 {
				class = " class=\"pugh-worse\""
			}
			if m.Because != nil {
				title = " title=\"" + esc(*m.Because) + "\""
			}
			fmt.Fprintf(b, "<td%s%s>%s</td>", class, title, signed(*m.Mark))
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("<tr class=\"pugh-total\"><td>Total</td><td></td>")
	best, keep := 0, ""
	for j, c := range cols {
		fmt.Fprintf(b, "<td>%s</td>", signed(totals[j]))
		if totals[j] > totals[best] {
			best = j
		}
		if c.Key == datum {
			keep = c.Label
		}
	}
	b.WriteString("</tr>\n</tbody>\n</table>\n</div>\n")
	if len(cols) == 0 {
		return
	}
	// the choice alone: the matrix above compares it with the others, so no other option stands here
	says := "Suggestion: " + cols[best].Label
	if cols[best].Key == datum || totals[best] <= 0 {
		says = "Keep " + keep + ": nothing beats it"
	}
	fmt.Fprintf(b, "<p class=\"pugh-suggestion\">%s</p>\n", esc(says))
}

// signed gives a mark with its sign.
func signed(x float64) string {
	if x > 0 {
		return fmt.Sprintf("+%v", x)
	}
	return fmt.Sprint(x)
}

var (
	dataBlock = regexp.MustCompile(`(?s)<script type="application/json" id="se-instance">(.*?)</script>`)
	metaTag   = regexp.MustCompile(`<meta name="(se-[a-z]+)" content="([^"]*)">`)
)

// Pull reads a page back to its document: the data block and the metas only, never the visible page (D10). It
// refuses a block whose hash differs from the page's se-hash.
func Pull(page []byte) (Doc, error) {
	m := dataBlock.FindSubmatch(page)
	if m == nil {
		return Doc{}, fmt.Errorf("the page has no data block se-instance")
	}
	inst, err := decode(m[1])
	if err != nil {
		return Doc{}, fmt.Errorf("the data block se-instance: %w", err)
	}
	meta := map[string]string{}
	for _, x := range metaTag.FindAllSubmatch(page, -1) {
		meta[string(x[1])] = html.UnescapeString(string(x[2]))
	}
	if h := meta["se-hash"]; h != Hash(inst) {
		return Doc{}, fmt.Errorf("the data block's hash is %s; the page names %s", Hash(inst), h)
	}
	return Doc{Template: meta["se-template"], ID: meta["se-id"], State: meta["se-state"], Instance: inst}, nil
}

// Meta gives the head entry name of a page, such as se-home, or "".
func Meta(page []byte, name string) string {
	for _, x := range metaTag.FindAllSubmatch(page, -1) {
		if string(x[1]) == name {
			return html.UnescapeString(string(x[2]))
		}
	}
	return ""
}
