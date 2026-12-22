// Package register writes SE into the harnesses of the machine, takes it out again, and says whether it is in force
// (C23): for Claude Code the plugin with SE's agents, hooks and tools and the local door's hook.json, for Copilot the
// agent files. It knows no installer: what installs SE calls it, and the session start asks InForce.
package register

import (
	"cmp"
	"crypto/rand"
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"se"
	"se/internal/agent/plugin"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/resolve"
)

// Harnesses are the harness programs SE registers in (C23), in the order of a report.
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

// Agent gives the name of SE's agent in the harness h: Claude Code names an agent of a plugin <plugin>:<agent>.
func Agent(h string) string {
	if h == "claude" {
		return plugin.Name + ":se"
	}
	return "se"
}

// pluginDir gives the folder of SE's plugin for Claude Code: se in the skills folder of its config folder
// (CLAUDE_CONFIG_DIR, else ~/.claude). Claude Code loads a plugin there at user scope as se@skills-dir, on a
// machine and in a cloud session alike (AB1.1), with no settings to write.
func pluginDir(x sio.IO) string {
	dir := x.Home + "/.claude"
	if d := x.Env["CLAUDE_CONFIG_DIR"]; d != "" {
		dir = strings.TrimSuffix(d, "/")
	}
	return dir + "/skills/" + plugin.Name + "/"
}

// agentDir is the folder of the agent files of a harness that has no plugin of SE (Copilot).
func agentDir(h string) string { return "/." + h + "/agents/" }

// agents gives SE's agent files (E5) by name: the SE agent and the agents it hands work to, each from the folder of
// its module (agents: in its module.yaml, MOD1.7).
func agents() map[string][]byte {
	mods := se.Modules()
	out := map[string][]byte{}
	for name, p := range resolve.BuiltinTable().Agents {
		out[name], _ = fs.ReadFile(mods, p)
	}
	return out
}

// generated gives SE's plugin for Claude Code, generated from the registry (DEC-3a), with the door of hook.json.
func generated(x sio.IO, version string) (map[string][]byte, error) {
	reg, err := resolve.Default()
	if err != nil {
		return nil, err
	}
	c, err := readDoor(x)
	if err != nil {
		return nil, err
	}
	return plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: version, Install: x.Install, Agents: agents(),
		Hooks: resolve.BuiltinTable().Hooks, Exe: exe(x),
		Door: plugin.Door{Port: c.Port, Token: c.Token}})
}

// exe gives the ending of a program's file on the machine of x: .exe on Windows.
func exe(x sio.IO) string {
	if x.Programs == nil {
		return ""
	}
	return strings.TrimPrefix(x.Programs.File("se"), "se")
}

// doorPath gives the path of hook.json on the machine of x.
func doorPath(x sio.IO) string {
	goos := "linux"
	if x.OS != nil {
		goos, _, _ = x.OS.Name()
	}
	return localdoor.ConfigPath(x.Env, goos, x.Home)
}

// readDoor reads hook.json.
func readDoor(x sio.IO) (localdoor.Config, error) {
	b, err := x.Files.Read(doorPath(x))
	if err != nil {
		return localdoor.Config{}, err
	}
	return localdoor.Decode(b)
}

// EnsureDoor writes hook.json unless a good one is there (H2, H3): the first free port of the range from the
// user's start, and a new token, in a file only the user can read. renew takes another port and a new token
// (--new-port).
func EnsureDoor(x sio.IO, renew bool) error {
	old, err := readDoor(x)
	if err == nil && !renew {
		return nil
	}
	user := x.Env["USER"]
	if user == "" {
		user = x.Env["USERNAME"]
	}
	if user == "" {
		user = x.Home
	}
	port, err := localdoor.Choose(user, func(p int) bool { return p == old.Port || x.Answers != nil && x.Answers(p) })
	if err != nil {
		return err
	}
	token, err := localdoor.NewToken(rand.Reader)
	if err != nil {
		return err
	}
	p := doorPath(x)
	if err := x.Files.Write(p, localdoor.Config{Port: port, Token: token}.Bytes(), files.Installer); err != nil {
		return err
	}
	if x.OS != nil {
		return x.OS.Mode(p, 0o600)
	}
	return nil
}

// Isolated says whether this is a test or development SE (SE_HUB_DIR set): it writes no harness file (H4).
func Isolated(x sio.IO) bool { return x.Env[localdoor.HubDirEnv] != "" }

// Write writes the files of SE at version for the harness h: for Claude Code the plugin, whole, and no file of an older plugin;
// for Copilot the agent files.
func Write(x sio.IO, h, version string) error {
	if h != "claude" {
		for name, b := range agents() {
			if err := x.Files.Write(x.Home+agentDir(h)+name, b, files.Installer); err != nil {
				return err
			}
		}
		return nil
	}
	want, err := generated(x, version)
	if err != nil {
		return err
	}
	dir := pluginDir(x)
	for _, p := range below(x, dir) {
		if _, keep := want[p]; !keep {
			if err := x.Files.Remove(dir+p, files.Installer); err != nil {
				return err
			}
		}
	}
	for p, b := range want {
		if err := x.Files.Write(dir+p, b, files.Installer); err != nil {
			return err
		}
	}
	if x.OS != nil { // the hooks file holds the door's token: only the user reads it (H5)
		return x.OS.Mode(dir+"hooks/hooks.json", 0o600)
	}
	return nil
}

// Remove removes SE's files for the harness h; the person's own files stay.
func Remove(x sio.IO, h string) error {
	if h != "claude" {
		for name := range agents() {
			if err := x.Files.Remove(x.Home+agentDir(h)+name, files.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
				return err
			}
		}
		return nil
	}
	if err := x.Files.Remove(doorPath(x), files.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	dir := pluginDir(x)
	seen := map[string]bool{strings.TrimSuffix(dir, "/"): true}
	for _, p := range below(x, dir) {
		if err := x.Files.Remove(dir+p, files.Installer); err != nil {
			return err
		}
		for f := path.Dir(p); f != "."; f = path.Dir(f) {
			seen[dir+f] = true
		}
	}
	// The folders go last, deepest first: a folder is removed once it is empty.
	folders := slices.Collect(maps.Keys(seen))
	slices.SortFunc(folders, func(a, b string) int {
		return cmp.Or(strings.Count(b, "/")-strings.Count(a, "/"), strings.Compare(a, b))
	})
	for _, f := range folders {
		if err := x.Files.Remove(f, files.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
			return err
		}
	}
	return nil
}

// InForce says whether SE's files for the harness h are in force: for Claude Code each file of the plugin as it
// is generated, and no other file.
func InForce(x sio.IO, h, version string) bool {
	if h != "claude" {
		for name := range agents() {
			if _, err := x.Files.Read(x.Home + agentDir(h) + name); err != nil {
				return false
			}
		}
		return true
	}
	want, err := generated(x, version)
	if err != nil {
		return false
	}
	have := below(x, pluginDir(x))
	if len(have) != len(want) {
		return false
	}
	for _, p := range have {
		if b, err := x.Files.Read(pluginDir(x) + p); err != nil || string(b) != string(want[p]) {
			return false
		}
	}
	return true
}

// below gives the files below dir, relative to it; none for no folder.
func below(x sio.IO, dir string) []string {
	var out []string
	var walk func(rel string)
	walk = func(rel string) {
		names, err := x.Files.List(dir + rel)
		if err != nil {
			return
		}
		for _, n := range names {
			if _, err := x.Files.Read(dir + rel + n); err == nil {
				out = append(out, rel+n)
			} else {
				walk(rel + n + "/")
			}
		}
	}
	walk("")
	return out
}
