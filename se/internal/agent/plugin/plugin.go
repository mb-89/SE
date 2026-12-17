// Package plugin generates SE's Claude Code plugin from the registry (AB1.1, DEC-3a): the hooks, the MCP entry
// `se mcp` beside the harness's own tools (DEC-3d), one skill per session command word, the agent files and the
// status band's mod (AB5). Nothing in the plugin is written by hand; the mod is SE's embedded source.
package plugin

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"se/internal/agent/statusbar"
	"se/internal/registry"
)

// Name is the plugin's name: Claude Code shows the skills as /se:<word>, the agent as se:se and the MCP server as
// plugin:se:se.
const Name = "se"

// Input is what the plugin is generated from.
type Input struct {
	Tools   []registry.Tool   // the registry's tools
	Version string            // SE's version
	Install string            // SE's installed folder
	Agents  map[string][]byte // the release's agent files, by file name
}

// Hook is one row of the hook table: on Event, for the tools that Matcher names ("" for all), Claude Code runs
// Command.
type Hook struct{ Event, Matcher, Command string }

// prompts are the tools that send a prompt: AB6's sender check runs on them (SP7 finding 1). Every tool goes to
// se-hook once a guard/check responder runs (PS3).
const prompts = "Skill|CronCreate|ScheduleWakeup|SendMessage|RemoteTrigger|mcp__.*"

// Hooks gives the hook table H of AB1.1. se-hook (AB1.2) takes the duties that a built package moved to it; the
// old `se hook` keeps the others until their packages move them.
func Hooks(install string) []Hook {
	old := func(ev string) string { return install + "/bin/se hook " + ev }
	client := install + "/bin/se-hook"
	return []Hook{
		{"SessionStart", "", old("SessionStart")},
		{"SessionStart", "", client},
		{"UserPromptExpansion", "", client},
		{"UserPromptSubmit", "", client},
		{"PreToolUse", "", install + "/hooks/pre.sh"},
		{"PreToolUse", prompts, client},
		{"PostToolUse", "", old("PostToolUse")},
		{"PreCompact", "", old("PreCompact")},
		{"PreCompact", "", client},
		{"Stop", "", old("Stop")},
		{"SessionEnd", "", old("SessionEnd")},
		{"SessionEnd", "", client},
	}
}

// Generate gives the plugin's files: path in the plugin folder to bytes. The same input gives the same bytes.
func Generate(in Input) map[string][]byte {
	out := map[string][]byte{
		".claude-plugin/plugin.json": jsonFile(map[string]any{
			"name":        Name,
			"version":     in.Version,
			"description": "SE, a systematic engineering agent: its hooks, its MCP tools, its /se: commands and its agents",
			"mcpServers":  map[string]any{"se": map[string]any{"command": in.Install + "/bin/se", "args": []string{"mcp"}}},
			"types":       "./types/index.d.ts",
		}),
		"hooks/hooks.json": hooksFile(Hooks(in.Install)),
	}
	// The status band (AB5): its mod is the plugin's hooks module, named in hooks.json.
	_ = fs.WalkDir(statusbar.Mod(), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out[p], _ = fs.ReadFile(statusbar.Mod(), p)
		}
		return nil
	})
	for name, b := range in.Agents {
		out["agents/"+name] = b
	}
	words := map[string][]registry.Tool{}
	for _, t := range in.Tools {
		if t.In(registry.PlaceSession) {
			w := strings.Fields(t.Name)[0]
			words[w] = append(words[w], t)
		}
	}
	for w, ts := range words {
		out["skills/"+w+"/SKILL.md"] = skill(w, ts)
	}
	return out
}

// hooksFile gives hooks.json: per event, one entry per row, in the table's order, and the band's mod as the
// hooks module.
func hooksFile(table []Hook) []byte {
	type command struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	}
	type entry struct {
		Matcher string    `json:"matcher,omitempty"`
		Hooks   []command `json:"hooks"`
	}
	events := map[string][]entry{}
	for _, h := range table {
		events[h.Event] = append(events[h.Event], entry{h.Matcher, []command{{"command", h.Command}}})
	}
	return jsonFile(map[string]any{"hooks": events, "modules": []string{"./register.tsx"}})
}

// skill gives the SKILL.md of the session command word w: its commands' purposes, the MCP tool of each and what the
// agent does in a session. A line the person types is caught by the hook before the model (AB6); the agent's own
// call of the skill reads this body.
func skill(w string, ts []registry.Tool) []byte {
	slices.SortFunc(ts, func(a, b registry.Tool) int { return strings.Compare(a.Name, b.Name) })
	var purposes []string
	var b strings.Builder
	for _, t := range ts {
		purposes = append(purposes, t.Purpose)
	}
	fmt.Fprintf(&b, "---\nname: %s\ndescription: %s\n---\n", w, yamlText("SE: "+strings.Join(purposes, "; ")))
	fmt.Fprintf(&b, "The arguments: $ARGUMENTS\n\n")
	for _, t := range ts {
		fmt.Fprintf(&b, "- `/se:%s`: %s.", t.Name, t.Purpose)
		if t.In(registry.PlaceTool) {
			fmt.Fprintf(&b, " Call the MCP tool `%s` with the arguments.", t.AgentName())
		} else {
			fmt.Fprintf(&b, " Run `se %s` with the arguments in the shell.", t.Name)
		}
		fmt.Fprintf(&b, " Then: %s.\n", t.Places[registry.PlaceSession])
	}
	return []byte(b.String())
}

// yamlText gives s as a YAML string that is safe in front matter.
func yamlText(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func jsonFile(v any) []byte {
	b, _ := json.MarshalIndent(v, "", "  ")
	return append(b, '\n')
}
