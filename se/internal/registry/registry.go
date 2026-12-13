package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/msg"
)

// Tool is one registered tool (RG1.1): a command of a manifest, with the element that declares it. Its name is the
// words after `se`; it is the shell command `se <name>`, the session command `/se:<name>` and the agent tool
// AgentName, each only where it declares a place.
type Tool struct {
	Command
	Element string `json:"element"`
}

// AgentName gives the name of the agent tool: se_ and the words of the name joined by _ (cfg set gives se_cfg_set).
// A command word has no _, so the name maps back to one tool.
func (t Tool) AgentName() string { return "se_" + strings.ReplaceAll(t.Name, " ", "_") }

// In says whether the tool declares the place.
func (t Tool) In(place string) bool {
	_, ok := t.Places[place]
	return ok
}

// Registry holds every tool of the manifests once, sorted by name. RG1.2 generates the commands and RG1.3 the MCP
// tools from it.
type Registry struct {
	tools   []Tool
	byName  map[string]int
	byAgent map[string]int
}

// Replaced is one hand step a tool replaces, as its words, with the tool's name. The tools-first guard reads it.
type Replaced struct {
	Words []string
	Tool  string
}

const registered = "each command of the manifests is registered once, with a purpose and at least one place"

// New registers the commands of the manifests. It refuses a command declared twice, a command with no purpose and a
// command with no place.
func New(ms []*Manifest) (*Registry, error) {
	r := &Registry{byName: map[string]int{}, byAgent: map[string]int{}}
	owner := map[string]string{}
	var errs []error
	for _, m := range ms {
		for _, c := range m.Commands {
			where := fmt.Sprintf("the command %q of the element %s", c.Name, m.Element)
			switch first, twice := owner[c.Name]; {
			case twice:
				errs = append(errs, &msg.Refusal{Cause: where + " is declared by the element " + first + " too",
					Expectation: registered, Remedy: fmt.Sprintf("keep the command %q in one manifest", c.Name)})
				continue
			case strings.TrimSpace(c.Purpose) == "":
				errs = append(errs, &msg.Refusal{Cause: where + " has no purpose", Expectation: registered,
					Remedy: "write the command's purpose in its manifest (C5)"})
			case len(c.Places) == 0:
				errs = append(errs, &msg.Refusal{Cause: where + " declares no place", Expectation: registered,
					Remedy: "declare what the command does in the shell, the session or the agent's tool"})
			}
			owner[c.Name] = m.Element
			r.tools = append(r.tools, Tool{Command: c, Element: m.Element})
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	slices.SortFunc(r.tools, func(a, b Tool) int { return strings.Compare(a.Name, b.Name) })
	for i, t := range r.tools {
		r.byName[t.Name] = i
		r.byAgent[t.AgentName()] = i
	}
	return r, nil
}

// FromItems registers the commands of the value registry/manifests, as the shell and the agent read it from the
// hub. It gives the same registry as New of the manifests.
func FromItems(items []*msg.Item) (*Registry, error) {
	var ms []*Manifest
	for _, it := range items {
		b, err := json.Marshal(it.Fields)
		var m Manifest
		if err == nil {
			err = json.Unmarshal(b, &m)
		}
		if err != nil {
			return nil, &msg.Refusal{Cause: it.Path + ": the item's fields are no manifest: " + err.Error(),
				Expectation: "an item of registry/manifests with the fields of " + Template,
				Remedy:      "check the writer of registry/manifests"}
		}
		ms = append(ms, &m)
	}
	return New(ms)
}

// Default gives the registry of the manifests built into SE.
func Default() (*Registry, error) {
	ms, err := Load(Builtin())
	if err != nil {
		return nil, err
	}
	return New(ms)
}

// Tools gives every tool, sorted by name.
func (r *Registry) Tools() []Tool { return slices.Clone(r.tools) }

// Get gives the tool with the name (the words after se).
func (r *Registry) Get(name string) (Tool, bool) { return r.at(r.byName, name) }

// Agent gives the tool with the agent tool name (se_cfg_set).
func (r *Registry) Agent(name string) (Tool, bool) { return r.at(r.byAgent, name) }

func (r *Registry) at(index map[string]int, key string) (Tool, bool) {
	i, ok := index[key]
	if !ok {
		return Tool{}, false
	}
	return r.tools[i], true
}

// In gives the tools that declare the place, sorted by name.
func (r *Registry) In(place string) []Tool {
	return slices.DeleteFunc(r.Tools(), func(t Tool) bool { return !t.In(place) })
}

// Replaced gives each hand step a tool replaces, as its words, with the tool (the old E4.replaced call).
func (r *Registry) Replaced() []Replaced {
	var out []Replaced
	for _, t := range r.tools {
		for _, s := range t.Replaces {
			if w := strings.Fields(s); len(w) > 0 {
				out = append(out, Replaced{Words: w, Tool: t.Name})
			}
		}
	}
	return out
}

// ReservedFor says whether the request's args make the tool's command a reserved act (F64, RG1.6): one of its
// reserved conditions is met. A condition is met when each input it names has its value, or starts with its prefix
// (a value that ends in *).
func (t Tool) ReservedFor(args map[string]any) bool {
	return slices.ContainsFunc(t.Reserved, func(cond map[string]string) bool {
		for in, want := range cond {
			v, ok := args[strings.ReplaceAll(in, "-", "_")]
			got := fmt.Sprint(v)
			switch {
			case !ok:
				return false
			case strings.HasSuffix(want, "*") && strings.HasPrefix(got, strings.TrimSuffix(want, "*")):
			case got != want:
				return false
			}
		}
		return len(cond) > 0
	})
}
