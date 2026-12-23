package sedoc

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// besides gives the first text of the home b that a new write of its document takes away, "" for none: a person can write into
// the file beside what the template keeps, such as a key of their own, a comment, or a text around the block. b is a home that
// ReadHome reads.
func besides(b []byte) string {
	s := strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "---\n")
	head, body, _ := strings.Cut(s, "\n---\n")
	var top yaml.Node
	if yaml.Unmarshal([]byte(head), &top) != nil || len(top.Content) == 0 {
		return ""
	}
	if c := comment(&top); c != "" {
		return c
	}
	se := value(top.Content[0], "se")
	if se == nil { // the front matter is the document, and its body is a field: a key too many is an answer that does not fit
		return ""
	}
	for _, k := range []struct {
		in   *yaml.Node
		keys []string
	}{{top.Content[0], []string{"se"}}, {se, []string{"template", "id", "state"}}} {
		for i := 0; i+1 < len(k.in.Content); i += 2 {
			if name := k.in.Content[i].Value; !slices.Contains(k.keys, name) {
				return "the key " + name
			}
		}
	}
	above, rest, _ := strings.Cut(body, "```se:")
	_, rest, _ = strings.Cut(rest, "\n")
	data, below, _ := strings.Cut(rest, "```")
	titles := 0
	for _, l := range strings.Split(above+"\n"+below, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "# ") && titles == 0 {
			titles++ // SE writes it from the title
		} else if l != "" {
			return l
		}
	}
	var block yaml.Node
	if yaml.Unmarshal([]byte(data), &block) != nil {
		return ""
	}
	return comment(&block)
}

// value gives the value of the key of a YAML map, nil for none.
func value(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// comment gives the first comment of the YAML node, "" for none.
func comment(n *yaml.Node) string {
	for _, c := range []string{n.HeadComment, n.LineComment, n.FootComment} {
		if c != "" {
			first, _, _ := strings.Cut(c, "\n")
			return first
		}
	}
	for _, c := range n.Content {
		if s := comment(c); s != "" {
			return s
		}
	}
	return ""
}
