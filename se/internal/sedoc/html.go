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
)

// Render gives the HTML page of the document d and its coverage report (SET1.2).
func (t *Template) Render(d Doc) ([]byte, []Coverage, error) {
	as, err := Adapters(t.std)
	if err != nil {
		return nil, nil, err
	}
	return t.RenderWith(d, as["html"])
}

// htmlAdapter is the HTML adapter: the layout vocabulary natively, the field table, and one standalone page.
func htmlAdapter() *Adapter {
	return &Adapter{Native: map[string]Draw{"se-std/structure/*": drawStructure, "se-std/form": drawForm, "se-std/form/context": drawContext,
		"se-std/form/applicability-matrix": drawApplies, "se-std/form/options": drawOptions}, Table: htmlTable, Page: htmlPage}
}

// htmlPage writes the page of a document: the body, and the coverage report in the footer.
func htmlPage(t *Template, d Doc, body []byte, report []Coverage) ([]byte, error) {
	title := ""
	if p, err := get(d.Instance, t.Layout.Title); err == nil {
		title, _ = p.(string)
	}
	b := bytes.NewBuffer(slices.Clone(body))
	if len(report) > 0 {
		b.WriteString("<footer class=\"se-coverage\">\n")
		for _, c := range report {
			fmt.Fprintf(b, "<p>%s</p>\n", html.EscapeString(c.String()))
		}
		b.WriteString("</footer>\n")
	}
	return Shell{Doc: d, Title: title, Tokens: t.Tokens, CSS: css, Body: b.Bytes()}.Page()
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
func drawStructure(b *bytes.Buffer, t *Template, n Node, inst any) {
	switch n.Node {
	case "document":
		title, _ := getAs[string](inst, n.Title)
		fmt.Fprintf(b, "<h1>%s</h1>\n", html.EscapeString(title))
	case "section":
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(n.Heading))
	case "field":
		t.field(b, n, inst)
	case "matrix":
		t.matrix(b, n, inst)
	}
}

// field writes a labelled value; with each, one for each item of a list, named by its label.
func (t *Template) field(b *bytes.Buffer, n Node, inst any) {
	if n.Each == "" {
		if v, err := get(inst, n.At); err == nil {
			fmt.Fprintf(b, "<dl><dt>%s</dt><dd>%s</dd></dl>\n", html.EscapeString(n.Label), html.EscapeString(fmt.Sprint(v)))
		}
		return
	}
	list, _ := getAs[[]any](inst, n.Each)
	b.WriteString("<dl>\n")
	for _, it := range list {
		v, err := get(it, n.At)
		if err != nil {
			continue
		}
		label, _ := getAs[string](it, "/label")
		fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(label), html.EscapeString(fmt.Sprint(v)))
	}
	b.WriteString("</dl>\n")
}

// matrix writes a decision matrix. Below its table stand the choice of the person and the reasons of the marks, for a
// phone shows no title of a cell.
func (t *Template) matrix(b *bytes.Buffer, n Node, inst any) {
	t.marks(b, n, inst)
	cols, _ := getAs[[]any](inst, n.Columns)
	rows, _ := getAs[[]any](inst, n.Rows)
	labels := map[string]string{}
	for _, c := range cols {
		key, _ := getAs[string](c, "/key")
		labels[key], _ = getAs[string](c, "/label")
	}
	if w, err := get(inst, "/winner"); err == nil {
		key, _ := getAs[string](w, "/candidate")
		because, _ := getAs[string](w, "/because")
		changes, _ := getAs[string](w, "/changes_if")
		formTable(b, []string{"winner", "because", "changes_if"}, []map[string]any{{"winner": labels[key], "because": because, "changes_if": changes}})
	}
	var reasons, judged []map[string]any
	for _, c := range cols {
		row := map[string]any{}
		row["candidate"], _ = getAs[string](c, "/label")
		var of, why []any
		keys, _ := getAs[[]any](c, "/combines")
		for _, k := range keys {
			key, _ := k.(string)
			of = append(of, labels[key])
		}
		for _, r := range rows {
			key, _ := getAs[string](r, "/key")
			at := "/marks/" + escapeToken(key)
			if because, ok := getAs[string](c, at+"/because"); ok {
				mark, _ := getAs[float64](c, at+"/mark")
				criterion, _ := getAs[string](r, "/label")
				why = append(why, signed(mark)+" "+criterion+": "+because)
			}
		}
		for k, v := range map[string][]any{"combines": of, "reasons": why} {
			if len(v) > 0 {
				row[k] = v
			}
		}
		if len(row) > 1 {
			reasons = append(reasons, row)
		}
	}
	for _, r := range rows {
		row := map[string]any{}
		for k, at := range map[string]string{"criterion": "/label", "judged_by": "/judged_by", "from": "/from"} {
			if v, ok := getAs[string](r, at); ok {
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

// marks writes the table of the matrix: a row per criterion with its weight, a column per candidate with its marks, the
// totals (weight times mark), and the suggestion: the candidate with the highest total.
func (t *Template) marks(b *bytes.Buffer, n Node, inst any) {
	rows, _ := getAs[[]any](inst, n.Rows)
	cols, _ := getAs[[]any](inst, n.Columns)
	datum, _ := getAs[string](inst, n.Datum)
	b.WriteString("<div class=\"pugh-scroll\" role=\"region\" aria-label=\"Decision matrix\">\n<table class=\"pugh-matrix\">\n<thead>\n<tr><th>Criterion</th><th>Weight</th>")
	for _, c := range cols {
		label, _ := getAs[string](c, "/label")
		head := label
		if short, ok := getAs[string](c, "/short"); ok && short != "" {
			head += " · " + short
		}
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(head))
	}
	b.WriteString("</tr>\n</thead>\n<tbody>\n")
	totals := make([]float64, len(cols))
	for _, r := range rows {
		key, _ := getAs[string](r, "/key")
		label, _ := getAs[string](r, "/label")
		weight, _ := getAs[float64](r, "/weight")
		fmt.Fprintf(b, "<tr><td>%s</td><td>%s</td>", html.EscapeString(label), num(weight))
		for j, c := range cols {
			at := "/marks/" + escapeToken(key)
			mv, err := get(c, at+"/mark")
			if err != nil {
				b.WriteString("<td></td>")
				continue
			}
			mark, _ := mv.(float64)
			totals[j] += weight * mark
			class := ""
			switch {
			case mark > 0:
				class = " class=\"pugh-better\""
			case mark < 0:
				class = " class=\"pugh-worse\""
			}
			title := ""
			if because, ok := getAs[string](c, at+"/because"); ok {
				title = " title=\"" + html.EscapeString(because) + "\""
			}
			fmt.Fprintf(b, "<td%s%s>%s</td>", class, title, signed(mark))
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("<tr class=\"pugh-total\"><td>Total</td><td></td>")
	for j := range cols {
		fmt.Fprintf(b, "<td>%s</td>", signed(totals[j]))
	}
	b.WriteString("</tr>\n</tbody>\n</table>\n</div>\n")
	best, datumLabel := -1, ""
	for j, c := range cols {
		k, _ := getAs[string](c, "/key")
		if k == datum {
			datumLabel, _ = getAs[string](c, "/label")
		}
		if best < 0 || totals[j] > totals[best] {
			best = j
		}
	}
	if best < 0 {
		return
	}
	label, _ := getAs[string](cols[best], "/label")
	if k, _ := getAs[string](cols[best], "/key"); k == datum || totals[best] <= 0 {
		fmt.Fprintf(b, "<p class=\"pugh-suggestion\">Keep %s: nothing beats it</p>\n", html.EscapeString(datumLabel))
		return
	}
	// the choice alone: the matrix above compares it with the others, so no other option stands here
	fmt.Fprintf(b, "<p class=\"pugh-suggestion\">Suggestion: %s</p>\n", html.EscapeString(label))
}

func num(x float64) string { return strconv.FormatFloat(x, 'g', -1, 64) }

func signed(x float64) string {
	if x > 0 {
		return "+" + num(x)
	}
	return num(x)
}

func escapeToken(k string) string {
	return strings.ReplaceAll(strings.ReplaceAll(k, "~", "~0"), "/", "~1")
}

// getAs gives the value at the pointer p of v as a T, and whether it is one.
func getAs[T any](v any, p string) (T, bool) {
	x, _ := get(v, p)
	t, ok := x.(T)
	return t, ok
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
