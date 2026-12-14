package filter

// This file reads the value of a `filters` key of a .base file: a statement, or an object with one key and, or or
// not over a list (help.obsidian.md/bases/syntax, "Filters").

import (
	"gopkg.in/yaml.v3"
)

// ParseYAML reads the YAML text of a filters value. The empty text is true.
func ParseYAML(src []byte) (Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, &Error{Line: 1, Column: 1, Cause: "the YAML cannot be read: " + err.Error(),
			Expectation: "a statement, or an object with and, or or not", Remedy: "correct the YAML"}
	}
	return FromYAML(&doc)
}

// FromYAML reads a filters value from its YAML node. Errors carry the line and column in the YAML file.
func FromYAML(n *yaml.Node) (Node, error) {
	if n == nil || n.Kind == 0 {
		return &Lit{Kind: "bool", Value: "true"}, nil
	}
	at := Pos{Line: n.Line, Column: n.Column}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return &Lit{At: at, Kind: "bool", Value: "true"}, nil
		}
		return FromYAML(n.Content[0])
	case yaml.ScalarNode:
		base := at
		if n.Style == yaml.SingleQuotedStyle || n.Style == yaml.DoubleQuotedStyle {
			base.Column++
		}
		return parseAt(n.Value, base)
	case yaml.MappingNode:
		if len(n.Content) != 2 {
			return nil, fail(at, "a filter object has more than one key", "one key: and, or or not",
				"split the object into a list under and")
		}
		key, list := n.Content[0], n.Content[1]
		op := map[string]string{"and": "&&", "or": "||", "not": "||"}[key.Value]
		if op == "" {
			return nil, fail(Pos{Line: key.Line, Column: key.Column}, "the key "+quote(key.Value)+" is not a filter key",
				"and, or or not", "use and, or or not")
		}
		if list.Kind != yaml.SequenceNode {
			return nil, fail(Pos{Line: list.Line, Column: list.Column}, "the value of "+key.Value+" is not a list",
				"a list of statements or objects", "write each statement as a list item, starting with -")
		}
		var out Node
		for _, item := range list.Content {
			x, err := FromYAML(item)
			if err != nil {
				return nil, err
			}
			if out == nil {
				out = x
			} else {
				out = &Binary{At: x.Pos(), Op: op, L: out, R: x}
			}
		}
		if out == nil { // an empty group keeps every item
			return &Lit{At: at, Kind: "bool", Value: "true"}, nil
		}
		if key.Value == "not" { // none of them
			return &Unary{At: at, Op: "!", X: out}, nil
		}
		return out, nil
	}
	return nil, fail(at, "a filter cannot be a YAML list here", "a statement, or an object with and, or or not",
		"put the list under and, or or not")
}
