// Package start is what SE does when a session starts (AB1.3). Identify at start (F1.b): SE's status bar is the
// identification. Where the bar cannot show, the first message names SE, its version, help and its documentation.
package start

import (
	"encoding/json"
	"path"
	"strings"
)

// Reader reads a file through the files port (sio.Files).
type Reader interface {
	Read(path string) ([]byte, error)
}

// Identity is SE's identity for the session start: Line names SE, Notice is the line for the person (one line, cut
// to fit), Context is what the agent gets.
type Identity struct{ Line, Notice, Context string }

// noticeMax is the most characters of the notice (T7).
const noticeMax = 120

// terminal is the value of CLAUDE_CODE_ENTRYPOINT for Claude Code's interactive terminal: the only surface that
// draws a statusLine. Every other value (remote, sdk-*, claude-vscode, claude-desktop, none) has no row SE fills.
const terminal = "cli"

// BarShows says whether SE's status bar shows in the session of the dialect under env (I9): the dialect is claude,
// the entry point is the terminal, and the statusLine in force is a command whose program is se. In force: the
// first of the project's .claude/settings.local.json, .claude/settings.json and the user's settings.json (in
// CLAUDE_CONFIG_DIR, else ~/.claude) that has a statusLine. A file that cannot be read or parsed counts as none.
func BarShows(dialect string, env map[string]string, fs Reader) bool {
	if dialect != "claude" || env["CLAUDE_CODE_ENTRYPOINT"] != terminal {
		return false
	}
	for _, p := range settings(env) {
		b, err := fs.Read(p)
		if err != nil {
			continue
		}
		var s struct {
			Line *struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"statusLine"`
		}
		if json.Unmarshal(b, &s) != nil || s.Line == nil {
			continue
		}
		return s.Line.Type == "command" && program(s.Line.Command) == "se"
	}
	return false
}

// settings gives the Claude Code settings files in their order of precedence, the highest first.
func settings(env map[string]string) []string {
	cfg := env["CLAUDE_CONFIG_DIR"]
	if cfg == "" {
		h := env["HOME"]
		if h == "" {
			h = env["USERPROFILE"]
		}
		cfg = h + "/.claude"
	}
	return []string{".claude/settings.local.json", ".claude/settings.json", strings.TrimRight(cfg, "/\\") + "/settings.json"}
}

// program gives the base name of the program a command runs, without .exe.
func program(cmd string) string {
	f := strings.Fields(strings.ReplaceAll(cmd, "\\", "/"))
	if len(f) == 0 {
		return ""
	}
	return strings.TrimSuffix(path.Base(strings.Trim(f[0], `"'`)), ".exe")
}

// Identify gives SE's identity (I2, I3): SE's version, help, and the README of the installed folder when it is
// there. A line never names a missing file.
func Identify(version, install string, fs Reader) Identity {
	head := "SE " + version + ", systematic engineering agent. Help: /se:help."
	line, notice := head, head
	readme := strings.TrimRight(install, "/\\") + "/README.md"
	if _, err := fs.Read(readme); err == nil && install != "" {
		line = head + " Documentation: " + readme
		notice = head + " Documentation: " + cut(readme, noticeMax-len([]rune(head))-len(" Documentation: "))
	}
	return Identity{Line: line, Notice: notice, Context: line + "\nThis session shows no SE status bar: in your " +
		"first answer, say that you are SE, a systematic engineering agent, and where its documentation is."}
}

// cut gives p in at most n characters: the middle is replaced by "…", the end (the file) stays.
func cut(p string, n int) string {
	r := []rune(p)
	if len(r) <= n {
		return p
	}
	if n < 2 {
		return "…"
	}
	tail := (n - 1) * 2 / 3
	return string(r[:n-1-tail]) + "…" + string(r[len(r)-tail:])
}
