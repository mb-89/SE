package install

import (
	"cmp"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/agent/plugin"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/registry"
)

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

// agents gives SE's agent files (E5) by name: the SE agent and the agents it hands work to.
func agents() map[string][]byte {
	es, _ := release.ReadDir("release/agents")
	out := map[string][]byte{}
	for _, e := range es {
		out[e.Name()], _ = release.ReadFile("release/agents/" + e.Name())
	}
	return out
}

// generated gives SE's plugin for Claude Code, generated from the registry (DEC-3a).
func generated(x sio.IO, version string) (map[string][]byte, error) {
	reg, err := registry.Default()
	if err != nil {
		return nil, err
	}
	return plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: version, Install: x.Install, Agents: agents()}), nil
}

// register writes the files of SE at version for the harness h: for Claude Code the plugin, whole, and no file of an older plugin;
// for Copilot the agent files.
func register(x sio.IO, h, version string) error {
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
	return nil
}

// unregister removes SE's files for the harness h; the person's own files stay.
func unregister(x sio.IO, h string) error {
	if h != "claude" {
		for name := range agents() {
			if err := x.Files.Remove(x.Home+agentDir(h)+name, files.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
				return err
			}
		}
		return nil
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

// registered says whether SE's files for the harness h are in force: for Claude Code each file of the plugin as it
// is generated, and no other file.
func registered(x sio.IO, h, version string) bool {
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
