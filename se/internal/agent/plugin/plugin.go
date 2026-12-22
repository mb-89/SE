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
	sio "se/internal/io"
	"se/internal/io/localdoor"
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

// IDInvalid is the ID of the error of a hook entry that fails the check (H13, DEC-U81).
const IDInvalid = "plugin.hook.invalid"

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
			// the band names SE's version also in a folder with no feed
			out[p] = bytes.Replace(b, []byte("const VERSION = ''"), []byte("const VERSION = '"+in.Version+"'"), 1)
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
		"PreCompact", "Stop", "SessionEnd"}
}

// httpEvents gives the events that take an HTTP hook (SP13: SessionStart and Setup take only command hooks).
func httpEvents() []string {
	return []string{"UserPromptExpansion", "UserPromptSubmit", "PreToolUse", "PostToolUse", "PreCompact", "Stop",
		"SessionEnd"}
}

// headerVars gives the variables the HTTP hooks send as headers (bridgehead's RoleHeader and PackageHeader).
func headerVars() map[string]string {
	return map[string]string{"X-SE-Role": "SE_ROLE", "X-SE-Package": "SE_PACKAGE"}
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
// door's literal loopback URL with a port of the range, a token of 64 hex, a timeout of 2 s (1 s on SessionEnd,
// whose hooks share 1.5 s); for a command, a command. A failed check gives the error IDInvalid and no file. The band's mod is the hooks module (AB5).
func HooksFile(table []Hook, d Door) ([]byte, error) {
	type group struct {
		Matcher string  `json:"matcher,omitempty"`
		Hooks   []entry `json:"hooks"`
	}
	bad := func(h Hook, why string) error {
		return fmt.Errorf("%s: the hook entry %s %q is refused: %s; remedy: fix the hook table of the plugin "+
			"(se/internal/agent/plugin) or run RUNME setup install --new-port", IDInvalid, h.Event, h.Matcher, why)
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
			e = entry{Type: "http", URL: "http://127.0.0.1:" + strconv.Itoa(d.Port) + "/hook/claude", Timeout: 2,
				Headers: map[string]string{"Authorization": "Bearer " + d.Token}, AllowedEnvVars: []string{"SE_PACKAGE", "SE_ROLE"}}
			for hd, v := range headerVars() {
				e.Headers[hd] = "$" + v
			}
			if h.Event == "SessionEnd" {
				e.Timeout = 1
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

// Harnesses are the harness programs SE registers in (C23), in the order of the installer's report.
func Harnesses() []string { return []string{"claude", "copilot"} }

// Found lists the harnesses that answer `<name> --version` on this machine.
func Found(p sio.Programs) []string {
	var out []string
	for _, h := range Harnesses() {
		if r, err := p.Run(h, []string{"--version"}, ""); err == nil && r.Exit == 0 {
			out = append(out, h)
		}
	}
	return out
}

// AgentName gives the name of SE's agent in the harness h: Claude Code names an agent of a plugin <plugin>:<agent>.
func AgentName(h string) string {
	if h == "claude" {
		return Name + ":se"
	}
	return "se"
}
