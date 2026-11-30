package start_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"se/components/start"
	"se/components/template"
)

// The refresh, `se refresh` (docs/start.md "Start and refresh"): on the git simulation's
// repositories, SE's trial start, Claude Code's command line and SE's finder's lock the programs'
// fake.

const (
	seRemote   = "https://git.example.org/team/se.git"
	libRemote  = "https://git.example.org/team/lib.git"
	toolRemote = "https://git.example.org/team/tool.git"
)

// mover is the fake of the programs a move runs: the trial's start, its tree's `se_start.py ...
// status --offline` (trialTree), which greets with the
// version its tree's se.toml sets or fails as its BROKEN file says; `se_modules.py lock`, which
// writes the lock; Claude Code's command line, claude; SE's finder and upgrade guide, finder.
type mover struct {
	t      *testing.T
	claude func(args []string) (string, string, int)
	finder func(dir string, argv []string) (string, string, int)
	calls  [][]string
}

// trialTree is the SE tree whose trial entrance argv runs, `<se>/scripts/se_start.py --cache <file>
// [--root <project>] status --offline` as released SEs run it; "" for any other command.
func trialTree(argv []string) string {
	for i, a := range argv {
		if strings.HasSuffix(a, "/scripts/se_start.py") && len(argv) > i+2 && argv[len(argv)-2] == "status" &&
			argv[len(argv)-1] == "--offline" && argv[i+1] == "--cache" {
			return filepath.FromSlash(strings.TrimSuffix(a, "/scripts/se_start.py"))
		}
	}
	return ""
}

func after(argv []string, flag string) string {
	for i, a := range argv[:len(argv)-1] {
		if a == flag {
			return argv[i+1]
		}
	}
	return ""
}

func (m *mover) run(_ context.Context, dir string, argv []string) (string, string, int, error) {
	m.calls = append(m.calls, argv)
	switch {
	case trialTree(argv) != "":
		se := trialTree(argv)
		if broken, err := os.ReadFile(filepath.Join(se, "BROKEN")); err == nil {
			return "", string(broken), 1, nil
		}
		v, _, _ := start.CheckoutVersion(se)
		return "SE " + v.String() + " started\n", "", 0, nil
	case argv[0] == "claude" && m.claude != nil:
		out, errs, code := m.claude(argv[1:])
		return out, errs, code, nil
	case argv[0] == "claude":
		return "", "", -1, errors.New(`exec: "claude": executable file not found in $PATH`)
	case len(argv) > 3 && argv[len(argv)-4] == "lock":
		root := after(argv, "--root")
		locked, _ := template.Lock(root)
		locked[argv[len(argv)-3]] = [2]string{argv[len(argv)-2], argv[len(argv)-1]}
		writeLock(m.t, root, locked)
		return "", "", 0, nil
	case m.finder != nil:
		out, errs, code := m.finder(dir, argv)
		return out, errs, code, nil
	}
	return "", "", 1, errors.New("unexpected command " + strings.Join(argv, " "))
}

func writeLock(t *testing.T, root string, entries map[string][2]string) {
	var names []string
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	text := "# The lock.\n"
	for _, name := range names {
		text += "\n[components." + name + "]\nversion = \"" + entries[name][0] + "\"\nref = \"" + entries[name][1] + "\"\n"
	}
	write(t, filepath.Join(root, "se.lock"), text)
}

// repos is the Python suite's fixture: an se remote with v1.0.0, v1.1.0 and v2.0.0 and a clone of
// it on main at v1.0.0; component remotes lib (v1.0.0, v1.1.0, v2.0.0) and tool (v1.0.0 only); a
// project locked at lib 1.0.0 and tool 1.0.0, both placed, and mine a local path.
type repos struct {
	t                         *testing.T
	git                       *sim
	se, project, config, base string
	upstream, lib             *simRepo
	programs                  *mover
	env                       map[string]string
	atLock                    int // the finder's `sync --quiet` runs, which places the cached locks
}

func newRepos(t *testing.T) *repos {
	base, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("HOME", filepath.Join(base, "home"))
	t.Setenv("USERPROFILE", filepath.Join(base, "home"))
	r := &repos{t: t, git: newSim(t), base: base, se: filepath.Join(base, "se"), project: filepath.Join(base, "project"),
		config: filepath.Join(base, "local.toml"), env: map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(base, "claude")}}
	r.programs = &mover{t: t}
	r.upstream = r.git.repo(seRemote)
	for _, v := range []string{"1.0.0", "1.1.0", "2.0.0"} {
		r.git.release(r.upstream, v, nil)
	}
	se := r.git.clone(seRemote, r.se)
	se.heads["main"] = r.upstream.tags["v1.0.0"]
	r.git.move(se, se.heads["main"])
	r.lib = r.git.repo(libRemote)
	for _, v := range []string{"1.0.0", "1.1.0", "2.0.0"} {
		r.git.release(r.lib, v, nil)
	}
	tool := r.git.repo(toolRemote)
	r.git.release(tool, "1.0.0", nil)
	locked := map[string][2]string{}
	for name, url := range map[string]string{"lib": libRemote, "tool": toolRemote} {
		clone := r.git.clone(url, filepath.Join(r.project, ".se", "modules", name))
		clone.branch = ""
		r.git.move(clone, r.git.urls[url].tags["v1.0.0"])
		locked[name] = [2]string{"1.0.0", clone.head}
	}
	local := filepath.Join(base, "local-lib")
	write(t, filepath.Join(local, "se.toml"), "[project]\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(r.project, "se.toml"), "[components.lib]\nversion = \"^1\"\n\n[components.tool]\nversion = \"^1\"\n\n[components.mine]\nversion = \"^0.1\"\n")
	writeLock(t, r.project, locked)
	write(t, r.config, "[paths]\nmine = \""+filepath.ToSlash(local)+"\"\n")
	return r
}

func (r *repos) world() start.World {
	return start.World{Now: func() float64 { return 1_000_000 }, Run: r.programs.run, Env: func(name string) string { return r.env[name] },
		Spawn: func(string, []string) error { return errors.New("no spawn") }, Self: "/bin/se"}
}

func (r *repos) request() start.Request {
	return start.Request{SE: r.se, Root: r.project, Local: r.config, Cache: filepath.Join(r.base, "cache.json")}
}

func (r *repos) refresh() ([]string, bool) {
	return start.Refresh(ctx, r.world(), r.request())
}

func (r *repos) lock() map[string][2]string {
	locked, err := template.Lock(r.project)
	if err != nil {
		r.t.Fatal(err)
	}
	return locked
}

func version(t *testing.T, dir string) string {
	v, _, err := start.CheckoutVersion(dir)
	if err != nil {
		t.Fatal(err)
	}
	return v.String()
}

func anyLine(lines []string, test func(string) bool) bool {
	for _, line := range lines {
		if test(line) {
			return true
		}
	}
	return false
}

func TestRefreshMovesOnlyWhatIsDueAndTwiceIsANoOp(t *testing.T) {
	r := newRepos(t)
	before := r.lock()
	lines, ok := r.refresh()
	if !ok {
		t.Fatal(lines)
	}
	equal(t, lines, []string{
		`SE: 2.0.0 is outside SE's major 1; not applied; to take it, install SE 2.0.0 again as docs/install.md "Install" says, then follow SE's docs/upgrading.md, section "SE 2"`,
		"SE: 1.0.0 (" + r.upstream.tags["v1.0.0"][:7] + ") -> 1.1.0",
		`lib: 2.0.0 is outside ^1; not applied; to take it, set version = "^2.0" in [components.lib] of ` + filepath.ToSlash(filepath.Join(r.project, "se.toml")) +
			", then run: uv run --no-project python " + filepath.ToSlash(r.se) + "/scripts/se_modules.py update lib",
		"lib: 1.0.0 -> 1.1.0 (se.lock, a local cache)",
		"mine: local, not touched"})
	lock := r.lock()
	equal(t, lock["lib"], [2]string{"1.1.0", r.lib.tags["v1.1.0"]})
	equal(t, lock["tool"], before["tool"])
	equal(t, r.git.repos[filepath.Join(r.project, ".se", "modules", "lib")].head, lock["lib"][1])
	equal(t, version(t, r.se), "1.1.0")
	equal(t, r.git.repos[r.se].branch, "main") // fast-forwarded, still on main
	if !has(r.git.calls, "worktree remove --force") {
		t.Fatal("the trial worktrees are removed")
	}
	again, ok := r.refresh()
	if !ok || again[0] != "Everything is up to date; nothing moved." || anyLine(again, func(l string) bool { return strings.Contains(l, "->") }) {
		t.Fatal(again)
	}
	if c := start.ReadCache(filepath.Join(r.base, "cache.json")); c.CheckedAt == nil {
		t.Fatal("the greeting after a refresh shows the new state")
	}
}

func TestADueVersionThatFailsItsTrialLeavesTheOldOneInUse(t *testing.T) {
	r := newRepos(t)
	r.git.release(r.lib, "1.2.0", nil, "1.0.0") // its se.toml names another version
	before := r.lock()["lib"]
	lines, ok := r.refresh()
	if ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "lib: not refreshed, 1.0.0 stays in use: module lib v1.2.0: v1.2.0 sets version 1.0.0 in its se.toml")
	equal(t, lines[len(lines)-1], "Try again with: se refresh --se "+filepath.ToSlash(r.se))
	equal(t, r.lock()["lib"], before)
	equal(t, r.git.repos[filepath.Join(r.project, ".se", "modules", "lib")].head, before[1])
	lineWith(t, lines, "SE: 1.0.0 ("+r.upstream.tags["v1.0.0"][:7]+") -> 1.1.0") // the rest moves
}

func TestAnSEVersionThatDoesNotStartIsNotSwitchedTo(t *testing.T) {
	r := newRepos(t)
	r.git.release(r.upstream, "1.2.0", map[string]string{"BROKEN": "broken start\n"})
	head := r.git.repos[r.se].head
	lines, ok := r.refresh()
	if ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "SE: not refreshed, 1.0.0 stays in use: SE v1.2.0 does not start: broken start")
	equal(t, r.git.repos[r.se].head, head)
}

func TestADevelopmentCheckoutOfSEIsLeftAlone(t *testing.T) {
	r := newRepos(t)
	r.git.repos[r.se].dirty = true
	lines, ok := r.refresh()
	if ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "SE: not refreshed, 1.0.0 stays in use: the se checkout "+r.se+" has local changes; commit or discard them")
}

// installed is a copy of the se remote at tag without git, as an installer leaves it.
func (r *repos) installed(tag, where string) string {
	for name, text := range r.git.commits[r.upstream.tags[tag]].files {
		write(r.t, filepath.Join(where, filepath.FromSlash(name)), text)
	}
	write(r.t, filepath.Join(where, ".claude-plugin", "plugin.json"), `{"name": "se", "repository": "`+seRemote+`"}`)
	return where
}

// claudeRecord is Claude Code's command line on a fake record: `plugin list --json` reads it;
// `plugin update` installs the se remote at serves as a new versioned copy and rewrites the record.
type claudeRecord struct {
	r      *repos
	record string
	serves string
	calls  [][]string
}

func (c *claudeRecord) answer(args []string) (string, string, int) {
	c.calls = append(c.calls, args)
	data, _ := os.ReadFile(c.record)
	switch strings.Join(args[:2], " ") {
	case "plugin list":
		return string(data), "", 0
	case "plugin update":
		var entries []map[string]any
		json.Unmarshal(data, &entries)
		for _, e := range entries {
			if e["id"] == args[2] {
				path := c.r.installed(c.serves, filepath.Join(filepath.Dir(e["installPath"].(string)), strings.TrimPrefix(c.serves, "v")))
				e["installPath"], e["version"] = path, strings.TrimPrefix(c.serves, "v")
			}
		}
		write(c.r.t, c.record, jsonOf(entries))
		return `{"ok": true}`, "", 0
	}
	return "", "unknown command", 1
}

func (r *repos) asPlugin(serves string) *claudeRecord {
	cache := filepath.Join(r.base, "claude", "plugins", "cache", "se", "se")
	delete(r.git.repos, r.se)
	r.se = r.installed("v1.0.0", filepath.Join(cache, "1.0.0"))
	c := &claudeRecord{r: r, record: filepath.Join(r.base, "claude", "plugins", "installed_plugins.json"), serves: serves}
	write(r.t, c.record, jsonOf([]map[string]any{{"id": "se@se", "version": "1.0.0", "scope": "user", "enabled": true, "installPath": r.se}}))
	r.programs.claude = c.answer
	return c
}

func TestAnInstalledPluginIsUpdatedThroughClaudeCode(t *testing.T) {
	r := newRepos(t)
	c := r.asPlugin("v1.1.0")
	lines, ok := r.refresh()
	if !ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "SE: 1.0.0 -> 1.1.0 (claude plugin update se@se; restart Claude Code to load it)")
	if !anyLine(func() []string {
		var out []string
		for _, a := range c.calls {
			out = append(out, strings.Join(a, " "))
		}
		return out
	}(), func(l string) bool { return l == "plugin update se@se --scope user --json" }) {
		t.Fatal(c.calls)
	}
	var entries []map[string]any
	data, _ := os.ReadFile(c.record)
	json.Unmarshal(data, &entries)
	equal(t, entries[0]["version"], "1.1.0")
	equal(t, version(t, entries[0]["installPath"].(string)), "1.1.0")
}

func TestAnUpdatedPluginThatDoesNotStartLeavesTheOldInstallInUse(t *testing.T) {
	r := newRepos(t)
	r.git.release(r.upstream, "1.2.0", map[string]string{"BROKEN": "broken start\n"})
	c := r.asPlugin("v1.2.0")
	record, _ := os.ReadFile(c.record)
	lines, ok := r.refresh()
	if ok {
		t.Fatal(lines)
	}
	line := lineWith(t, lines, "SE: not refreshed, 1.0.0 stays in use: ")
	if !strings.Contains(line, "SE v1.2.0 does not start: broken start") || !strings.Contains(line, "is back in") {
		t.Fatal(line)
	}
	now, _ := os.ReadFile(c.record)
	equal(t, string(now), string(record))
}

func TestACloudSetupScriptCloneIsPulledLikeACheckout(t *testing.T) {
	r := newRepos(t)
	r.upstream.heads["release"] = r.upstream.tags["v1.0.0"]
	r.upstream.branch = "release" // the clone takes the default branch
	r.upstream.head = r.upstream.tags["v1.0.0"]
	delete(r.git.repos, r.se)
	r.se = filepath.Join(r.base, "home", ".claude", "skills", "se")
	r.git.clone(seRemote, r.se)
	lines, ok := r.refresh()
	if !ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "SE: 1.0.0 ("+r.upstream.tags["v1.0.0"][:7]+") -> 1.1.0")
	equal(t, version(t, r.se), "1.1.0")
	equal(t, r.git.repos[r.se].branch, "release")
}

func TestACopilotCopyNamesTheOneCommandAndWhy(t *testing.T) {
	r := newRepos(t)
	c := r.asPlugin("v1.1.0")
	write(t, c.record, "[]") // Claude Code has no plugin here
	r.se = r.installed("v1.0.0", filepath.Join(r.base, "copilot", "se"))
	lines, ok := r.refresh()
	if !ok {
		t.Fatal(lines)
	}
	line := lineWith(t, lines, "SE: 1.0.0 -> 1.1.0 is due, but ")
	if !strings.Contains(line, "only VS Code can update") || !strings.Contains(line, "Chat: Install Plugin from Source") {
		t.Fatal(line)
	}
	equal(t, version(t, r.se), "1.0.0")
	for _, a := range c.calls {
		if a[1] == "update" {
			t.Fatal(c.calls)
		}
	}
}

func TestSEAtALocalPathIsNeverTouched(t *testing.T) {
	r := newRepos(t)
	data, _ := os.ReadFile(r.config)
	write(t, r.config, string(data)+"se = \""+filepath.ToSlash(r.se)+"\"\n")
	head := r.git.repos[r.se].head
	lines, ok := r.refresh()
	if !ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "SE: local, not touched")
	if anyLine(lines, func(l string) bool { return strings.HasPrefix(l, "SE: ") && strings.Contains(l, "->") }) {
		t.Fatal(lines)
	}
	equal(t, r.git.repos[r.se].head, head)
}

// A release is trial-started through its own entrance, as every released SE trial-starts it: its
// tree's `se_start.py --cache <file> --root <project> status --offline` (v21.0.0's `_starts`),
// which runs that release's own binary, never the running one.
func TestASEReleaseIsTrialStartedThroughItsOwnEntranceAsReleasedSEsRunIt(t *testing.T) {
	r := newRepos(t)
	if lines, ok := r.refresh(); !ok {
		t.Fatal(lines)
	}
	var trials [][]string
	for _, call := range r.programs.calls {
		if trialTree(call) != "" {
			trials = append(trials, call)
		}
	}
	if len(trials) == 0 {
		t.Fatal("no trial start ran")
	}
	argv := trials[0]
	at := trialTree(argv)
	equal(t, argv[:6], []string{"uv", "run", "--no-project", "--python", ">=" + start.PythonVersion, "python"})
	equal(t, argv[6:8], []string{filepath.ToSlash(filepath.Join(at, "scripts", "se_start.py")), "--cache"})
	equal(t, argv[9:], []string{"--root", r.project, "status", "--offline"})
}
