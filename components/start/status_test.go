package start_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kern/v4/git"
	"se/components/start"
)

// The start's status, the session's greeting: on a fixture plugin and project on disk, git the
// door's scripted origins, every program the world's fake, the cache a file the test seeds as
// `se start-check` writes it.

const (
	seURL   = "https://git.example.org/team/se.git"
	libURL  = "https://git.example.org/team/lib.git"
	toolURL = "https://git.example.org/team/tool.git"
	obsURL  = "https://git.example.org/team/obs.git"
	deepURL = "https://git.example.org/team/deep.git"
	aSHA    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// origins answers `git remote get-url origin` of each clone a test names; any other command fails.
type origins map[string]string

func (o origins) Run(_ context.Context, c git.Command) (string, error) {
	if strings.Join(c.Args, " ") == "remote get-url origin" {
		if url, ok := o[c.Dir]; ok {
			return url + "\n", nil
		}
	}
	return "", &git.Error{Command: c, Code: 2, Stderr: "error: No such remote 'origin'", Err: errors.New("exit status 2")}
}

// checkouts answers origins as they do, and `git config --get core.hooksPath` of each checkout
// hooks names; unset elsewhere.
type checkouts struct {
	origins
	hooks map[string]string
}

func (c checkouts) Run(ctx context.Context, cmd git.Command) (string, error) {
	if strings.Join(cmd.Args, " ") == "config --get core.hooksPath" {
		if path, ok := c.hooks[cmd.Dir]; ok {
			return path + "\n", nil
		}
		return "", &git.Error{Command: cmd, Code: 1, Err: errors.New("exit status 1")}
	}
	return c.origins.Run(ctx, cmd)
}

// loaders is the fake of the programs the greeting runs: SE's finder places SE's tree (refusing
// with refusal), obs's probe answers obs and installed, `obs-components install` installs one that
// offered holds, an adapter's --help answers 0 unless broken names it, kern's status answers
// answer per checkout. It records each command.
type loaders struct {
	refusal         string
	obs             string // "": obs does not import
	installed       map[string]any
	offered, broken []string
	answer          func(root string) any
	calls           [][]string
	envs            [][]string // each call's variables over the process's (start.Env), as calls
	asked           [][2]string
}

func newLoaders() *loaders {
	return &loaders{obs: "10.3.2", installed: map[string]any{"obs-html": obsHTML()},
		answer: func(string) any { return map[string]any{"state": "running", "health": map[string]any{"pid": 7}} }}
}

func obsHTML() map[string]any {
	return map[string]any{"version": "0.5.2", "kind": "adapter", "folder": "/obs/obs-html", "command": []any{"uv", "run", "obs-html"}}
}

func holds(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}
	return false
}

func (l *loaders) run(ctx context.Context, dir string, argv []string) (string, string, int, error) {
	if !(len(argv) > 2 && argv[1] == "status" && argv[2] == "--root") {
		l.envs = append(l.envs, start.Env(ctx))
	}
	switch {
	case len(argv) > 2 && argv[1] == "status" && argv[2] == "--root":
		l.asked = append(l.asked, [2]string{argv[0], argv[3]})
		answer := l.answer(argv[3])
		if answer == nil {
			return "", "", 1, nil
		}
		data, _ := json.Marshal(answer)
		return string(data) + "\n", "", 0, nil
	case strings.HasSuffix(strings.Join(argv, " "), "sync --quiet"):
		l.calls = append(l.calls, argv)
		if l.refusal != "" {
			return "", "error: " + l.refusal + "\n", 1, nil
		}
		return "", "", 0, nil
	}
	l.calls = append(l.calls, argv)
	if len(argv) > 2 && argv[len(argv)-2] == "-c" && argv[len(argv)-1] == start.ObsProbe {
		if l.obs == "" {
			return "", "ModuleNotFoundError: No module named 'obs'\n", 1, nil
		}
		data, _ := json.Marshal(map[string]any{"obs": l.obs, "installed": l.installed})
		return string(data) + "\n", "", 0, nil
	}
	if holds(argv, "obs-components") {
		name, version := argv[len(argv)-2], argv[len(argv)-1]
		if !holds(l.offered, name) {
			return "", "obs-components: install: " + name + ": no remote offers it\n", 1, nil
		}
		l.installed[name] = map[string]any{"version": version, "kind": "adapter", "folder": "/obs/" + name, "command": []any{"uv", "run", name}}
		return "obs-components: installed " + name + " " + version + " (adapter)\n", "", 0, nil
	}
	if argv[len(argv)-1] == "--help" {
		if holds(l.broken, argv[2]) {
			return "", "ImportError: broken\n", 1, nil
		}
		return "usage: ...\n", "", 0, nil
	}
	return "", "", 1, fmt.Errorf("unexpected loader command %q", argv)
}

type fixture struct {
	t                          *testing.T
	se, project, config, cache string
	now                        float64
	spawned                    [][]string
	loaders                    *loaders
	live                       start.Object
	env                        map[string]string
	origins                    origins
	hooks                      map[string]string // each checkout's core.hooksPath
	probes                     []start.Probe     // the battery's; none unless a test names them
}

func (f *fixture) world() start.World {
	return start.World{
		Now:   func() float64 { return f.now },
		Spawn: func(_ string, argv []string) error { f.spawned = append(f.spawned, argv); return nil },
		Run:   f.loaders.run,
		Live:  func(context.Context, string) start.Object { return f.live },
		Env:   func(name string) string { return f.env[name] },
		Self:  "/bin/se",
		Probe: func() []start.Probe { return f.probes },
	}
}

// plugin is a fixture plugin: three agents (SE and two sub-agents) and two skills in its layout.
func plugin(t *testing.T, path, version string) {
	write(t, filepath.Join(path, "se.toml"), "[project]\nversion = \""+version+"\"\ndocs_url = \"https://docs.example.com/se/\"\n")
	for _, name := range []string{"se", "integrator", "worker"} {
		write(t, filepath.Join(path, "agents", name+".md"), "---\nname: "+name+"\n---\n")
	}
	for _, name := range []string{"catch-up", "decision"} {
		write(t, filepath.Join(path, "skills", name, "SKILL.md"), "---\nname: "+name+"\n---\n")
	}
	write(t, filepath.Join(path, "skills", "decision", "example.md"), "not a skill\n")
	for _, name := range []string{"boot-report.md", "boot-details.md"} {
		report, err := os.ReadFile(filepath.Join("..", "..", "templates", name))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(path, "templates", name), string(report))
	}
}

// setup is the Python suite's fixture: SE 1.2.0 at its origin, a project with lib (^1.2, locked
// 1.2.0), tool (~2.0.1, locked 2.0.3), mine (a local path at 3.1.0) and obs (a commit pin), each
// placed clone found at its origin.
func setup(t *testing.T) *fixture {
	t.Helper()
	base, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("HOME", filepath.Join(base, "home"))
	t.Setenv("USERPROFILE", filepath.Join(base, "home"))
	f := &fixture{t: t, se: filepath.Join(base, "se"), project: filepath.Join(base, "project"),
		config: filepath.Join(base, "local.toml"), cache: filepath.Join(base, "cache.json"), now: 1_000_000,
		loaders: newLoaders(), env: map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(base, "claude-home")}, origins: origins{}, hooks: map[string]string{}}
	plugin(t, f.se, "1.2.0")
	write(t, filepath.Join(f.se, ".git", "HEAD"), "")
	f.origins[f.se] = seURL
	local := filepath.Join(base, "local-lib")
	write(t, filepath.Join(local, "se.toml"), "[project]\nversion = \"3.1.0\"\n")
	write(t, filepath.Join(f.project, "se.toml"), "\n[components.lib]\nversion = \"^1.2\"\n\n[components.tool]\nversion = \"~2.0.1\"\n\n[components.mine]\nversion = \"^3\"\n\n[components.obs]\nref = \""+aSHA+"\"\n")
	write(t, filepath.Join(f.project, "se.lock"), "\n[components.lib]\nversion = \"1.2.0\"\nref = \""+aSHA+"\"\n\n[components.tool]\nversion = \"2.0.3\"\nref = \""+aSHA+"\"\n")
	for _, name := range []string{"lib", "tool", "obs", "deep", "mine"} {
		f.clone(f.project, name)
	}
	write(t, f.config, "[paths]\nmine = \""+filepath.ToSlash(local)+"\"\n")
	t.Cleanup(git.Use(checkouts{f.origins, f.hooks}))
	return f
}

// clone places the clone of name under root's .se/modules, found at its origin.
func (f *fixture) clone(root, name string) {
	dir := filepath.Join(root, ".se", "modules", name)
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		f.t.Fatal(err)
	}
	f.origins[dir] = "https://git.example.org/team/" + name + ".git"
}

// seed writes the cache an earlier check left, at the fixture's now: each url's tags, and work.
func (f *fixture) seed(tags map[string][]string, work any) {
	remotes := map[string]any{}
	for url, list := range tags {
		var versions [][3]int
		for _, tag := range list {
			v, _ := start.ParseVersion(strings.TrimPrefix(tag, "v"))
			versions = append(versions, v)
		}
		remotes[url] = map[string]any{"versions": versions}
	}
	f.writeCache(map[string]any{"checked_at": f.now, "started_at": nil, "remotes": remotes, "work": work, "components": nil})
}

func (f *fixture) writeCache(data map[string]any) {
	text, _ := json.Marshal(data)
	write(f.t, f.cache, string(text))
}

// checked is the cache of the Python suite's check: every remote's tags as setup holds them.
func (f *fixture) checked() {
	f.seed(map[string][]string{seURL: {"v1.2.0", "v1.3.0", "v2.0.0"}, libURL: {"v1.2.0", "v1.4.1", "v2.0.0"},
		toolURL: {"v2.0.3", "v2.1.0"}, obsURL: {"v0.9.0"}}, nil)
}

func (f *fixture) request(mode string, args ...string) start.StatusRequest {
	req := start.StatusRequest{SE: f.se, Root: f.project, Local: f.config, Cache: f.cache, Host: "claude", Offline: true}
	switch mode {
	case "greeting": // with the details, which most tests read; brief is the report alone
		req.Greeting, req.Full = true, true
	case "brief":
		req.Greeting = true
	case "hook":
		req.Hook, req.Full = true, true
	}
	for i := 0; i < len(args); i += 2 {
		switch args[i] {
		case "--kern-bin":
			req.KernBin = args[i+1]
		case "--kern-failed":
			req.KernFailed = args[i+1]
		case "--kern-off":
			req.KernOff = args[i+1]
		case "--host":
			req.Host = args[i+1]
		case "--note":
			req.Notes = append(req.Notes, args[i+1])
		case "--root":
			req.Root = args[i+1]
		case "--online":
			req.Offline = false
			i--
		}
	}
	return req
}

func (f *fixture) status(req start.StatusRequest) string {
	f.t.Helper()
	out, code := start.Status(ctx, f.world(), req)
	if code != 0 {
		f.t.Fatalf("exit code %d: %s", code, out)
	}
	return out
}

// said is the start report, then what the start found for the session alone, as --greeting
// prints them.
func (f *fixture) said(args ...string) []string {
	f.t.Helper()
	return strings.Split(f.status(f.request("greeting", args...)), "\n")
}

// report and session split the greeting's lines at the heading of what the session alone gets.
func split(lines []string) (report, session []string) {
	for i, line := range lines {
		if line == "For the session, not part of the report:" {
			return lines[:i-1], lines[i+1:]
		}
	}
	return lines, nil
}

// head is the report down to its update line: what comes before its versions and self-tests.
func head(report []string) []string {
	for i, line := range report {
		if line == "Versions:" {
			return report[:i-1]
		}
	}
	return report
}

// updateLine is the report's update line, the last above its versions.
func updateLine(report []string) string {
	h := head(report)
	return h[len(h)-1]
}

func (f *fixture) hook(args ...string) map[string]any {
	f.t.Helper()
	var data map[string]any
	out := f.status(f.request("hook", args...))
	if err := json.Unmarshal([]byte(out), &data); err != nil {
		f.t.Fatalf("%v: %s", err, out)
	}
	return data
}

func context_(data map[string]any) string {
	if text, ok := data["additionalContext"].(string); ok {
		return text
	}
	return data["hookSpecificOutput"].(map[string]any)["additionalContext"].(string)
}

func (f *fixture) report() start.Report {
	return start.ReadStatus(ctx, f.world(), f.se, f.project, f.config, f.cache, false)
}

func states(r start.Report) map[string]start.State {
	found := map[string]start.State{}
	for _, s := range r.States {
		found[s.Item.Name] = s
	}
	return found
}

func lineWith(t *testing.T, lines []string, prefix string) string {
	t.Helper()
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	t.Fatalf("no line %q in %q", prefix, lines)
	return ""
}

func filtered(lines []string, prefixes ...string) []string {
	var out []string
	for _, line := range lines {
		for _, p := range prefixes {
			if strings.HasPrefix(line, p) {
				out = append(out, line)
				break
			}
		}
	}
	return out
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

// Requirement 1: counts from what loaded.

func TestTheCountsComeFromTheFixturePlugin(t *testing.T) {
	f := setup(t)
	write(t, filepath.Join(f.se, "skills", "work-model", "references", "rules.md"), "# Rules\n\n### gen-001 Mechanize first\n\n### pub-002 A generic identity\n")
	write(t, filepath.Join(f.se, "skills", "a-note", "SKILL.md"), "---\nname: a-note\ndescription: 'A note.'\n---\n<!-- Code generated by se_plugin.py build from guidance/a-note.md. DO NOT EDIT. -->\n")
	docs := "https://docs.example.com/se/"
	equal(t, f.said()[:5], []string{"SE 1.2.0 started", "[2 skills](" + docs + "#docs-skills)", "[3 rules](" + docs + "#docs-rules)",
		"[2 sub-agents](" + docs + "#docs-sub-agents)", "[Documentation](" + docs + ")"})
}

func TestTheCountsOfSEsOwnLayoutAreItsRegistries(t *testing.T) {
	// The live layout: counted from the registries on disk, never written down.
	c := start.CountsOf(filepath.Join("..", ".."))
	if c.Skills == 0 || c.Rules == 0 || c.Subagents == 0 {
		t.Fatalf("counts %+v", c)
	}
}

// Requirement 1: each component's state.

func TestUpToDateOutOfDateNewerMajorLocalPathAndCommitPin(t *testing.T) {
	f := setup(t)
	f.checked()
	s := states(f.report())
	v := func(a, b, c int) *start.Version { return &start.Version{a, b, c} }
	equal(t, [2]any{s["tool"].Due, s["tool"].Outside}, [2]any{(*start.Version)(nil), v(2, 1, 0)}) // ~2.0.1 admits 2.0.x
	equal(t, [2]any{s["lib"].Due, s["lib"].Outside}, [2]any{v(1, 4, 1), v(2, 0, 0)})
	equal(t, [2]any{s["SE"].Due, s["SE"].Outside}, [2]any{v(1, 3, 0), v(2, 0, 0)})
	equal(t, [2]any{s["mine"].Item.Kind, s["mine"].Item.Version}, [2]any{"local", v(3, 1, 0)})
	equal(t, [2]any{s["obs"].Due, s["obs"].Latest}, [2]any{(*start.Version)(nil), v(0, 9, 0)})
	lines := strings.Split(f.status(f.request("")), "\n")
	if !strings.HasPrefix(lineWith(t, lines, "tool:"), `tool: in use 2.0.3; latest 2.1.0; up to date; 2.1.0 is outside ~2.0.1, never applied by refresh; to take it, set version = "^2.1" in [components.tool] of `) {
		t.Fatal(lines)
	}
	if !strings.HasPrefix(lineWith(t, lines, "lib:"), `lib: in use 1.2.0; latest 2.0.0; update due to 1.4.1; 2.0.0 is outside ^1.2, never applied by refresh; to take it, set version = "^2.0" in [components.lib] of `) {
		t.Fatal(lines)
	}
	if line := lineWith(t, lines, "mine:"); !strings.HasPrefix(line, "mine: in use 3.1.0 (local path ") || !strings.HasSuffix(line, "local, refresh never touches it") {
		t.Fatal(line)
	}
	lineWith(t, lines, "obs: in use none (pinned to commit aaaaaaa); latest 0.9.0; pinned by commit")
	lineWith(t, lines, "SE: in use 1.2.0; latest 2.0.0; update due to 1.3.0; 2.0.0 is outside SE's major 1, never applied by refresh; to take it, install SE 2.0.0 again as docs/install.md \"Install\" says, then follow SE's docs/upgrading.md, section \"SE 2\"")
	lineWith(t, lines, "Refresh: se refresh --se "+filepath.ToSlash(f.se))
	equal(t, lines[1], "Update check: 0 min ago")
}

func TestTheReportIsItsTemplateFilledATableOfEveryComponentAndTheOneUpdateLine(t *testing.T) {
	// The person's shape of 23 Nov: no paths, no `uv run`, no per-module lines; one update line.
	f := setup(t)
	f.checked()
	report, _ := split(f.said())
	equal(t, head(report)[5:], []string{"", "| component | loaded | newest |", "|---|---|---|",
		"| SE | 1.2.0 | 2.0.0 |", "| lib | 1.2.0 | 2.0.0 |", "| tool | 2.0.3 | 2.1.0 |",
		"| mine | 3.1.0 | local |", "| obs | none | 0.9.0 |", "", "To update: /se:update"})
	text := strings.Join(report, "\n")
	if strings.Contains(text, "uv run") || strings.Contains(text, filepath.ToSlash(f.se)) {
		t.Fatal(text)
	}
}

func TestAnSESeveralMajorsBehindIsOneRowAndTheOneUpdateLine(t *testing.T) {
	// SE 5.x with SE 12 released: SE's row names both, and the one update line takes it.
	f := setup(t)
	plugin(t, f.se, "5.134.2")
	write(t, filepath.Join(f.project, "se.toml"), "") // a project of no components: SE's row alone
	write(t, filepath.Join(f.project, "se.lock"), "")
	f.seed(map[string][]string{seURL: {"v5.134.2", "v11.1.0", "v12.0.0"}}, nil)
	report, _ := split(f.said())
	equal(t, head(report)[len(head(report))-4:], []string{"|---|---|---|", "| SE | 5.134.2 | 12.0.0 |", "", "To update: /se:update"})
	lines := strings.Split(f.status(f.request("")), "\n")
	lineWith(t, lines, `SE: in use 5.134.2; latest 12.0.0; up to date; 12.0.0 is outside SE's major 5, never applied by refresh; to take it, install SE 12.0.0 again as docs/install.md "Install" says, then follow SE's docs/upgrading.md, sections "SE 6" to "SE 12", in order`)
}

func TestAProjectPinOfSEIsNamedWithItsRemovalAndTheReportStillAppears(t *testing.T) {
	// A project holds no SE pin (docs/method.md "The pin"): the start names the removal, never a
	// rename, and goes on (SE#1767's comment from obs-html#58).
	f := setup(t)
	write(t, filepath.Join(f.project, "se.toml"), "[modules.se]\nurl = \"../SE.git\"\nversion = \"^5.0\"\n")
	f.seed(map[string][]string{seURL: {"v1.2.0"}}, nil)
	text := strings.Join(f.said(), "\n")
	if !strings.Contains(text, "a project holds no SE pin") || !strings.Contains(text, "remove [modules.se] and its entry in se.lock") || strings.Contains(text, "rename") {
		t.Fatal(text)
	}
}

func TestAnUpToDateReportSaysSoInItsLastLineAndTheSessionGetsNothing(t *testing.T) {
	f := setup(t)
	write(t, filepath.Join(f.project, "se.toml"), "[components.lib]\nversion = \"^1.2\"\n\n[components.tool]\nversion = \"~2.0.1\"\n")
	f.seed(map[string][]string{seURL: {"v1.2.0"}, libURL: {"v1.2.0"}, toolURL: {"v2.0.3"}}, nil)
	lines := f.said()
	equal(t, updateLine(lines), "Everything is current.")
	if _, session := split(lines); session != nil {
		t.Fatal(session)
	}
}

func TestAReportBeforeTheFirstCheckSaysTheNewestVersionsAreNotReadYet(t *testing.T) {
	f := setup(t)
	lines := f.said()
	lineWith(t, lines, "| lib | 1.2.0 | unknown |")
	report, _ := split(lines)
	equal(t, updateLine(report), "Newest versions not read yet; the next start shows them.")
}

func TestANestedComponentTheLockHoldsIsARowOfItsOwn(t *testing.T) {
	f := setup(t)
	lock := filepath.Join(f.project, "se.lock")
	data, _ := os.ReadFile(lock)
	write(t, lock, string(data)+"\n[components.deep]\nversion = \"0.3.0\"\nref = \""+aSHA+"\"\n")
	f.seed(map[string][]string{seURL: {"v1.2.0"}, deepURL: {"v0.3.0", "v0.4.0"}}, nil)
	lineWith(t, f.said(), "| deep | 0.3.0 | 0.4.0 |")
}

func manifest(t *testing.T, root, name string) {
	write(t, filepath.Join(root, ".claude-plugin", "plugin.json"), `{"name": "`+name+`"}`)
}

func TestAPluginOlderThanTheSECheckoutItWorksOnIsNamedInOneLine(t *testing.T) {
	// A cloud container restored from a cached snapshot runs an older plugin than the checkout;
	// the start runs from the checkout (SE#1835) and says why the plugin can be older.
	f := setup(t)
	f.seed(current(), nil)
	manifest(t, f.se, "se")
	plugin(t, f.project, "1.4.0")
	manifest(t, f.project, "se")
	os.MkdirAll(filepath.Join(f.project, "scripts"), 0o755)
	_, session := split(f.said())
	equal(t, session, []string{`SE root: this checkout of SE (1.4.0), not the installed SE 1.2.0 the host loaded: every call of the start goes to the checkout, and SE's scripts run from it; the host's plugin is older: in the cloud, a container restored from a cached snapshot, which the environment rebuilds only when its setup script changes (docs/install.md "Cloud sessions")`})
	// Current: the switch alone; a checkout of another plugin: no line.
	plugin(t, f.project, "1.2.0")
	lineWith(t, split2(f.said()), "SE root: this checkout of SE (1.2.0), not the installed SE 1.2.0 the host loaded: every call of the start goes to the checkout, and SE's scripts run from it")
	manifest(t, f.project, "other")
	if _, session := split(f.said()); session != nil {
		t.Fatal(session)
	}
}

func split2(lines []string) []string {
	_, session := split(lines)
	return session
}

func TestTheHandoverFileIsNamedForTheSessionWhereTheCheckoutHoldsOne(t *testing.T) {
	// The catch-up's Close writes .se/handover.md on a local device; the next start names it.
	f := setup(t)
	f.seed(current(), nil)
	if _, session := split(f.said()); session != nil {
		t.Fatal(session)
	}
	handover := write(t, filepath.Join(f.project, ".se", "handover.md"), "## State\n\nAll integrated.\n")
	report, session := split(f.said())
	equal(t, session, []string{"Handover: " + filepath.ToSlash(handover) + ", written by the previous SE session on this machine; read it first: where the work stands and how to resume"})
	if strings.Contains(strings.Join(report, "\n"), "Handover") {
		t.Fatal(report)
	}
}

// Requirement 4: errors say where they come from and the remedy; the greeting still appears.

func TestAFailedCheckIsNamedAndTheGreetingStillAppears(t *testing.T) {
	f := setup(t)
	f.writeCache(map[string]any{"checked_at": f.now, "remotes": map[string]any{
		seURL:  map[string]any{"error": "cannot reach " + seURL + ": Could not resolve host"},
		libURL: map[string]any{"error": "cannot reach " + libURL + ": Could not resolve host"}}})
	lines := f.said()
	equal(t, lines[0], "SE 1.2.0 started")
	lineWith(t, lines, "Update check not done: lib: cannot reach "+libURL+": Could not resolve host; run it by hand to see the cause: se start-check --se "+filepath.ToSlash(f.se))
}

func TestABadManifestIsNamedAndTheGreetingStillAppears(t *testing.T) {
	f := setup(t)
	write(t, filepath.Join(f.project, "se.toml"), "[components.lib]\nurl = 1\n")
	lines := f.said()
	equal(t, lines[0], "SE 1.2.0 started")
	line := lineWith(t, lines, "Update check not done: modules of ")
	if !strings.Contains(line, "url is refused") {
		t.Fatal(line)
	}
}

func TestAnInstalledCopyIsCheckedAgainstItsPluginManifestsRepository(t *testing.T) {
	f := setup(t)
	os.RemoveAll(filepath.Join(f.se, ".git"))
	write(t, filepath.Join(f.se, ".claude-plugin", "plugin.json"), `{"name": "se", "repository": "`+seURL+`"}`)
	f.checked()
	s := states(f.report())["SE"]
	equal(t, [2]any{s.Item.Note, s.Due}, [2]any{"an installed copy", &start.Version{1, 3, 0}})
}

func TestAnInstalledCopyIsCheckedAgainstTheMarketplaceClaudeCodeInstalledItFrom(t *testing.T) {
	f := setup(t)
	os.RemoveAll(filepath.Join(f.se, ".git"))
	claude := f.env["CLAUDE_CONFIG_DIR"]
	write(t, filepath.Join(claude, "plugins", "installed_plugins.json"), `{"plugins": {"se@team": [{"installPath": "`+filepath.ToSlash(f.se)+`"}]}}`)
	write(t, filepath.Join(claude, "plugins", "known_marketplaces.json"), `{"team": {"source": {"source": "git", "url": "`+seURL+`"}}}`)
	f.checked()
	s := states(f.report())["SE"]
	equal(t, [3]any{s.Item.Note, s.Item.URL, s.Due}, [3]any{"an installed copy", seURL, &start.Version{1, 3, 0}})
	write(t, filepath.Join(claude, "plugins", "known_marketplaces.json"), `{"team": {"source": {"source": "github", "repo": "alice/se"}}}`)
	equal(t, states(f.report())["SE"].Item.URL, "https://github.com/alice/se")
}

func TestAnInstalledCopyWithoutARepositoryIsNotChecked(t *testing.T) {
	f := setup(t)
	os.RemoveAll(filepath.Join(f.se, ".git"))
	f.checked()
	s := states(f.report())["SE"]
	equal(t, [2]any{s.Item.URL, s.Due}, [2]any{"", (*start.Version)(nil)})
}

// Requirement 1 and acceptance: status answers from the cache, never the network.

func TestStatusAnswersFromAFreshCacheAndStartsNoCheck(t *testing.T) {
	f := setup(t)
	f.checked()
	r := f.report()
	equal(t, len(f.spawned), 0)
	equal(t, states(r)["lib"].Due, &start.Version{1, 4, 1})
}

func TestAStaleCacheAnswersAtOnceAndChecksInTheBackground(t *testing.T) {
	f := setup(t)
	f.checked()
	f.now += start.MaxAge + 1
	r := f.report()
	equal(t, len(f.spawned), 1)
	argv := f.spawned[0]
	equal(t, argv, []string{"/bin/se", "start-check", "--se", f.se, "--cache", f.cache, "--root", f.project, "--local", f.config})
	equal(t, states(r)["lib"].Due, &start.Version{1, 4, 1}) // the last check's answer meanwhile
	f.report()                                              // a second start while the check runs starts no second one
	equal(t, len(f.spawned), 1)
	if c := start.ReadCache(f.cache); c.StartedAt == nil || *c.StartedAt != f.now || c.CheckedAt == nil {
		t.Fatalf("cache %+v", c)
	}
}

func TestNoCacheYetSaysTheCheckRunsInTheBackground(t *testing.T) {
	f := setup(t)
	lines := f.said("--online")
	equal(t, lines[len(lines)-1], "Update check not done: running in the background; the next start shows its result")
	equal(t, len(f.spawned), 1)
}

func TestOfflineStartsNoCheckAndSaysItDidNotRun(t *testing.T) {
	f := setup(t)
	lines := f.said()
	equal(t, lines[len(lines)-1], "Update check not done: not run yet; the next start shows its result")
	equal(t, len(f.spawned), 0)
}

func TestANewModuleWithoutACachedAnswerStartsACheck(t *testing.T) {
	f := setup(t)
	f.checked()
	write(t, filepath.Join(f.project, "se.toml"), "[components.new]\nversion = \"^1\"\n")
	f.clone(f.project, "new")
	f.report()
	equal(t, len(f.spawned), 1)
}

func TestTheCacheThatStatusWritesReadsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deep", "cache.json")
	at := 5.5
	c := start.Cache{StartedAt: &at, Remotes: start.Object{seURL: map[string]any{"versions": []any{[]any{json.Number("1"), json.Number("2"), json.Number("0")}}}},
		Work: start.Object{"retro": map[string]any{"due": true}}}
	if err := c.Write(path); err != nil {
		t.Fatal(err)
	}
	back := start.ReadCache(path)
	if back.CheckedAt != nil || *back.StartedAt != 5.5 || back.Components != nil || back.Work["retro"].(map[string]any)["due"] != true {
		t.Fatalf("%+v", back)
	}
	equal(t, start.Assess(start.Item{Name: "SE", Kind: "se", Version: &start.Version{1, 2, 0}, URL: seURL}, back.Remotes).Latest, &start.Version{1, 2, 0})
}

// The hook's JSON: the person sees the report, a stop above it; the session gets the rest.
