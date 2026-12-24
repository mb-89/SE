package state

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
)

// FrontMatter gives the keys of the front matter of a Markdown file at its top level, each as a text without quotes and comments: a list of
// texts as "[a, b]", and no map. It gives the text after it too. A file with no front matter gives no keys and the whole text. Where the
// front matter is no YAML, as a note of a person can be, the lines "key: value" count.
func FrontMatter(b []byte) (map[string]string, string) {
	keys := map[string]string{}
	f, ok := keep.Cut(b)
	if !ok {
		return keys, keep.Plain(f.Body)
	}
	var doc yaml.Node
	if yaml.Unmarshal([]byte(f.Head), &doc) == nil && len(doc.Content) == 1 && doc.Content[0].Kind == yaml.MappingNode {
		for i, m := 0, doc.Content[0].Content; i+1 < len(m); i += 2 {
			switch v := m[i+1]; v.Kind {
			case yaml.ScalarNode, yaml.AliasNode:
				keys[m[i].Value] = strings.TrimSpace(strings.Join(texts(v), ""))
			case yaml.SequenceNode:
				keys[m[i].Value] = "[" + strings.Join(texts(v), ", ") + "]"
			}
		}
		return keys, keep.LF(f.Body)
	}
	for _, l := range strings.Split(keep.LF(f.Head), "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && l[0] != ' ' && l[0] != '\t' { // an indented line belongs to the key above it
			keys[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return keys, keep.LF(f.Body)
}

// texts gives the texts of a value of YAML: those of a list in a list too, and an entry of a map as it is written, "F1: x".
func texts(n *yaml.Node) (out []string) {
	switch n.Kind {
	case yaml.AliasNode: // it is not followed: an anchor can hold itself
		return []string{"*" + n.Value}
	case yaml.SequenceNode:
		for _, e := range n.Content {
			out = append(out, texts(e)...)
		}
		return out
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			out = append(out, n.Content[i].Value+": "+strings.Join(texts(n.Content[i+1]), " "))
		}
		return out
	}
	return []string{n.Value}
}

// List reads a front matter list, "[a, b]", as its items.
func List(v string) []string {
	out := []string{}
	for _, s := range strings.Split(strings.Trim(v, "[]"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
