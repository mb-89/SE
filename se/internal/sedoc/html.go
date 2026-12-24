package sedoc

// The HTML adapter (SET1.1, D9, D10): one standalone page. Its own CSS is inline, with the style tokens as CSS
// custom properties. The document is in the data block <script type="application/json" id="se-instance">, so the
// page reads back to the exact document; metas name the template, the ID, the state and the hash.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/sedoc/value"
)

// natives are the renderers of the page, by the ID of the template.
var natives = map[string]Draw{"se-std/structure/document": drawStructure, "se-std/structure/section": drawStructure,
	"se-std/structure/field": drawStructure, "se-std/structure/matrix": drawStructure, "se-std/form": drawForm,
	"se-std/form/context": drawContext, "se-std/form/applicability-matrix": drawApplies, "se-std/form/options": drawOptions}

// Render gives the HTML page of the document d and its coverage report (SET1.2), which stands in the footer too.
func (t *Template) Render(d Doc) ([]byte, []Coverage, error) {
	var b bytes.Buffer
	var report []Coverage
	t.host(&b, natives, t.Layout, d.Instance, &report)
	title := as[string](d.Instance, t.Layout.Title)
	if len(report) > 0 {
		b.WriteString("<footer class=\"se-coverage\">\n")
		for _, c := range report {
			fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(c.String()))
		}
		b.WriteString("</footer>\n")
	}
	page, err := Shell{Doc: d, Title: title, Tokens: t.Tokens, CSS: css, Body: b.Bytes()}.Page()
	return page, report, err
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

// htmlTable draws the field table (A4).
func htmlTable(b *bytes.Buffer, label string, rows []Row) {
	fmt.Fprintf(b, "<table class=\"se-fields\">\n<caption>%s</caption>\n<thead><tr><th>Field</th><th>Value</th></tr></thead>\n<tbody>\n", html.EscapeString(label))
	for _, r := range rows {
		fmt.Fprintf(b, "<tr data-pointer=\"%s\"><td>%s</td><td>%s</td></tr>\n", html.EscapeString(r.Pointer), html.EscapeString(r.Label), html.EscapeString(r.Value))
	}
	b.WriteString("</tbody>\n</table>\n")
}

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
	var groups map[string]map[string]json.RawMessage
	if json.Unmarshal(tokens, &groups) != nil {
		return ""
	}
	var lines []string
	for g, toks := range groups {
		for n, raw := range toks {
			if strings.HasPrefix(n, "$") {
				continue
			}
			var tok struct {
				Value json.RawMessage `json:"$value"`
			}
			if json.Unmarshal(raw, &tok) != nil {
				continue
			}
			var s string
			var list []string
			var dim struct {
				Value float64 `json:"value"`
				Unit  string  `json:"unit"`
			}
			switch {
			case json.Unmarshal(tok.Value, &s) == nil:
			case json.Unmarshal(tok.Value, &list) == nil:
				s = strings.Join(list, ", ")
			case json.Unmarshal(tok.Value, &dim) == nil:
				s = strconv.FormatFloat(dim.Value, 'g', -1, 64) + dim.Unit
			default:
				continue
			}
			lines = append(lines, "  --"+g+"-"+n+": "+s+";")
		}
	}
	slices.Sort(lines)
	return ":root {\n" + strings.Join(lines, "\n") + "\n}\n"
}

// drawStructure draws a node of the layout vocabulary: the host draws the children of a document and a section.
func drawStructure(b *bytes.Buffer, _ *Template, n Node, inst any) {
	switch n.Node {
	case "document":
		fmt.Fprintf(b, "<h1>%s</h1>\n", html.EscapeString(as[string](inst, n.Title)))
	case "section":
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(n.Heading))
	case "field":
		drawField(b, n, inst)
	case "matrix":
		drawMatrix(b, n, inst)
	}
}

// drawField writes a labelled value; with each, one for each item of a list, named by its label.
func drawField(b *bytes.Buffer, n Node, inst any) {
	pair := func(label string, v any) {
		fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>", html.EscapeString(label), html.EscapeString(fmt.Sprint(v)))
	}
	if n.Each == "" {
		if v, err := get(inst, n.At); err == nil {
			b.WriteString("<dl>")
			pair(n.Label, v)
			b.WriteString("</dl>\n")
		}
		return
	}
	b.WriteString("<dl>\n")
	for _, it := range as[[]any](inst, n.Each) {
		if v, err := get(it, n.At); err == nil {
			pair(as[string](it, "/label"), v)
			b.WriteString("\n")
		}
	}
	b.WriteString("</dl>\n")
}

// criterion and candidate are a row and a column of a decision matrix.
type criterion struct {
	Key, Label, From string
	JudgedBy         string `json:"judged_by"`
	Weight           float64
}

type candidate struct {
	Key, Label, Short string
	Combines          []string
	Marks             map[string]struct {
		Mark    *float64
		Because string
	}
}

// drawMatrix writes a decision matrix. Below its table stand the choice of the person and the reasons of the marks, for a
// phone shows no title of a cell.
func drawMatrix(b *bytes.Buffer, n Node, inst any) {
	rows, cols := as[[]criterion](inst, n.Rows), as[[]candidate](inst, n.Columns)
	drawMarks(b, rows, cols, as[string](inst, n.Datum))
	labels := map[string]string{}
	for _, c := range cols {
		labels[c.Key] = c.Label
	}
	if w := as[map[string]string](inst, "/winner"); w != nil {
		formTable(b, []string{"winner", "because", "changes_if"}, []map[string]any{{"winner": labels[w["candidate"]], "because": w["because"], "changes_if": w["changes_if"]}})
	}
	var reasons, judged []map[string]any
	add := func(to *[]map[string]any, key, label string, row map[string]any) {
		if row, some := value.Filled(row).(map[string]any); some {
			row[key] = label
			*to = append(*to, row)
		}
	}
	for _, c := range cols {
		var of, why []any
		for _, k := range c.Combines {
			of = append(of, labels[k])
		}
		for _, r := range rows {
			if m := c.Marks[r.Key]; m.Because != "" && m.Mark != nil {
				why = append(why, signed(*m.Mark)+" "+r.Label+": "+m.Because)
			}
		}
		add(&reasons, "candidate", c.Label, map[string]any{"combines": of, "reasons": why})
	}
	for _, r := range rows {
		add(&judged, "criterion", r.Label, map[string]any{"judged_by": r.JudgedBy, "from": r.From})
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
	b.WriteString("<div class=\"pugh-scroll\" role=\"region\" aria-label=\"Decision matrix\">\n<table class=\"pugh-matrix\">\n<thead>\n<tr><th>Criterion</th><th>Weight</th>")
	for _, c := range cols {
		if c.Short != "" {
			c.Label += " · " + c.Short
		}
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(c.Label))
	}
	b.WriteString("</tr>\n</thead>\n<tbody>\n")
	totals := make([]float64, len(cols))
	for _, r := range rows {
		fmt.Fprintf(b, "<tr><td>%s</td><td>%s</td>", html.EscapeString(r.Label), num(r.Weight))
		for j, c := range cols {
			m := c.Marks[r.Key]
			if m.Mark == nil {
				b.WriteString("<td></td>")
				continue
			}
			totals[j] += r.Weight * *m.Mark
			attrs := ""
			switch {
			case *m.Mark > 0:
				attrs = " class=\"pugh-better\""
			case *m.Mark < 0:
				attrs = " class=\"pugh-worse\""
			}
			if m.Because != "" {
				attrs += " title=\"" + html.EscapeString(m.Because) + "\""
			}
			fmt.Fprintf(b, "<td%s>%s</td>", attrs, signed(*m.Mark))
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("<tr class=\"pugh-total\"><td>Total</td><td></td>")
	best, datumLabel := -1, ""
	for j, c := range cols {
		fmt.Fprintf(b, "<td>%s</td>", signed(totals[j]))
		if c.Key == datum {
			datumLabel = c.Label
		}
		if best < 0 || totals[j] > totals[best] {
			best = j
		}
	}
	b.WriteString("</tr>\n</tbody>\n</table>\n</div>\n")
	switch {
	case best < 0:
	case cols[best].Key == datum || totals[best] <= 0:
		fmt.Fprintf(b, "<p class=\"pugh-suggestion\">Keep %s: nothing beats it</p>\n", html.EscapeString(datumLabel))
	default: // the choice alone: the matrix above compares it with the others, so no other option stands here
		fmt.Fprintf(b, "<p class=\"pugh-suggestion\">Suggestion: %s</p>\n", html.EscapeString(cols[best].Label))
	}
}

func num(x float64) string { return strconv.FormatFloat(x, 'g', -1, 64) }

func signed(x float64) string {
	if x > 0 {
		return "+" + num(x)
	}
	return num(x)
}

// as gives the value at the pointer p of v as a T; what is not there, or is of another type, stays empty.
func as[T any](v any, p string) (out T) {
	x, _ := get(v, p)
	b, _ := json.Marshal(x)
	_ = json.Unmarshal(b, &out)
	return out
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
