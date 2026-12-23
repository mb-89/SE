package lsp

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/templates"
)

// The offers of the server in an item: the values that its template lists for the field at the cursor (CK6.2, F44.e).

// choices gives the values that the template lists for the field at the path; false for a field with no list of values.
type choices func(template string, path []string) (templates.Choices, bool)

// fieldValue is the value of a field of the front matter in which the cursor stands. Of a list it is one element.
type fieldValue struct {
	Template string   // what the item names as its template
	Path     []string // the keys down to the field
	Range    span     // the value, which an offer replaces
	Prefix   string   // its text up to the cursor, without a quote
	Quote    string   // the quote that it begins with, "" for none
	Element  bool     // it is an element of a list
	Others   []string // the other elements of the list
}

// dashLine is an element of a YAML list in block form: its indent, and the text after the dash.
var dashLine = regexp.MustCompile(`^( *)-( +)(.*)$`)

// completeField gives the items for the place at in the text of an item: the values of its field that begin with what stands
// before the cursor, in the order of the template. Any other place has none.
func completeField(text string, at position, ask choices) []item {
	out := []item{}
	v, ok := fieldValueAt(text, at)
	if !ok {
		return out
	}
	c, ok := ask(v.Template, v.Path)
	if !ok || v.Element && !c.List {
		return out
	}
	for i, s := range c.Values {
		if !strings.HasPrefix(strings.ToLower(s), strings.ToLower(v.Prefix)) || slices.Contains(v.Others, s) {
			continue
		}
		it := item{Label: s, Kind: kindEnumMember, Detail: v.Path[len(v.Path)-1], Doc: c.Doc, Sort: fmt.Sprintf("%04d", i)}
		if c.Bool {
			it.Kind = kindValue
		}
		if v.Quote != "" { // the editor compares what stands there, the quote included
			it.Filter = v.Quote + s
		}
		written := s
		if !c.Bool {
			written = scalar(s, v.Quote)
		}
		if c.List && !v.Element { // the first element of a list that nobody began
			written = "[" + written + "]"
		}
		it.TextEdit = edit{v.Range, written}
		out = append(out, it)
	}
	return out
}

// fieldValueAt gives the value at the place at of text; false for a place in no value of the front matter.
func fieldValueAt(text string, at position) (v fieldValue, ok bool) {
	lines := linesOf(text)
	if lines[0] != "---" {
		return v, false
	}
	lines = lines[1:]
	if end := slices.Index(lines, "---"); end >= 0 {
		lines = lines[:end]
	}
	n := at.Line - 1
	if n < 0 || n >= len(lines) {
		return v, false
	}
	for i := range lines {
		if p, value, _, ok := valueAt(lines, i); ok && len(p) == 1 && p[0] == "template" {
			v.Template = bare(value)
		}
	}
	line := lines[n]
	var value string
	var start int
	if m := dashLine.FindStringSubmatchIndex(line); m != nil {
		if v.Path, v.Others, ok = listAbove(lines, n, m[3]-m[2]); !ok {
			return v, false
		}
		v.Element, value, start = true, uncommented(line[m[6]:]), m[6]
	} else if v.Path, value, start, ok = valueAt(lines, n); !ok {
		return v, false
	} else if strings.HasPrefix(value, "[") {
		if value, start, ok = v.flow(line, value, start, at.Character); !ok {
			return v, false
		}
	}
	from, to, ok := within(line, value, start, at.Character)
	if !ok {
		return v, false
	}
	v.Range = span{position{at.Line, from}, position{at.Line, to}}
	if value != "" {
		v.Prefix = value[:bytesOf(value, at.Character-from)]
		if q := value[:1]; q == `"` || q == "'" {
			v.Quote, v.Prefix = q, strings.Trim(v.Prefix, q)
		}
	}
	return v, true
}

// flow narrows the value [a, b] at the byte start of line to the element at the column, and keeps the other ones. ok is
// false outside the brackets.
func (v *fieldValue) flow(line, value string, start, column int) (element string, at int, ok bool) {
	v.Element = true
	i, quote := 1, byte(0)
	add := func(end int) {
		text := value[i:end]
		first := start + i
		blank := len(text) - len(strings.TrimLeft(text, " "))
		if !ok && column >= units(line[:first]) && column <= units(line[:first+len(text)]) {
			element, at, ok = strings.TrimSpace(text), first+blank, true
		} else if t := bare(strings.TrimSpace(text)); t != "" {
			v.Others = append(v.Others, t)
		}
		i = end + 1
	}
	for j := 1; j < len(value); j++ {
		switch b := value[j]; {
		case quote != 0:
			if b == quote {
				quote = 0
			}
		case b == '"' || b == '\'':
			quote = b
		case b == ',':
			add(j)
		case b == ']':
			add(j)
			return element, at, ok
		}
	}
	// Nobody closed the list yet: its last element goes to the end of the line, the space there included.
	rest := line[start+len(value):]
	value += rest[:len(rest)-len(strings.TrimLeft(rest, " "))]
	add(len(value))
	return element, at, ok
}

// listAbove gives the keys down to the list in block form whose element in line n has the indent, and its other elements.
func listAbove(lines []string, n, indent int) (path, others []string, ok bool) {
	take := func(i int) bool { // false: the line ends the list
		m := dashLine.FindStringSubmatch(lines[i])
		if m != nil && len(m[1]) == indent {
			others = append(others, bare(uncommented(m[3])))
			return true
		}
		t := strings.TrimSpace(lines[i])
		return t == "" || t == "-" || t[0] == '#'
	}
	for i := n + 1; i < len(lines) && take(i); i++ {
	}
	for i := n - 1; i >= 0; i-- {
		if take(i) {
			continue
		}
		p := keyLine.FindStringSubmatch(lines[i])
		if p == nil || len(p[1]) > indent || uncommented(p[4]) != "" {
			return nil, nil, false
		}
		return append(above(lines, i, len(p[1])), bare(p[2])), others, true
	}
	return nil, nil, false
}

// scalar writes a text as a YAML value, also in a list: in the quote that is there, else with one only where it needs it.
func scalar(s, quote string) string {
	var back []any
	if quote == "" && yaml.Unmarshal([]byte("["+s+"]"), &back) == nil && len(back) == 1 && back[0] == s {
		return s
	}
	if quote == "'" {
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// bytesOf gives the number of bytes of the first n UTF-16 units of s.
func bytesOf(s string, n int) int {
	for i, r := range s {
		if n <= 0 {
			return i
		}
		n -= units(string(r))
	}
	return len(s)
}
