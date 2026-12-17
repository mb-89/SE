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

// Render gives the page of the document d and the content pointers its layout does not show (coverage).
func (t *Template) Render(d Doc) ([]byte, []string, error) {
	data, err := json.Marshal(d.Instance) // Marshal escapes <, > and &: no <!--, <script or </script in the block
	if err != nil {
		return nil, nil, err
	}
	shown := map[string]bool{}
	var body bytes.Buffer
	t.draw(&body, t.Layout, d.Instance, shown)
	var b bytes.Buffer
	title := ""
	if p, err := get(d.Instance, t.Layout.Title); err == nil {
		title, _ = p.(string)
	}
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	for _, m := range [][2]string{{"se-template", d.Template}, {"se-id", d.ID}, {"se-state", d.State}, {"se-hash", Hash(d.Instance)}} {
		fmt.Fprintf(&b, "<meta name=%q content=\"%s\">\n", m[0], html.EscapeString(m[1]))
	}
	fmt.Fprintf(&b, "<title>%s</title>\n<style>\n%s%s</style>\n</head>\n<body>\n", html.EscapeString(title), t.cssTokens(), css)
	b.Write(body.Bytes())
	fmt.Fprintf(&b, "<script type=\"application/json\" id=\"se-instance\">%s</script>\n</body>\n</html>\n", data)
	return b.Bytes(), coverage(d.Instance, shown), nil
}

const css = `body { font-family: var(--font-body); color: var(--color-text); background: var(--color-background); max-width: 60rem; margin: 2rem auto; padding: 0 1rem; }
table.pugh-matrix { border-collapse: collapse; }
table.pugh-matrix th, table.pugh-matrix td { border: 1px solid var(--color-border); padding: 0.25rem 0.5rem; text-align: center; }
table.pugh-matrix th:first-child, table.pugh-matrix td:first-child { text-align: left; }
.pugh-better { color: var(--color-better); } .pugh-worse { color: var(--color-worse); }
.pugh-suggestion { font-weight: 600; }
dt { font-weight: 600; } dd { margin: 0 0 var(--size-space) 1rem; color: var(--color-muted); }
`

// cssTokens gives the style tokens as CSS custom properties: --<group>-<name>.
func (t *Template) cssTokens() string {
	var groups map[string]map[string]json.RawMessage
	if json.Unmarshal(t.Tokens, &groups) != nil {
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

// draw writes the node n of the layout for the instance inst and marks the pointers it shows.
func (t *Template) draw(b *bytes.Buffer, n Node, inst any, shown map[string]bool) {
	text := func(p string) string {
		v, err := get(inst, p)
		if err != nil {
			return ""
		}
		shown[p] = true
		s, _ := v.(string)
		return s
	}
	switch n.Node {
	case "document":
		fmt.Fprintf(b, "<h1>%s</h1>\n", html.EscapeString(text(n.Title)))
	case "section":
		fmt.Fprintf(b, "<h2>%s</h2>\n", html.EscapeString(n.Heading))
	case "field":
		t.field(b, n, inst, shown)
	case "matrix":
		t.matrix(b, n, inst, shown)
	}
	for _, c := range n.Children {
		t.draw(b, c, inst, shown)
	}
}

// field writes a labelled value; with each, one for each item of a list, named by its label.
func (t *Template) field(b *bytes.Buffer, n Node, inst any, shown map[string]bool) {
	if n.Each == "" {
		if v, err := get(inst, n.At); err == nil {
			shown[n.At] = true
			fmt.Fprintf(b, "<dl><dt>%s</dt><dd>%s</dd></dl>\n", html.EscapeString(n.Label), html.EscapeString(fmt.Sprint(v)))
		}
		return
	}
	list, _ := getList(inst, n.Each)
	b.WriteString("<dl>\n")
	for i, it := range list {
		v, err := get(it, n.At)
		if err != nil {
			continue
		}
		shown[n.Each+"/"+strconv.Itoa(i)+n.At] = true
		label, _ := getString(it, "/label")
		fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(label), html.EscapeString(fmt.Sprint(v)))
	}
	b.WriteString("</dl>\n")
}

// matrix writes a decision matrix: a row per criterion with its weight, a column per candidate with its marks and
// reasons, the totals (weight times mark), and the suggestion: the candidate with the highest total.
func (t *Template) matrix(b *bytes.Buffer, n Node, inst any, shown map[string]bool) {
	rows, _ := getList(inst, n.Rows)
	cols, _ := getList(inst, n.Columns)
	datum, _ := getString(inst, n.Datum)
	if datum != "" {
		shown[n.Datum] = true
	}
	b.WriteString("<div class=\"pugh-scroll\" role=\"region\" aria-label=\"Decision matrix\">\n<table class=\"pugh-matrix\">\n<thead>\n<tr><th>Criterion</th><th>Weight</th>")
	for j, c := range cols {
		label, _ := getString(c, "/label")
		head := label
		if short, ok := getString(c, "/short"); ok && short != "" {
			head += " · " + short
			shown[n.Columns+"/"+strconv.Itoa(j)+"/short"] = true
		}
		shown[n.Columns+"/"+strconv.Itoa(j)+"/label"] = true
		shown[n.Columns+"/"+strconv.Itoa(j)+"/key"] = true
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(head))
	}
	b.WriteString("</tr>\n</thead>\n<tbody>\n")
	totals := make([]float64, len(cols))
	for i, r := range rows {
		key, _ := getString(r, "/key")
		label, _ := getString(r, "/label")
		w, _ := get(r, "/weight")
		weight, _ := w.(float64)
		for _, f := range []string{"/key", "/label", "/weight"} {
			shown[n.Rows+"/"+strconv.Itoa(i)+f] = true
		}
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
			base := n.Columns + "/" + strconv.Itoa(j) + at
			shown[base+"/mark"] = true
			class := ""
			switch {
			case mark > 0:
				class = " class=\"pugh-better\""
			case mark < 0:
				class = " class=\"pugh-worse\""
			}
			title := ""
			if because, ok := getString(c, at+"/because"); ok {
				title = " title=\"" + html.EscapeString(because) + "\""
				shown[base+"/because"] = true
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
		k, _ := getString(c, "/key")
		if k == datum {
			datumLabel, _ = getString(c, "/label")
		}
		if best < 0 || totals[j] > totals[best] {
			best = j
		}
	}
	if best < 0 {
		return
	}
	label, _ := getString(cols[best], "/label")
	if k, _ := getString(cols[best], "/key"); k == datum || totals[best] <= 0 {
		fmt.Fprintf(b, "<p class=\"pugh-suggestion\">Keep %s: nothing beats it</p>\n", html.EscapeString(datumLabel))
		return
	}
	fmt.Fprintf(b, "<p class=\"pugh-suggestion\">Suggestion: %s (%s against the datum %s)</p>\n",
		html.EscapeString(label), signed(totals[best]), html.EscapeString(datumLabel))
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

func getList(v any, p string) ([]any, bool) {
	x, err := get(v, p)
	if err != nil {
		return nil, false
	}
	l, ok := x.([]any)
	return l, ok
}

func getString(v any, p string) (string, bool) {
	x, err := get(v, p)
	if err != nil {
		return "", false
	}
	s, ok := x.(string)
	return s, ok
}

// coverage gives the leaf pointers of the instance that the page does not show.
func coverage(inst any, shown map[string]bool) []string {
	out := []string{}
	var visit func(v any, p string)
	visit = func(v any, p string) {
		switch x := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(keys(x)) {
				visit(x[k], p+"/"+escapeToken(k))
			}
		case []any:
			for i, e := range x {
				visit(e, p+"/"+strconv.Itoa(i))
			}
		default:
			if !shown[p] {
				out = append(out, p)
			}
		}
	}
	visit(inst, "")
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
