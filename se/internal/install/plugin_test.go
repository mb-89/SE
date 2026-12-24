package install

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"se/internal/agent/plugin"
	"se/internal/agent/start"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/resolve"
)

// claudePlugin is where Claude Code loads SE's plugin from on the test machine: the skills folder of its config folder.
const claudePlugin = "/h/.claude/skills/se/"

// wantPlugin gives the plugin as the installer must write it for x.
func wantPlugin(t *testing.T, x sio.IO, version string) map[string][]byte {
	t.Helper()
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{} // the agent files of the modules (MOD1.7)
	for n, p := range map[string]string{"se.md": "../agent/agents/se.md", "se-prose-review.md": "../process/agents/se-prose-review.md", "se-retro.md": "../learn/agents/se-retro.md", "se-dev.md": "../agent/agents/se-dev.md"} {
		files[n], _ = os.ReadFile(p)
	}
	b, err := x.Files.Read(hookConfig)
	if err != nil {
		t.Fatalf("hook.json: %v", err)
	}
	c, err := localdoor.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	out, err := plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: version, Install: x.Install, Updates: "/h/.se/updates", Folders: "/h/.se/folders.json", Agents: files, Hooks: resolve.BuiltinTable().Hooks,
		Door: plugin.Door{Port: c.Port, Token: c.Token}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// hookConfig is where the door's port and token live on the test machine (H3).
const hookConfig = "/h/.config/se/hook.json"

// H-9: the install leaves the person's settings.json byte for byte, writes hook.json with a port of the range and
// a token, and puts that port and token in SE's plugin hooks file.
func TestPersonSettingsUntouched(t *testing.T) {
	x, _ := machine(t)
	o := &modeOS{OS: x.OS, modes: map[string]uint32{}}
	x.OS = o
	mine := []byte(`{"hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"mine"}]}]}, "x": 1}` + "\n")
	if err := x.Files.Write("/h/.claude/settings.json", mine, files.Installer); err != nil {
		t.Fatal(err)
	}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	if b, _ := x.Files.Read("/h/.claude/settings.json"); string(b) != string(mine) {
		t.Errorf("settings.json changed: %s", b)
	}
	b, err := x.Files.Read(hookConfig)
	if err != nil {
		t.Fatalf("hook.json: %v", err)
	}
	c, err := localdoor.Decode(b)
	if err != nil || c.Port < localdoor.First || c.Port > localdoor.Last || len(c.Token) != 64 {
		t.Errorf("hook.json: %+v, %v", c, err)
	}
	for _, p := range []string{hookConfig, claudePlugin + "hooks/hooks.json"} {
		if m := o.modes[p]; m != 0o600 {
			t.Errorf("%s mode %o; want 600: it holds the token", p, m)
		}
	}
	hooks, _ := x.Files.Read(claudePlugin + "hooks/hooks.json")
	if !strings.Contains(string(hooks), fmt.Sprintf("http://127.0.0.1:%d/hook/claude", c.Port)) || !strings.Contains(string(hooks), c.Token) {
		t.Errorf("hooks.json has no URL of port %d or no token: %s", c.Port, hooks)
	}
	// A second install keeps the port and the token; --new-port takes another port and a new token.
	run(x, "y\n", "install")
	if b2, _ := x.Files.Read(hookConfig); string(b2) != string(b) {
		t.Errorf("a second install changed hook.json: %s", b2)
	}
	if a, _ := run(x, "y\n", "install", "--new-port"); a.Kind != cli.Done {
		t.Fatalf("install --new-port: %+v", a)
	}
	b3, _ := x.Files.Read(hookConfig)
	if c3, err := localdoor.Decode(b3); err != nil || c3.Port == c.Port || c3.Token == c.Token {
		t.Errorf("--new-port: %+v, %v; want another port than %d and a new token", c3, err, c.Port)
	}
	if v := Verify(x); len(v) > 0 {
		t.Errorf("verify after --new-port: %q", v)
	}
}

// H-7 (install part): with SE_HUB_DIR set, the install writes no harness file and no hook.json.
func TestHubDirWritesNoHarnessFile(t *testing.T) {
	x, _ := machine(t)
	x.Env = map[string]string{"SE_HUB_DIR": "/run/x"}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	if got := filesBelow(t, x, claudePlugin); len(got) > 0 {
		t.Errorf("plugin files %q with SE_HUB_DIR; want none", got)
	}
	for _, p := range []string{hookConfig, "/run/x/hook.json"} {
		if _, err := x.Files.Read(p); err == nil {
			t.Errorf("%s is written with SE_HUB_DIR; the daemon writes its own", p)
		}
	}
}

// filesBelow gives the paths of the files below dir, relative to it, as the files port lists them.
func filesBelow(t *testing.T, x sio.IO, dir string) []string {
	t.Helper()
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

// I1 (card, IF1.g, first half): the install places the generated plugin in Claude Code's skills folder, where a
// local and a cloud session both load it at user scope. SE writes no harness settings.
func TestInstallPlacesThePlugin(t *testing.T) {
	x, _ := machine(t)
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	want := wantPlugin(t, x, releases.This())
	got := filesBelow(t, x, claudePlugin)
	if len(got) != len(want) {
		t.Errorf("plugin files %q; want %d files", got, len(want))
	}
	for p, b := range want {
		if have, err := x.Files.Read(claudePlugin + p); err != nil || string(have) != string(b) {
			t.Errorf("%s: %v %q", p, err, have)
		}
	}
	for _, p := range []string{"/h/.claude/settings.json", "/h/.claude.json", "/h/.claude/agents/se.md"} {
		if _, err := x.Files.Read(p); err == nil {
			t.Errorf("%s is written; SE writes only its plugin folder", p)
		}
	}
	if b, err := x.Files.Read("/h/.se/README.md"); err != nil || !strings.Contains(string(b), "/se:help") {
		t.Errorf("README.md in the installed folder: %v %q", err, b)
	}
	if b, err := x.Files.Read("/h/.se/bin/se-hook"); err != nil || len(b) == 0 {
		t.Errorf("bin/se-hook: %v", err)
	}
}

// I2: CLAUDE_CONFIG_DIR moves Claude Code's config folder, and the plugin with it.
func TestConfigFolderIsHonoured(t *testing.T) {
	x, _ := machine(t)
	x.Env = map[string]string{"CLAUDE_CONFIG_DIR": "/h/cfg"}
	run(x, "", "install")
	if _, err := x.Files.Read("/h/cfg/skills/se/.claude-plugin/plugin.json"); err != nil {
		t.Errorf("plugin.json in the config folder: %v", err)
	}
	if _, err := x.Files.Read(claudePlugin + ".claude-plugin/plugin.json"); err == nil {
		t.Error("plugin.json in ~/.claude while CLAUDE_CONFIG_DIR is set")
	}
}

// I3 (card, second half, F17.b): remove --all takes the plugin away whole; the person's own skills stay.
func TestRemoveTakesThePluginAway(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	_ = x.Files.Write("/h/.claude/skills/mine/SKILL.md", []byte("mine"), files.Installer)
	if a, _ := run(x, "y\n", "remove", "--all"); a.Kind != cli.Done {
		t.Fatalf("remove --all: %+v", a)
	}
	if left := filesBelow(t, x, claudePlugin); len(left) > 0 {
		t.Errorf("left in the plugin folder: %q", left)
	}
	if names, _ := x.Files.List("/h/.claude/skills"); len(names) != 1 || names[0] != "mine" {
		t.Errorf("skills folder after remove: %q; want only mine", names)
	}
}

// I4: an upgrade generates the plugin again: the new version, and no file of the old plugin that the new one has not.
func TestUpgradeGeneratesAgain(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	_ = x.Files.Write(claudePlugin+"skills/gone/SKILL.md", []byte("an old skill"), files.Installer)
	x.Releases.(*releases.Fake).Releases = []string{releases.This(), "99.0.0"}
	if a, _ := run(x, "y\n", "upgrade"); a.Kind != cli.Done {
		t.Fatalf("upgrade: %+v", a)
	}
	if b, _ := x.Files.Read(claudePlugin + ".claude-plugin/plugin.json"); !strings.Contains(string(b), `"version": "99.0.0"`) {
		t.Errorf("plugin.json after the upgrade: %s", b)
	}
	if _, err := x.Files.Read(claudePlugin + "skills/gone/SKILL.md"); err == nil {
		t.Error("a skill of the old plugin stays")
	}
}

// I5: a changed plugin file is not in force: verify names the plugin and repair writes it again.
func TestRepairWritesThePluginAgain(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	_ = x.Files.Write(claudePlugin+"hooks/hooks.json", []byte("{}"), files.Installer)
	if v := Verify(x); len(v) != 1 || v[0] != "SE is not registered in claude" {
		t.Fatalf("verify: %q", v)
	}
	if a, _ := run(x, "", "repair"); a.Result != "repaired: the registration in claude" || len(Verify(x)) > 0 {
		t.Errorf("repair: %+v %q", a, Verify(x))
	}
	// A file that SE did not generate is a skill or a hook the harness loads too.
	_ = x.Files.Write(claudePlugin+"skills/stray/SKILL.md", []byte("stray"), files.Installer)
	if v := Verify(x); len(v) != 1 {
		t.Fatalf("verify with a stray file: %q", v)
	}
	run(x, "", "repair")
	if _, err := x.Files.Read(claudePlugin + "skills/stray/SKILL.md"); err == nil || len(Verify(x)) > 0 {
		t.Errorf("after repair: stray %v, verify %q", err, Verify(x))
	}
	_ = x.Files.Remove(claudePlugin+"agents/se-prose-review.md", files.Installer)
	if v := Verify(x); len(v) != 1 {
		t.Fatalf("verify with a missing file: %q", v)
	}
}

// TF2: the session command of a tool file is part of no install: the module toolfile writes it where SE is installed, the
// check passes it and a new install leaves it.
func TestTheSessionCommandOfAToolFileStays(t *testing.T) {
	x, _ := machine(t)
	const at = claudePlugin + "skills/greeter/SKILL.md"
	if err := ToolSkill(x, "greeter"); err != nil {
		t.Fatal(err)
	}
	if _, err := x.Files.Read(at); err == nil {
		t.Error("it was written where SE is not installed")
	}
	run(x, "", "install")
	if err := ToolSkill(x, "greeter"); err != nil {
		t.Fatal(err)
	}
	if v := Verify(x); len(v) != 0 {
		t.Errorf("verify: %q", v)
	}
	_ = x.Files.Write(claudePlugin+"skills/stray/SKILL.md", []byte("stray"), files.Installer)
	run(x, "", "repair")
	if _, err := x.Files.Read(at); err != nil {
		t.Errorf("the repair took it away: %v", err)
	}
	if _, err := x.Files.Read(claudePlugin + "skills/stray/SKILL.md"); err == nil {
		t.Error("the repair left a stray file")
	}
}

// modeOS records the file modes that the install sets.
type modeOS struct {
	sio.OS
	modes map[string]uint32
}

func (o *modeOS) Mode(p string, m uint32) error { o.modes[p] = m; return o.OS.Mode(p, m) }

// MS1.3 B4: the start notice's check sees the band of the plugin that the install writes, so a session with the
// installed plugin gets no "no SE status bar" notice.
func TestInstalledBandIsSeenAtStart(t *testing.T) {
	x, _ := machine(t)
	env := map[string]string{"HOME": "/h", "CLAUDE_CODE_ENTRYPOINT": "remote"}
	if start.BarShows("claude", env, x.Files) {
		t.Fatal("before the install: BarShows = true; want false")
	}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	if !start.BarShows("claude", env, x.Files) {
		t.Errorf("after the install: BarShows = false; want true: the plugin se with the band's module is in %s", claudePlugin)
	}
}

// T3 of MOD1.7: the plugin's agent files are the modules' files, byte for byte.
func TestAgentFilesFromModules(t *testing.T) {
	got := agents()
	for n, p := range map[string]string{"se.md": "../agent/agents/se.md", "se-prose-review.md": "../process/agents/se-prose-review.md", "se-retro.md": "../learn/agents/se-retro.md", "se-dev.md": "../agent/agents/se-dev.md"} {
		want, err := os.ReadFile(p)
		if err != nil || len(want) == 0 || string(got[n]) != string(want) {
			t.Errorf("%s: %d bytes; want the %d of %s (%v)", n, len(got[n]), len(want), p, err)
		}
	}
	if len(got) != 4 {
		t.Errorf("agent files %v; want se.md, se-dev.md, se-prose-review.md and se-retro.md", got)
	}
}

// Story 6: before the removal deletes the person's words it says what goes, and asks. With nobody at a terminal it needs
// --yes. It takes SE's other folders on the machine too, and says it when a second run finds nothing.
func TestRemoveAsksAndTakesEveryFolder(t *testing.T) {
	x, _ := machine(t)
	x.Own = []string{"/h/state/se", "/h/run/se"}
	run(x, "", "install")
	for p, text := range map[string]string{"/h/state/se/p-1/notes-open": "2", "/h/state/se/q-1/notes-open": "1", "/h/run/se/hub.json": "x", "/h/state/other/a": "x"} {
		if err := x.Files.Write(p, []byte(text), files.Installer); err != nil {
			t.Fatal(err)
		}
	}
	const what = "deletes 3 open notes and all in /h/.se, /h/.claude/skills/se, /h/state/se, /h/run/se"
	stays := func(why string) {
		t.Helper()
		if _, err := x.Files.Read("/h/state/se/p-1/notes-open"); err != nil {
			t.Fatalf("%s: the notes went: %v", why, err)
		}
		if l, _ := readLock(x); l.SE == "" {
			t.Fatalf("%s: SE went", why)
		}
	}
	if a, said := run(x, "n\n", "remove"); a.Kind != cli.Done || a.Result != "nothing is removed" || !strings.Contains(said, what) {
		t.Errorf("no: %+v %q", a, said)
	}
	stays("no")
	p := x.Programs.(*programs.Fake)
	p.Headless = true
	if a, _ := run(x, "y\n", "remove"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, what) || a.Note.Remedy != "RUNME setup remove --yes" {
		t.Errorf("no terminal: %+v", a)
	}
	p.Headless = false
	stays("no terminal")
	if a, _ := run(x, "y\n", "remove"); a.Kind != cli.Done || !strings.Contains(a.Result, "settings, logs and notes") {
		t.Fatalf("yes: %+v", a)
	}
	for _, dir := range append(x.Own, x.Install) {
		if names, err := x.Files.List(dir); err == nil {
			t.Errorf("%s stays with %q", dir, names)
		}
	}
	if _, err := x.Files.Read("/h/state/other/a"); err != nil {
		t.Errorf("a file of another program: %v", err)
	}
	if a, said := run(x, "", "remove"); a.Kind != cli.Done || a.Result != "SE is not installed; nothing of it is left" || said != "" {
		t.Errorf("the second remove: %+v %q", a, said)
	}
}
