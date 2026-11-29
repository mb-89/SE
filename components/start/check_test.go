package start_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/git"
	"se/components/start"
)

// The update check, `se start-check` (docs/start.md "Start and refresh"): every remote read once,
// the work and the component listing asked of their programs, all kept in the cache the greeting
// reads. The fixture is status_test.go's; the remotes answer from the tags a test gives them.

// tagged answers the fixture's origins and hooks as checkouts does, and `git ls-remote` of each url
// from its tags; a url it lacks cannot be reached.
type tagged struct {
	checkouts
	tags  map[string][]string
	mu    sync.Mutex // the check reads each remote in a goroutine of its own
	reads []string
}

func (g *tagged) Run(ctx context.Context, c git.Command) (string, error) {
	if len(c.Args) > 0 && c.Args[0] == "ls-remote" {
		url := c.Args[len(c.Args)-1]
		g.mu.Lock()
		g.reads = append(g.reads, url)
		g.mu.Unlock()
		list, ok := g.tags[url]
		if !ok {
			return "", &git.Error{Command: c, Code: 128, Stderr: "fatal: unable to access '" + url + "': Could not resolve host", Err: errors.New("exit status 128")}
		}
		out := ""
		for _, tag := range list {
			out += aSHA + "\trefs/tags/" + tag + "\n"
		}
		return out, nil
	}
	return g.checkouts.Run(ctx, c)
}

// remotes makes the fixture's remotes answer with tags; the url it names nothing for is offline.
func (f *fixture) remotes(tags map[string][]string) *tagged {
	g := &tagged{checkouts: checkouts{f.origins, f.hooks}, tags: tags}
	f.t.Cleanup(git.Use(g))
	return g
}

// suite is the tags of setup's remotes as the Python suite's check found them.
func suite() map[string][]string {
	return map[string][]string{seURL: {"v1.2.0", "v1.3.0", "v2.0.0"}, libURL: {"v1.2.0", "v1.4.1", "v2.0.0"},
		toolURL: {"v2.0.3", "v2.1.0"}, obsURL: {"v0.9.0"}, deepURL: {}}
}

// programs is the fake of what the check runs: SE's work check answering work (failing with
// workFails), the project's listing answering listing; it records each command.
type programs struct {
	work      string
	workFails string
	listing   func(ctx context.Context, dir string, argv []string) (string, string, int, error)
	calls     [][]string
	dirs      []string
}

func (p *programs) run(ctx context.Context, dir string, argv []string) (string, string, int, error) {
	p.calls, p.dirs = append(p.calls, argv), append(p.dirs, dir)
	switch {
	case holds(argv, "work-check"):
		if p.workFails != "" {
			return "", "error: " + p.workFails + "\n", 1, nil
		}
		if p.work == "" {
			return "null\n", "", 0, nil
		}
		return p.work + "\n", "", 0, nil
	case p.listing != nil:
		return p.listing(ctx, dir, argv)
	}
	return "", "", 1, errors.New("unexpected command")
}

func (f *fixture) checkWorld(p *programs) start.World {
	w := f.world()
	w.Run = p.run
	return w
}

func (f *fixture) check(p *programs) ([]string, bool) {
	f.t.Helper()
	lines, ok, err := start.Check(ctx, f.checkWorld(p), start.Request{SE: f.se, Root: f.project, Local: f.config, Cache: f.cache})
	if err != nil {
		f.t.Fatal(err)
	}
	return lines, ok
}

func jsonOf(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func TestTheCheckReadsEveryRemoteOnceAndNamesEachComponentsState(t *testing.T) {
	f := setup(t)
	g := f.remotes(suite())
	lines, ok := f.check(&programs{})
	if !ok {
		t.Fatal(lines)
	}
	equal(t, lines[:2], []string{"SE 1.2.0 started", "Update check: 0 min ago"})
	lineWith(t, lines, `tool: in use 2.0.3; latest 2.1.0; up to date; 2.1.0 is outside ~2.0.1, never applied by refresh; to take it, set version = "^2.1" in [components.tool] of `)
	lineWith(t, lines, `lib: in use 1.2.0; latest 2.0.0; update due to 1.4.1; 2.0.0 is outside ^1.2, never applied by refresh; to take it, set version = "^2.0" in [components.lib] of `)
	lineWith(t, lines, "obs: in use none (pinned to commit aaaaaaa); latest 0.9.0; pinned by commit")
	lineWith(t, lines, "Refresh: se refresh --se "+filepath.ToSlash(f.se))
	sort.Strings(g.reads)
	equal(t, g.reads, []string{libURL, obsURL, seURL, toolURL}) // one read each
	cache := start.ReadCache(f.cache)
	if cache.CheckedAt == nil || *cache.CheckedAt != f.now || cache.StartedAt != nil {
		t.Fatalf("cache %+v", cache)
	}
	equal(t, jsonOf(cache.Remotes[libURL]), `{"versions":[[1,2,0],[1,4,1],[2,0,0]]}`)
	report := start.ReadStatus(ctx, f.world(), f.se, f.project, f.config, f.cache, true)
	equal(t, states(report)["lib"].Due, &start.Version{1, 4, 1}) // the greeting reads what it cached
}

func TestAnUnreachableRemoteIsNamedWithTheRemedyAndTheReportStillAppears(t *testing.T) {
	f := setup(t)
	f.remotes(map[string][]string{})
	lines, ok := f.check(&programs{})
	if ok {
		t.Fatal("a failed read fails the check")
	}
	equal(t, lines[0], "SE 1.2.0 started")
	lineWith(t, lines, "Update check not done: lib: cannot reach "+libURL+": fatal: unable to access '"+libURL+"': Could not resolve host; run it by hand to see the cause: se start-check --se "+filepath.ToSlash(f.se))
	equal(t, jsonOf(start.ReadCache(f.cache).Remotes[libURL]), jsonOf(map[string]string{"error": "cannot reach " + libURL + ": fatal: unable to access '" + libURL + "': Could not resolve host"}))
}

func TestAnInstalledCopyIsCheckedAtItsPluginManifestsRepository(t *testing.T) {
	f := setup(t)
	os.RemoveAll(filepath.Join(f.se, ".git"))
	delete(f.origins, f.se)
	write(t, filepath.Join(f.se, ".claude-plugin", "plugin.json"), `{"name": "se", "repository": "`+seURL+`"}`)
	g := f.remotes(suite())
	lines, _ := f.check(&programs{})
	lineWith(t, lines, "SE: in use 1.2.0 (an installed copy); latest 2.0.0; update due to 1.3.0")
	if !holds(g.reads, seURL) {
		t.Fatal(g.reads)
	}
}

func TestTheCheckCachesTheWorkItsPythonReadsAndNamesItsLines(t *testing.T) {
	f := setup(t)
	f.remotes(current())
	write(t, filepath.Join(f.project, ".git", "HEAD"), "")
	p := &programs{work: jsonOf(due())}
	lines, _ := f.check(p)
	equal(t, workLines(lines), []string{retroLine(f.se), overhaulLine(f.se),
		f.fleetLine("Fleet: 3 findings (failed check #7; stray branch #3, #5)")})
	equal(t, p.calls[0][len(p.calls[0])-3:], []string{"work-check", "--worktree", f.project})
	equal(t, p.calls[0][:7], []string{"uv", "run", "--no-project", "--python", ">=" + start.PythonVersion, "python", filepath.ToSlash(filepath.Join(f.se, "scripts", "work_tickets.py"))})
	equal(t, jsonOf(start.ReadCache(f.cache).Work), jsonOf(due())) // the greeting reads it there
}

func TestWithoutGhOrOutsideACheckoutTheWorkCheckNamesNothing(t *testing.T) {
	f := setup(t)
	f.remotes(current())
	p := &programs{work: jsonOf(due())}
	lines, _ := f.check(p)
	equal(t, workLines(lines), []string(nil)) // the project is no checkout: nothing runs
	equal(t, len(p.calls), 0)
	write(t, filepath.Join(f.project, ".git", "HEAD"), "")
	p.work = ""
	lines, _ = f.check(p)
	equal(t, workLines(lines), []string(nil)) // no gh: the work check answers null
	equal(t, len(p.calls), 1)
	if start.ReadCache(f.cache).Work != nil {
		t.Fatal("no work is cached")
	}
}

func TestAWorkCheckThatFailsNamesItsCauseInEachPart(t *testing.T) {
	f := setup(t)
	f.remotes(current())
	write(t, filepath.Join(f.project, ".git", "HEAD"), "")
	lines, _ := f.check(&programs{workFails: "Cannot read the project config se.toml"})
	why := "work_tickets.py work-check failed: Cannot read the project config se.toml"
	equal(t, workLines(lines), []string{"Retro check not done: " + why + "; run it by hand to see the cause: se start-check --se " + filepath.ToSlash(f.se),
		"Fleet check not done: " + why + "; run it by hand to see the cause: se start-check --se " + filepath.ToSlash(f.se)})
}

func TestTheRefreshReadsNoWorkAndKeepsTheCachedOne(t *testing.T) {
	f := setup(t)
	f.remotes(current())
	write(t, filepath.Join(f.project, ".git", "HEAD"), "")
	p := &programs{work: jsonOf(due())}
	f.check(p)
	lines, ok := start.Refresh(ctx, f.checkWorld(p), start.Request{SE: f.se, Root: f.project, Local: f.config, Cache: f.cache})
	if !ok {
		t.Fatal(lines)
	}
	equal(t, lines[0], "Everything is up to date; nothing moved.")
	equal(t, len(p.calls), 1) // refresh reads no work
	equal(t, jsonOf(start.ReadCache(f.cache).Work), jsonOf(due()))
}

// The project's components: its listing command, run by the check, reported by the greeting.

const listingTable = `component  kind     installed      newest  repository
html       adapter  1.0.0          1.1.0   https://git.example.org/team/obs-html.git  (update)
dark       style    not installed  2.0.0   https://git.example.org/team/obs-dark.git
plain      style    1.0.0          1.0.0   https://git.example.org/team/obs-plain.git
gone       style    0.3.0          -       -
`

func (f *fixture) withListing() {
	path := filepath.Join(f.project, "se.toml")
	data, _ := os.ReadFile(path)
	write(f.t, path, "[project]\ncomponents = [\"uv\", \"run\", \"obs-components\"]\n"+string(data))
}

func TestTheCheckRunsTheListingInTheCheckoutAndTheGreetingNamesWhatItOffers(t *testing.T) {
	f := setup(t)
	f.remotes(current())
	f.withListing()
	p := &programs{listing: func(context.Context, string, []string) (string, string, int, error) {
		return listingTable, "obs-components: warning: a host cannot be listed\n", 0, nil
	}}
	lines, _ := f.check(p)
	equal(t, p.calls, [][]string{{"uv", "run", "obs-components"}})
	equal(t, p.dirs, []string{f.project})
	equal(t, componentLines(lines), []string{"Component html (adapter): 1.0.0 -> 1.1.0; update it: uv run obs-components update html",
		"Component dark (style): not installed, newest 2.0.0; install it: uv run obs-components install dark"})
	cached := start.ReadCache(f.cache).Components
	equal(t, jsonOf(cached["command"]), `["uv","run","obs-components"]`)
	equal(t, cached["root"], filepath.ToSlash(f.project))
	equal(t, componentLines(f.said()), componentLines(lines)) // the greeting reads it
}

func TestAProjectWithoutTheSettingRunsNoListing(t *testing.T) {
	f := setup(t)
	f.remotes(current())
	p := &programs{listing: func(context.Context, string, []string) (string, string, int, error) {
		t.Fatal("no listing")
		return "", "", 0, nil
	}}
	lines, _ := f.check(p)
	equal(t, componentLines(lines), []string(nil))
	if start.ReadCache(f.cache).Components != nil {
		t.Fatal("no listing is cached")
	}
}

func TestTheListingsTableIsReadRowByRow(t *testing.T) {
	offers, err := start.ParseListing(listingTable)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, jsonOf(offers[1]), `{"installed":"not installed","kind":"style","name":"dark","newest":"2.0.0"}`)
	equal(t, len(offers), 4)
	_, err = start.ParseListing("component  kind  installed  newest  repository\nhtml  adapter\n")
	equal(t, err.Error(), "a row has 2 columns, not 5: html  adapter")
}

func TestAListingThatFailsHasNoTableTakesTooLongOrDoesNotStartAnswersItsError(t *testing.T) {
	argv := []string{"obs-components"}
	answer := func(out, errs string, code int, err error) start.Run {
		return func(context.Context, string, []string) (string, string, int, error) { return out, errs, code, err }
	}
	slow := func(ctx context.Context, _ string, _ []string) (string, string, int, error) {
		<-ctx.Done()
		return "", "", -1, nil
	}
	for _, c := range []struct {
		run  start.Run
		want string
	}{
		{answer("", "obs-components: no remote\n", 1, nil), "obs-components failed with exit code 1: obs-components: no remote"},
		{answer("nothing here\n", "", 0, nil), "obs-components: its output holds no table headed component  kind  installed  newest  repository"},
		{slow, "obs-components took longer than 0.05 s"},
		{answer("", "", -1, errors.New("exec: \"obs-components\": executable file not found in $PATH")), "obs-components did not start: exec: \"obs-components\": executable file not found in $PATH"},
	} {
		equal(t, start.ListComponents(ctx, c.run, t.TempDir(), argv, 50*time.Millisecond), start.Object{"error": c.want})
	}
}

func TestTheCheckVerbsRemedyNamesTheSEBinary(t *testing.T) {
	f := setup(t)
	f.remotes(map[string][]string{})
	lines, _ := f.check(&programs{})
	for _, line := range lines {
		if strings.Contains(line, "se_start") {
			t.Fatal(line)
		}
	}
}
