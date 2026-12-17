package plugin

import (
	"encoding/json"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/agent/statusbar"
	"se/internal/registry"
)

func input(t *testing.T) Input {
	t.Helper()
	reg, err := registry.Default()
	if err != nil {
		t.Fatal(err)
	}
	return Input{Tools: reg.Tools(), Version: "7.2.0", Install: "/h/.se",
		Agents: map[string][]byte{"se.md": []byte("---\nname: se\n---\nthe agent\n"), "se-prose-review.md": []byte("---\nname: se-prose-review\n---\nx\n")}}
}

// sessionWords gives the first words of the registry's session commands, sorted.
func sessionWords(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, tl := range input(t).Tools {
		if tl.In(registry.PlaceSession) {
			seen[strings.Fields(tl.Name)[0]] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// G1 (card, IF1.g): the plugin is generated from the registry, with the MCP entry and the agent files.
func TestThePluginIsGeneratedFromTheRegistry(t *testing.T) {
	in := input(t)
	out := Generate(in)
	var manifest struct {
		Name, Version, Description string
		MCPServers                 map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(out[".claude-plugin/plugin.json"], &manifest); err != nil {
		t.Fatalf("plugin.json: %v: %s", err, out[".claude-plugin/plugin.json"])
	}
	if manifest.Name != "se" || manifest.Version != "7.2.0" || manifest.Description == "" {
		t.Errorf("plugin.json: %+v", manifest)
	}
	if s := manifest.MCPServers["se"]; s.Command != "/h/.se/bin/se" || !slices.Equal(s.Args, []string{"mcp"}) {
		t.Errorf("MCP entry se: %+v; want /h/.se/bin/se mcp", s)
	}
	var skills []string
	for p := range out {
		if w, ok := strings.CutPrefix(p, "skills/"); ok {
			skills = append(skills, strings.TrimSuffix(w, "/SKILL.md"))
		}
	}
	slices.Sort(skills)
	if want := sessionWords(t); len(want) == 0 || !slices.Equal(skills, want) {
		t.Errorf("skills %v; want one per session word %v", skills, want)
	}
	for _, tl := range in.Tools {
		if tl.In(registry.PlaceSession) {
			w := strings.Fields(tl.Name)[0]
			if b := string(out["skills/"+w+"/SKILL.md"]); !strings.Contains(b, tl.Purpose) {
				t.Errorf("skill %s does not hold the purpose of %q: %s", w, tl.Name, b)
			}
		}
	}
	for name, b := range in.Agents {
		if got := out["agents/"+name]; string(got) != string(b) {
			t.Errorf("agents/%s: %q; want the release's file", name, got)
		}
	}
}

// G2: hooks.json holds exactly the rows of table H, each command under the installation.
func TestTheHookTable(t *testing.T) {
	out := Generate(input(t))
	var got struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct{ Type, Command string }
		} `json:"hooks"`
	}
	if err := json.Unmarshal(out["hooks/hooks.json"], &got); err != nil {
		t.Fatalf("hooks.json: %v", err)
	}
	const se, client, pre = "/h/.se/bin/se hook ", "/h/.se/bin/se-hook", "/h/.se/hooks/pre.sh"
	prompts := "Skill|CronCreate|ScheduleWakeup|SendMessage|RemoteTrigger|mcp__.*"
	want := map[string][]string{
		"SessionStart":        {"|" + se + "SessionStart", "|" + client},
		"UserPromptExpansion": {"|" + client},
		"UserPromptSubmit":    {"|" + client},
		"PreToolUse":          {"|" + pre, prompts + "|" + client},
		"PostToolUse":         {"|" + se + "PostToolUse"},
		"PreCompact":          {"|" + se + "PreCompact", "|" + client},
		"Stop":                {"|" + se + "Stop"},
		"SessionEnd":          {"|" + se + "SessionEnd", "|" + client},
	}
	if !slices.Equal(slices.Sorted(maps.Keys(got.Hooks)), slices.Sorted(maps.Keys(want))) {
		t.Fatalf("events %v; want %v", slices.Sorted(maps.Keys(got.Hooks)), slices.Sorted(maps.Keys(want)))
	}
	for ev, rows := range got.Hooks {
		var have []string
		for _, r := range rows {
			for _, h := range r.Hooks {
				if h.Type != "command" {
					t.Errorf("%s: type %q", ev, h.Type)
				}
				have = append(have, r.Matcher+"|"+h.Command)
			}
		}
		if !slices.Equal(have, want[ev]) {
			t.Errorf("%s: %q; want %q", ev, have, want[ev])
		}
	}
}

// G3: the plugin is generated whole: the same input gives the same bytes, and a changed purpose changes its skill
// and nothing else.
func TestEveryFileIsGenerated(t *testing.T) {
	in := input(t)
	a, b := Generate(in), Generate(in)
	if _, ok := a["skills/cfg/SKILL.md"]; !ok {
		t.Fatalf("no skills/cfg/SKILL.md among %d files", len(a))
	}
	if !maps.EqualFunc(a, b, func(x, y []byte) bool { return string(x) == string(y) }) {
		t.Fatal("two runs give different files")
	}
	i := slices.IndexFunc(in.Tools, func(tl registry.Tool) bool { return tl.Name == "cfg set" })
	if i < 0 {
		t.Fatal("no cfg set in the registry")
	}
	in.Tools = slices.Clone(in.Tools)
	in.Tools[i].Purpose = "a changed purpose"
	c := Generate(in)
	for p := range a {
		if changed := string(a[p]) != string(c[p]); changed != (p == "skills/cfg/SKILL.md") {
			t.Errorf("%s changed: %v", p, changed)
		}
	}
	if len(a) != len(c) {
		t.Errorf("%d files, then %d", len(a), len(c))
	}
}

// G4: the skill tells the agent which MCP tool to call, with the typed arguments.
func TestSkillBody(t *testing.T) {
	b := string(Generate(input(t))["skills/cfg/SKILL.md"])
	for _, want := range []string{"name: cfg\n", "se_cfg_get", "se_cfg_set", "$ARGUMENTS"} {
		if !strings.Contains(b, want) {
			t.Errorf("skills/cfg/SKILL.md has no %q:\n%s", want, b)
		}
	}
}

// G5 (AB5): the plugin carries the status band: the band's mod as its hooks module, its types, and the skill
// status that the band's dashboard names. The mod reads the feed that the hook client writes.
func TestThePluginCarriesTheBand(t *testing.T) {
	out := Generate(input(t))
	var hooks struct {
		Modules []string `json:"modules"`
	}
	if err := json.Unmarshal(out["hooks/hooks.json"], &hooks); err != nil || !slices.Equal(hooks.Modules, []string{"./register.tsx"}) {
		t.Errorf("hooks.json modules %v (%v); want [./register.tsx]", hooks.Modules, err)
	}
	var manifest struct{ Types string }
	if err := json.Unmarshal(out[".claude-plugin/plugin.json"], &manifest); err != nil || manifest.Types != "./types/index.d.ts" {
		t.Errorf("plugin.json types %q (%v); want ./types/index.d.ts", manifest.Types, err)
	}
	m := statusbar.Mod()
	for _, p := range []string{"hooks/register.tsx", "types/index.d.ts"} {
		want, err := fs.ReadFile(m, p)
		if err != nil || len(want) == 0 || string(out[p]) != string(want) {
			t.Errorf("%s: %d bytes; want the embedded mod's file (%v)", p, len(out[p]), err)
		}
	}
	if _, ok := out["skills/status/SKILL.md"]; !ok {
		t.Error("no skills/status/SKILL.md: the band's dashboard names /se:status")
	}
}
