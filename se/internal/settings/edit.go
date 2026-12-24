package settings

// This file changes one key of a settings file and keeps the rest of it: the comments, the layout and the order.

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
)

// SetKey gives the settings file b with key set to v. The key's value changes where it is, nested or dotted. A new key
// goes at the end of the deepest map its key starts with, with the rest of its key dotted. A key of module goes under
// components.se.config.<module> (MOD1.13), and a copy of it at the top of the file goes away; module "" is the top.
//
// What a person wrote in the file stays byte for byte; where it cannot, and where b is no map, it gives the error.
func SetKey(b []byte, module, key string, v *yaml.Node) ([]byte, error) {
	doc, top := tree(b)
	if module != "" {
		// the copy never sits under components, whose keys are no settings. Its map stays, empty: a comment in it could have no place
		if m, _, i := lookup(top, key); i >= 0 {
			m.Content = slices.Delete(m.Content, i, i+2)
		}
		top = child(top, "components", "se", "config", module)
	}
	m, rest, i := lookup(top, key)
	if i < 0 {
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: rest}, v)
		return keep.YAML(b, doc)
	}
	at := &m.Content[i+1]
	if j := index(*at, "value"); j >= 0 && v.Kind == yaml.ScalarNode { // the long form keeps its why and by
		at = &(*at).Content[j+1]
	}
	v.HeadComment, v.LineComment, v.FootComment = (*at).HeadComment, (*at).LineComment, (*at).FootComment
	*at = v
	return keep.YAML(b, doc)
}

// Unset gives the settings file b without key, at the top and in the entry of its module, and without a map that then holds
// nothing; the rest of the file stays as it is.
func Unset(b []byte, module, key string) ([]byte, error) {
	keys := []string{key}
	if module != "" {
		keys = append(keys, "components.se.config."+module+"."+key)
	}
	return without(b, keys)
}

// without gives the settings file b without the keys, each as a path from the top; b itself where it has none of them.
func without(b []byte, keys []string) ([]byte, error) {
	doc, top := tree(b)
	had := false
	for _, k := range keys {
		had = take(top, k) || had
	}
	if !had {
		return b, nil
	}
	return keep.YAML(b, doc)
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
// map; keep.YAML refuses to write that over a file that holds something.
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

// take takes key out of the map m, and each map that holds nothing more with it.
func take(m *yaml.Node, key string) bool {
	if i := index(m, key); i >= 0 {
		m.Content = slices.Delete(m.Content, i, i+2)
		return true
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		rest, ok := strings.CutPrefix(key, m.Content[i].Value+".")
		if v := m.Content[i+1]; ok && v.Kind == yaml.MappingNode && index(v, "value") < 0 && take(v, rest) {
			if len(v.Content) == 0 {
				m.Content = slices.Delete(m.Content, i, i+2)
			}
			return true
		}
	}
	return false
}
