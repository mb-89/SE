package sedoc

// The adapter host (SET1.2): an adapter covers what it has a native renderer for. For each node of a layout, the host
// picks the nearest one: that of the node's template, else that of its nearest ancestor, else the field table, which
// every adapter draws (R3). The render's coverage report names each node that did not get a native renderer of its own
// template, so nothing disappears silently.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/derived/place"
)

// FieldTable names the field table in a coverage report: the drawing every adapter has (A4).
const FieldTable = "field-table"

// Coverage is one line of the render's coverage report (A5): a node drawn by an ancestor's renderer or as the
// field table.
type Coverage struct{ Pointer, Template, By string }

// String gives the line as the answer and the page show it.
func (c Coverage) String() string {
	how := "drawn by " + c.By
	if c.By == FieldTable {
		how = "drawn as a field table"
	}
	return cmp.Or(c.Pointer, "/") + " (" + c.Template + "): " + how
}

// Draw draws a node natively. The host draws the children of a document and a section after it.
type Draw func(b *bytes.Buffer, t *Template, n Node, inst any)

// Row is one row of the field table: a leaf of the instance below the node, with its label and value.
type Row struct{ Pointer, Label, Value string }

// Adapter writes a document in one form.
type Adapter struct {
	Extension string          // of its files
	Native    map[string]Draw // its renderers, by a template ID or a pattern ending in /* ("*" for every template)
	Table     func(b *bytes.Buffer, label string, rows []Row)
	Page      func(t *Template, d Doc, body []byte, report []Coverage) ([]byte, error)
}

// Adapters gives SE's adapters by name. A Markdown render is not the home, so it gets an extension of its own.
func Adapters() map[string]*Adapter {
	return map[string]*Adapter{
		"html": {Extension: ".html", Table: htmlTable, Page: htmlPage,
			Native: map[string]Draw{"se-std/structure/*": drawStructure, "se-std/form": drawForm, "se-std/form/context": drawContext,
				"se-std/form/applicability-matrix": drawApplies, "se-std/form/options": drawOptions}},
		"markdown": {Extension: ".render.md", // it writes the document as its home does: every template is native (A7)
			Native: map[string]Draw{"*": func(*bytes.Buffer, *Template, Node, any) {}}, Table: func(*bytes.Buffer, string, []Row) {},
			Page: func(t *Template, d Doc, _ []byte, _ []Coverage) ([]byte, error) { return t.Home(d) }},
	}
}

// pick gives the renderer for the template id with its ancestry, nearest first (A2), and its match: for each of them the
// one of that ID, else the closest pattern above it. No draw: the field table is left.
func (a *Adapter) pick(id string, ancestry []string) (match string, draw Draw, own bool) {
	for d, match := range append([]string{id}, ancestry...) {
		for above := match; ; above = path.Dir(above) {
			if draw := a.Native[match]; draw != nil {
				return match, draw, d == 0
			}
			if above == "." {
				break
			}
			if match = path.Dir(above) + "/*"; match == "./*" {
				match = "*"
			}
		}
	}
	return FieldTable, nil, false
}

// nodeID gives the template ID of a layout node: its template for a widget, else the layout vocabulary's.
func nodeID(n Node) string {
	if n.Node == "widget" {
		return n.Template
	}
	return "se-std/structure/" + n.Node
}

// RenderWith renders the document d through the adapter a and gives the page and the coverage report.
func (t *Template) RenderWith(d Doc, a *Adapter) ([]byte, []Coverage, error) {
	report := []Coverage{}
	var body bytes.Buffer
	t.host(&body, a, t.Layout, d.Instance, &report)
	page, err := a.Page(t, d, body.Bytes(), report)
	return page, report, err
}

// host draws the node n and its children.
func (t *Template) host(b *bytes.Buffer, a *Adapter, n Node, inst any, report *[]Coverage) {
	id := nodeID(n)
	at := cmp.Or(n.Each, n.At)
	by, draw, own := a.pick(id, t.ancestry(id))
	if draw != nil {
		draw(b, t, n, inst)
	} else {
		v, _ := get(inst, at) // none: an empty table
		a.Table(b, cmp.Or(n.Label, id), Rows(v, at))
	}
	if !own {
		*report = append(*report, Coverage{Pointer: at, Template: id, By: by})
	}
	if n.Node == "document" || n.Node == "section" {
		for _, ch := range n.Children {
			t.host(b, a, ch, inst, report)
		}
	}
}

// Rows gives the field table of v, the value at the pointer at (A4): one row per leaf, with its pointer, its path
// below at as the label, and its value.
func Rows(v any, at string) []Row {
	var out []Row
	var visit func(v any, p string, label []string)
	visit = func(v any, p string, label []string) {
		switch x := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				visit(x[k], p+"/"+place.Escape(k), append(slices.Clone(label), k))
			}
		case []any:
			for i, e := range x {
				visit(e, p+"/"+strconv.Itoa(i), append(slices.Clone(label), strconv.Itoa(i+1)))
			}
		default:
			val, text := x.(string)
			if !text && x != nil {
				b, _ := json.Marshal(x)
				val = string(b)
			}
			out = append(out, Row{Pointer: p, Label: strings.Join(label, " / "), Value: val})
		}
	}
	visit(v, at, nil)
	return out
}

// ancestry gives the ancestry of the template ID id, nearest first (A3): the ancestry field of its package in the
// template's data module, found by the ID without its module part. The layout vocabulary has none.
func (t *Template) ancestry(id string) []string {
	if strings.HasPrefix(id, "se-std/structure/") || t.std == nil {
		return nil
	}
	_, dir, ok := strings.Cut(id, "/")
	if !ok {
		return nil
	}
	b, err := fs.ReadFile(t.std, dir+"/content.cue")
	if err != nil {
		return nil
	}
	var out []string
	_ = t.ctx.CompileBytes(b).LookupPath(cue.ParsePath("template.ancestry")).Decode(&out)
	return out
}
