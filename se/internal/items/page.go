package items

// This file reads one Markdown file of the project into its entry: what the index keeps of it, and what an editor checks
// before the file is saved.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/vc"
)

// Entry is one indexed Markdown file. An item stores inputs only (C11): what is derived is computed on read.
type Entry struct {
	Path     string         `json:"path"`
	ID       string         `json:"id"`                  // the front matter id, else the file name without .md
	Template string         `json:"template,omitempty"`  // the front matter template
	Hash     string         `json:"hash"`                // the SHA-256 of the file's bytes, in hex
	Fields   map[string]any `json:"fields,omitempty"`    // the front matter; none for a file without one
	Body     string         `json:"body"`                // the text after the front matter
	BodyLine int            `json:"body_line,omitempty"` // the line of the file where the body starts
	Lines    map[string]int `json:"lines,omitempty"`     // the line of the file of each top-level front matter key
	Links    []string       `json:"links,omitempty"`     // the [[...]] targets of the front matter and the body
	Parts    []string       `json:"parts,omitempty"`     // the IDs that the page defines beside its own: rows, sections, facets
	Problem  string         `json:"problem,omitempty"`   // why the front matter could not be read
	Named    string         `json:"named,omitempty"`     // the ID that the front matter names, also when it cannot be read
}

// hashOf gives the hash of the bytes of a file, and "" for no file.
func HashOf(b []byte) string {
	if b == nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// parse reads the bytes of the Markdown file at p into an entry. Bad front matter gives an entry with its
// problem, so that a check can report it (IT1.5).
func Parse(p string, data []byte) Entry {
	e := Entry{Path: p, ID: strings.TrimSuffix(path.Base(p), ".md"), Hash: HashOf(data)}
	head, body, ok := Fenced(string(data))
	e.Body = body
	e.BodyLine = 1
	if ok {
		e.BodyLine = strings.Count(head, "\n") + 4 // the two rulers and the lines of the head
		var front map[string]any
		if err := yaml.Unmarshal([]byte(head), &front); err != nil {
			e.Problem = "the front matter is no YAML map: " + firstLine(err.Error())
		} else if b, err := json.Marshal(front); err != nil {
			e.Problem = "the front matter has a value JSON cannot hold: " + firstLine(err.Error())
		} else {
			// The JSON round trip gives the values the saved index gives back (numbers, times), so a loaded entry
			// equals a parsed one.
			_ = json.Unmarshal(b, &e.Fields)
			e.Lines = keyLines(head)
		}
		if id, ok := e.Fields["id"].(string); ok && id != "" {
			e.ID = id
		}
		if t, ok := e.Fields["template"].(string); ok {
			e.Template = t
		}
	}
	e.Named = vc.ItemID(data)
	e.Parts = Parts(p, e.Named, data)
	e.Links = append(bracketed(head), bracketed(Uncoded(body))...)
	if len(e.Links) == 0 {
		e.Links = nil
	}
	return e
}

// keyLines gives the line in the file of each top-level key of a front matter: the head starts at line 2, after
// the first ruler. A finding of a field points there (PS2.2 C9).
func keyLines(head string) map[string]int {
	var n yaml.Node
	if yaml.Unmarshal([]byte(head), &n) != nil || len(n.Content) == 0 || n.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	m := n.Content[0]
	out := map[string]int{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		out[m.Content[i].Value] = m.Content[i].Line + 1
	}
	return out
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

// bracketed gives what stands inside every [[ ]] of a text. A link that names a placeholder in angle brackets,
// like [[<name>]], is no link. Ported from quackitect (src/index/front.go).
func bracketed(said string) []string {
	var out []string
	rest := said
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			return out
		}
		rest = rest[open+2:]
		shut := strings.Index(rest, "]]")
		if shut < 0 {
			return out
		}
		target := strings.TrimSpace(rest[:shut])
		if target != "" && !strings.ContainsAny(target, "<>\n") {
			out = append(out, target)
		}
		rest = rest[shut+2:]
	}
}

// Defines gives the IDs that e defines; an ID in test data is no item of the project.
func (e *Entry) Defines() []string {
	if Planted(e.Path) {
		return nil
	}
	return append(slices.Clone(e.Parts), e.Named)
}

// HasID says whether e is an item of the project with an ID.
func (e *Entry) HasID() bool { return e.Named != "" && !Planted(e.Path) }
