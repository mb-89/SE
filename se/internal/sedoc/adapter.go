package sedoc

// The host of a page (SET1.2). For each node of a layout it picks the renderer of the node's template, else the one of the
// nearest ancestor, else the field table, which draws every value (R3). The coverage report names each node that did not get
// the renderer of its own template, so nothing disappears silently.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/sedoc/value"
)

// FieldTable names the field table in a coverage report: the drawing of a node that has no renderer (A4).
const FieldTable = "field-table"

// Coverage is one line of the render's coverage report (A5): a node drawn by an ancestor's renderer or as the
// field table.
type Coverage struct{ Pointer, Template, By string }

// String gives the line as the answer and the page show it.
func (c Coverage) String() string {
	p := c.Pointer
	if p == "" {
		p = "/"
	}
	if c.By == FieldTable {
		return p + " (" + c.Template + "): drawn as a field table"
	}
	return p + " (" + c.Template + "): drawn by " + c.By
}

// Draw draws a node natively. The host draws the children of a document and a section after it.
type Draw func(b *bytes.Buffer, t *Template, n Node, inst any)

// Row is one row of the field table: a leaf of the instance below the node, with its label and value.
type Row struct{ Pointer, Label, Value string }

// pick gives the renderer of the first template of ids that has one, and that template (A2).
func pick(natives map[string]Draw, ids ...string) (Draw, string) {
	for _, id := range ids {
		if d := natives[id]; d != nil {
			return d, id
		}
	}
	return nil, FieldTable
}

// host draws the node n and its children with the renderers natives, by the ID of a template.
func (t *Template) host(b *bytes.Buffer, natives map[string]Draw, n Node, inst any, report *[]Coverage) {
	id := "se-std/structure/" + n.Node
	if n.Node == "widget" {
		id = n.Template
	}
	at := cmp.Or(n.Each, n.At)
	draw, by := pick(natives, append([]string{id}, t.ancestry(id)...)...)
	if by != id {
		*report = append(*report, Coverage{Pointer: at, Template: id, By: by})
	}
	if draw != nil {
		draw(b, t, n, inst)
	} else {
		v, _ := get(inst, at) // none: a table with no row
		htmlTable(b, cmp.Or(n.Label, id), Rows(v, at))
	}
	if n.Node == "document" || n.Node == "section" {
		for _, ch := range n.Children {
			t.host(b, natives, ch, inst, report)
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
				visit(x[k], p+"/"+value.Escape(k), append(slices.Clone(label), k))
			}
		case []any:
			for i, e := range x {
				visit(e, p+"/"+strconv.Itoa(i), append(slices.Clone(label), strconv.Itoa(i+1)))
			}
		default:
			val, isText := x.(string)
			if !isText && x != nil {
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
