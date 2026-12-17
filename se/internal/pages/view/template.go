package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
)

// node is one JSON value with the order of an object's keys kept: the fields of a template are in schema order.
type node struct {
	keys []string
	obj  map[string]*node
	arr  []*node
	val  any // a string, a json.Number, a bool or nil
}

func (n *node) get(k string) *node {
	if n == nil || n.obj == nil {
		return nil
	}
	return n.obj[k]
}

func (n *node) str(k string) string {
	if v := n.get(k); v != nil {
		if s, ok := v.val.(string); ok {
			return s
		}
	}
	return ""
}

func readNode(d *json.Decoder) (*node, error) {
	tok, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		n := &node{obj: map[string]*node{}}
		for d.More() {
			kt, err := d.Token()
			if err != nil {
				return nil, err
			}
			k, _ := kt.(string)
			v, err := readNode(d)
			if err != nil {
				return nil, err
			}
			if _, dup := n.obj[k]; !dup {
				n.keys = append(n.keys, k)
			}
			n.obj[k] = v
		}
		_, err := d.Token()
		return n, err
	case json.Delim('['):
		n := &node{arr: []*node{}}
		for d.More() {
			v, err := readNode(d)
			if err != nil {
				return nil, err
			}
			n.arr = append(n.arr, v)
		}
		_, err := d.Token()
		return n, err
	}
	return &node{val: tok}, nil
}

// ParseTemplate reads a template's JSON Schema (V2): its name (`$id`, else its title), title, description, and the
// properties in their order with type, description, enum and required. A schema it cannot read is refused (Q5).
func ParseTemplate(schema []byte) (Template, error) {
	d := json.NewDecoder(bytes.NewReader(schema))
	d.UseNumber()
	root, err := readNode(d)
	if err == nil {
		if _, err2 := d.Token(); err2 != io.EOF {
			err = fmt.Errorf("more than one JSON value")
		}
	}
	if err != nil {
		return Template{}, refuse("the template schema is no JSON (%v); want one JSON Schema object; remedy: write the template as PS2.1 does", err)
	}
	if root.obj == nil {
		return Template{}, refuse("the template schema is no object; want a JSON Schema object; remedy: write the template as PS2.1 does")
	}
	if ty := root.str("type"); ty != "" && ty != "object" {
		return Template{}, refuse("the template's top level has type %q; want type \"object\"; remedy: a template describes the front matter of one item", ty)
	}
	props := root.get("properties")
	if props == nil || props.obj == nil || len(props.keys) == 0 {
		return Template{}, refuse("the template %q has no properties; want at least one field in \"properties\"; remedy: name the item's fields", root.str("title"))
	}
	t := Template{Title: root.str("title"), Help: root.str("description")}
	t.Name = strings.TrimSuffix(strings.TrimSuffix(path.Base(root.str("$id")), ".json"), ".schema")
	if root.str("$id") == "" {
		t.Name = t.Title
	}
	if t.Title == "" {
		t.Title = t.Name
	}
	if t.Name == "" {
		return Template{}, refuse("the template has neither $id nor title; want one of them as its name; remedy: give the schema an $id")
	}
	required := map[string]bool{}
	if r := root.get("required"); r != nil {
		for _, v := range r.arr {
			if s, ok := v.val.(string); ok {
				required[s] = true
			}
		}
	}
	for _, k := range props.keys {
		p, err := resolve(root, props.obj[k], k)
		if err != nil {
			return Template{}, err
		}
		f := Field{Name: k, Title: p.str("title"), Help: p.str("description"), Type: p.str("type"), Required: required[k]}
		if f.Title == "" {
			f.Title = humanize(k)
		}
		if e := p.get("enum"); e != nil {
			for _, v := range e.arr {
				f.Enum = append(f.Enum, fmt.Sprint(v.val))
			}
		}
		t.Fields = append(t.Fields, f)
	}
	return t, nil
}

// resolve follows a local `$ref` ("#/$defs/x" or "#/definitions/x"); the field's own description wins.
func resolve(root, p *node, field string) (*node, error) {
	ref := p.str("$ref")
	if ref == "" {
		return p, nil
	}
	parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
	t := root
	if !strings.HasPrefix(ref, "#/") {
		t = nil
	}
	for _, s := range parts {
		t = t.get(s)
	}
	if t == nil || t.obj == nil {
		return nil, refuse("the field %q refers to %q, which names nothing; want a $ref to a definition in the same schema; remedy: add the definition under $defs", field, ref)
	}
	if p.str("description") == "" && p.str("title") == "" {
		return t, nil
	}
	merged := &node{obj: map[string]*node{}}
	for _, k := range t.keys {
		merged.keys, merged.obj[k] = append(merged.keys, k), t.obj[k]
	}
	for _, k := range []string{"title", "description"} {
		if v := p.get(k); v != nil {
			if _, ok := merged.obj[k]; !ok {
				merged.keys = append(merged.keys, k)
			}
			merged.obj[k] = v
		}
	}
	return merged, nil
}

// humanize makes a field name a title: "estimate_min" gives "Estimate min".
func humanize(k string) string {
	s := strings.NewReplacer("_", " ", "-", " ").Replace(k)
	if s == "" {
		return k
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
