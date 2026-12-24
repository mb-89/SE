package sedoc

// The Markdown home of a document (SET1.1, D8): front matter `se: {template, id, state}`, a heading with the title,
// and one fenced block ```se:<template>``` with the instance as YAML, in the template's field order. The writer is
// canonical: one document gives one byte sequence, so home to instance to home is exact.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
	"se/internal/work/state"
)

// Doc is one document: its template reference, its ID, its state and its instance.
type Doc struct {
	Template string `json:"template"` // se-std/<name>@<version>
	ID       string `json:"id"`
	State    string `json:"state"`
	Instance any    `json:"instance"`

	note string // what the answer says beside its text (Service.keep)
}

// Hash gives the hash of an instance: of its canonical JSON (keys sorted), as 16 hex digits.
func Hash(inst any) string {
	b, _ := json.Marshal(inst)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

// TemplateName gives the template name of a reference: se-std/pugh@1.0.0 gives pugh.
func TemplateName(ref string) string {
	_, name, _ := splitRef(ref)
	return name
}

// Home writes the document d of the template t as its Markdown home.
func (t *Template) Home(d Doc) ([]byte, error) {
	if t.HomeForm == HomeFrontMatter {
		return t.frontMatterHome(d)
	}
	node, err := t.node(d.Instance, nil, d.Instance)
	if err != nil {
		return nil, err
	}
	y, err := keep.Text(node)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "---\nse:\n  template: %s\n  id: %s\n  state: %s\n---\n\n", d.Template, d.ID, d.State)
	if h := heading(d.Instance); h != "" {
		b.WriteString(h + "\n\n")
	}
	fmt.Fprintf(&b, "```se:%s\n%s```\n", t.Name, y)
	return b.Bytes(), nil
}

// heading gives the heading that SE writes above the fields: the title of the document, or "".
func heading(inst any) string {
	m, _ := inst.(map[string]any)
	title, _ := m["title"].(string)
	if title = strings.Join(strings.Fields(title), " "); title == "" {
		return ""
	}
	return "# " + title
}

// Over writes the document d over its home old, in which was stands: only what differs between the two changes. What a
// person wrote around the fields, in the front matter, before and behind the block and as a comment in it, stays byte for
// byte. Where that cannot be, it gives a keep.Lost, which names the lines.
func (t *Template) Over(old []byte, was, d Doc) ([]byte, error) {
	f, ok := keep.Cut(old)
	if !ok {
		return nil, fmt.Errorf("the home has no front matter")
	}
	if t.HomeForm == HomeFrontMatter {
		return t.overFrontMatter(f, was, d)
	}
	var head yaml.Node
	if err := yaml.Unmarshal([]byte(f.Head), &head); err != nil {
		return nil, err
	}
	se := mapValue(head.Content[0], "se")
	if se == nil || se.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("the front matter holds no se: with the template, the id and the state, as a document of %s has it", t.Name)
	}
	for _, kv := range [][3]string{{"template", was.Template, d.Template}, {"id", was.ID, d.ID}, {"state", was.State, d.State}} {
		if kv[1] == kv[2] {
			continue
		}
		n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[2]}
		if v := mapValue(se, kv[0]); v != nil {
			*v = *n
		} else {
			se.Content = append(se.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[0]}, n)
		}
	}
	h, err := keep.YAML([]byte(f.Head), &head)
	if err != nil {
		return nil, err
	}
	b, err := cutBlock(f.Body, TemplateName(was.Template))
	if err != nil {
		return nil, err
	}
	above := f.Open + f.Head + f.Close
	if len(b.at) > 1 { // an example or an older version beside the data: SE does not guess
		return nil, below(twice("the document holds more than one block of its data", strings.Split(f.Body, "\n"), b.at), above)
	}
	text, err := retitle(b.before, heading(was.Instance), heading(d.Instance), keep.EOL(string(old)))
	if err != nil {
		return nil, below(err, above)
	}
	node, err := t.node(d.Instance, nil, d.Instance)
	if err != nil {
		return nil, err
	}
	data, err := keep.YAML([]byte(b.data), node)
	if err != nil {
		return nil, below(err, above+b.before+b.fence)
	}
	f.Head = string(h)
	f.Body = text + b.fence + string(data) + b.behind
	return f.Bytes(), nil
}

// below counts the lines that an error of keep names from the top of the file: before is what stands above them.
func below(err error, before string) error {
	var l keep.Lost
	if errors.As(err, &l) {
		return l.Below(strings.Count(before, "\n"))
	}
	return err
}

// retitle puts the new heading in the place of the one SE wrote: that with those words, outside a block of code. A heading that a
// person wrote stays as it is; where two have the words, SE does not guess.
func retitle(text, was, now, eol string) (string, error) {
	if was == now {
		return text, nil
	}
	if was == "" {
		return text + now + eol + eol, nil
	}
	lines, at := strings.SplitAfter(text, "\n"), []int{}
	var fence keep.Fence
	for i, l := range lines {
		if !fence.In(l) && strings.HasPrefix(l, "#") && strings.Join(strings.Fields(l), " ") == was {
			at = append(at, i)
		}
	}
	if len(at) > 1 {
		return "", twice("the document holds its title in more than one heading", lines, at)
	}
	for _, i := range at {
		lines[i] = now + lines[i][len(strings.TrimRight(lines[i], "\r\n")):]
		if now == "" {
			lines[i] = ""
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
				lines[i+1] = ""
			}
		}
	}
	return strings.Join(lines, ""), nil
}

// twice refuses a change that two lines could take.
func twice(cause string, lines []string, at []int) error {
	l := keep.Lost{Cause: cause}
	for _, i := range at {
		l.Lines = append(l.Lines, keep.Line{N: i + 1, Text: strings.TrimSpace(lines[i])})
	}
	return l
}

// block is the body of a fenced home, cut at its block. The parts together are the body. at are the lines where a block of the name begins.
type block struct {
	before, fence, data, behind string
	at                          []int
}

// cutBlock cuts the body of a home at the first block of the template name. The block ends at the first line of ``` that is
// not indented deeper than its fence: in a field, a line of ``` always is.
func cutBlock(body, name string) (block, error) {
	fence := "```se:" + name
	lines := strings.SplitAfter(body, "\n")
	opens := func(l string) bool { return strings.TrimSpace(l) == fence }
	i := slices.IndexFunc(lines, opens)
	if i < 0 {
		return block{}, fmt.Errorf("the home has no block %s", fence)
	}
	in := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
	for j := i + 1; j < len(lines); j++ {
		if e := lines[j]; strings.HasPrefix(strings.TrimLeft(e, " "), "```") && len(e)-len(strings.TrimLeft(e, " ")) <= in {
			at := []int{i}
			for k, l := range lines[j:] {
				if opens(l) {
					at = append(at, j+k)
				}
			}
			return block{strings.Join(lines[:i], ""), lines[i], strings.Join(lines[i+1:j], ""), strings.Join(lines[j:], ""), at}, nil
		}
	}
	return block{}, fmt.Errorf("the block %s does not end with ```", fence)
}

// node gives v at the path p as a YAML node, the keys of a map in the template's order.
func (t *Template) node(v any, p []any, inst any) (*yaml.Node, error) {
	switch x := v.(type) {
	case map[string]any:
		n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for _, k := range t.order(slices.Sorted(maps.Keys(x)), p, inst) {
			c, err := t.node(x[k], append(slices.Clone(p), any(k)), inst)
			if err != nil {
				return nil, err
			}
			n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, c)
		}
		return n, nil
	case []any:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for i, e := range x {
			c, err := t.node(e, append(slices.Clone(p), any(i)), inst)
			if err != nil {
				return nil, err
			}
			n.Content = append(n.Content, c)
		}
		return n, nil
	case string:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: x}, nil
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(int64(x), 10)}, nil
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: strconv.FormatFloat(x, 'g', -1, 64)}, nil
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(x)}, nil
	case nil:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}, nil
	}
	return nil, fmt.Errorf("a value of type %T cannot be in a document", v)
}

// ReadHome reads a Markdown home: its front matter and its one fenced block. It does not check the instance.
func ReadHome(b []byte) (Doc, error) {
	f, ok := keep.Cut(b)
	if !ok && !strings.HasPrefix(keep.LF(string(b)), "---\n") {
		return Doc{}, fmt.Errorf("the home has no front matter: it starts with ---")
	}
	if !ok {
		return Doc{}, fmt.Errorf("the front matter of the home does not end with ---")
	}
	fm := keep.LF(f.Head)
	if !strings.Contains(fm, "\nse:") && !strings.HasPrefix(fm, "se:") {
		return readFrontMatter(fm, keep.LF(f.Body))
	}
	var head struct {
		SE struct {
			Template string `yaml:"template"`
			ID       string `yaml:"id"`
			State    string `yaml:"state"`
		} `yaml:"se"`
	}
	if err := yaml.Unmarshal([]byte(fm), &head); err != nil {
		return Doc{}, fmt.Errorf("the front matter of the home: %w", err)
	}
	if head.SE.Template == "" {
		return Doc{}, fmt.Errorf("the front matter names no se.template")
	}
	bl, err := cutBlock(keep.LF(f.Body), TemplateName(head.SE.Template))
	if err != nil {
		return Doc{}, err
	}
	fence, data := strings.TrimSpace(bl.fence), bl.data
	var v any
	if err := yaml.Unmarshal([]byte(data), &v); err != nil {
		return Doc{}, fmt.Errorf("the block %s: %w", fence, err)
	}
	inst, err := decode(mustJSON(v))
	if err != nil {
		return Doc{}, fmt.Errorf("the block %s holds no JSON value: %w", fence, err)
	}
	return Doc{Template: head.SE.Template, ID: head.SE.ID, State: head.SE.State, Instance: inst}, nil
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(jsonable(v))
	if err != nil {
		return []byte("null")
	}
	return b
}

// jsonable turns what YAML decodes (maps with any keys) into what JSON can hold.
func jsonable(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = jsonable(e)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[fmt.Sprint(k)] = jsonable(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = jsonable(e)
		}
		return out
	}
	return v
}

// HistoryPath gives the history file of the home at p: <home without .md>.history.jsonl (D11).
func HistoryPath(p string) string { return strings.TrimSuffix(p, ".md") + state.HistorySuffix }

// Snapshot is one line of a document's history (D11).
type Snapshot struct {
	Hash     string `json:"hash"`
	Parent   string `json:"parent"`
	Template string `json:"template"`
	ID       string `json:"id"`
	State    string `json:"state"`
	Actor    string `json:"actor"`
	Cause    string `json:"cause"` // create, patch or edit
	At       string `json:"at"`
	Instance any    `json:"instance"`
}
