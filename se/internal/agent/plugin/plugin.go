// Package plugin generates SE's Claude Code plugin from the registry (AB1.1, DEC-3a): the hooks, the MCP entry
// `se mcp` beside the harness's own tools (DEC-3d), one skill per session command word, the agent files and the
// status band's mod (AB5). Nothing in the plugin is written by hand; the mod is SE's embedded source.
package plugin

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/agent/statusbar"
	"se/internal/errid"
	"se/internal/io/localdoor"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/resolve"
)

// Name is the plugin's name: Claude Code shows the skills as /se:<word>, the agent as se:se and the MCP server as
// plugin:se:se.
const Name = "se"

// Input is what the plugin is generated from.
type Input struct {
	Tools   []resolve.Tool    // the registry's tools
	Version string            // SE's version
	Install string            // SE's installed folder
	Updates string            // the file with what RUNME would take now (install.UpdatesFile)
	Folders string            // the file with the feed of each folder above projects (statusbar.FoldersFile)
	Agents  map[string][]byte // the modules' agent files, by file name (MOD1.7)
	Door    Door              // the local door the HTTP hooks post to (AB1.5)
	Hooks   []resolve.Hook    // the rows of the hook table: the modules' hooks: (MOD1.7)
	Exe     string            // the suffix of an installed program's file: .exe on Windows, else "" (CI1.2)
}

// Door is the port and token of SE's local door (localdoor.Config, H3).
type Door struct {
	Port  int
	Token string
}

// Hook is one row of the hook table: on Event, for the tools that Matcher names ("" for all), Claude Code runs
// Command, or with HTTP posts the event to the local door (AB1.5).
type Hook struct {
	Event, Matcher, Command string
	HTTP                    bool
}

// Hooks gives the hook table H (AB1.1, AB1.5) from the rows of the modules' hooks: (MOD1.7), with {install} the
// installation folder. An installed program {install}/bin/<name> gets the suffix exe (CI1.2). A row with door posts
// its event to the local door as an HTTP hook.
func Hooks(rows []resolve.Hook, install, exe string) []Hook {
	out := make([]Hook, 0, len(rows))
	for _, r := range rows {
		c := installed().ReplaceAllString(r.Command, "${1}"+exe)
		out = append(out, Hook{Event: r.Event, Matcher: r.Matcher, HTTP: r.Door,
			Command: strings.ReplaceAll(c, "{install}", install)})
	}
	return out
}

// installed finds an installed program in a hook command: {install}/bin/<name>.
func installed() *regexp.Regexp { return regexp.MustCompile(`(\{install\}/bin/[A-Za-z0-9-]+)`) }

// Generate gives the plugin's files: path in the plugin folder to bytes. The same input gives the same bytes. A
// hook entry that fails the check gives the error and no files (H13).
func Generate(in Input) (map[string][]byte, error) {
	hooks, err := HooksFile(Hooks(in.Hooks, in.Install, in.Exe), in.Door)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{
		".claude-plugin/plugin.json": jsonFile(map[string]any{
			"name":        Name,
			"version":     in.Version,
			"description": "SE, a systematic engineering agent: its hooks, its MCP tools, its /se: commands and its agents",
			"mcpServers":  map[string]any{"se": map[string]any{"command": in.Install + "/bin/se" + in.Exe, "args": []string{"mcp"}}},
			"types":       "./types/index.d.ts",
		}),
		"hooks/hooks.json": hooks,
	}
	// The status band (AB5): its mod is the plugin's hooks module, named in hooks.json.
	_ = fs.WalkDir(statusbar.Mod(), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(statusbar.Mod(), p)
			// the band names SE's version, and says that there is no marker, also in a folder with no feed
			for name, v := range map[string]string{"VERSION": in.Version, "NO_MARKER": msg.NoMarker, "MARKER": sio.MarkLine,
				"UPDATES": in.Updates, "FOLDERS": in.Folders} {
				b = bytes.Replace(b, []byte("const "+name+" = ''"), []byte("const "+name+" = '"+v+"'"), 1)
			}
			out[p] = b
		}
		return nil
	})
	for name, b := range in.Agents {
		out["agents/"+name] = b
	}
	words := map[string][]resolve.Tool{}
	for _, t := range in.Tools {
		if t.In(resolve.PlaceSession) {
			w := strings.Fields(t.Name)[0]
			words[w] = append(words[w], t)
		}
	}
	for w, ts := range words {
		out["skills/"+w+"/SKILL.md"] = skill(w, ts)
	}
	return out, nil
}

// events gives the hook events of Claude Code that SE may name.
func events() []string {
	return []string{"SessionStart", "Setup", "UserPromptExpansion", "UserPromptSubmit", "PreToolUse", "PostToolUse",
		"PostToolUseFailure", "PreCompact", "Stop", "SessionEnd"}
}

// httpEvents gives the events that take an HTTP hook (SP13: SessionStart and Setup take only command hooks).
func httpEvents() []string {
	return []string{"UserPromptExpansion", "UserPromptSubmit", "PreToolUse", "PostToolUse", "PostToolUseFailure", "PreCompact",
		"Stop", "SessionEnd"}
}

// entry is one hook of hooks.json.
type entry struct {
	Type           string            `json:"type"`
	Command        string            `json:"command,omitempty"`
	URL            string            `json:"url,omitempty"`
	Timeout        int               `json:"timeout,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	AllowedEnvVars []string          `json:"allowedEnvVars,omitempty"`
}

// HooksFile gives hooks.json of the table: per event, one entry per row, in the table's order. Each entry is built
// from a Go struct and checked before it is given (H13): a known event; for HTTP, an event that takes it, the
// door's literal loopback URL with a port of the range, a token of 64 hex, a timeout (localdoor.Wait); for a command, a command. A failed check gives the error errid.AgentHookInvalid and no file. The band's mod is the hooks module (AB5).
func HooksFile(table []Hook, d Door) ([]byte, error) {
	type group struct {
		Matcher string  `json:"matcher,omitempty"`
		Hooks   []entry `json:"hooks"`
	}
	bad := func(h Hook, why string) error {
		return msg.Refuse(errid.AgentHookInvalid, fmt.Sprintf("the hook entry %s %q is refused: %s", h.Event, h.Matcher, why),
			"each hook entry of the plugin is one that the harness takes",
			"fix the hook table of the plugin (se/internal/agent/plugin) or run RUNME setup install --new-port")
	}
	out := map[string][]group{}
	for _, h := range table {
		if !slices.Contains(events(), h.Event) {
			return nil, bad(h, "no hook event of Claude Code")
		}
		if _, err := regexp.Compile(h.Matcher); err != nil {
			return nil, bad(h, "the matcher is no regular expression")
		}
		e := entry{Type: "command", Command: h.Command}
		if h.HTTP {
			switch {
			case !slices.Contains(httpEvents(), h.Event):
				return nil, bad(h, "Claude Code takes no HTTP hook on "+h.Event)
			case d.Port < localdoor.First || d.Port > localdoor.Last:
				return nil, bad(h, "the port "+strconv.Itoa(d.Port)+" is out of the door's range")
			case !isToken(d.Token):
				return nil, bad(h, "the token is no 64 hex")
			}
			e = entry{Type: "http", URL: "http://127.0.0.1:" + strconv.Itoa(d.Port) + "/hook/claude", Timeout: int(localdoor.Wait(h.Event).Seconds()),
				Headers: map[string]string{"Authorization": "Bearer " + d.Token}}
			for _, hd := range []string{localdoor.PackageHeader, localdoor.RoleHeader} { // what a tool call and a session's end need
				v := localdoor.Headers()[hd]
				e.Headers[hd], e.AllowedEnvVars = "$"+v, append(e.AllowedEnvVars, v)
			}
		} else if strings.TrimSpace(h.Command) == "" {
			return nil, bad(h, "a command hook with no command")
		}
		out[h.Event] = append(out[h.Event], group{h.Matcher, []entry{e}})
	}
	return jsonFile(map[string]any{"hooks": out, "modules": []string{"./register.tsx"}}), nil
}

// isToken says whether t is 32 bytes as hex.
func isToken(t string) bool {
	b, err := hex.DecodeString(t)
	return err == nil && len(b) == 32
}

// skill gives the SKILL.md of the session command word w: its commands' purposes, the MCP tool of each and what the
// agent does in a session. A line the person types is caught by the hook before the model (AB6); the agent's own
// call of the skill reads this body.
func skill(w string, ts []resolve.Tool) []byte {
	slices.SortFunc(ts, func(a, b resolve.Tool) int { return strings.Compare(a.Name, b.Name) })
	var purposes []string
	var b strings.Builder
	for _, t := range ts {
		purposes = append(purposes, t.Purpose)
	}
	fmt.Fprintf(&b, "---\nname: %s\ndescription: %s\n---\n", w, yamlText("SE: "+strings.Join(purposes, "; ")))
	fmt.Fprintf(&b, "The arguments: $ARGUMENTS\n\n")
	for _, t := range ts {
		fmt.Fprintf(&b, "- `/se:%s`: %s.", t.Name, t.Purpose)
		if t.In(resolve.PlaceTool) {
			fmt.Fprintf(&b, " Call the MCP tool `%s` with the arguments.", t.AgentName())
		} else {
			fmt.Fprintf(&b, " Run `se %s` with the arguments in the shell.", t.Name)
		}
		fmt.Fprintf(&b, " Then: %s.\n", t.Places[resolve.PlaceSession])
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

// ToolSkill gives the path, below the plugin, and the text of the session command /se:<name> of the tool files that are
// called name (TF2). The text depends on the name alone: two projects with a tool of one name share the file.
func ToolSkill(name string) (path string, text []byte) {
	return "skills/" + name + "/SKILL.md", fmt.Appendf(nil, `---
name: %[1]s
description: %[2]s
---
The arguments: $ARGUMENTS

%[1]s is a tool of a project: a tool file that its se.yaml names under components. The first argument is the command.

- Call the MCP tool se_tool_%[1]s_<command>, with the other arguments as its list args. Where there is none, run
  se tool %[1]s with all the arguments in the shell.
- With no arguments, run se tool %[1]s -h in the shell, which lists the commands.
- Then show the answer. When SE says that only the person runs the command, tell the person to run it in their own shell.
- When SE knows no tool %[1]s, say that this project has none.
`, name, yamlText("SE: run a command of the project's tool "+name))
}

// IsToolSkill says whether the file at path, below the plugin, is the session command of a tool file.
func IsToolSkill(path string, text []byte) bool {
	name, ok := strings.CutPrefix(path, "skills/")
	name, end := strings.CutSuffix(name, "/SKILL.md")
	if !ok || !end {
		return false
	}
	_, want := ToolSkill(name)
	return bytes.Equal(text, want)
}
