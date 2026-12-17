// Package sedoc is SE's document component (SET1.1, D1): the only write path of an SE document. The write gate
// checks each instance against its template in CUE; a document lives as a Markdown home in the project, with a
// history of snapshots and a standalone HTML page. The four requests doc/create, doc/patch, doc/get and doc/render
// reach it through the hub.
package sedoc

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// Module is the name of the data module that holds the templates (SET1.1, D2; the name is a proposal, SE#2744).
const Module = "se-std"

// Template is one template of se-std: its content schema, its layout and its examples.
type Template struct {
	Name, Version string
	schema        cue.Value // the content definition, #<Name>
	ctx           *cue.Context
	Layout        Node            // the layout tree
	Tokens        json.RawMessage // the style tokens (DTCG)
	Valid         map[string]any  // the valid examples by file name, decoded as JSON
	Ancestry      []string        // the templates this one specializes, nearest first (SET1.2, A3)
	std           fs.FS           // the data module, for the ancestry of a widget's template
}

// Ref gives the template reference of a home: se-std/<name>@<version>.
func (t *Template) Ref() string { return Module + "/" + t.Name + "@" + t.Version }

// Node is a node of the layout vocabulary (se-std/structure, D12).
type Node struct {
	Node     string `json:"node"`
	Title    string `json:"title,omitempty"`
	Heading  string `json:"heading,omitempty"`
	Label    string `json:"label,omitempty"`
	At       string `json:"at,omitempty"`
	Each     string `json:"each,omitempty"`
	Rows     string `json:"rows,omitempty"`
	Columns  string `json:"columns,omitempty"`
	Datum    string `json:"datum,omitempty"`
	Template string `json:"template,omitempty"` // a widget's template (SET1.2)
	Children []Node `json:"children,omitempty"`
}

// Load reads the template name from the data module std: its content (content.cue), its layout (layout.cue on the
// vocabulary structure/structure.cue), the style tokens and the valid examples.
func Load(std fs.FS, name string) (*Template, error) {
	read := func(p string) ([]byte, error) {
		b, err := fs.ReadFile(std, p)
		if err != nil {
			return nil, fmt.Errorf("the template %s/%s has no %s: %w", Module, name, p, err)
		}
		return b, nil
	}
	content, err := read(name + "/content.cue")
	if err != nil {
		return nil, err
	}
	ctx := cuecontext.New()
	c := ctx.CompileBytes(content, cue.Filename(name+"/content.cue"))
	if c.Err() != nil {
		return nil, fmt.Errorf("%s/%s: %w", Module, name, c.Err())
	}
	t := &Template{Name: name, ctx: ctx}
	meta := c.LookupPath(cue.ParsePath("template"))
	t.std = std
	if err := meta.Decode(&struct {
		Name     *string   `json:"name"`
		Version  *string   `json:"version"`
		Ancestry *[]string `json:"ancestry"`
	}{&t.Name, &t.Version, &t.Ancestry}); err != nil || t.Version == "" {
		return nil, fmt.Errorf("%s/%s: content.cue names no template version", Module, name)
	}
	t.schema = c.LookupPath(cue.MakePath(cue.Def(strings.ToUpper(name[:1]) + name[1:])))
	if !t.schema.Exists() {
		return nil, fmt.Errorf("%s/%s: content.cue has no definition #%s", Module, name, strings.ToUpper(name[:1])+name[1:])
	}
	structure, err := read("structure/structure.cue")
	if err != nil {
		return nil, err
	}
	layout, err := read(name + "/layout.cue")
	if err != nil {
		return nil, err
	}
	l := ctx.CompileString(string(structure)+"\n"+string(layout), cue.Filename(name+"/layout.cue"))
	if err := l.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("%s/%s: the layout: %w", Module, name, err)
	}
	if err := l.LookupPath(cue.ParsePath("layout")).Decode(&t.Layout); err != nil {
		return nil, fmt.Errorf("%s/%s: the layout: %w", Module, name, err)
	}
	if t.Tokens, err = read("style/tokens.json"); err != nil {
		return nil, err
	}
	t.Valid = map[string]any{}
	dir := name + "/examples/valid"
	es, _ := fs.ReadDir(std, dir)
	for _, e := range es {
		b, err := read(dir + "/" + e.Name())
		if err != nil {
			return nil, err
		}
		v, err := decode(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path.Join(dir, e.Name()), err)
		}
		t.Valid[e.Name()] = v
	}
	return t, nil
}

// decode reads JSON as the gate holds an instance: maps, lists, strings, float64 numbers, bools and nil.
func decode(b []byte) (any, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// example gives the value at the pointer p in the first valid example, as JSON, or "".
func (t *Template) example(p []any) string {
	names := make([]string, 0, len(t.Valid))
	for n := range t.Valid {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if v, ok := at(t.Valid[n], p); ok {
			b, _ := json.Marshal(v)
			return string(b)
		}
	}
	return ""
}

// at gives the value at the path p of v.
func at(v any, p []any) (any, bool) {
	for _, s := range p {
		switch x := v.(type) {
		case map[string]any:
			k, ok := s.(string)
			if !ok {
				return nil, false
			}
			if v, ok = x[k]; !ok {
				return nil, false
			}
		case []any:
			i, ok := s.(int)
			if !ok || i < 0 || i >= len(x) {
				return nil, false
			}
			v = x[i]
		default:
			return nil, false
		}
	}
	return v, true
}
