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

	"kern/git"
	"se/components/start"
)

// The start's status, the session's greeting (scripts/se_start.py `status` until it moved here):
// on a fixture plugin and project on disk, git the door's scripted origins, every program the
// world's fake, the cache a file the test seeds as `se_start.py check` writes it.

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

func (l *loaders) run(_ context.Context, dir string, argv []string) (string, string, int, error) {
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
}

func (f *fixture) world() start.World {
	return start.World{
		Now:   func() float64 { return f.now },
		Spawn: func(_ string, argv []string) error { f.spawned = append(f.spawned, argv); return nil },
		Run:   f.loaders.run,
		Live:  func(context.Context, string) start.Object { return f.live },
		Env:   func(name string) string { return f.env[name] },
		Self:  "/bin/se",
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
	report, err := os.ReadFile(filepath.Join("..", "..", "templates", "boot-report.md"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(path, "templates", "boot-report.md"), string(report))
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
		loaders: newLoaders(), env: map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(base, "claude-home")}, origins: origins{}}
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
	t.Cleanup(git.Use(f.origins))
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
	case "greeting":
		req.Greeting = true
	case "hook":
		req.Hook = true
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
	lineWith(t, lines, "Refresh: uv run python "+filepath.ToSlash(f.se)+"/scripts/se_start.py refresh")
	equal(t, lines[1], "Update check: 0 min ago")
}

func TestTheReportIsItsTemplateFilledATableOfEveryComponentAndTheOneUpdateLine(t *testing.T) {
	// The person's shape of 23 Nov: no paths, no `uv run`, no per-module lines; one update line.
	f := setup(t)
	f.checked()
	report, _ := split(f.said())
	equal(t, report[5:], []string{"", "| component | loaded | newest |", "|---|---|---|",
		"| SE | 1.2.0 | 2.0.0 |", "| lib | 1.2.0 | 2.0.0 |", "| tool | 2.0.3 | 2.1.0 |",
		"| mine | 3.1.0 | local |", "| obs | none | 0.9.0 |", "", "To update: /se:update"})
	text := strings.Join(report, "\n")
	if strings.Contains(text, "uv run") || strings.Contains(text, filepath.ToSlash(f.se)) {
		t.Fatal(text)
	}
}

func TestAnSESeveralMajorsBehindIsOneRowAndTheOneUpdateLine(t *testing.T) {
	// SE 5.x with SE 12 released: SE's row names both, and a project's own pin of se is no second row.
	f := setup(t)
	plugin(t, f.se, "5.134.2")
	write(t, filepath.Join(f.project, "se.toml"), "[components.se]\nversion = \"^5.134\"\n")
	write(t, filepath.Join(f.project, "se.lock"), "[components.se]\nversion = \"5.134.2\"\nref = \""+aSHA+"\"\n")
	f.seed(map[string][]string{seURL: {"v5.134.2", "v11.1.0", "v12.0.0"}}, nil)
	report, _ := split(f.said())
	equal(t, report[len(report)-4:], []string{"|---|---|---|", "| SE | 5.134.2 | 12.0.0 |", "", "To update: /se:update"})
	lines := strings.Split(f.status(f.request("")), "\n")
	lineWith(t, lines, `SE: in use 5.134.2; latest 12.0.0; up to date; 12.0.0 is outside SE's major 5, never applied by refresh; to take it, install SE 12.0.0 again as docs/install.md "Install" says, then follow SE's docs/upgrading.md, sections "SE 6" to "SE 12", in order`)
}

func TestAnUpToDateReportSaysSoInItsLastLineAndTheSessionGetsNothing(t *testing.T) {
	f := setup(t)
	write(t, filepath.Join(f.project, "se.toml"), "[components.lib]\nversion = \"^1.2\"\n\n[components.tool]\nversion = \"~2.0.1\"\n")
	f.seed(map[string][]string{seURL: {"v1.2.0"}, libURL: {"v1.2.0"}, toolURL: {"v2.0.3"}}, nil)
	lines := f.said()
	equal(t, lines[len(lines)-1], "Everything is current.")
	if _, session := split(lines); session != nil {
		t.Fatal(session)
	}
}

func TestAReportBeforeTheFirstCheckSaysTheNewestVersionsAreNotReadYet(t *testing.T) {
	f := setup(t)
	lines := f.said()
	lineWith(t, lines, "| lib | 1.2.0 | unknown |")
	report, _ := split(lines)
	equal(t, report[len(report)-1], "Newest versions not read yet; the next start shows them.")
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
	// A cloud container restored from a cached snapshot runs an older plugin than the checkout.
	f := setup(t)
	f.seed(current(), nil)
	manifest(t, f.se, "se")
	manifest(t, f.project, "se")
	write(t, filepath.Join(f.project, "se.toml"), "[project]\nversion = \"1.4.0\"\n")
	_, session := split(f.said())
	equal(t, session, []string{`SE 1.2.0 runs, older than this checkout's SE 1.4.0: in the cloud, a container restored from a cached snapshot, which the environment rebuilds only when its setup script changes (docs/install.md "Cloud sessions")`})
	// Current, or a checkout of another plugin: no line.
	for _, c := range [][2]string{{"1.2.0", "se"}, {"1.4.0", "other"}} {
		write(t, filepath.Join(f.project, "se.toml"), "[project]\nversion = \""+c[0]+"\"\n")
		manifest(t, f.project, c[1])
		if _, session := split(f.said()); session != nil {
			t.Fatal(c, session)
		}
	}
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
	lineWith(t, lines, "Update check not done: lib: cannot reach "+libURL+": Could not resolve host; run it by hand to see the cause: uv run python "+filepath.ToSlash(f.se)+"/scripts/se_start.py check")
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
	equal(t, argv[len(argv)-1], "check")
	equal(t, argv[:7], []string{"uv", "run", "--no-project", "--python", ">=" + start.PythonVersion, "python", filepath.ToSlash(filepath.Join(f.se, "scripts", "se_start.py"))})
	equal(t, argv[7:len(argv)-1], []string{"--cache", f.cache, "--root", f.project, "--local", f.config})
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

func TestTheHookShowsThePersonTheReportAStopAboveItAndHandsTheRestToTheSession(t *testing.T) {
	var data map[string]any
	json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started", "Everything is current."},
		[]string{"se bootstrap: installing uv", "SE cannot start: no lib"}, "/bin/se", "/opt/se", "claude",
		func(string) string { return "" }, []string{"Retro due: 9 issues"})), &data)
	equal(t, data["systemMessage"], "SE cannot start: no lib\nSE 1.2.0 started\nEverything is current.")
	hook := data["hookSpecificOutput"].(map[string]any)
	equal(t, hook["hookEventName"], "SessionStart")
	if !strings.HasPrefix(hook["additionalContext"].(string), data["systemMessage"].(string)+"\n\nFor the session, not part of the report:\nse bootstrap: installing uv\nRetro due: 9 issues\n\n") {
		t.Fatal(hook["additionalContext"])
	}
}

func TestCopilotsHookOutputHandsTheSameGreetingAsItsOneField(t *testing.T) {
	// Copilot's sessionStart reads only additionalContext (scripts/hosts.sh).
	none := func(string) string { return "" }
	var claude, copilot map[string]any
	json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started: ..."}, nil, "/bin/se", "/opt/se", "claude", none, nil)), &claude)
	json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started: ..."}, nil, "/bin/se", "/opt/se", "copilot", none, nil)), &copilot)
	equal(t, copilot, map[string]any{"additionalContext": context_(claude)})
}

func TestTheHookOutputIsJSONAsPythonWritesIt(t *testing.T) {
	// ASCII only, Python's separators: the hook's JSON reads the same as before the port.
	out := start.HookOutput([]string{"SE 1.2.0 started — ü 🙂 \"q\" <&>"}, nil, "/bin/se", "/opt/se", "copilot", func(string) string { return "" }, nil)
	if !strings.HasPrefix(out, `{"additionalContext": "SE 1.2.0 started \u2014 \u00fc \ud83d\ude42 \"q\" <&>\n\n`) {
		t.Fatal(out)
	}
}

func TestTheHandOverAsksTheFirstMessageToOpenWithTheLiveReportAndNeverSaysItWasShown(t *testing.T) {
	// In a Claude Code cloud session hook output reaches only the model: the hand-over never claims
	// the person saw the report, and asks for it live after every start, restart and compaction.
	for _, host := range []string{"claude", "copilot"} {
		var data map[string]any
		json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started"}, nil, "/opt/bin/se-2.0.0", "/opt/se", host, func(string) string { return "" }, nil)), &data)
		text := context_(data)
		if strings.Contains(text, "already shown") || strings.Contains(text, "shown to the person") {
			t.Fatal(text)
		}
		if !strings.Contains(text, "open your first message after every start, restart and compaction with the live report: run `/opt/bin/se-2.0.0 start-status --se /opt/se --greeting`") ||
			!strings.Contains(text, "never this copy or a report of an earlier start") {
			t.Fatal(text)
		}
	}
}

func agentRoot(t *testing.T) string {
	root := filepath.Join(t.TempDir(), "se")
	write(t, filepath.Join(root, "agents", "se.md"), "# se\n")
	return root
}

func contexts(root string, env map[string]string) map[string]map[string]any {
	found := map[string]map[string]any{}
	for _, host := range []string{"claude", "copilot"} {
		var data map[string]any
		json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started: ..."}, []string{"n"}, "/bin/se", root, host, func(n string) string { return env[n] }, nil)), &data)
		found[host] = data
	}
	return found
}

func TestDefaultAgentSEEndsTheHandOverWithTheSentenceForBothHosts(t *testing.T) {
	root := agentRoot(t)
	sentence := "This session acts as the se agent unless it was started as another agent (--agent, an agent picker) or its first message names another agent file, also where a compaction summarized that message: read " + root + "/agents/se.md first and act as it defines."
	found := contexts(root, map[string]string{"SE_DEFAULT_AGENT": "se"})
	for host, data := range found {
		if text := context_(data); !strings.HasSuffix(text, "\n\n"+sentence) || strings.Count(text, sentence) != 1 {
			t.Fatal(host, text)
		}
	}
	if strings.Contains(found["claude"]["systemMessage"].(string), "acts as the se agent") {
		t.Fatal(found["claude"])
	}
}

func TestDefaultAgentThatNamesNoAgentGivesTheNoteAndNoSentence(t *testing.T) {
	// `worker` is no agent a session starts as; `se` without its agent file names none either.
	for _, value := range []string{"worker", "se"} {
		root := agentRoot(t)
		if value == "se" {
			root = filepath.Join(t.TempDir(), "se")
		}
		note := "SE: SE_DEFAULT_AGENT names no agent a session starts as: " + value
		found := contexts(root, map[string]string{"SE_DEFAULT_AGENT": value})
		for host, data := range found {
			text := context_(data)
			if !strings.HasPrefix(text, "SE 1.2.0 started: ...\n\nFor the session, not part of the report:\n"+note+"\nn\n") || strings.Contains(text, "acts as the se agent") {
				t.Fatal(value, host, text)
			}
		}
		equal(t, found["claude"]["systemMessage"], "SE 1.2.0 started: ...")
	}
}

func TestDefaultAgentUnsetOrEmptyLeavesTheOutputByteIdentical(t *testing.T) {
	root := agentRoot(t)
	for _, host := range []string{"claude", "copilot"} {
		unset := start.HookOutput([]string{"SE 1.2.0 started: ..."}, []string{"n"}, "/bin/se", root, host, func(string) string { return "" }, nil)
		empty := start.HookOutput([]string{"SE 1.2.0 started: ..."}, []string{"n"}, "/bin/se", root, host, func(string) string { return "" }, nil)
		if unset != empty || strings.Contains(unset, "acts as the se agent") || strings.Contains(unset, "SE_DEFAULT_AGENT") {
			t.Fatal(host, unset)
		}
	}
}

func TestTheHookContextNamesSEsRootForTheSessionOnly(t *testing.T) {
	// The session finds SE's scripts at the root the hook names, not by searching for the plugin.
	f := setup(t)
	data := f.hook()
	text := context_(data)
	if !strings.Contains(text, "\nSE root: "+f.se+"\n") || !strings.Contains(text, "<se>/scripts/<name>.py") ||
		strings.Contains(data["systemMessage"].(string), "SE root") {
		t.Fatal(text)
	}
}

// kern's state, as bootstrap.sh hands it over (docs/start.md "Kern").

// bareKern: the installed SE pins kern 0.2.0 by its go.mod (se.toml [components.kern]), its clone placed.
func bareKern(t *testing.T, se string) {
	data, _ := os.ReadFile(filepath.Join(se, "se.toml"))
	write(t, filepath.Join(se, "se.toml"), string(data)+"\n[components.kern]\ngo = true\n")
	write(t, filepath.Join(se, "go.mod"), "module se\n\nrequire kern v0.2.0\n")
	write(t, filepath.Join(se, ".se", "modules", "kern", "release.toml"), "version = \"0.2.0\"\ndownload = \"https://example.com/alice/kern/releases/download/v{version}\"\n")
}

// kernGreeting is the hook's lines for the session with bootstrap.sh's kern arguments, kern's
// status answering answer, the project inside a git checkout, so the core runs for it. kern is
// SE's one required component here: the report shows its row and, where it did not load, the stop.
func (f *fixture) kernGreeting(answer any, stops string, args ...string) []string {
	t := f.t
	t.Helper()
	bareKern(t, f.se)
	write(t, filepath.Join(f.project, ".git", "HEAD"), "")
	f.loaders.answer = func(string) any { return answer }
	data := f.hook(args...)
	shown := strings.Split(data["systemMessage"].(string), "\n")
	if len(filtered(shown, "kern 0.2.0:")) > 0 {
		t.Fatal("no daemon line in the report", shown)
	}
	stop := filtered(shown, start.Stop)
	if stops != "-" {
		if stops == "" && len(stop) != 0 || stops != "" && (len(stop) != 1 || !strings.HasPrefix(stop[0], start.Stop+": the required component kern did not load: "+stops)) {
			t.Fatalf("stops %q", stop)
		}
	}
	lines := strings.Split(context_(data), "\n")
	for i, line := range lines {
		if line == "For the session, not part of the report:" {
			return lines[i:]
		}
	}
	t.Fatal(lines)
	return nil
}

func TestTheGreetingNamesARunningKernUnderItsFirstLine(t *testing.T) {
	f := setup(t)
	lines := f.kernGreeting(map[string]any{"state": "running", "health": map[string]any{"pid": 42}}, "", "--kern-bin", "/k/kern-0.2.0")
	equal(t, lines[1], "kern 0.2.0: running")                            // no pid
	equal(t, f.loaders.asked, [][2]string{{"/k/kern-0.2.0", f.project}}) // asked once, for its line and its row
}

func TestTheGreetingNamesKernStartingOrFailedWithTheCause(t *testing.T) {
	// A kern that does not answer running stops the start, naming it and the cause (docs/boot.md
	// "Required components"); the session's line says the same as before.
	for _, c := range []struct {
		args       []string
		answer     any
		line, stop string
	}{
		{[]string{"--kern-bin", "/k"}, map[string]any{"state": "starting"}, "kern 0.2.0: starting", "/k the core is starting; see "},
		{[]string{"--kern-failed", "kern start: boom", "--kern-bin", "/k"}, map[string]any{"state": "running"}, "kern 0.2.0: failed: kern start: boom", "kern start: boom"},
		{[]string{"--kern-bin", "/k"}, map[string]any{"state": "not running"}, "kern 0.2.0: failed: not running after its start; see ", "/k the core is not running; see "},
		{[]string{"--kern-bin", "/k"}, nil, "kern 0.2.0: failed: its status does not answer; see ", "/k its status does not answer; see "},
	} {
		f := setup(t)
		lines := f.kernGreeting(c.answer, c.stop, c.args...)
		if !strings.HasPrefix(lines[1], c.line) {
			t.Fatal(c.line, lines)
		}
		if strings.Contains(c.line, "see ") && !strings.HasSuffix(lines[1], filepath.Join(f.project, ".se", ".runtime", "core.log")) {
			t.Fatal(lines[1])
		}
	}
}

func TestTheGreetingNamesACoreThatEndedAtItsStartWithTheFirstLinesItSaid(t *testing.T) {
	// kern's status names what a core that ended at its start said (its died file); the greeting
	// says failed with it, not starting: the core se-v0.1.0 shipped refused main's wiring so.
	f := setup(t)
	said := "kern serve: index: the catalog is broken:\n  wiring line 58: instance retro-due: no component retro-due is registered"
	lines := f.kernGreeting(map[string]any{"state": "not running", "health": map[string]any{}, "died": said}, "-", "--kern-bin", "/k")
	equal(t, lines[1:5], []string{"kern 0.2.0: failed: the core ended at its start; it said:",
		"  kern serve: index: the catalog is broken:",
		"    wiring line 58: instance retro-due: no component retro-due is registered",
		"  (all of it in " + filepath.Join(f.project, ".se", ".runtime", "core.log") + ")"})
}

func TestUnderCopilotAFailedKernSaysSERunsWithoutIt(t *testing.T) {
	// Copilot's sessions work with no core, through SE's scripts and gh, and the greeting says so;
	// Claude Code's greeting stays as it is.
	for _, host := range []string{"copilot", "claude"} {
		f := setup(t)
		bareKern(t, f.se)
		lines := strings.Split(context_(f.hook("--host", host, "--kern-failed", "no se 0.3.0 release, and no go to build it")), "\n")
		at := -1
		for i, line := range lines {
			if line == "SE runs without kern: every step goes through SE's scripts and gh." {
				at = i
			}
		}
		if (at >= 0) != (host == "copilot") || at >= 0 && !strings.HasPrefix(lines[at-1], "kern 0.2.0: failed: ") {
			t.Fatal(host, lines)
		}
	}
}

func TestWithoutWordOfKernTheGreetingNamesNone(t *testing.T) {
	f := setup(t)
	lines := f.kernGreeting(nil, "-")
	if len(filtered(lines, "kern")) > 0 || len(f.loaders.asked) > 0 {
		t.Fatal(lines, f.loaders.asked)
	}
}

func TestTheGreetingNamesTheApplicationsOwnBinaryWhereItBuildsOne(t *testing.T) {
	// Where se.toml names a [binary] release, the line is the application's own binary, not the
	// bare kern: SE's is se (components/release.toml), kern's core plus SE's Go components.
	f := setup(t)
	write(t, filepath.Join(f.se, "se.toml"), "[project]\nversion = \"5.0.0\"\n[binary]\nrelease = \"components/release.toml\"\n")
	write(t, filepath.Join(f.se, "components", "release.toml"), "version = \"0.1.0\"\ndownload = \"https://example.com/alice/SE/releases/download/se-v{version}\"\nbinary = \"se\"\npackage = \"./cmd/se\"\n")
	lines := f.kernGreeting(map[string]any{"state": "running", "health": map[string]any{"pid": 7}}, "-", "--kern-bin", "/k/se-0.1.0")
	equal(t, lines[1], "se 0.1.0: running")
}

// SE's required components (docs/boot.md "Required components"): kern, obs and obs-html, loaded
// from SE's root wherever the session starts, each row the version that answered.

// requiredSE: the installed SE declares kern (by its go.mod), obs and obs-html, and locks them;
// kern's clone is placed, its binary named in SE's runtime as bootstrap.sh names it for SE's root.
func (f *fixture) requiredSE() {
	t := f.t
	bareKern(t, f.se)
	data, _ := os.ReadFile(filepath.Join(f.se, "se.toml"))
	write(t, filepath.Join(f.se, "se.toml"), string(data)+"\n[components.obs]\nversion = \"^10.3.2\"\n\n[components.obs-html]\nversion = \"^0.5.2\"\n")
	write(t, filepath.Join(f.se, "se.lock"), "[components.kern]\nversion = \"0.2.0\"\nref = \""+aSHA+"\"\n\n[components.obs]\nversion = \"10.3.2\"\nref = \""+aSHA+"\"\n\n[components.obs-html]\nversion = \"0.5.2\"\nref = \""+aSHA+"\"\n")
	write(t, filepath.Join(f.se, ".se", ".runtime", "kern.path"), "/bin/se-kern-0.2.0\n")
	for _, name := range []string{"kern", "obs", "obs-html"} {
		f.clone(f.se, name)
	}
}

// requiredStart is `--greeting` of the SE requiredSE made, started in where (default: a folder
// that is no repository and holds no project): the report's lines and what the session alone gets.
func (f *fixture) requiredStart(where string, args ...string) ([]string, []string) {
	f.t.Helper()
	if !isFile(filepath.Join(f.se, "se.lock")) {
		f.requiredSE()
	}
	if where == "" {
		where = filepath.Join(filepath.Dir(f.se), "home")
	}
	os.MkdirAll(where, 0o755)
	return split(f.said(append([]string{"--root", where}, args...)...))
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func table(lines []string) []string {
	var out []string
	for _, line := range lines {
		if strings.HasPrefix(line, "| ") && !strings.HasPrefix(line, "| component") {
			out = append(out, line)
		}
	}
	return out
}

func TestStartedInAFolderThatIsNoRepositoryTheReportListsSEKernObsAndObsHTMLAsTheyAnswered(t *testing.T) {
	f := setup(t)
	report, _ := f.requiredStart("")
	equal(t, table(report), []string{"| SE | 1.2.0 | unknown |", "| kern | 0.2.0 | unknown |", "| obs | 10.3.2 | unknown |", "| obs-html | 0.5.2 | unknown |"})
	if len(filtered(report, start.Stop)) > 0 {
		t.Fatal(report)
	}
	equal(t, report[len(report)-1], "Newest versions not read yet; the next start shows them.") // the required rows count too
	place, probe, run := f.loaders.calls[0], f.loaders.calls[1], f.loaders.calls[2]
	equal(t, place, []string{"uv", "run", "--no-project", "--python", ">=3.11", "python", filepath.ToSlash(filepath.Join(f.se, "scripts", "se_modules.py")), "--root", f.se, "--local", f.config, "sync", "--quiet"}) // SE's own tree, placed from SE's root
	equal(t, f.loaders.asked, [][2]string{{"/bin/se-kern-0.2.0", f.se}})                                                                                                                                              // the core runs for SE's root
	equal(t, probe[:5], []string{"uv", "run", "--quiet", "--project", filepath.Join(f.se, ".se", "modules", "obs")})
	equal(t, run, []string{"uv", "run", "obs-html", "--help"}) // obs-html runs, not only installs
}

func TestTheUpdateLineCountsTheRequiredRowsWhoseNewestIsNotRead(t *testing.T) {
	// SE's own row is read and current, the required rows' newest not read yet: the last line says
	// so, not that everything is current.
	f := setup(t)
	f.seed(map[string][]string{seURL: {"v1.2.0"}}, nil)
	report, _ := f.requiredStart("")
	equal(t, table(report)[0], "| SE | 1.2.0 | 1.2.0 |")
	lineWith(t, report, "| obs | 10.3.2 | unknown |")
	equal(t, report[len(report)-1], "Newest versions not read yet; the next start shows them.")
}

func (f *fixture) newestRead(se, kern, obs, obsHTML string) {
	f.seed(map[string][]string{seURL: {se}, "https://git.example.org/team/kern.git": {kern},
		"https://git.example.org/team/obs.git": {obs}, "https://git.example.org/team/obs-html.git": {obsHTML}}, nil)
}

func TestARequiredRowBehindItsNewestNamesTheNextSEReleaseNeverEverythingCurrent(t *testing.T) {
	// 24 Nov: kern and obs behind their newest, both locked by SE, and the report still said
	// "Everything is current."; only a new SE release moves them, and the last line says so.
	f := setup(t)
	f.newestRead("v1.2.0", "v0.3.0", "v10.4.0", "v0.5.2")
	report, _ := f.requiredStart("")
	equal(t, table(report), []string{"| SE | 1.2.0 | 1.2.0 |", "| kern | 0.2.0 | 0.3.0 |", "| obs | 10.3.2 | 10.4.0 |", "| obs-html | 0.5.2 | 0.5.2 |"})
	equal(t, report[len(report)-1], "The next SE release brings kern 0.3.0 and obs 10.4.0.")
}

func TestSEBehindAndARequiredRowBehindNameTheUpdateAndTheNextSERelease(t *testing.T) {
	f := setup(t)
	f.newestRead("v1.3.0", "v0.3.0", "v10.3.2", "v0.5.2")
	report, _ := f.requiredStart("")
	equal(t, report[len(report)-1], "To update: /se:update. The next SE release brings kern 0.3.0.")
}

func TestAReportWhoseEveryRowIsCurrentSaysEverythingIsCurrent(t *testing.T) {
	f := setup(t)
	f.newestRead("v1.2.0", "v0.2.0", "v10.3.2", "v0.5.2")
	report, _ := f.requiredStart("")
	equal(t, report[len(report)-1], "Everything is current.")
}

func TestARequiredComponentThatDidNotLoadIsNamedInTheLastLine(t *testing.T) {
	f := setup(t)
	f.newestRead("v1.2.0", "v0.2.0", "v10.3.2", "v0.5.2")
	f.loaders.obs = ""
	report, _ := f.requiredStart("")
	lineWith(t, table(report), "| obs | none | 10.3.2 |")
	equal(t, report[len(report)-1], "Not loaded: obs and obs-html. SE cannot start.")
}

func TestTheLastLineIsComputedFromTheTablesRowsAlone(t *testing.T) {
	// The 24 Nov report's rows, kern 2.1.0 with newest 2.2.0 locked by SE, and the other cases.
	row := func(name, loaded, newest string, locked bool) start.LockedRow {
		return start.LockedRow{Row: start.Row{Name: name, Loaded: loaded, Newest: newest}, Locked: locked}
	}
	for name, c := range map[string]struct {
		rows          []start.LockedRow
		update, names string
	}{
		"required-behind": {[]start.LockedRow{row("SE", "14.0.0", "14.0.0", false), row("kern", "2.1.0", "2.2.0", true), row("obs", "10.3.2", "10.4.0", true), row("obs-html", "0.5.2", "0.5.2", true)}, "next", "kern 2.2.0 and obs 10.4.0"},
		"se-behind":       {[]start.LockedRow{row("SE", "14.0.0", "14.1.0", false), row("kern", "2.1.0", "2.1.0", true)}, "due", ""},
		"not-installed":   {[]start.LockedRow{row("SE", "14.0.0", "14.0.0", false), row("lib", "none", "1.0.0", false)}, "due", ""},
		"unread":          {[]start.LockedRow{row("SE", "14.0.0", "14.0.0", false), row("kern", "2.1.0", "unknown", true)}, "unknown", ""},
		"off-and-local":   {[]start.LockedRow{row("SE", "14.0.0", "14.0.0", false), row("kern", "off", "2.2.0", true), row("mine", "3.1.0", "local", false)}, "current", ""},
		"current":         {[]start.LockedRow{row("SE", "14.0.0", "14.0.0", false), row("kern", "2.1.0", "2.1.0", true)}, "current", ""},
		"three":           {[]start.LockedRow{row("SE", "14.0.0", "14.0.0", false), row("a", "none", "1.0.0", true), row("b", "none", "1.0.0", true), row("c", "none", "1.0.0", true)}, "stopped", "a, b and c"},
	} {
		update, names := start.UpdateLine(c.rows)
		if update != c.update || names != c.names {
			t.Fatalf("%s: %q %q", name, update, names)
		}
	}
}

func TestTheLoadedColumnIsTheVersionThatAnsweredNeverTheLockedOne(t *testing.T) {
	// obs answers 10.4.0 from its clone while SE locks 10.3.2: the row says 10.4.0.
	f := setup(t)
	f.loaders.obs = "10.4.0"
	report, _ := f.requiredStart("")
	lineWith(t, table(report), "| obs | 10.4.0 | unknown |")
}

func TestObsHTMLMissingIsInstalledAtSEsLockedVersionAndThenAnswers(t *testing.T) {
	f := setup(t)
	f.loaders.installed, f.loaders.offered = map[string]any{}, []string{"obs-html"}
	report, _ := f.requiredStart("")
	lineWith(t, table(report), "| obs-html | 0.5.2 | unknown |")
	equal(t, filteredCalls(f.loaders.calls, "obs-components"), [][]string{{"uv", "run", "--quiet", "--project", filepath.Join(f.se, ".se", "modules", "obs"), "obs-components", "install", "obs-html", "0.5.2"}})
}

func filteredCalls(calls [][]string, word string) [][]string {
	var out [][]string
	for _, argv := range calls {
		if holds(argv, word) {
			out = append(out, argv)
		}
	}
	return out
}

func TestObsHTMLAtAnotherVersionIsInstalledAtTheLockedOne(t *testing.T) {
	f := setup(t)
	old := obsHTML()
	old["version"] = "0.4.0"
	f.loaders.installed, f.loaders.offered = map[string]any{"obs-html": old}, []string{"obs-html"}
	report, _ := f.requiredStart("")
	lineWith(t, table(report), "| obs-html | 0.5.2 | unknown |")
	install := filteredCalls(f.loaders.calls, "obs-components")
	equal(t, install[0][len(install[0])-3:], []string{"install", "obs-html", "0.5.2"})
}

func TestARequiredComponentThatDoesNotLoadStopsTheStartNamingItAndTheCause(t *testing.T) {
	for name, c := range map[string]struct {
		set   func(*loaders)
		stops []string
	}{
		"not-offered":         {func(l *loaders) { l.installed = map[string]any{} }, []string{"obs-html did not load: `obs-components install obs-html 0.5.2` from "}},
		"does-not-run":        {func(l *loaders) { l.broken = []string{"obs-html"} }, []string{"obs-html did not load: uv run obs-html --help in /obs/obs-html failed: ImportError: broken"}},
		"obs-does-not-import": {func(l *loaders) { l.obs = "" }, []string{"obs did not load: obs does not import from ", "obs-html did not load: obs does not import"}},
	} {
		f := setup(t)
		c.set(f.loaders)
		report, _ := f.requiredStart("")
		shown := filtered(report, start.Stop)
		if len(shown) != len(c.stops) {
			t.Fatal(name, shown)
		}
		for i, stop := range c.stops {
			if !strings.HasPrefix(shown[i], start.Stop+": the required component "+stop) {
				t.Fatal(name, shown[i])
			}
		}
		if !strings.HasSuffix(report[len(c.stops)], " started") {
			t.Fatal(name, "the stops stand above the report", report)
		}
		lineWith(t, table(report), "| "+strings.Fields(c.stops[len(c.stops)-1])[0]+" | none |")
	}
}

func TestWithKernsBinaryMissingTheStartStopsNamingKernAndTheCommandThatPlacesIt(t *testing.T) {
	f := setup(t)
	f.requiredSE()
	os.Remove(filepath.Join(f.se, ".se", ".runtime", "kern.path"))
	report, _ := f.requiredStart("")
	equal(t, filtered(report, start.Stop), []string{start.Stop + ": the required component kern did not load: no binary is placed for " + f.se + "; the start's hook places and starts it: bash " + filepath.ToSlash(f.se) + "/scripts/bootstrap.sh --hook"})
	lineWith(t, table(report), "| kern | none | unknown |")
	equal(t, len(f.loaders.asked), 0)
}

func TestAStaleCoreRecordWhoseProcessIsGoneDoesNotHideTheLiveCoreOfSEsRoot(t *testing.T) {
	// The session's checkout keeps an old record (kern.path of a binary whose core is gone): the
	// live core of SE's root counts, and the report says kern loaded.
	f := setup(t)
	checkout := filepath.Join(filepath.Dir(f.se), "checkout")
	os.MkdirAll(filepath.Join(checkout, ".git"), 0o755)
	write(t, filepath.Join(checkout, ".se", ".runtime", "kern.path"), "/bin/se-1.1.0\n")
	f.loaders.answer = func(root string) any {
		if root == f.se {
			return map[string]any{"state": "running", "health": map[string]any{"pid": 7}}
		}
		return map[string]any{"state": "stopped"}
	}
	report, _ := f.requiredStart(checkout)
	if len(filtered(report, start.Stop)) > 0 {
		t.Fatal(report)
	}
	lineWith(t, table(report), "| kern | 0.2.0 | unknown |")
	equal(t, f.loaders.asked, [][2]string{{"/bin/se-1.1.0", checkout}, {"/bin/se-kern-0.2.0", f.se}})
}

func TestWhereNoCoreRunsTheReportNamesTheSessionCheckoutsCause(t *testing.T) {
	f := setup(t)
	checkout := filepath.Join(filepath.Dir(f.se), "checkout")
	os.MkdirAll(filepath.Join(checkout, ".git"), 0o755)
	write(t, filepath.Join(checkout, ".se", ".runtime", "kern.path"), "/bin/se-1.1.0\n")
	f.loaders.answer = func(string) any { return map[string]any{"state": "stopped"} }
	report, _ := f.requiredStart(checkout)
	equal(t, filtered(report, start.Stop), []string{start.Stop + ": the required component kern did not load: /bin/se-1.1.0 the core is stopped; see " + filepath.Join(checkout, ".se", ".runtime", "core.log")})
}

func TestAKernBootstrapCouldNotPlaceStopsTheStartWithItsCause(t *testing.T) {
	f := setup(t)
	report, _ := f.requiredStart("", "--kern-failed", "no se 1.1.0 release at https://example.com, and no go to build it")
	equal(t, filtered(report, start.Stop), []string{start.Stop + ": the required component kern did not load: no se 1.1.0 release at https://example.com, and no go to build it"})
}

func TestACoreTheMachineSwitchedOffIsNoStopAndTheSessionIsTold(t *testing.T) {
	f := setup(t)
	report, session := f.requiredStart("", "--kern-off", "SE_HOOK_CORE is off in the environment")
	lineWith(t, table(report), "| kern | off | unknown |")
	if len(filtered(report, start.Stop)) > 0 || len(f.loaders.asked) > 0 {
		t.Fatal(report, f.loaders.asked)
	}
	lineWith(t, session, "kern is not loaded: SE_HOOK_CORE is off in the environment")
}

func TestSEsTreeThatCannotBePlacedStopsTheStartNamingItsComponents(t *testing.T) {
	f := setup(t)
	f.loaders.refusal = "the required component obs is missing (se -> obs)."
	report, _ := f.requiredStart("")
	equal(t, filtered(report, start.Stop), []string{start.Stop + ": SE's required components (kern, obs, obs-html) cannot be placed in " + f.se + ": the required component obs is missing (se -> obs)."})
}

func TestInAProjectItsOwnComponentsFollowAndOneSEsRowsShowIsNotListedTwice(t *testing.T) {
	// The project locks lib and tool; it also locks obs at 10.1.0, which SE's row already shows as
	// loaded: one row, and the session is told the project's lock differs.
	f := setup(t)
	lock, _ := os.ReadFile(filepath.Join(f.project, "se.lock"))
	write(t, filepath.Join(f.project, "se.lock"), string(lock)+"\n[components.obs]\nversion = \"10.1.0\"\nref = \""+aSHA+"\"\n")
	text, _ := os.ReadFile(filepath.Join(f.project, "se.toml"))
	write(t, filepath.Join(f.project, "se.toml"), strings.Replace(string(text), "[components.obs]\nref = \""+aSHA+"\"", "[components.obs]\nversion = \"^10.1\"", 1))
	report, session := f.requiredStart(f.project)
	var names []string
	for _, row := range table(report) {
		names = append(names, strings.Split(row, " | ")[0][2:])
	}
	equal(t, names, []string{"SE", "kern", "obs", "obs-html", "lib", "tool", "mine"})
	lineWith(t, session, "obs: the project locks 10.1.0; SE loaded 10.3.2 for itself")
}

func TestTheHookShowsTheStopAboveTheReport(t *testing.T) {
	f := setup(t)
	f.requiredSE()
	f.loaders.obs = ""
	shown := strings.Split(f.hook("--root", filepath.Join(filepath.Dir(f.se), "home"))["systemMessage"].(string), "\n")
	if !strings.HasPrefix(shown[0], start.Stop+": the required component obs did not load: ") || shown[2] != "SE 1.2.0 started" {
		t.Fatal(shown)
	}
}

func TestUnderCopilotTheStartContextNamesTheRequestGuards(t *testing.T) {
	// docs/copilot.md "What a session costs": the session reads which guards are on; Claude
	// Code's greeting stays as it is.
	for _, host := range []string{"copilot", "claude"} {
		f := setup(t)
		guards := filtered(strings.Split(context_(f.hook("--host", host)), "\n"), "Copilot guards: ")
		if host == "claude" && len(guards) != 0 || host == "copilot" && (len(guards) != 1 ||
			!strings.Contains(guards[0], "refuse_stop = false: on") || !strings.Contains(guards[0], "start_sessions = true: off")) {
			t.Fatal(host, guards)
		}
	}
}

func TestTheCopilotGuardsLineNamesEachGuardAndAnUnreadableSetting(t *testing.T) {
	// scripts/copilot_guards.py `state`, as the start context's line says it.
	root := t.TempDir()
	equal(t, start.CopilotGuards(root, "claude"), []string(nil))
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = false: on, the Stop hook never refuses a stop; it says what is undelivered; [copilot] start_sessions = true: off, today's behaviour. docs/copilot.md \"What a session costs\" says what each costs."})
	write(t, filepath.Join(root, "se.toml"), "[copilot]\nrefuse_stop = true\nstart_sessions = false\n")
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = true: off, today's behaviour; [copilot] start_sessions = false: on, SE starts no session; it prints the line that starts one. docs/copilot.md \"What a session costs\" says what each costs."})
	write(t, filepath.Join(root, "se.toml"), "[copilot]\nrefuse_stop = \"yes\"\n")
	broken := " (copilot.refuse_stop in " + filepath.Join(root, "se.toml") + " must be true or false; fix it or remove it for the built-in false; every guard stays on)"
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = false: on, the Stop hook never refuses a stop; it says what is undelivered" + broken + "; [copilot] start_sessions = false: on, SE starts no session; it prints the line that starts one" + broken + ". docs/copilot.md \"What a session costs\" says what each costs."})
}

// What is due in the work: a retro, an overhaul and the fleet's findings, from the cache.

func due() map[string]any {
	return map[string]any{
		"retro": map[string]any{"count": 12, "landed": 12, "failed": 0, "due_after": 10, "due": true,
			"reason": "12 came back since the last retro (due at 10)", "open": []any{}},
		"overhaul": map[string]any{"count": 3, "due_after": 3, "due": true,
			"reason": "3 retros closed since the last overhaul (due at 3)", "open": []any{}},
		"fleet": map[string]any{"findings": []any{map[string]any{"kind": "failed check", "issue": 7},
			map[string]any{"kind": "stray branch", "issue": 3}, map[string]any{"kind": "stray branch", "issue": 5}}}}
}

func (f *fixture) seedWork(work any) { f.seed(current(), work) }

// current is every remote of setup at the version in use: nothing moves.
func current() map[string][]string {
	return map[string][]string{seURL: {"v1.2.0"}, libURL: {"v1.2.0"}, toolURL: {"v2.0.3"}, obsURL: {}}
}

func workLines(lines []string) []string { return filtered(lines, "Retro", "Overhaul", "Fleet") }

const retroRun = "; the next issue SE files (work_tickets.py file) files it first, and a retro agent runs it in its own session: "

func retroLine(se string) string {
	return "Retro due: 12 came back since the last retro (due at 10)" + retroRun + "uv run python " + filepath.ToSlash(se) + "/scripts/retro.py collect <retro issue> --out <draft>"
}

func overhaulLine(se string) string {
	return "Overhaul due: 3 retros closed since the last overhaul (due at 3)" + retroRun + "uv run python " + filepath.ToSlash(se) + "/scripts/overhaul.py read <overhaul issue> --out <draft>"
}

func (f *fixture) fleetLine(head string) string {
	return head + "; see each with its remedy: uv run python " + filepath.ToSlash(f.se) + "/scripts/work_tickets.py fleet-check --worktree " + filepath.ToSlash(f.project)
}

func TestWithTheOverhaulCountdownOffTheGreetingIsUnchanged(t *testing.T) {
	// A cache from a work check with the countdown off holds no overhaul part: the retro and the
	// fleet lines alone.
	f := setup(t)
	work := due()
	delete(work, "overhaul")
	f.seedWork(work)
	equal(t, workLines(f.said()), []string{retroLine(f.se), f.fleetLine("Fleet: 3 findings (failed check #7; stray branch #3, #5)")})
}

func TestADueRetroOverhaulAndTheFleetsFindingsAppearFromASeededCache(t *testing.T) {
	f := setup(t)
	f.seedWork(due())
	expected := []string{retroLine(f.se), overhaulLine(f.se), f.fleetLine("Fleet: 3 findings (failed check #7; stray branch #3, #5)")}
	_, session := split(f.said())
	equal(t, session, expected)
	equal(t, workLines(strings.Split(f.status(f.request("")), "\n")), expected)
	equal(t, len(f.spawned), 0)
}

func TestThePartsKernHoldsLiveReplaceTheCachedOnesAndSaySo(t *testing.T) {
	f := setup(t)
	f.seedWork(due())
	num := func(n int) json.Number { return json.Number(fmt.Sprint(n)) }
	f.live = start.Object{"fleet": map[string]any{"findings": []any{map[string]any{"kind": "conflict", "issue": num(9)}}, "issues": num(14), "from": "kern"}}
	equal(t, workLines(f.said()), []string{retroLine(f.se), overhaulLine(f.se),
		f.fleetLine("Fleet: 1 finding (conflict #9), live from kern over 14 issues read")})
	f.live["retro"] = map[string]any{"count": num(3), "due_after": num(3), "due": true, "open": []any{},
		"reason": "3 came back since the last retro (due at 3)", "issues": num(14), "from": "kern"}
	if line := workLines(f.said())[0]; !strings.HasPrefix(line, "Retro due: 3 came back since the last retro (due at 3), live from kern; ") {
		t.Fatal(line)
	}
	f.live["overhaul"] = map[string]any{"count": num(4), "due_after": num(3), "due": true, "open": []any{}, "issues": num(14),
		"reason": "4 retros closed since the last overhaul (due at 3)", "from": "kern"}
	if line := workLines(f.said())[1]; !strings.HasPrefix(line, "Overhaul due: 4 retros closed since the last overhaul (due at 3), live from kern; ") {
		t.Fatal(line)
	}
	f.live["overhaul"] = map[string]any{"count": num(2), "due_after": num(3), "due": false, "open": []any{}, "reason": "", "issues": num(14), "from": "kern"}
	if len(filtered(workLines(f.said()), "Overhaul")) > 0 {
		t.Fatal("an overhaul not due is no line")
	}
	// An open run is named while it is open, due or not: it holds back SE's filing.
	retro := f.live["retro"].(map[string]any)
	retro["due"], retro["open"] = false, []any{num(41)}
	equal(t, workLines(f.said())[0], "Retro open: #41, live from kern; SE files no new issue until the person has decided its findings in an SE session; a retro agent runs it in its own session: uv run python "+filepath.ToSlash(f.se)+"/scripts/retro.py collect <retro issue> --out <draft>")
}

func TestWithoutACoreTheLiveReadAnswersNoneAndTheCacheStands(t *testing.T) {
	root := t.TempDir()
	equal(t, start.CoreWork(ctx, root), start.Object(nil))
	write(t, filepath.Join(root, ".se", ".runtime", "standing.json"), `{"bus": "nats://127.0.0.1:9", "users": {"client": "x"}}`)
	equal(t, start.CoreWork(ctx, root), start.Object(nil)) // a standing file whose bus is gone
	equal(t, start.CoreWork(ctx, ""), start.Object(nil))
	f := setup(t)
	f.seedWork(due())
	equal(t, len(workLines(f.said())), 3)
}

func TestTheLiveReadKeepsOnlyThePartsWhoseNamesHoldIssues(t *testing.T) {
	n := func(v int) json.Number { return json.Number(fmt.Sprint(v)) }
	retro := map[string]any{"issues": n(4), "count": n(6), "landed": n(1), "failed": n(1), "due_after": n(10), "due": false, "reason": "", "open": nil}
	names := start.Object{"fleet/findings": map[string]any{"issues": n(0), "findings": []any{}}, "retro-due/due": retro}
	equal(t, start.LiveWork(names), start.Object{"retro": map[string]any{"count": n(6), "landed": n(1), "failed": n(1), "due_after": n(10), "due": false,
		"reason": "", "open": []any{}, "issues": n(4), "from": "kern"}})
	// The overhaul part comes from the same name, retro-due/due, where it counts the retros, and
	// only where its countdown is on: with overhaul_after and overhaul_days 0 it names none.
	retro["retros"], retro["overhaul_after"], retro["overhaul_days"] = n(2), n(0), n(0)
	if _, ok := start.LiveWork(names)["overhaul"]; ok {
		t.Fatal("an overhaul countdown that is off names no part")
	}
	retro["overhaul_days"], retro["overhaul_due"], retro["overhaul_reason"], retro["overhaul_open"] = n(30), true, "r", []any{n(7)}
	equal(t, start.LiveWork(names)["overhaul"], map[string]any{"count": n(2), "due_after": n(0), "due": true, "reason": "r", "open": []any{n(7)}, "issues": n(4), "from": "kern"})
	// A partial view of the fleet is no verdict: the cached check stands; a complete one replaces it.
	names["fleet/findings"] = map[string]any{"issues": n(1), "complete": false, "findings": []any{}}
	if _, ok := start.LiveWork(names)["fleet"]; ok {
		t.Fatal("a partial fleet view is no verdict")
	}
	names["fleet/findings"] = map[string]any{"issues": n(9), "complete": true, "findings": []any{}}
	equal(t, start.LiveWork(names)["fleet"], map[string]any{"findings": []any{}, "issues": n(9), "from": "kern"})
	names["fleet/findings"] = map[string]any{"issues": n(0), "findings": []any{}}
	retro["issues"] = n(0)
	equal(t, start.LiveWork(names), start.Object(nil))
}

func TestTheLinesAreAbsentWithoutGhWithoutACacheOrWithNothingDue(t *testing.T) {
	for _, work := range []any{nil, map[string]any{"retro": map[string]any{"count": 9, "due_after": 10, "due": false, "open": []any{}}, "fleet": map[string]any{"findings": []any{}}}} {
		f := setup(t)
		equal(t, workLines(f.said()), []string(nil)) // no cache yet
		f.seedWork(work)
		if _, session := split(f.said()); session != nil {
			t.Fatal(session)
		}
	}
}

func TestAFailedReadNamesItsPartAndTheRemedy(t *testing.T) {
	f := setup(t)
	f.seedWork(map[string]any{"retro": map[string]any{"error": "gh api failed: HTTP 502"}, "fleet": map[string]any{"findings": []any{}}})
	equal(t, workLines(f.said()), []string{"Retro check not done: gh api failed: HTTP 502; run it by hand to see the cause: uv run python " + filepath.ToSlash(f.se) + "/scripts/se_start.py check"})
}

// The project's components: its listing command, run by the check, reported by the greeting.

func (f *fixture) withComponents() {
	path := filepath.Join(f.project, "se.toml")
	data, _ := os.ReadFile(path)
	write(f.t, path, "[project]\ncomponents = [\"uv\", \"run\", \"obs-components\"]\n"+string(data))
}

func (f *fixture) listing(found map[string]any) {
	var data map[string]any
	text, _ := os.ReadFile(f.cache)
	json.Unmarshal(text, &data)
	found["root"], found["command"] = filepath.ToSlash(f.project), []string{"uv", "run", "obs-components"}
	data["components"] = found
	f.writeCache(data)
}

func componentLines(lines []string) []string { return filtered(lines, "Component") }

func TestTheGreetingNamesEachNewComponentAndEachUpdateWithTheCommandThatTakesIt(t *testing.T) {
	f := setup(t)
	f.withComponents()
	f.seedWork(nil)
	offer := func(name, kind, installed, newest string) map[string]any {
		return map[string]any{"name": name, "kind": kind, "installed": installed, "newest": newest}
	}
	f.listing(map[string]any{"offers": []any{offer("html", "adapter", "1.0.0", "1.1.0"), offer("dark", "style", "not installed", "2.0.0"),
		offer("plain", "style", "1.0.0", "1.0.0"), offer("gone", "style", "0.3.0", "-")}})
	lines := f.said()
	equal(t, componentLines(lines), []string{"Component html (adapter): 1.0.0 -> 1.1.0; update it: uv run obs-components update html",
		"Component dark (style): not installed, newest 2.0.0; install it: uv run obs-components install dark"})
	equal(t, componentLines(strings.Split(f.status(f.request("")), "\n")), componentLines(lines))
	equal(t, len(f.spawned), 0) // status answers from the cache and runs nothing
}

func TestAProjectWithoutTheSettingPrintsNothingNew(t *testing.T) {
	f := setup(t)
	f.seedWork(nil)
	equal(t, componentLines(f.said()), []string(nil))
}

func TestAListingNotYetRunForTheProjectsCommandStartsTheCheck(t *testing.T) {
	f := setup(t)
	f.seedWork(nil)
	f.said("--online")
	equal(t, len(f.spawned), 0)
	f.withComponents()
	lines := f.said("--online")
	if len(f.spawned) != 1 || f.spawned[0][len(f.spawned[0])-1] != "check" {
		t.Fatal(f.spawned)
	}
	equal(t, componentLines(lines), []string{"Component check not done: running in the background; the next start shows its result"})
}

func TestAFailedListingIsOneWarningLineAndTheGreetingStillAppears(t *testing.T) {
	f := setup(t)
	f.withComponents()
	f.seedWork(nil)
	f.listing(map[string]any{"error": "obs-components failed"})
	lines := f.said()
	equal(t, lines[0], "SE 1.2.0 started")
	equal(t, componentLines(lines), []string{"Component check not done: obs-components failed; run it by hand to see the cause: uv run python " + filepath.ToSlash(f.se) + "/scripts/se_start.py check"})
}

func TestASettingThatIsNoArgumentArrayIsOneWarningLine(t *testing.T) {
	f := setup(t)
	path := filepath.Join(f.project, "se.toml")
	data, _ := os.ReadFile(path)
	write(t, path, "[project]\ncomponents = \"uv run obs-components\"\n"+string(data))
	f.seedWork(nil)
	equal(t, componentLines(f.said()), []string{"Component check not done: [project] components of " + filepath.ToSlash(path) + ` is no argument array; set it as components = ["uv", "run", "obs-components"]`})
}

// The outside skills SE's agents rely on (se.toml [roles]): the greeting names one the session lacks.

const pluginDev = "plugin-dev@claude-plugins-official:plugin-structure"

func (f *fixture) withRoles(roles string) {
	path := filepath.Join(f.se, "se.toml")
	data, _ := os.ReadFile(path)
	write(f.t, path, string(data)+roles)
}

func (f *fixture) skillLine() []string {
	var out []string
	for _, line := range f.said() {
		if strings.Contains(line, "SE's agents") || strings.HasPrefix(line, "Skills check") {
			out = append(out, line)
		}
	}
	return out
}

func TestAListedSkillTheSessionLacksIsNamedInOneLineWithItsInstall(t *testing.T) {
	f := setup(t)
	f.withRoles("[roles.worker]\nskills = [\"" + pluginDev + "\"]\n[roles.reviewer]\nskills = [\"" + pluginDev + "\", \"example-skills@anthropic-agent-skills:skill-creator\"]\n")
	equal(t, f.skillLine(), []string{"Missing for SE's agents: plugin-dev:plugin-structure (worker, reviewer); example-skills:skill-creator (reviewer). Install: claude plugin install plugin-dev@claude-plugins-official && claude plugin install example-skills@anthropic-agent-skills"})
}

func TestTheRolesKeepTheFilesOrder(t *testing.T) {
	f := setup(t)
	f.withRoles("[roles.zeta]\nskills = [\"a@m:x\"]\n[roles.alpha]\nskills = [\"a@m:x\"]\n")
	equal(t, f.skillLine(), []string{"Missing for SE's agents: a:x (zeta, alpha). Install: claude plugin install a@m"})
}

func TestAnInstalledOrSkillsFolderPluginIsNotNamed(t *testing.T) {
	f := setup(t)
	f.withRoles("[roles.worker]\nskills = [\"" + pluginDev + "\", \"tools@team:lint\"]\n")
	claude := f.env["CLAUDE_CONFIG_DIR"]
	write(t, filepath.Join(claude, "plugins", "installed_plugins.json"), `{"version": 2, "plugins": {"plugin-dev@claude-plugins-official": [{}]}}`)
	write(t, filepath.Join(claude, "skills", "tools", ".claude-plugin", "plugin.json"), "{}")
	equal(t, f.skillLine(), []string(nil))
}

func TestAPluginFromAnotherMarketplaceDoesNotCount(t *testing.T) {
	f := setup(t)
	f.withRoles("[roles.worker]\nskills = [\"" + pluginDev + "\"]\n")
	write(t, filepath.Join(f.env["CLAUDE_CONFIG_DIR"], "plugins", "installed_plugins.json"), `{"version": 2, "plugins": {"plugin-dev@elsewhere": [{}]}}`)
	equal(t, len(f.skillLine()), 1)
}

func TestInTheCloudTheLineSaysTheEnvironmentProvidesPlugins(t *testing.T) {
	f := setup(t)
	f.env["CLAUDE_CODE_REMOTE"] = "true"
	f.withRoles("[roles.worker]\nskills = [\"" + pluginDev + "\"]\n")
	equal(t, f.skillLine(), []string{`Missing for SE's agents: plugin-dev:plugin-structure (worker). This cloud session lacks them; the cloud environment provides plugins (docs/install.md "Claude Code cloud")`})
}

func TestABadRolesListIsNamedAndTheGreetingStillAppears(t *testing.T) {
	f := setup(t)
	f.withRoles("[roles.worker]\nskills = [\"plugin-dev\"]\n")
	equal(t, f.said()[0], "SE 1.2.0 started")
	equal(t, f.skillLine(), []string{"Skills check not done: " + filepath.Join(f.se, "se.toml") + ": [roles.worker] skills entry 'plugin-dev' is not `<plugin>@<marketplace>:<skill>`"})
}

func TestWithoutDocsURLTheGreetingNamesTheDocsOfSEsHome(t *testing.T) {
	f := setup(t)
	write(t, filepath.Join(f.se, "se.toml"), "[project]\nversion = \"1.2.0\"\n")
	f.origins[f.se] = "https://github.com/alice/se.git"
	lineWith(t, f.said(), "[Documentation](https://alice.github.io/se/)")
	delete(f.origins, f.se) // no origin: nothing guesses one
	lineWith(t, f.said(), "[Documentation](.)")
	lineWith(t, f.said(), "[2 skills](.#docs-skills)")
}

func TestTheFullStatusShowsTheNotesTheFirstLineAndKernsLineAboveTheComponents(t *testing.T) {
	// The status by hand (and the refresh's trial start): the notes, the report's first line,
	// kern's line, then each component.
	f := setup(t)
	bareKern(t, f.se)
	f.checked()
	lines := strings.Split(f.status(f.request("", "--note", "a note", "--kern-failed", "boom")), "\n")
	equal(t, lines[:3], []string{"a note", "SE 1.2.0 started", "kern 0.2.0: failed: boom"})
}

func TestTheVerbRefusesWithoutSEsRoot(t *testing.T) {
	// The start's lines answer from the root it names; a template that is gone is a stop.
	f := setup(t)
	os.Remove(filepath.Join(f.se, "templates", "boot-report.md"))
	lines := f.said()
	if !strings.HasPrefix(lines[0], start.Stop+": the start report cannot be written: ") {
		t.Fatal(lines)
	}
}
