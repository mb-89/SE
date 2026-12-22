package resolve_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/resolve"
)

// The tests of RG1.1: every tool once, from the manifests, with its purpose.

var places = []string{resolve.PlaceShell, resolve.PlaceSession, resolve.PlaceTool}

func defaultRegistry(t *testing.T) *resolve.Registry {
	t.Helper()
	r, err := resolve.Default()
	if err != nil {
		t.Fatalf("the built-in registry does not build: %v", err)
	}
	return r
}

// resolve finds the longest registered tool name that starts the words.
func resolveWords(r *resolve.Registry, words []string) (resolve.Tool, bool) {
	for n := len(words); n > 0; n-- {
		if tool, ok := r.Get(strings.Join(words[:n], " ")); ok {
			return tool, true
		}
	}
	return resolve.Tool{}, false
}

// R1, the card's test: each tool a story uses is registered once, in the place the story uses, with its purpose.
func TestStoryToolsAreRegisteredOnce(t *testing.T) {
	r := defaultRegistry(t)
	lines, _ := storyLines(t)
	for _, l := range lines {
		if l.place == resolve.PlaceShell && len(l.words) > 0 && (l.words[0] == "-h" || l.words[0] == "--help") {
			continue // se -h is the command line's own help (MF1.2)
		}
		tool, ok := resolveWords(r, l.words)
		if !ok {
			t.Errorf("%s: no registered tool", l)
			continue
		}
		n := 0
		for _, other := range r.Tools() {
			if other.Name == tool.Name {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: the tool %q is registered %d times, want 1", l, tool.Name, n)
		}
		if _, declared := tool.Places[l.place]; !declared { // a command that waits for its element is registered too
			t.Errorf("%s: the tool %q is not registered in the place %s", l, tool.Name, l.place)
		}
		if tool.Purpose == "" {
			t.Errorf("%s: the tool %q has no purpose", l, tool.Name)
		}
	}
}

// R2: each command of each manifest is one tool, found by its name, its agent tool name and its places.
func TestEveryCommandIsOneTool(t *testing.T) {
	r := defaultRegistry(t)
	ms, _ := builtinManifests(t)
	n := 0
	for _, m := range ms {
		for _, c := range m.Commands {
			n++
			tool, ok := r.Get(c.Name)
			if !ok {
				t.Errorf("the command %q of %s is not registered", c.Name, m.Element)
				continue
			}
			if tool.Element != m.Element || !reflect.DeepEqual(tool.Command, c) {
				t.Errorf("the tool %q is not the command of %s: %+v", c.Name, m.Element, tool)
			}
			agent := "se_" + strings.ReplaceAll(c.Name, " ", "_")
			if tool.AgentName() != agent {
				t.Errorf("the tool %q has the agent tool name %q, want %q", c.Name, tool.AgentName(), agent)
			}
			if back, ok := r.Agent(agent); !ok || back.Name != c.Name {
				t.Errorf("the agent tool %q does not give the tool %q back", agent, c.Name)
			}
			for _, p := range places {
				_, declared := c.Places[p]
				listed := slices.ContainsFunc(r.In(p), func(x resolve.Tool) bool { return x.Name == c.Name })
				offered := declared && c.WaitsFor == ""
				if tool.In(p) != offered || listed != offered {
					t.Errorf("the tool %q in the place %s: In %v, listed %v, want %v", c.Name, p, tool.In(p), listed, offered)
				}
			}
		}
	}
	if got := len(r.Tools()); got != n || n == 0 {
		t.Errorf("the registry has %d tools, the manifests %d commands", got, n)
	}
	if !slices.IsSortedFunc(r.Tools(), func(a, b resolve.Tool) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("the tools are not sorted by name")
	}
	if _, ok := r.Get("no such tool"); ok {
		t.Error("Get finds a tool that is not registered")
	}
}

// R3: a command in two manifests, a command with no purpose and a command with no place are refused.
func TestRegistryRefuses(t *testing.T) {
	cmd := func(name, purpose string, places map[string]string) resolve.Command {
		return resolve.Command{Name: name, Purpose: purpose, Places: places}
	}
	shell := map[string]string{resolve.PlaceShell: "runs it"}
	for _, c := range []struct {
		name string
		ms   []*resolve.Manifest
		want string
	}{
		{"twice", []*resolve.Manifest{
			{Element: "one", Commands: []resolve.Command{cmd("sample run", "run it", shell)}},
			{Element: "two", Commands: []resolve.Command{cmd("sample run", "run it", shell)}},
		}, `"sample run"`},
		{"no purpose", []*resolve.Manifest{
			{Element: "one", Commands: []resolve.Command{cmd("sample run", "", shell)}},
		}, "purpose"},
		{"no place", []*resolve.Manifest{
			{Element: "one", Commands: []resolve.Command{cmd("sample run", "run it", nil)}},
		}, "place"},
	} {
		_, err := resolve.New(c.ms)
		refusal(t, c.name, err, c.want)
	}
}

// R7: the hand steps the tools replace, as words with their tool.
func TestReplaced(t *testing.T) {
	r := defaultRegistry(t)
	got := r.Replaced()
	want := resolve.Replaced{Words: []string{"git", "push", "by", "the", "agent"}, Tool: "push"}
	if !slices.ContainsFunc(got, func(x resolve.Replaced) bool { return reflect.DeepEqual(x, want) }) {
		t.Errorf("Replaced gives %+v, want it to hold %+v", got, want)
	}
	n := 0
	for _, tool := range r.Tools() {
		n += len(tool.Replaces)
	}
	if len(got) != n {
		t.Errorf("Replaced gives %d hand steps, the tools declare %d", len(got), n)
	}
}
