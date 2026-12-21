// Package designinput is the design input check of the Checks element (DI1.1). It checks a design input, and its
// design output when it has one, against the work item template DesignInput (PS2.6), with the template check of
// PS2.2. The shape is the template's: this package names no field and no section of its own (DEC-U52).
package designinput

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/msg"
	"se/internal/templates"
)

// Rule is the prefix of the rules of the check: design-input.field-value, design-input.field-unknown and
// design-input.field-missing (templates.Findings).
const Rule = "design-input"

// Template is the template of a design input, as an item names it. Query asks items/query for it.
const Template = "design-input"

// TemplateName is the work item template that a design input is checked against.
const TemplateName = "DesignInput"

// Applies tells whether an item is a design input: its template is design-input, or a folder of its path is
// design-input (the preliminary inputs have no template).
func Applies(it *msg.Item) bool {
	if it == nil {
		return false
	}
	if it.Template == Template || strings.HasPrefix(it.Template, Template+"/") {
		return true
	}
	return slices.Contains(strings.Split(path.Dir(it.Path), "/"), "design-input")
}

// Check gives the findings of one item under the DesignInput template of set. An item that is no design input, or
// a set without the template, gives none.
func Check(set *templates.Set, it *msg.Item) []msg.Finding {
	if !Applies(it) {
		return nil
	}
	t := set.Get(TemplateName)
	if t == nil {
		return nil
	}
	ps := templates.Check(t, templates.ItemOf(t, it.Fields, it.Body))
	return templates.Findings(Rule, it.Path, t.Name, ps, nil)
}

// CheckFile gives the findings of the Markdown file at p.
func CheckFile(set *templates.Set, p string, data []byte) []msg.Finding {
	return Check(set, Parse(p, data))
}

// Parse makes an item from the bytes of the Markdown file at p, as the items element reads it: the front matter in
// fields, the rest in the body. Bad front matter gives an item with no fields. The template is the front matter's,
// else design-input for a design input's path, else "none".
func Parse(p string, data []byte) *msg.Item {
	h := sha256.Sum256(data)
	it := &msg.Item{Path: p, Hash: hex.EncodeToString(h[:]), Fields: map[string]any{}}
	head, body, ok := fenced(string(data))
	it.Body = body
	if ok {
		var front map[string]any
		if yaml.Unmarshal([]byte(head), &front) == nil {
			if b, err := json.Marshal(front); err == nil {
				_ = json.Unmarshal(b, &it.Fields)
			}
		}
		if t, ok := it.Fields["template"].(string); ok {
			it.Template = t
		}
	}
	if it.Template == "" && Applies(it) {
		it.Template = Template
	}
	if it.Template == "" {
		it.Template = "none"
	}
	return it
}

// fenced gives the text between the two front matter rulers and the body after them (as the items element does).
func fenced(text string) (head, body string, ok bool) {
	said := strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(said, "---\n") {
		return "", said, false
	}
	end := strings.Index(said[4:], "\n---")
	if end < 0 {
		return "", said, false
	}
	head = said[4 : 4+end]
	body = said[4+end+4:]
	if cut := strings.IndexByte(body, '\n'); cut >= 0 {
		body = body[cut+1:]
	} else {
		body = ""
	}
	return head, body, true
}
