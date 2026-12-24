// Package items is what the other modules need of the Items element (IT1): what the text of one page says (its entry, its
// IDs, its requirements, its faults), and the questions to the index over the hub. The index itself, its watcher and its
// answers are in items/index, which only the starter of a program and a test kit import: so a change there reaches no check.
package items

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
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

// HashOf gives the hash of the bytes of a file.
func HashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Parse reads the bytes of the Markdown file at p into an entry. Bad front matter gives an entry with its
// problem, so that a check can report it (IT1.5).
func Parse(p string, data []byte) Entry {
	h := itemHead(data)
	head, body, ok := fenced(string(data))
	e := Entry{Path: p, ID: strings.TrimSuffix(path.Base(p), ".md"), Hash: HashOf(data), Body: body, BodyLine: 1, Named: h.id,
		Parts: partsOf(p, data, h), Links: append(bracketed(head), bracketed(uncoded(body))...)}
	if !ok {
		return e
	}
	e.BodyLine = strings.Count(head, "\n") + 4 // the two rulers and the lines of the head
	var n yaml.Node
	var front map[string]any
	err := yaml.Unmarshal([]byte(head), &n)
	if err == nil && len(n.Content) > 0 {
		err = n.Decode(&front)
	}
	if err != nil {
		e.Problem = "the front matter is no YAML map: " + firstLine(err.Error())
		return e
	}
	b, err := json.Marshal(front)
	if err != nil {
		e.Problem = "the front matter has a value JSON cannot hold: " + firstLine(err.Error())
		return e
	}
	// The JSON round trip gives the values the saved index gives back (numbers, times), so a loaded entry
	// equals a parsed one.
	_ = json.Unmarshal(b, &e.Fields)
	if len(n.Content) > 0 && n.Content[0].Kind == yaml.MappingNode {
		e.Lines = map[string]int{} // the head starts at line 2, after the first ruler (PS2.2 C9)
		for m, i := n.Content[0], 0; i+1 < len(m.Content); i += 2 {
			e.Lines[m.Content[i].Value] = m.Content[i].Line + 1
		}
	}
	if id, _ := e.Fields["id"].(string); id != "" {
		e.ID = id
	}
	e.Template, _ = e.Fields["template"].(string)
	return e
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

// fenced gives the text between the two front matter rulers and the body after them. A text with no front matter
// gives its whole text as the body. Ported from quackitect (src/index/front.go).
func fenced(text string) (head, body string, ok bool) {
	f, ok := keep.Cut([]byte(text))
	return strings.TrimSuffix(keep.LF(f.Head), "\n"), keep.Plain(f.Body), ok
}

var (
	// quotes are the marks of a quotation at the start of a line.
	quotes   = regexp.MustCompile(`^(?:[ \t]*> ?)+`)
	codeSpan = regexp.MustCompile("``[^`](?:.*?[^`])?``|`[^`]*`")
	wikiLink = regexp.MustCompile(`(?s)\[\[(.*?)\]\]`)
)

// uncoded gives a Markdown text without its fenced code, and with a space for each code span.
func uncoded(body string) string {
	var out strings.Builder
	var fence keep.Fence
	for l := range strings.Lines(body) {
		if fence.In(quotes.ReplaceAllString(l, "")) { // also in a quotation
			continue
		}
		out.WriteString(codeSpan.ReplaceAllString(l, " "))
	}
	return out.String()
}

// bracketed gives what stands inside every [[ ]] of a text. A link that names a placeholder in angle brackets,
// like [[<name>]], is no link.
func bracketed(said string) (out []string) {
	for _, m := range wikiLink.FindAllStringSubmatch(said, -1) {
		if target := strings.TrimSpace(m[1]); target != "" && !strings.ContainsAny(target, "<>\n") {
			out = append(out, target)
		}
	}
	return out
}
