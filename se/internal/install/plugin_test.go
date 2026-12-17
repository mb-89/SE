package install

import (
	"strings"
	"testing"

	"se/internal/agent/plugin"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/registry"
)

// claudePlugin is where Claude Code loads SE's plugin from on the test machine: the skills folder of its config folder.
const claudePlugin = "/h/.claude/skills/se/"

// wantPlugin gives the plugin as the installer must write it for x.
func wantPlugin(t *testing.T, x sio.IO, version string) map[string][]byte {
	t.Helper()
	reg, err := registry.Default()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, n := range []string{"se.md", "se-prose-review.md"} {
		files[n], _ = release.ReadFile("release/agents/" + n)
	}
	return plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: version, Install: x.Install, Agents: files})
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
	want := wantPlugin(t, x, "7.2.0")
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
	x.Releases.(*releases.Fake).Releases = []string{"7.2.0", "7.3.0"}
	if a, _ := run(x, "y\n", "upgrade"); a.Kind != cli.Done {
		t.Fatalf("upgrade: %+v", a)
	}
	if b, _ := x.Files.Read(claudePlugin + ".claude-plugin/plugin.json"); !strings.Contains(string(b), `"version": "7.3.0"`) {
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
