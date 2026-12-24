package lsp

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"se/internal/sedoc"
	"se/internal/templates"
)

// The offers of the values of a field in the front matter of an item (CK6.2): those that its template lists.

const (
	// kindEnumMember is the kind EnumMember of a completion item.
	kindEnumMember = 20
	// templateField names the template of an item.
	templateField = "template"
)

// fieldValueContext is the place of a value in the front matter.
type fieldValueContext struct {
	Key     string
	Prefix  string
	Range   span     // the prefix, which the chosen item replaces
	Present []string // the other elements of a list
	List    bool     // the place is in a list such as [a, b]
}

// frontKey is a line of the front matter that gives a top-level key its value.
var frontKey = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_-]*):([ \t]+|$)`)

// frontMatter gives the lines of the text, and the line that closes its front matter; 0: the text has none.
func frontMatter(text string) ([]string, int) {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	if lines[0] != "---" {
		return lines, 0
	}
	return lines, max(slices.Index(lines[1:], "---")+1, 0)
}

// offset gives the byte of line at the character of the protocol, which counts units of UTF-16; false: there is none.
func offset(line string, character int) (int, bool) {
	n := 0
	for i, r := range line {
		if n == character {
			return i, true
		}
		n += utf16.RuneLen(r)
	}
	return len(line), n == character
}

// locateFieldValue gives the place of a value at pos; false: pos is at no value of the front matter.
func locateFieldValue(text string, pos position) (fieldValueContext, bool) {
	none := fieldValueContext{}
	lines, end := frontMatter(text)
	if pos.Line <= 0 || pos.Line >= end {
		return none, false
	}
	line := lines[pos.Line]
	m := frontKey.FindStringSubmatch(line)
	at, ok := offset(line, pos.Character)
	if m == nil || !ok || at < len(m[0]) || m[2] == "" {
		return none, false
	}
	typed := line[len(m[0]):at]
	if strings.HasPrefix(typed, "#") || strings.Contains(typed, " #") {
		return none, false
	}
	c := fieldValueContext{Key: m[1]}
	if rest, list := strings.CutPrefix(typed, "["); list {
		if strings.Contains(rest, "]") {
			return none, false
		}
		c.List = true
		parts := strings.Split(rest, ",")
		typed = parts[len(parts)-1]
		after, _, _ := strings.Cut(line[at:], "]")
		behind := strings.Split(after, ",")[1:] // the first part belongs to the element at pos
		for _, p := range append(parts[:len(parts)-1], behind...) {
			c.Present = append(c.Present, strings.Trim(p, " \t\"'"))
		}
	}
	c.Prefix = strings.TrimLeft(typed, " \t")
	if c.Prefix != "" && (c.Prefix[0] == '"' || c.Prefix[0] == '\'') {
		c.Prefix = c.Prefix[1:] // the quote stays
	}
	from := units(line[:at-len(c.Prefix)])
	c.Range = span{position{pos.Line, from}, position{pos.Line, pos.Character}}
	return c, true
}

// fieldValueItems gives the items for the place in a field, whose JSON Schema is field: the values of an enum, true and
// false, or the values of a list of enum values that it does not have yet.
func fieldValueItems(ctx fieldValueContext, field map[string]any) []item {
	out := []item{}
	def := field
	if list := field["type"] == "array"; list != ctx.List {
		return out
	} else if list {
		def, _ = field["items"].(map[string]any)
	}
	kind := kindEnumMember
	values, _ := def["enum"].([]any)
	if def["type"] == "boolean" {
		kind, values = kindValue, []any{true, false}
	}
	doc, _ := field["description"].(string)
	seen := slices.Clone(ctx.Present)
	for _, x := range values {
		var v string
		switch x := x.(type) {
		case string:
			v = x
		case bool:
			v = "false"
			if x {
				v = "true"
			}
		default:
			continue
		}
		if slices.Contains(seen, v) || !strings.HasPrefix(strings.ToLower(v), strings.ToLower(ctx.Prefix)) {
			continue
		}
		seen = append(seen, v)
		out = append(out, item{Label: v, Kind: kind, Detail: ctx.Key, Documentation: doc, TextEdit: edit{ctx.Range, v}})
	}
	return out
}

// templateOf gives the template that the front matter of the text names, "" for none. It reads the one line: the front
// matter need not be YAML while the person writes it.
func templateOf(text string) string {
	lines, end := frontMatter(text)
	for i := 1; i < end; i++ {
		if m := frontKey.FindStringSubmatch(lines[i]); m != nil && m[1] == templateField {
			v, _, _ := strings.Cut(lines[i][len(m[0]):], " #")
			return strings.Trim(v, " \t\"'")
		}
	}
	return ""
}

// fieldOffers gives the items at the place in the open item d, with the template that its check takes (items.CheckText).
// A template that SE does not have gives none. The caller holds c.mu.
func (c *session) fieldOffers(d *document, at position) []item {
	none := []item{}
	ctx, ok := locateFieldValue(d.text, at)
	ref := templateOf(d.text)
	if !ok || ref == "" {
		return none
	}
	var set *templates.Set
	if c.s.o.Templates != nil {
		set = c.s.o.Templates(d.space.place.Top)
	}
	var field map[string]any
	if t := set.Get(templates.NameOf(ref)); t != nil {
		field, ok = templates.Field(t.Value, ctx.Key)
	} else if strings.HasPrefix(ref, sedoc.Module+"/") {
		field, ok = d.space.docs.Field(ref, ctx.Key)
	} else {
		ok = false
	}
	if !ok {
		return none
	}
	return fieldValueItems(ctx, field)
}
