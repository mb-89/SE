// Package output reads the text of what a step writes: a file or a folder, and in it the documents that SE keeps. A filled
// form (TPL1) reads as the text that a hold asks for: it is an output like any other, so one check judges both.
package output

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io/port"
	"se/internal/keep"
)

// Junk are the names of the folders that a build or a test run makes. They are no output of a step.
func Junk() []string {
	return []string{"__pycache__", ".pytest_cache", "node_modules", ".venv", "target", "dist", "coverage"}
}

// Text gives the text of the file p, or of every text file below the folder p ("docs/"), joined; "" when missing. A
// document that SE keeps gives the text of its fields.
func Text(f sio.Files, p string) (string, error) {
	var out []string
	err := each(f, p, func(_, text string) {
		if form, ok := formText(text); ok {
			text = form
		}
		out = append(out, text)
	})
	return strings.Join(out, "\n"), err
}

// each calls do with the text of the file p, or of every text file below the folder p, by its path.
func each(f sio.Files, p string, do func(p, text string)) error {
	return EachFile(f, strings.TrimSuffix(p, "/"), func(p string, b []byte, err error) error {
		if errors.Is(err, sio.ErrNotFound) {
			return nil
		}
		if err == nil && !slices.Contains(b, 0) && !strings.HasSuffix(p, HistorySuffix) {
			do(p, strings.ReplaceAll(string(b), "\r\n", "\n"))
		}
		return err
	})
}

// EachFile calls do with the file p, or with every file below the folder p, but for what a build or a test run makes: that is no
// output and no input. For what is not there, or does not read, do gets the error. An error of do ends it.
func EachFile(f sio.Files, p string, do func(p string, b []byte, err error) error) error {
	b, err := f.Read(p)
	if err == nil {
		return do(p, b, nil)
	}
	names, lerr := f.List(p)
	switch {
	case lerr != nil && errors.Is(err, sio.ErrNotFound): // nothing is there, or it is a folder that does not read
		return do(p, nil, lerr)
	case lerr != nil:
		return do(p, nil, err)
	}
	for _, n := range names {
		if n = path.Base(n); !slices.Contains(Junk(), n) {
			if err := EachFile(f, p+"/"+n, do); err != nil {
				return err
			}
		}
	}
	return nil
}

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
	err = each(f, p, func(p, text string) {
		f, ours := front(text)
		if !ours {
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

// front gives the front matter of a text; ok is false when it is not that of a document of SE.
func front(text string) (f keep.Front, ok bool) {
	f, ok = keep.Cut([]byte(text))
	return f, ok && strings.HasPrefix(keep.LF(f.Head), "se:\n")
}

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
	f, ok := front(text)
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
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i].Value, root.Content[i+1]
		if k == "id" || k == "title" {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\n", FieldName(k))
		if v.Kind == yaml.SequenceNode {
			for _, e := range v.Content {
				b.WriteString("- " + lineOf(e) + "\n")
			}
		} else {
			b.WriteString(lineOf(v) + "\n")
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
		for i := 0; i+1 < len(n.Content); i += 2 {
			if k := n.Content[i].Value; !slices.Contains(heads, k) {
				parts = append(parts, FieldName(k)+": "+lineOf(n.Content[i+1]))
			}
		}
		return strings.Join(parts, " ")
	}
	return strings.Join(strings.Fields(n.Value), " ")
}
