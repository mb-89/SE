package settings

// This file changes one key of a settings file and keeps the rest of it: the comments, the layout and the order.

import (
	"bytes"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// SetKey gives the settings file b with key set to v. The key's value changes where it is, nested or dotted. A new key
// goes at the end of the deepest map its key starts with, with the rest of its key dotted. A key of module goes under
// components.se.config.<module> (MOD1.13), and a copy of it at the top of the file goes away; module "" is the top.
func SetKey(b []byte, module, key string, v *yaml.Node) []byte {
	doc, top := tree(b)
	if module != "" {
		// the copy is found as Unset finds it: it never sits under components, whose keys are no settings
		if m, _, i := lookup(top, key); i >= 0 {
			m.Content = slices.Delete(m.Content, i, i+2)
		}
		top = child(top, "components", "se", "config", module)
	}
	m, rest, i := lookup(top, key)
	if i < 0 {
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: rest}, v)
		return encode(doc)
	}
	at := &m.Content[i+1]
	if j := index(*at, "value"); j >= 0 && v.Kind == yaml.ScalarNode { // the long form keeps its why and by
		at = &(*at).Content[j+1]
	}
	v.HeadComment, v.LineComment, v.FootComment = (*at).HeadComment, (*at).LineComment, (*at).FootComment
	*at = v
	return encode(doc)
}

// Unset gives the settings file b without key; the rest of the file stays as it is.
func Unset(b []byte, key string) []byte {
	doc, top := tree(b)
	if m, _, i := lookup(top, key); i >= 0 {
		m.Content = slices.Delete(m.Content, i, i+2)
	}
	return encode(doc)
}

// replace puts the entry v in the place of the whole entry of key, or takes it out for nil, with each map that holds nothing
// more. module is as in SetKey.
func replace(b []byte, module, key string, v *yaml.Node) []byte {
	doc, top := tree(b)
	at := top
	if module != "" {
		at = child(top, "components", "se", "config", module)
	}
	m, _, i := lookup(at, key)
	switch {
	case v == nil && module != "":
		take(top, "components.se.config."+module+"."+key)
	case v == nil:
		take(top, key)
	case i < 0:
		return SetKey(b, module, key, v)
	default:
		old := m.Content[i+1]
		v.HeadComment, v.LineComment, v.FootComment = old.HeadComment, old.LineComment, old.FootComment
		m.Content[i+1] = v
	}
	return encode(doc)
}

// index gives the index of the key k in the map m, or -1.
func index(m *yaml.Node, k string) int {
	if m.Kind != yaml.MappingNode {
		return -1
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == k {
			return i
		}
	}
	return -1
}

// child gives the map at the path of keys under m; a missing map on the path, or a value that is no map, is made.
func child(m *yaml.Node, path ...string) *yaml.Node {
	for _, k := range path {
		i := index(m, k)
		if i < 0 {
			i = len(m.Content)
			m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, nil)
		}
		if n := m.Content[i+1]; n == nil || n.Kind != yaml.MappingNode {
			m.Content[i+1] = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		}
		m = m.Content[i+1]
	}
	return m
}

// tree gives the document of a settings file and its top map; an empty file or one that is no map gives an empty
// map.
func tree(b []byte) (doc, top *yaml.Node) {
	doc = &yaml.Node{}
	if yaml.Unmarshal(b, doc) != nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 ||
		doc.Content[0].Kind != yaml.MappingNode {
		top = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		return &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{top}}, top
	}
	return doc, doc.Content[0]
}

// lookup looks for key in the map m, nested or dotted at any depth (as ParseProject reads it). It gives the map that
// holds the key and the key's index there, or the deepest map the key starts with, the rest of the key and -1. A map
// with the field value is the long form of a value {value, why, by}, not a map of keys.
func lookup(m *yaml.Node, key string) (*yaml.Node, string, int) {
	if i := index(m, key); i >= 0 {
		return m, key, i
	}
	deepest, rest := m, key
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i].Value, m.Content[i+1]
		if !strings.HasPrefix(key, k+".") || v.Kind != yaml.MappingNode || index(v, "value") >= 0 {
			continue
		}
		mm, r, j := lookup(v, strings.TrimPrefix(key, k+"."))
		if j >= 0 {
			return mm, r, j
		}
		if deepest == m {
			deepest, rest = mm, r
		}
	}
	return deepest, rest, -1
}

// encode writes the document with an indent of two; an empty map is an empty file.
func encode(doc *yaml.Node) []byte {
	if len(doc.Content[0].Content) == 0 && doc.Content[0].HeadComment == "" && doc.HeadComment == "" {
		return nil
	}
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	_ = e.Encode(doc)
	_ = e.Close()
	return b.Bytes()
}
