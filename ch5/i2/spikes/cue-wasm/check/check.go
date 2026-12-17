// Package check is the CUE checker of the spike. The same code runs native and inside the wasm guest.
// The walk is a copy of the SP2 probe's walk (../cue/probe/main.go).
package check

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/encoding/yaml"
)

//go:embed data
var Data embed.FS

type Finding struct {
	File, Path, Kind, Expectation, Remedy string
	Line                                  int
}

// Model is a compiled template set in one CUE context.
type Model struct {
	ctx   *cue.Context
	model cue.Value
}

// Load compiles CUE source. It is the cost a module pays at its start.
func Load(src []byte, name string) (*Model, error) {
	ctx := cuecontext.New()
	v := ctx.CompileBytes(src, cue.Filename(name))
	if err := v.Validate(); err != nil {
		return nil, err
	}
	return &Model{ctx, v}, nil
}

// Templates loads the embedded templates.cue.
func Templates() *Model {
	src, _ := Data.ReadFile("data/templates.cue")
	m, err := Load(src, "templates.cue")
	if err != nil {
		panic(err)
	}
	return m
}

// Contracts loads the embedded copy of ch6/i2/contracts/contracts.cue.
func Contracts() *Model {
	src, _ := Data.ReadFile("data/contracts.cue")
	m, err := Load(src, "contracts.cue")
	if err != nil {
		panic(err)
	}
	return m
}

// Item checks a Markdown item with YAML front matter against the template def (for example "#Requirement").
func (m *Model) Item(def, file string, src []byte) []Finding {
	tmpl := m.model.LookupPath(cue.ParsePath(def))
	fm, first := frontMatter(src)
	expr, err := yaml.Extract(file, fm)
	if err != nil {
		return []Finding{{File: file, Kind: "yaml", Remedy: err.Error()}}
	}
	data := m.ctx.BuildFile(expr)
	if data.Kind() != cue.StructKind {
		data = m.ctx.CompileString("{}")
	}
	var out []Finding
	walk(tmpl, data, nil, file, first, &out)
	return out
}

// JSON checks one JSON message against the definition def (for example "#Finding").
func (m *Model) JSON(def, file string, msg []byte) []Finding {
	tmpl := m.model.LookupPath(cue.ParsePath(def))
	data := m.ctx.CompileBytes(msg, cue.Filename(file))
	if data.Err() != nil {
		return []Finding{{File: file, Kind: "json", Remedy: data.Err().Error()}}
	}
	var out []Finding
	walk(tmpl, data, nil, file, 1, &out)
	return out
}

// Request is the envelope of the guest's se_handle: one item or message to check.
type Request struct {
	Model string `json:"model"` // "templates" or "contracts"
	Def   string `json:"def"`
	File  string `json:"file"`
	Kind  string `json:"kind"` // "item" or "json"
	Body  string `json:"body"`
}

// Handle answers one request as JSON. Native and guest call the same function.
func Handle(models map[string]*Model, in []byte) []byte {
	var r Request
	if err := json.Unmarshal(in, &r); err != nil {
		b, _ := json.Marshal(map[string]string{"refused": err.Error()})
		return b
	}
	m := models[r.Model]
	if m == nil {
		return []byte(`{"refused":"no such model"}`)
	}
	var f []Finding
	if r.Kind == "json" {
		f = m.JSON(r.Def, r.File, []byte(r.Body))
	} else {
		f = m.Item(r.Def, r.File, []byte(r.Body))
	}
	b, _ := json.Marshal(map[string]any{"answer": f})
	return b
}

func frontMatter(src []byte) ([]byte, int) {
	lines := bytes.SplitAfter(src, []byte("\n"))
	if len(lines) == 0 || strings.TrimSpace(string(lines[0])) != "---" {
		return nil, 0
	}
	var out []byte
	for _, l := range lines[1:] {
		if strings.TrimSpace(string(l)) == "---" {
			return out, 2
		}
		out = append(out, l...)
	}
	return nil, 0
}

func walk(tmpl, data cue.Value, path []string, file string, first int, out *[]Finding) {
	at := func(p []string) string { return strings.Join(p, ".") }
	it, _ := data.Fields()
	for it.Next() {
		sel, dv := it.Selector(), it.Value()
		p := append(append([]string{}, path...), sel.String())
		line := dv.Pos().Line() + first - 1
		if !tmpl.Allows(sel) {
			*out = append(*out, Finding{file, at(p), "unknown field", "one of " + strings.Join(fieldNames(tmpl), ", "),
				"Remove the field" + nearest(sel.String(), tmpl), line})
			continue
		}
		tv := tmpl.LookupPath(cue.MakePath(sel))
		if !tv.Exists() {
			tv = tmpl.LookupPath(cue.MakePath(sel.Optional()))
		}
		if !tv.Exists() {
			tv = tmpl.LookupPath(cue.MakePath(cue.AnyString))
		}
		if tv.IncompleteKind() == cue.StructKind && dv.Kind() == cue.StructKind {
			walk(tv, dv, p, file, first, out)
			continue
		}
		if err := tv.Unify(dv).Validate(cue.Concrete(true)); err != nil {
			*out = append(*out, Finding{file, at(p), "wrong value", fmt.Sprint(tv), "Change the value to match.", line})
		}
	}
	ti, _ := tmpl.Fields(cue.Optional(true))
	for ti.Next() {
		if ti.IsOptional() || data.LookupPath(cue.MakePath(ti.Selector())).Exists() {
			continue
		}
		if d, ok := ti.Value().Default(); ok && d.IsConcrete() && ti.FieldType()&cue.RequiredConstraint == 0 {
			continue
		}
		required := ti.FieldType()&cue.RequiredConstraint != 0
		if !required && ti.Value().IsConcrete() && ti.Value().Kind() != cue.StructKind && ti.Value().Kind() != cue.ListKind {
			continue
		}
		p := append(append([]string{}, path...), strings.TrimRight(ti.Selector().String(), "?!"))
		*out = append(*out, Finding{file, at(p), "missing field", fmt.Sprint(ti.Value()), "Add the field " + p[len(p)-1] + ".", first - 1})
	}
}

func fieldNames(v cue.Value) []string {
	var n []string
	it, _ := v.Fields(cue.Optional(true))
	for it.Next() {
		n = append(n, strings.TrimRight(it.Selector().String(), "?!"))
	}
	return n
}

func nearest(name string, v cue.Value) string {
	best, bd := "", 3
	for _, f := range fieldNames(v) {
		if d := lev(name, f); d < bd {
			best, bd = f, d
		}
	}
	if best == "" {
		return "."
	}
	return ", or rename it to " + best + "."
}

func lev(a, b string) int {
	d := make([]int, len(b)+1)
	for j := range d {
		d[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := d[0]
		d[0] = i
		for j := 1; j <= len(b); j++ {
			t := d[j]
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			d[j] = min(d[j]+1, d[j-1]+1, prev+c)
			prev = t
		}
	}
	return d[len(b)]
}
