// Package start is what SE does when a session starts (AB1.3). Identify at start (F1.b): SE's status band (AB5)
// is the identification. Where the bar cannot show, the first message names SE, its version, help and its documentation.
package start

import (
	"encoding/json"
	"slices"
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

// surfaces are the values of CLAUDE_CODE_ENTRYPOINT whose interface draws a plugin's band above the prompt (AB5,
// AB5.3): the terminal, a cloud session in the Claude app, VS Code and the desktop app. A headless run (sdk-*),
// an empty value and a value SE does not know draw nothing.
func surfaces() []string { return []string{"cli", "remote", "claude-vscode", "claude-desktop"} }

// The plugin that draws the band (AB5): its name, and its module in hooks/, which AB1.1's install writes to the
// skills folder of Claude Code's config folder.
const (
	plugin = "se"
	module = "./register.tsx"
)

// BarShows says whether SE's status band shows in the session of the dialect under env (MS1.3): the dialect is
// claude, the entry point is a surface that draws the band, and the plugin se with the band's module is in the
// skills folder of the config folder (CLAUDE_CONFIG_DIR, else ~/.claude), where Claude Code loads it at user
// scope. A file that is missing or cannot be parsed counts as no band: a missing identity is worse than a
// repeated one.
func BarShows(dialect string, env map[string]string, fs Reader) bool {
	if dialect != "claude" || !slices.Contains(surfaces(), env["CLAUDE_CODE_ENTRYPOINT"]) {
		return false
	}
	dir := config(env) + "/skills/" + plugin + "/"
	var manifest struct {
		Name string `json:"name"`
	}
	if b, err := fs.Read(dir + ".claude-plugin/plugin.json"); err != nil || json.Unmarshal(b, &manifest) != nil ||
		manifest.Name != plugin {
		return false
	}
	var hooks struct {
		Modules []string `json:"modules"`
	}
	if b, err := fs.Read(dir + "hooks/hooks.json"); err != nil || json.Unmarshal(b, &hooks) != nil ||
		!slices.Contains(hooks.Modules, module) {
		return false
	}
	_, err := fs.Read(dir + "hooks/" + strings.TrimPrefix(module, "./"))
	return err == nil
}

// config gives Claude Code's config folder: CLAUDE_CONFIG_DIR, else .claude in the home folder.
func config(env map[string]string) string {
	if d := env["CLAUDE_CONFIG_DIR"]; d != "" {
		return strings.TrimRight(d, "/\\")
	}
	h := env["HOME"]
	if h == "" {
		h = env["USERPROFILE"]
	}
	return h + "/.claude"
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
