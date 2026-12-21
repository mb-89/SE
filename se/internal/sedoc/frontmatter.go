package sedoc

// The front-matter home of a document (SET1.4, W2): the form of a work item, as it is in this project. The fields of
// the instance are the front matter, in the template's order; the field "template" names the template, "id" the
// document, and "se-state: draft" marks a draft (a home without it is complete). A field "body" holds the Markdown
// below the front matter as parts: the text before the first heading ("lead"), the "## " headings in order
// ("outline") and one part per heading ("sections"); "### " headings nest. The writer is canonical, as the fenced
// home's is: home to instance to home is exact.

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// StateKey is the front matter key of a draft.
const StateKey = "se-state"

// BodyField is the field of an instance that holds the body's parts.
const BodyField = "body"

func (t *Template) frontMatterHome(d Doc) ([]byte, error) {
	m, ok := d.Instance.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("a front matter home needs an object as its instance")
	}
	head := map[string]any{}
	for k, v := range m {
		if k != BodyField {
			head[k] = v
		}
	}
	head["template"] = d.Template
	n, err := t.node(head, nil, head)
	if err != nil {
		return nil, err
	}
	if d.State == Draft {
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: StateKey},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: Draft})
	}
	var y bytes.Buffer
	enc := yaml.NewEncoder(&y)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString("---\n" + y.String() + "---\n")
	if body, ok := m[BodyField].(map[string]any); ok {
		text, err := renderParts(body, 2)
		if err != nil {
			return nil, err
		}
		if text != "" {
			b.WriteString("\n" + text + "\n")
		}
	} else if ok := m[BodyField] != nil; ok {
		return nil, fmt.Errorf("the field %s must hold parts (lead, outline, sections)", BodyField)
	}
	return b.Bytes(), nil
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
	if text := strings.TrimSpace(body); text != "" {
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
	mark := strings.Repeat("#", level) + " "
	var lead, names []string
	byName := map[string][]string{}
	cur, fence := "", false
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && level <= 6 && strings.HasPrefix(l, mark) {
			cur = strings.TrimSpace(l[len(mark):])
			base, n := cur, 1
			for _, seen := byName[cur]; seen; _, seen = byName[cur] {
				n++
				cur = base + " (" + strconv.Itoa(n) + ")"
			}
			names = append(names, cur)
			byName[cur] = []string{}
			continue
		}
		if cur == "" {
			lead = append(lead, l)
		} else {
			byName[cur] = append(byName[cur], l)
		}
	}
	secs := map[string]any{}
	for _, n := range names {
		secs[n] = partsAt(byName[n], level+1)
	}
	return map[string]any{"lead": strings.TrimSpace(strings.Join(lead, "\n")), "outline": strings.Join(names, "\n"), "sections": secs}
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
	for _, k := range slices.Sorted(maps.Keys(secs)) {
		if !slices.Contains(names, k) {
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
