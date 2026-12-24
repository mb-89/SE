package install

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"se"
	"se/internal/agent/plugin"
	"se/internal/agent/statusbar"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/filerules"
	"se/internal/io/localdoor/hookport"
	"se/internal/resolve"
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
func pluginDir(x doorset.IO) string {
	return strings.TrimSuffix(hookport.HooksPath(x.Env, x.Home), "hooks/hooks.json")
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

// generated gives SE's plugin for Claude Code: SE's own files, and the skills of the components in the lock (MOD1.17).
func generated(x doorset.IO, l lock) (map[string][]byte, error) {
	out, err := own(x, l.SE)
	if err != nil {
		return nil, err
	}
	maps.Copy(out, skillsOf(x, l, out).files)
	return out, nil
}

// own gives the files of the plugin that SE itself makes, generated from the registry (DEC-3a), with the door of hook.json.
func own(x doorset.IO, version string) (map[string][]byte, error) {
	reg, err := resolve.Default()
	if err != nil {
		return nil, err
	}
	c, err := readDoor(x)
	if err != nil {
		return nil, err
	}
	return plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: version, Install: x.Install, Updates: x.Install + "/" + UpdatesFile, Folders: x.Install + "/" + statusbar.FoldersFile, Agents: agents(),
		Hooks: resolve.BuiltinTable().Hooks, Exe: strings.TrimPrefix(Program(x, "se"), "bin/se"),
		Door: plugin.Door{Port: c.Port, Token: c.Token}})
}

// doorPath gives the path of hook.json on the machine of x.
func doorPath(x doorset.IO) string {
	goos := "linux"
	if x.OS != nil {
		goos, _, _ = x.OS.Name()
	}
	return hookport.ConfigPath(x.Env, goos, x.Home)
}

// readDoor reads hook.json.
func readDoor(x doorset.IO) (hookport.Config, error) {
	b, err := x.Files.Read(doorPath(x))
	if err != nil {
		return hookport.Config{}, err
	}
	return hookport.Decode(b)
}

// ensureDoor writes hook.json unless a good one is there (H2, H3): the first free port of the range from the
// user's start, and a new token, in a file only the user can read. renew takes another port and a new token
// (--new-port).
func ensureDoor(x doorset.IO, renew bool) error {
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
	port, err := hookport.Choose(hookport.StartAt(user), func(p int) bool { return p == old.Port || x.Answers != nil && x.Answers(p) })
	if err != nil {
		return err
	}
	token, err := hookport.NewToken(rand.Reader)
	if err != nil {
		return err
	}
	p := doorPath(x)
	if err := x.Files.Write(p, hookport.Config{Port: port, Token: token}.Bytes(), filerules.Installer); err != nil {
		return err
	}
	if x.OS != nil {
		return x.OS.Mode(p, 0o600)
	}
	return nil
}

// isolated says whether this is a test or development SE (SE_HUB_DIR set): it writes no harness file (H4).
func isolated(x doorset.IO) bool { return x.Env[sio.HubDirEnv] != "" }

// register writes the files of SE, as the lock l has it, for the harness h: for Claude Code the plugin, whole, and no file
// of an older plugin; for Copilot the agent files.
func register(x doorset.IO, h string, l lock) error {
	if h != "claude" {
		for name, b := range agents() {
			if err := x.Files.Write(x.Home+agentDir(h)+name, b, filerules.Installer); err != nil {
				return err
			}
		}
		return nil
	}
	want, err := generated(x, l)
	if err != nil {
		return err
	}
	dir := pluginDir(x)
	there, err := below(x, dir)
	if err != nil {
		return err
	}
	var gone []string
	for _, p := range there {
		if _, keep := want[p]; !keep && !toolSkill(x, p) {
			if err := x.Files.Remove(dir+p, filerules.Installer); err != nil {
				return err
			}
			gone = append(gone, p)
		}
	}
	if err := emptied(x, dir, gone, want); err != nil {
		return err
	}
	for p, b := range want {
		if err := x.Files.Write(dir+p, b, filerules.Installer); err != nil {
			return err
		}
	}
	if x.OS != nil { // the hooks file holds the door's token: only the user reads it (H5)
		return x.OS.Mode(dir+"hooks/hooks.json", 0o600)
	}
	return nil
}

// unregister removes SE's files for the harness h; the person's own files stay.
func unregister(x doorset.IO, h string) error {
	if h != "claude" {
		for name := range agents() {
			if err := x.Files.Remove(x.Home+agentDir(h)+name, filerules.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
				return err
			}
		}
		return nil
	}
	if err := x.Files.Remove(doorPath(x), filerules.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	return x.Files.RemoveAll(strings.TrimSuffix(pluginDir(x), "/"), filerules.Installer)
}

// registered says whether SE's files for the harness h are in force: for Claude Code each file of the plugin as it
// is generated, and no other file.
func registered(x doorset.IO, h string, l lock) bool {
	if h != "claude" {
		for name := range agents() {
			if _, err := x.Files.Read(x.Home + agentDir(h) + name); err != nil {
				return false
			}
		}
		return true
	}
	want, err := generated(x, l)
	if err != nil {
		return false
	}
	have, err := below(x, pluginDir(x))
	have = slices.DeleteFunc(have, func(p string) bool { return want[p] == nil && toolSkill(x, p) })
	if err != nil || len(have) != len(want) {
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
func below(x doorset.IO, dir string) ([]string, error) {
	var out []string
	var walk func(rel string) error
	walk = func(rel string) error {
		names, err := x.Files.List(dir + rel)
		if err != nil {
			return err
		}
		for _, n := range names {
			_, file := x.Files.Read(dir + rel + n)
			if file == nil {
				out = append(out, rel+n)
			} else if folder := walk(rel + n + "/"); folder != nil { // neither can be read
				return fmt.Errorf("%v; %v", file, folder)
			}
		}
		return nil
	}
	_, err := x.Files.List(dir)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err == nil {
		err = walk("")
	}
	return out, err
}

// toolSkill says whether the file p of the plugin is the session command of a tool file: the module toolfile writes it, and
// the install leaves it.
func toolSkill(x doorset.IO, p string) bool {
	b, err := x.Files.Read(pluginDir(x) + p)
	return err == nil && plugin.IsToolSkill(p, b)
}

// ToolSkill writes the session command of the tool file called name into the plugin of Claude Code, where SE is installed.
func ToolSkill(x doorset.IO, name string) error {
	if isolated(x) {
		return nil
	}
	if _, err := x.Files.Read(pluginDir(x) + ".claude-plugin/plugin.json"); errors.Is(err, sio.ErrNotFound) {
		return nil // no plugin: the install makes it, and the next start of the hub writes the command
	}
	p, text := plugin.ToolSkill(name)
	if b, err := x.Files.Read(pluginDir(x) + p); err == nil && bytes.Equal(b, text) {
		return nil
	}
	return x.Files.Write(pluginDir(x)+p, text, filerules.Installer)
}
