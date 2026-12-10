package install

import (
	"encoding/json"
	"errors"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
)

// The harness files SE writes in the home folder (C23): the agent of each harness; for Claude Code also the hooks
// of the session start and of the shell door in settings.json, and the MCP entry in ~/.claude.json.
const (
	claudeSettings = "/.claude/settings.json"
	claudeMCP      = "/.claude.json"
)

func agentFile(h string) string { return agentDir(h) + "se.md" }

func agentDir(h string) string { return "/." + h + "/agents/" }

// agents are the names of SE's agent files (E5): the SE agent and the agents it hands work to.
func agents() []string {
	es, _ := release.ReadDir("release/agents")
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// hooks are the hook commands SE registers in Claude Code, by event.
func hooks(x sio.IO) map[string]string {
	se := x.Install + "/bin/se hook "
	return map[string]string{"SessionStart": se + "SessionStart", "PreToolUse": x.Install + "/hooks/pre.sh",
		"PostToolUse": se + "PostToolUse", "UserPromptExpansion": se + "UserPromptExpansion",
		"PreCompact": se + "PreCompact", "SessionEnd": se + "SessionEnd", "Stop": se + "Stop"}
}

// register writes the harness files of SE for the harness h.
func register(x sio.IO, h string) error {
	for _, a := range agents() {
		b, _ := release.ReadFile("release/agents/" + a)
		if err := x.Files.Write(x.Home+agentDir(h)+a, b, files.Installer); err != nil {
			return err
		}
	}
	if h != "claude" {
		return nil
	}
	err := editJSON(x, x.Home+claudeSettings, func(m map[string]any) {
		hs, _ := m["hooks"].(map[string]any)
		if hs == nil {
			hs = map[string]any{}
		}
		for ev, cmd := range hooks(x) {
			list, _ := hs[ev].([]any)
			hs[ev] = append(without(list, x.Install), map[string]any{"matcher": "*",
				"hooks": []any{map[string]any{"type": "command", "command": cmd}}})
		}
		m["hooks"] = hs
	})
	if err != nil {
		return err
	}
	// No MCP entry for Claude Code: its shell door rewrites each command, so `se <command>` in the shell is the one
	// path, and the agent's calls carry the chat ID (CR-13 #814). An entry of an older SE is removed.
	return editJSON(x, x.Home+claudeMCP, func(m map[string]any) {
		s, _ := m["mcpServers"].(map[string]any)
		delete(s, "se")
	})
}

// unregister removes the harness files of SE for the harness h; the person's own entries stay.
func unregister(x sio.IO, h string) error {
	for _, a := range agents() {
		if err := x.Files.Remove(x.Home+agentDir(h)+a, files.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
			return err
		}
	}
	if h != "claude" {
		return nil
	}
	err := editJSON(x, x.Home+claudeSettings, func(m map[string]any) {
		hs, _ := m["hooks"].(map[string]any)
		for ev, v := range hs {
			list, _ := v.([]any)
			if list = without(list, x.Install); len(list) == 0 {
				delete(hs, ev)
			} else {
				hs[ev] = list
			}
		}
	})
	if err != nil {
		return err
	}
	return editJSON(x, x.Home+claudeMCP, func(m map[string]any) {
		s, _ := m["mcpServers"].(map[string]any)
		delete(s, "se")
	})
}

// registered says whether the agent of SE is in the harness h and, for Claude Code, the shell door is a hook.
func registered(x sio.IO, h string) bool {
	for _, a := range agents() {
		if _, err := x.Files.Read(x.Home + agentDir(h) + a); err != nil {
			return false
		}
	}
	if h != "claude" {
		return true
	}
	b, err := x.Files.Read(x.Home + claudeSettings)
	return err == nil && strings.Contains(string(b), hooks(x)["PreToolUse"])
}

// without gives the hook entries that do not run a command of the installation.
func without(list []any, install string) []any {
	var out []any
	for _, e := range list {
		if b, _ := json.Marshal(e); !strings.Contains(string(b), install+"/") {
			out = append(out, e)
		}
	}
	return out
}

// editJSON changes a JSON file of the harness; a missing file starts empty.
func editJSON(x sio.IO, p string, change func(map[string]any)) error {
	m := map[string]any{}
	b, err := x.Files.Read(p)
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	change(m)
	out, _ := json.MarshalIndent(m, "", "  ")
	return x.Files.Write(p, append(out, '\n'), files.Installer)
}
