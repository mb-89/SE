// Package offers gives what SE offers in each place, for the tests that ask all of it: the commands of the shell, the tools of
// the agent, and the skills.
package offers

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"se/internal/resolve"
)

// Offer is one thing that SE offers: a command of the shell, a tool of the agent, or a skill (/se:<name>).
type Offer struct {
	Name string // as the one who calls it writes it
	Tool resolve.Tool
	Args map[string]any // a value for each input that must be given
}

// Words are the words of the offer's command line after se.
func (o Offer) Words() []string {
	out := strings.Fields(o.Tool.Name)
	for _, in := range o.Tool.Inputs {
		if v, ok := o.Args[in.Name]; ok {
			if !in.Positional {
				out = append(out, "--"+in.Name)
			}
			out = append(out, fmt.Sprint(v))
		}
	}
	return out
}

// Of gives what the manifests offer in the place, each with a value for the inputs it must get. The values need
// not be right: a refusal is an answer.
func Of(t testing.TB, place string) []Offer {
	t.Helper()
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	var out []Offer
	for _, tool := range reg.In(place) {
		o := Offer{Name: map[string]string{resolve.PlaceShell: "se " + tool.Name, resolve.PlaceTool: tool.AgentName(),
			resolve.PlaceSession: "/se:" + tool.Name}[place], Tool: tool, Args: map[string]any{}}
		for _, in := range tool.Inputs {
			switch {
			case !in.Required && in.Name != "name": // se new with a name leaves the project as it is
			case len(in.Values) > 0:
				o.Args[in.Name] = in.Values[0]
			default:
				o.Args[in.Name] = map[string]string{"prefix": "RSK", "key": "workers.cap", "value": "3"}[in.Name]
				if o.Args[in.Name] == "" {
					o.Args[in.Name] = "demo"
				}
			}
		}
		out = append(out, o)
	}
	return out
}

// Calls gives the lines of an agent that calls each tool.
func Calls(t testing.TB, os []Offer) string {
	t.Helper()
	var b strings.Builder
	for i, o := range os {
		line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": i, "method": "tools/call",
			"params": map[string]any{"name": o.Name, "arguments": o.Args}})
		if err != nil {
			t.Fatal(err)
		}
		b.Write(append(line, '\n'))
	}
	return b.String()
}

// DeadEnd is what an offer answers that nothing answers.
func DeadEnd() *regexp.Regexp {
	return regexp.MustCompile(`not built|not implemented|no responder answers|no answer of the hub`)
}

// ViaAgent checks that the skill of a command that needs the agent sends the agent to something offered.
func ViaAgent(t testing.TB, o Offer) {
	t.Helper()
	if !o.Tool.In(resolve.PlaceTool) && !o.Tool.In(resolve.PlaceShell) {
		t.Errorf("%s: the skill names no tool and no shell command that the agent can run", o.Name)
	}
}
