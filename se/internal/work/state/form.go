package state

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// This file reads a filled form (TPL1) as the text that a hold asks for: a form is an output like any other, so one
// check judges both.

// FieldName gives the name of a field in words: why_now is "Why now".
func FieldName(k string) string {
	if k == "id" {
		return "ID"
	}
	s := strings.ReplaceAll(k, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

// formText gives the text of the home of a document that SE keeps: a heading for each field, and a line for each item of a
// list. A document with an ID is one item itself. ok is false for any other text.
func formText(text string) (string, bool) {
	if !strings.HasPrefix(text, "---\nse:\n") {
		return "", false
	}
	_, block, _ := strings.Cut(text, "\n```se:")
	_, block, _ = strings.Cut(block, "\n")
	block, _, ok := strings.Cut(block, "\n```")
	var doc yaml.Node
	if !ok || yaml.Unmarshal([]byte(block), &doc) != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return "", false
	}
	root := doc.Content[0]
	var b strings.Builder
	if id := value(root, "id"); id != "" {
		fmt.Fprintf(&b, "- %s\n", lineOf(root))
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i].Value, root.Content[i+1]
		if k == "id" || k == "title" {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\n", FieldName(k))
		if v.Kind == yaml.MappingNode { // a line for each field, so that no field is read as a word of another
			for j := 0; j+1 < len(v.Content); j += 2 {
				b.WriteString("- " + FieldName(v.Content[j].Value) + ": " + lineOf(v.Content[j+1]) + "\n")
			}
			continue
		}
		if v.Kind != yaml.SequenceNode {
			b.WriteString(lineOf(v) + "\n")
			continue
		}
		for _, e := range v.Content {
			b.WriteString("- " + lineOf(e) + "\n")
		}
	}
	return b.String(), true
}

// value gives the plain value of the field k of the mapping n, or "".
func value(n *yaml.Node, k string) string {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == k {
			return n.Content[i+1].Value
		}
	}
	return ""
}

// lineOf gives n in one line: a mapping starts with its ID and its name, then "<Field>: <value>" for each other field.
func lineOf(n *yaml.Node) string {
	switch n.Kind {
	case yaml.SequenceNode:
		var parts []string
		for _, e := range n.Content {
			parts = append(parts, lineOf(e))
		}
		return strings.Join(parts, ", ")
	case yaml.MappingNode:
		var parts []string
		heads := []string{"id", "name", "title"}
		for _, k := range heads {
			if v := value(n, k); v != "" {
				parts = append(parts, v)
			}
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if k := n.Content[i].Value; !slices.Contains(heads, k) {
				parts = append(parts, FieldName(k)+": "+lineOf(n.Content[i+1]))
			}
		}
		return strings.Join(parts, " ")
	}
	return strings.Join(strings.Fields(n.Value), " ")
}
