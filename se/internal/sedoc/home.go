package sedoc

// The Markdown home of a document (SET1.1, D8): front matter `se: {template, id, state}`, a heading with the title,
// and one fenced block ```se:<template>``` with the instance as YAML, in the template's field order. The writer is
// canonical: one document gives one byte sequence, so home to instance to home is exact.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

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
	var y bytes.Buffer
	enc := yaml.NewEncoder(&y)
	enc.SetIndent(2)
	if err := enc.Encode(node); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "---\nse:\n  template: %s\n  id: %s\n  state: %s\n---\n\n", d.Template, d.ID, d.State)
	if m, ok := d.Instance.(map[string]any); ok {
		if title, ok := m["title"].(string); ok && title != "" {
			fmt.Fprintf(&b, "# %s\n\n", strings.Join(strings.Fields(title), " "))
		}
	}
	fmt.Fprintf(&b, "```se:%s\n%s```\n", t.Name, y.String())
	return b.Bytes(), nil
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
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return Doc{}, fmt.Errorf("the home has no front matter: it starts with ---")
	}
	fm, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return Doc{}, fmt.Errorf("the front matter of the home does not end with ---")
	}
	if !strings.Contains(fm, "\nse:") && !strings.HasPrefix(fm, "se:") {
		return readFrontMatter(fm, body)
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
	fence := "```se:" + TemplateName(head.SE.Template) + "\n"
	_, after, ok := strings.Cut(body, fence)
	if !ok {
		return Doc{}, fmt.Errorf("the home has no block %s", strings.TrimSpace(fence))
	}
	data, _, ok := strings.Cut(after, "```")
	if !ok {
		return Doc{}, fmt.Errorf("the block %s does not end with ```", strings.TrimSpace(fence))
	}
	var v any
	if err := yaml.Unmarshal([]byte(data), &v); err != nil {
		return Doc{}, fmt.Errorf("the block %s: %w", strings.TrimSpace(fence), err)
	}
	inst, err := decode(mustJSON(v))
	if err != nil {
		return Doc{}, fmt.Errorf("the block %s holds no JSON value: %w", strings.TrimSpace(fence), err)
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
