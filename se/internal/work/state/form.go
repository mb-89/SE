package state

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/keep"
)

// This file reads a filled form (TPL1) as the text that a hold asks for: a form is an output like any other, so one
// check judges both.

// HistorySuffix ends the name of the file beside a document that holds its history. It is no output of a step: it says what
// the document said before.
const HistorySuffix = ".history.jsonl"

// Document is a document that SE keeps, in the output of a step.
type Document struct {
	Path     string
	Template string // without its version: se-std/form/modules
	Draft    bool   // not complete yet
}

// Documents gives the documents at p, a file or a folder, and says whether a text of any other kind stands there too.
func Documents(f sio.Files, p string) (docs []Document, other bool, err error) {
	err = eachText(f, p, func(p, text string) {
		f, ok := kept(text)
		if !ok {
			other = other || strings.TrimSpace(text) != ""
			return
		}
		var head struct {
			SE struct{ Template, State string }
		}
		_ = yaml.Unmarshal([]byte(f.Head), &head) // a broken head names no template
		name, _, _ := strings.Cut(head.SE.Template, "@")
		docs = append(docs, Document{Path: p, Template: name, Draft: head.SE.State != "complete"})
	})
	return docs, other, err
}

// FieldName gives the name of a field in words: why_now is "Why now".
func FieldName(k string) string {
	if k == "id" {
		return "ID"
	}
	s := strings.ReplaceAll(k, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

// kept cuts the text of a document that SE keeps at its front matter; ok is false for any other text.
func kept(text string) (f keep.Front, ok bool) {
	f, ok = keep.Cut([]byte(text))
	return f, ok && strings.HasPrefix(keep.LF(f.Head), "se:\n")
}

// fields gives each field of the mapping n with its value.
func fields(n *yaml.Node) iter.Seq2[string, *yaml.Node] {
	return func(yield func(k string, v *yaml.Node) bool) {
		for i := 0; i+1 < len(n.Content) && yield(n.Content[i].Value, n.Content[i+1]); i += 2 {
		}
	}
}

// formText gives the text of the home of a document that SE keeps: a heading for each field, and a line for each item of a
// list. A document with an ID is one item itself. ok is false for any other text.
func formText(text string) (string, bool) {
	f, ok := kept(text)
	if !ok {
		return "", false
	}
	_, block, _ := strings.Cut("\n"+keep.LF(f.Body), "\n```se:")
	_, block, _ = strings.Cut(block, "\n")
	block, _, ok = strings.Cut(block, "\n```")
	var doc yaml.Node
	if !ok || yaml.Unmarshal([]byte(block), &doc) != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return "", false
	}
	root := doc.Content[0]
	var b strings.Builder
	if id := value(root, "id"); id != "" {
		fmt.Fprintf(&b, "- %s\n", lineOf(root))
	}
	for k, v := range fields(root) {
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

// value gives the plain value of the field k of the mapping n, or "".
func value(n *yaml.Node, k string) string {
	for name, v := range fields(n) {
		if name == k {
			return v.Value
		}
	}
	return ""
}

// lineOf gives n in one line: a mapping starts with its ID and its name, then "<Field>: <value>" for each other field.
func lineOf(n *yaml.Node) string {
	var parts []string
	switch n.Kind {
	case yaml.SequenceNode:
		for _, e := range n.Content {
			parts = append(parts, lineOf(e))
		}
		return strings.Join(parts, ", ")
	case yaml.MappingNode:
		heads := []string{"id", "name", "title"}
		for _, k := range heads {
			if v := value(n, k); v != "" {
				parts = append(parts, v)
			}
		}
		for k, v := range fields(n) {
			if !slices.Contains(heads, k) {
				parts = append(parts, FieldName(k)+": "+lineOf(v))
			}
		}
		return strings.Join(parts, " ")
	}
	return strings.Join(strings.Fields(n.Value), " ")
}
