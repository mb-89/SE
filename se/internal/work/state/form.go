package state

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
)

// This file reads a filled form (TPL1) as the text that a hold asks for: a form is an output like any other, so one
// check judges both.

// HistorySuffix ends the name of the file beside a document that holds its history. It is no output of a step: it says what
// the document said before.
const HistorySuffix = ".history.jsonl"

// Document is a document that SE keeps, in the output of a step.
type Document struct {
	Path     string
	Template string   // without its version: se-std/form/modules
	Draft    bool     // not complete yet
	ID       string   // of the item that it is, such as S1; "" for none
	Blank    []string // the fields whose answer says nothing, such as "TODO"
}

// Documents gives the documents at p, a file or a folder, and says whether a text of any other kind stands there too.
func Documents(f sio.Files, p string) (docs []Document, other bool, err error) {
	err = eachText(f, p, func(p, text string) {
		if !strings.HasPrefix(text, documentHead) {
			other = other || strings.TrimSpace(text) != ""
			return
		}
		var head struct {
			SE struct{ Template, State string }
		}
		front, _, _ := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
		_ = yaml.Unmarshal([]byte(front), &head) // a broken head names no template
		name, _, _ := strings.Cut(head.SE.Template, "@")
		d := Document{Path: p, Template: name, Draft: head.SE.State != "complete"}
		if root, ok := fieldsOf(text); ok {
			d.ID, d.Blank = value(root, "id"), blank(root, "")
		}
		docs = append(docs, d)
	})
	return docs, other, err
}

// documentHead starts each document that SE keeps.
const documentHead = "---\nse:\n"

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
	if !strings.HasPrefix(text, documentHead+"  template: "+FormPrefix) { // any other document counts as the text that it is
		return "", false
	}
	root, ok := fieldsOf(text)
	if !ok {
		return "", false
	}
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

// fieldsOf gives the fields of the home of a document.
func fieldsOf(text string) (*yaml.Node, bool) {
	_, block, _ := strings.Cut(text, "\n```se:")
	_, block, _ = strings.Cut(block, "\n")
	block, _, ok := strings.Cut(block, "\n```")
	var doc yaml.Node
	if !ok || yaml.Unmarshal([]byte(block), &doc) != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, false
	}
	return doc.Content[0], true
}

// blank gives the fields below n whose text says nothing: blanks, a sign, or a word such as TODO. at is the path of n.
func blank(n *yaml.Node, at string) []string {
	var out []string
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			out = append(out, blank(n.Content[i+1], at+"/"+n.Content[i].Value)...)
		}
	case yaml.SequenceNode:
		for i, e := range n.Content {
			out = append(out, blank(e, fmt.Sprintf("%s/%d", at, i))...)
		}
	case yaml.ScalarNode:
		if !tells(n.Value) && len(signsOf(n.Value)) == 0 {
			out = append(out, at)
		}
	}
	return out
}

// signsOf gives the signs of a script that writes no blanks between words.
func signsOf(text string) []rune {
	return slices.DeleteFunc([]rune(text), func(r rune) bool {
		return !unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai)
	})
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

// LeftOut says whether the output at p has a line "Skipped: ..." with a reason.
func LeftOut(f sio.Files, p string) bool {
	left := false
	_ = eachText(f, p, func(_, text string) {
		left = left || !strings.HasPrefix(text, documentHead) && says(line(text, "Skipped"))
	})
	return left
}
