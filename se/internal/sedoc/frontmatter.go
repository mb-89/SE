package sedoc

// The front-matter home of a document (SET1.4, W2): the form of a work item, as it is in this project. The fields of
// the instance are the front matter, in the template's order; the field "template" names the template, "id" the
// document, and "se-state: draft" marks a draft (a home without it is complete). A field "body" holds the Markdown
// below the front matter as parts: the text before the first heading ("lead"), the "## " headings in order
// ("outline") and one part per heading ("sections"); "### " headings nest. The writer is canonical, as the fenced
// home's is: home to instance to home is exact.

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
)

// StateKey is the front matter key of a draft.
const StateKey = "se-state"

// BodyField is the field of an instance that holds the body's parts.
const BodyField = "body"

func (t *Template) frontMatterHome(d Doc) ([]byte, error) {
	n, body, err := t.parts(d)
	if err != nil {
		return nil, err
	}
	y, err := keep.Text(n)
	if err != nil {
		return nil, err
	}
	text, err := renderParts(body, 2)
	if err != nil {
		return nil, err
	}
	if text != "" {
		text = "\n" + text + "\n"
	}
	return []byte("---\n" + y + "---\n" + text), nil
}

// parts gives the front matter of d as a YAML tree, and the parts of its body.
func (t *Template) parts(d Doc) (head *yaml.Node, body map[string]any, err error) {
	m, ok := d.Instance.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("a front matter home needs an object as its instance")
	}
	fields := maps.Clone(m)
	delete(fields, BodyField)
	fields["template"] = d.Template
	if head, err = t.node(fields, nil, fields); err != nil {
		return nil, nil, err
	}
	if d.State == Draft {
		head.Content = append(head.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: StateKey},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: Draft})
	}
	if body, ok = m[BodyField].(map[string]any); !ok && m[BodyField] != nil {
		return nil, nil, fmt.Errorf("the field %s must hold parts (lead, outline, sections)", BodyField)
	}
	return head, body, nil
}

// overFrontMatter is Over for a home of this form, cut into f.
func (t *Template) overFrontMatter(f keep.Front, was, d Doc) ([]byte, error) {
	n, body, err := t.parts(d)
	if err != nil {
		return nil, err
	}
	text, err := renderParts(body, 2)
	if err != nil {
		return nil, err
	}
	h, err := keep.YAML([]byte(f.Head), n)
	if err != nil {
		return nil, below(err, f.Open)
	}
	_, old, err := t.parts(was)
	if err != nil {
		return nil, err
	}
	eol := keep.EOL(f.Open)
	f.Head = string(h)
	if !samePart(old, body) {
		if h := headed(body, 2); h != "" {
			return nil, keep.Lost{Cause: "a lead holds the heading " + strconv.Quote(h) + ", which would be read as a part: give it in outline and sections"}
		}
		lines, err := weave(strings.SplitAfter(f.Body, "\n"), body, 2, eol)
		if err != nil {
			return nil, err
		}
		f.Body = strings.Join(lines, "")
		if sections(f.Body) != sections(text) {
			return nil, keep.Lost{Cause: "the change of the body cannot be written around the text that is there"}
		}
		if !strings.HasSuffix(f.Close, "\n") && f.Body != "" {
			f.Close += eol
		}
	}
	return f.Bytes(), nil
}

// headed gives the first heading in a lead that would cut its part; "" for none.
func headed(p map[string]any, level int) string {
	lead, _ := p["lead"].(string)
	for l := 2; l <= level; l++ {
		if c := cutParts(strings.Split(lead, "\n"), l); len(c.names) > 0 {
			return c.heads[c.names[0]]
		}
	}
	secs, _ := p["sections"].(map[string]any)
	for _, k := range slices.Sorted(maps.Keys(secs)) {
		if sec, ok := secs[k].(map[string]any); ok {
			if h := headed(sec, level+1); h != "" {
				return h
			}
		}
	}
	return ""
}

// number is what Parts adds to the name of a repeated heading. It counts from the top, so it moves when one of them goes.
var number = regexp.MustCompile(`(?m)^(##+ .*?)( \(\d+\))+$`)

// sections gives a body in SE's own form, with no numbers.
func sections(body string) string {
	s, _ := renderParts(Parts(trimmed(body)), 2) // what Parts read can be written
	return number.ReplaceAllString(s, "$1")
}

// samePart says whether two bodies or two sections hold the same.
func samePart(a, b map[string]any) bool {
	x, no := renderParts(a, 2)
	y, err := renderParts(b, 2)
	return no == nil && err == nil && x == y
}

// weave writes the parts to over the lines of a body or a section: a section that is the same keeps its lines, and the
// lead that changed keeps the empty lines around it.
func weave(lines []string, to map[string]any, level int, eol string) ([]string, error) {
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	old := cutParts(lines, level)
	lead, _ := to["lead"].(string)
	out, own := slices.Clone(old.lead), false // whether the lines before the next heading are SE's: then it stands apart from them
	if lead != old.text() {
		own = old.text() == ""
		out = nil
		from, end := 0, len(old.lead)
		for ; from < end && strings.TrimSpace(old.lead[from]) == ""; from++ {
			out = append(out, old.lead[from])
		}
		if len(out) == 0 {
			out = []string{eol}
		}
		for ; end > from && strings.TrimSpace(old.lead[end-1]) == ""; end-- {
		}
		if lead != "" {
			out = append(out, written(lead, eol)...)
		}
		out = append(out, old.lead[end:]...)
	}
	secs, _ := to["sections"].(map[string]any)
	outline, _ := to["outline"].(string)
	for _, name := range strings.Split(outline, "\n") {
		sec, ok := secs[name].(map[string]any)
		if !ok {
			continue // no outline: renderParts refused any other
		}
		if n := len(out); n > 0 && out[n-1] != "" && !strings.HasSuffix(out[n-1], "\n") {
			out = append(slices.Clone(out[:n-1]), out[n-1]+eol)
		}
		if had, ok := old.under[name]; ok {
			if !samePart(partsAt(had, level+1), sec) {
				var err error
				if had, err = weave(had, sec, level+1, eol); err != nil {
					return nil, err
				}
			}
			if own {
				out = apart(out, eol)
			}
			out, own = append(append(out, old.heads[name]), had...), false
			continue
		}
		text, err := renderParts(sec, level+1)
		if err != nil {
			return nil, err
		}
		own = true
		out = append(apart(out, eol), written(strings.Repeat("#", level)+" "+name, eol)...)
		if text != "" {
			out = append(append(out, eol), written(text, eol)...)
		}
	}
	return out, nil
}

// apart sees to an empty line behind the lines, for a heading that comes next.
func apart(lines []string, eol string) []string {
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 || strings.TrimSpace(lines[len(lines)-1]) == "" {
		return lines
	}
	if last := len(lines) - 1; !strings.HasSuffix(lines[last], "\n") {
		lines = append(slices.Clone(lines[:last]), lines[last]+eol)
	}
	return append(lines, eol)
}

func written(text, eol string) []string {
	return strings.SplitAfter(strings.ReplaceAll(text, "\n", eol)+eol, "\n")
}

// readFrontMatter reads a home whose front matter holds the instance: fm is the front matter, body the rest.
func readFrontMatter(fm, body string) (Doc, error) {
	var v map[string]any
	if err := yaml.Unmarshal([]byte(fm), &v); err != nil {
		return Doc{}, fmt.Errorf("the front matter of the home: %w", err)
	}
	inst, err := decode(mustJSON(v))
	if err != nil {
		return Doc{}, fmt.Errorf("the front matter holds no JSON value: %w", err)
	}
	m, ok := inst.(map[string]any)
	if !ok {
		return Doc{}, fmt.Errorf("the front matter of the home is no mapping")
	}
	ref, _ := m["template"].(string)
	if ref == "" {
		return Doc{}, fmt.Errorf("the front matter names no template")
	}
	state := Complete
	if s, ok := m[StateKey].(string); ok {
		state = s
		delete(m, StateKey)
	}
	id, _ := m["id"].(string)
	if text := trimmed(body); text != "" {
		m[BodyField] = Parts(text)
	}
	return Doc{Template: ref, ID: id, State: state, Instance: m}, nil
}

// Parts reads a Markdown body into parts: the text before its first heading of the level, those headings in order,
// one per line, and one part per heading. It only splits. A heading inside a fenced code block is text; a repeated
// heading gets " (2)", " (3)", ... so that no part is lost.
func Parts(body string) map[string]any {
	return partsAt(strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n"), 2)
}

func partsAt(lines []string, level int) map[string]any {
	c := cutParts(lines, level)
	secs := map[string]any{}
	for _, n := range c.names {
		secs[n] = partsAt(c.under[n], level+1)
	}
	return map[string]any{"lead": c.text(), "outline": strings.Join(c.names, "\n"), "sections": secs}
}

// cutLines are the lines of a body or a section, cut at the headings of its level.
type cutLines struct {
	lead  []string
	names []string            // the headings in order, a repeated one with its number
	heads map[string]string   // the line of each heading
	under map[string][]string // the lines below it
}

// text gives the lead as its field holds it.
func (c cutLines) text() string {
	var b strings.Builder
	for i, l := range c.lead {
		b.WriteString(strings.TrimRight(l, "\r\n"))
		if i < len(c.lead)-1 {
			b.WriteString("\n")
		}
	}
	return trimmed(b.String())
}

// trimmed gives a text without the empty lines around it. The blanks before its first word stay: they can make it a block of code.
func trimmed(s string) string {
	for s = strings.TrimRight(s, " \t\r\n"); ; {
		l, rest, more := strings.Cut(s, "\n")
		if !more || strings.TrimSpace(l) != "" {
			return s
		}
		s = rest
	}
}

// cutParts cuts the lines, with or without their line ends.
func cutParts(lines []string, level int) cutLines {
	mark := strings.Repeat("#", level) + " "
	c := cutLines{heads: map[string]string{}, under: map[string][]string{}}
	cur, fence := "", keep.Fence{}
	last := map[string]int{} // the number that a repeated heading got last
	for _, l := range lines {
		if !fence.In(l) && level <= 6 && strings.HasPrefix(l, mark) && strings.TrimSpace(l[len(mark):]) != "" {
			cur = strings.TrimSpace(l[len(mark):])
			base, n := cur, max(last[cur], 1)
			for _, seen := c.under[cur]; seen; _, seen = c.under[cur] {
				n++
				cur = base + " (" + strconv.Itoa(n) + ")"
			}
			last[base] = n
			c.names = append(c.names, cur)
			c.heads[cur], c.under[cur] = l, []string{}
			continue
		}
		if len(c.names) == 0 {
			c.lead = append(c.lead, l)
		} else {
			c.under[cur] = append(c.under[cur], l)
		}
	}
	return c
}

// renderParts writes parts as Markdown: the lead, then each section under its heading of the level, with one blank
// line between blocks.
func renderParts(p map[string]any, level int) (string, error) {
	lead, _ := p["lead"].(string)
	outline, _ := p["outline"].(string)
	secs, _ := p["sections"].(map[string]any)
	var blocks []string
	if lead != "" {
		blocks = append(blocks, lead)
	}
	var names []string
	if outline != "" {
		names = strings.Split(outline, "\n")
	}
	named := map[string]bool{}
	for _, n := range names {
		named[n] = true
	}
	for _, k := range slices.Sorted(maps.Keys(secs)) {
		if !named[k] {
			return "", fmt.Errorf("the part %q is not in the outline", k)
		}
	}
	for _, n := range names {
		sec, ok := secs[n].(map[string]any)
		if !ok {
			return "", fmt.Errorf("the outline names the part %q, which has no section", n)
		}
		blocks = append(blocks, strings.Repeat("#", level)+" "+n)
		text, err := renderParts(sec, level+1)
		if err != nil {
			return "", err
		}
		if text != "" {
			blocks = append(blocks, text)
		}
	}
	return strings.Join(blocks, "\n\n"), nil
}
