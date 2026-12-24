package sedoc

// The adapter host (SET1.2): each adapter declares in a CUE manifest what it covers. For each node of a layout, the
// host picks the most specific native renderer of the adapter: one for the node's template, else one for the
// nearest ancestor, else the field table, which every adapter draws (R3). The render's coverage report names each
// node that did not get a native renderer of its own template, so nothing disappears silently.

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"se/internal/sedoc/place"
)

//go:embed adapters/*.cue
var adapterFiles embed.FS

// The coverage levels of a manifest entry (A1).
const (
	Native   = "native"
	Fallback = "fallback"
	None     = "none"
)

// FieldTable names the field table in a coverage report: the drawing every adapter has (A4).
const FieldTable = "field-table"

// Manifest is an adapter's manifest (A1).
type Manifest struct {
	Name      string   `json:"name"`
	Output    string   `json:"output"`
	Direction string   `json:"direction"`
	Tokens    []string `json:"tokens"`
	Coverage  []Entry  `json:"coverage"`
}

// Entry is one coverage entry: a template ID or a pattern ending in /* ("*" for every template), and its level.
type Entry struct {
	Match string `json:"match"`
	Level string `json:"level"`
}

// Coverage is one line of the render's coverage report (A5): a node drawn by an ancestor's renderer or as the
// field table.
type Coverage struct {
	Pointer  string `json:"pointer"`
	Template string `json:"template"`
	Level    string `json:"level"`
	By       string `json:"by"`
}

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

// Adapter is an adapter: its manifest, its native renderers by coverage match, its field table and its page.
type Adapter struct {
	Manifest
	Native map[string]Draw
	Table  func(b *bytes.Buffer, label string, rows []Row)
	Page   func(t *Template, d Doc, body []byte, report []Coverage) ([]byte, error)
}

// LoadManifest reads an adapter manifest: CUE with one field adapter, checked by se-std's #Adapter. A wrong one is
// refused with its path.
func LoadManifest(std fs.FS, path string, src []byte) (Manifest, error) {
	schema, err := fs.ReadFile(std, "structure/adapter.cue")
	if err != nil {
		return Manifest{}, fmt.Errorf("%s: se-std has no structure/adapter.cue: %w", path, err)
	}
	v := cuecontext.New().CompileString(string(schema)+"\n"+string(src), cue.Filename(path))
	a := v.LookupPath(cue.ParsePath("adapter")).Unify(v.LookupPath(cue.ParsePath("#Adapter")))
	if err := a.Validate(cue.Concrete(true)); err != nil || v.Err() != nil {
		if err == nil {
			err = v.Err()
		}
		return Manifest{}, fmt.Errorf("%s: the adapter manifest does not meet #Adapter: %s", path, firstLine(err))
	}
	var m Manifest
	if err := a.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

// check refuses an adapter whose native entries have no renderer.
func (a *Adapter) check() error {
	for _, e := range a.Coverage {
		if e.Level == Native && a.Native[e.Match] == nil {
			return fmt.Errorf("the adapter %s says native for %s but has no renderer for it", a.Name, e.Match)
		}
	}
	if a.Table == nil || a.Page == nil {
		return fmt.Errorf("the adapter %s has no field table or no page", a.Name)
	}
	return nil
}

// Adapters gives SE's adapters by name: html and markdown.
func Adapters(std fs.FS) (map[string]*Adapter, error) {
	out := map[string]*Adapter{}
	for name, a := range map[string]*Adapter{"html": htmlAdapter(), "markdown": markdownAdapter()} {
		p := "adapters/" + name + ".cue"
		src, err := adapterFiles.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if a.Manifest, err = LoadManifest(std, p, src); err != nil {
			return nil, err
		}
		if err := a.check(); err != nil {
			return nil, err
		}
		out[name] = a
	}
	return out, nil
}

// matches says whether the entry's match covers the template ID id.
func matches(match, id string) bool {
	if match == "*" || match == id {
		return true
	}
	prefix, ok := strings.CutSuffix(match, "/*")
	return ok && strings.HasPrefix(id, prefix+"/")
}

// choice is the renderer the host picked for a node.
type choice struct {
	level, by string
	draw      Draw
	own       bool // a native renderer of the node's own template
}

// pick ranks the entries for the template id with its ancestry, nearest first (A2): an exact match of id 3, any
// other match 2 minus a tenth of its distance (a pattern of id 2, the parent 1.9), the field table 0. A none entry
// is not applicable; a tie goes to the first entry.
func (a *Adapter) pick(id string, ancestry []string) choice {
	best, rank := choice{level: Fallback, by: FieldTable}, 0.0
	chain := append([]string{id}, ancestry...)
	for _, e := range a.Coverage {
		if e.Level == None {
			continue
		}
		r, own := -1.0, false
		for d, cid := range chain {
			if !matches(e.Match, cid) {
				continue
			}
			switch {
			case d == 0 && e.Match == cid:
				r, own = 3, true
			case d == 0:
				r, own = 2, true
			default:
				r = 2 - float64(d)/10
			}
			break
		}
		if r <= rank {
			continue
		}
		rank = r
		if e.Level == Fallback {
			best = choice{level: Fallback, by: FieldTable}
			continue
		}
		by := e.Match
		best = choice{level: Native, by: by, draw: a.Native[e.Match], own: own}
	}
	return best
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
	c := a.pick(id, t.ancestry(id))
	at := n.At
	if n.Each != "" {
		at = n.Each
	}
	switch {
	case c.level == Native && c.draw != nil:
		c.draw(b, t, n, inst)
		if !c.own {
			*report = append(*report, Coverage{Pointer: at, Template: id, Level: Native, By: c.by})
		}
	default:
		v, err := get(inst, at)
		if err != nil {
			v = nil
		}
		label := n.Label
		if label == "" {
			label = id
		}
		a.Table(b, label, Rows(v, at))
		*report = append(*report, Coverage{Pointer: at, Template: id, Level: Fallback, By: FieldTable})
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
			val := ""
			switch s := x.(type) {
			case string:
				val = s
			case nil:
				val = ""
			default:
				b, _ := json.Marshal(s)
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

// markdownAdapter writes the document as its home does: every template is native (A7).
func markdownAdapter() *Adapter {
	noop := func(*bytes.Buffer, *Template, Node, any) {}
	return &Adapter{Native: map[string]Draw{"*": noop},
		Table: func(*bytes.Buffer, string, []Row) {},
		Page:  func(t *Template, d Doc, _ []byte, _ []Coverage) ([]byte, error) { return t.Home(d) }}
}
