package registry_test

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/registry"
)

// The tests of RG1.1: every tool once, from the manifests, with its purpose; every old tool listed.

const handover = "../../../HANDOVER.md"

// oldManifests are the 22 manifests of the old TOML registry (se/internal/app/registry/*.toml), which RG1.2 deleted
// when the commands came from the manifests.
func oldManifests() []string {
	return []string{"bench", "change", "check", "checkpoint", "config", "correct", "decide", "explain", "findings",
		"house-rules", "mcp", "mode", "new", "push", "raid", "retro", "showcase", "state", "step", "test", "trace",
		"version"}
}

var places = []string{registry.PlaceShell, registry.PlaceSession, registry.PlaceTool}

func defaultRegistry(t *testing.T) *registry.Registry {
	t.Helper()
	r, err := registry.Default()
	if err != nil {
		t.Fatalf("the built-in registry does not build: %v", err)
	}
	return r
}

// resolve finds the longest registered tool name that starts the words.
func resolve(r *registry.Registry, words []string) (registry.Tool, bool) {
	for n := len(words); n > 0; n-- {
		if tool, ok := r.Get(strings.Join(words[:n], " ")); ok {
			return tool, true
		}
	}
	return registry.Tool{}, false
}

// R1, the card's test: each tool a story uses is registered once, in the place the story uses, with its purpose.
func TestStoryToolsAreRegisteredOnce(t *testing.T) {
	r := defaultRegistry(t)
	lines, _ := storyLines(t)
	for _, l := range lines {
		if l.place == registry.PlaceShell && len(l.words) > 0 && (l.words[0] == "-h" || l.words[0] == "--help") {
			continue // se -h is the command line's own help (MF1.2)
		}
		tool, ok := resolve(r, l.words)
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
		if !tool.In(l.place) {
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
				listed := slices.ContainsFunc(r.In(p), func(x registry.Tool) bool { return x.Name == c.Name })
				if tool.In(p) != declared || listed != declared {
					t.Errorf("the tool %q in the place %s: In %v, listed %v, want %v", c.Name, p, tool.In(p), listed, declared)
				}
			}
		}
	}
	if got := len(r.Tools()); got != n || n == 0 {
		t.Errorf("the registry has %d tools, the manifests %d commands", got, n)
	}
	if !slices.IsSortedFunc(r.Tools(), func(a, b registry.Tool) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("the tools are not sorted by name")
	}
	if _, ok := r.Get("no such tool"); ok {
		t.Error("Get finds a tool that is not registered")
	}
}

// R3: a command in two manifests, a command with no purpose and a command with no place are refused.
func TestRegistryRefuses(t *testing.T) {
	cmd := func(name, purpose string, places map[string]string) registry.Command {
		return registry.Command{Name: name, Purpose: purpose, Places: places}
	}
	shell := map[string]string{registry.PlaceShell: "runs it"}
	for _, c := range []struct {
		name string
		ms   []*registry.Manifest
		want string
	}{
		{"twice", []*registry.Manifest{
			{Element: "one", Commands: []registry.Command{cmd("sample run", "run it", shell)}},
			{Element: "two", Commands: []registry.Command{cmd("sample run", "run it", shell)}},
		}, `"sample run"`},
		{"no purpose", []*registry.Manifest{
			{Element: "one", Commands: []registry.Command{cmd("sample run", "", shell)}},
		}, "purpose"},
		{"no place", []*registry.Manifest{
			{Element: "one", Commands: []registry.Command{cmd("sample run", "run it", nil)}},
		}, "place"},
	} {
		_, err := registry.New(c.ms)
		refusal(t, c.name, err, c.want)
	}
}

// R4: the value registry/manifests gives the same registry as the manifests.
func TestItemsGiveTheSameRegistry(t *testing.T) {
	fsys, root := registry.Builtin()
	items, err := registry.Value(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := registry.FromItems(items)
	if err != nil {
		t.Fatalf("FromItems: %v", err)
	}
	want := defaultRegistry(t)
	if !reflect.DeepEqual(got.Tools(), want.Tools()) {
		t.Errorf("FromItems gives\n%+v\nwant\n%+v", got.Tools(), want.Tools())
	}
}

// handoverScripts gives the scripts that HANDOVER.md "Scripts: port or drop" names, but the branch of prior art.
func handoverScripts(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(handover)
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(b), "\n## Scripts: port or drop\n")
	if !ok {
		t.Fatal("HANDOVER.md has no section Scripts: port or drop")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	tick := regexp.MustCompile("`([^`]+)`")
	var out []string
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 3 || strings.HasPrefix(strings.TrimSpace(cells[1]), "Branch") {
			continue
		}
		for _, m := range tick.FindAllStringSubmatch(cells[1], -1) {
			if strings.Contains(m[1], ".") || m[1] == "RUNME" { // `ch4` to `ch8` name folders, not scripts
				out = append(out, m[1])
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("HANDOVER.md names no script")
	}
	return out
}

// R5, the card's test: each old tool is listed once; a ported one names registered tools; a kept or dropped one
// has a reason and is no registered tool.
func TestOldToolsAreListed(t *testing.T) {
	r := defaultRegistry(t)
	old, err := registry.OldTools()
	if err != nil {
		t.Fatalf("the old tools do not load: %v", err)
	}
	want := map[string]string{} // name -> from
	for _, n := range oldManifests() {
		want[n] = "se1 registry"
	}
	for _, s := range handoverScripts(t) {
		want[s] = "script"
	}
	seen := map[string]int{}
	for _, o := range old {
		seen[o.Name]++
		if from, ok := want[o.Name]; !ok || from != o.From {
			t.Errorf("the old tool %q (%s) is not an old tool of that source", o.Name, o.From)
		}
		switch o.Fate {
		case "ported":
			for _, a := range o.As {
				if _, ok := r.Get(a); !ok {
					t.Errorf("the old tool %q is ported as %q, and no such tool is registered", o.Name, a)
				}
			}
		default:
			if o.From == "se1 registry" {
				if _, ok := r.Get(o.Name); ok {
					t.Errorf("the old tool %q is %s, and a tool of that name is registered", o.Name, o.Fate)
				}
			}
		}
	}
	for name := range want {
		if seen[name] != 1 {
			t.Errorf("the old tool %q is listed %d times, want 1", name, seen[name])
		}
	}
}

// R6: the list of old tools is read strictly.
func TestOldToolsAreReadStrictly(t *testing.T) {
	const good = "template: old-tools/1\ntools:\n  - name: trace\n    from: se1 registry\n    fate: dropped\n    reason: no story uses it\n"
	if _, err := registry.ParseOldTools([]byte(good)); err != nil {
		t.Fatalf("a good list is refused: %v", err)
	}
	for _, c := range []struct{ name, text, want string }{
		{"unknown field", good + "    owner: checks\n", "owner"},
		{"unknown fate", strings.Replace(good, "dropped", "lost", 1), "lost"},
		{"ported without as", strings.Replace(good, "dropped", "ported", 1), "as"},
		{"no reason", strings.Replace(good, "    reason: no story uses it\n", "", 1), "reason"},
		{"unknown source", strings.Replace(good, "se1 registry", "elsewhere", 1), "elsewhere"},
		{"wrong template", strings.Replace(good, "old-tools/1", "old-tools/2", 1), "old-tools/2"},
	} {
		_, err := registry.ParseOldTools([]byte(c.text))
		refusal(t, c.name, err, c.want)
	}
}

// R7: the hand steps the tools replace, as words with their tool.
func TestReplaced(t *testing.T) {
	r := defaultRegistry(t)
	got := r.Replaced()
	want := registry.Replaced{Words: []string{"git", "push", "by", "the", "agent"}, Tool: "push"}
	if !slices.ContainsFunc(got, func(x registry.Replaced) bool { return reflect.DeepEqual(x, want) }) {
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
