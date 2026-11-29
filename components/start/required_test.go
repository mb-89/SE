package start_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/components/start"
)

// SE's required components at the greeting: the table, the update line and the stops (status_test.go holds the fixture).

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
	equal(t, updateLine(report), "Newest versions not read yet; the next start shows them.") // the required rows count too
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
	equal(t, updateLine(report), "Newest versions not read yet; the next start shows them.")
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
	equal(t, updateLine(report), "The next SE release brings kern 0.3.0 and obs 10.4.0.")
}

func TestSEBehindAndARequiredRowBehindNameTheUpdateAndTheNextSERelease(t *testing.T) {
	f := setup(t)
	f.newestRead("v1.3.0", "v0.3.0", "v10.3.2", "v0.5.2")
	report, _ := f.requiredStart("")
	equal(t, updateLine(report), "To update: /se:update. The next SE release brings kern 0.3.0.")
}

func TestAReportWhoseEveryRowIsCurrentSaysEverythingIsCurrent(t *testing.T) {
	f := setup(t)
	f.newestRead("v1.2.0", "v0.2.0", "v10.3.2", "v0.5.2")
	report, _ := f.requiredStart("")
	equal(t, updateLine(report), "Everything is current.")
}

func TestARequiredComponentThatDidNotLoadIsNamedInTheLastLine(t *testing.T) {
	f := setup(t)
	f.newestRead("v1.2.0", "v0.2.0", "v10.3.2", "v0.5.2")
	f.loaders.obs = ""
	report, _ := f.requiredStart("")
	lineWith(t, table(report), "| obs | none | 10.3.2 |")
	equal(t, updateLine(report), "Not loaded: obs and obs-html. SE cannot start.")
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
			!strings.Contains(guards[0], "refuse_stop = false (built in): the Stop hook never refuses a stop")) {
			t.Fatal(host, guards)
		}
	}
}

func TestTheCopilotGuardsLineNamesWhatEachSettingMakesSEDo(t *testing.T) {
	// scripts/copilot_guards.py `state`, as the start context's line says it: the setting, whether
	// it is built in, and the behaviour it causes; Claude Code's greeting has no line.
	root := t.TempDir()
	equal(t, start.CopilotGuards(root, "claude"), []string(nil))
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = false (built in): the Stop hook never refuses a stop; it says what is undelivered. docs/copilot.md \"What a session costs\" says what each costs."})
	write(t, filepath.Join(root, "se.toml"), "[copilot]\nrefuse_stop = true\n")
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = true: the Stop hook refuses a stop while the work is undelivered, [stop] refusals times in a row. docs/copilot.md \"What a session costs\" says what each costs."})
	write(t, filepath.Join(root, "se.toml"), "[copilot]\nrefuse_stop = false\n")
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = false (built in): the Stop hook never refuses a stop; it says what is undelivered. docs/copilot.md \"What a session costs\" says what each costs."})
}

func TestNoGuardLineNamesAStateWithoutItsBehaviour(t *testing.T) {
	// The 24 Nov greeting read `start_sessions = true: off, today's behaviour`, which a session took
	// for "starting is off" (retro #1810): a line says what SE does, never only `on` or `off`.
	for _, text := range []string{"", "[copilot]\nrefuse_stop = true\n"} {
		root := t.TempDir()
		write(t, filepath.Join(root, "se.toml"), text)
		line := start.CopilotGuards(root, "copilot")[0]
		if strings.Contains(line, ": on,") || strings.Contains(line, ": off,") || strings.Contains(line, "today's behaviour") ||
			strings.Contains(line, "start_sessions") || !strings.Contains(line, "the Stop hook ") {
			t.Fatal(line)
		}
	}
}

func TestAnUnreadableGuardSettingKeepsEveryGuardOnAndSaysSo(t *testing.T) {
	for _, text := range []string{"[copilot]\nrefuse_stop = \"yes\"\n", "[copilot\n", "copilot = false\n", "copilot = \"refuse_stop\"\n", "copilot = [true]\n"} {
		root := t.TempDir()
		write(t, filepath.Join(root, "se.toml"), text)
		line := start.CopilotGuards(root, "copilot")[0]
		if !strings.HasPrefix(line, "Copilot guards: [copilot] refuse_stop = false: the Stop hook never refuses a stop; it says what is undelivered (") ||
			!strings.Contains(line, "; every guard stays on)") || strings.Contains(line, "(built in)") {
			t.Fatal(text, line)
		}
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "se.toml"), "[copilot]\nrefuse_stop = \"yes\"\n")
	broken := " (copilot.refuse_stop in " + filepath.Join(root, "se.toml") + " must be true or false; fix it or remove it for the built-in false; every guard stays on)"
	equal(t, start.CopilotGuards(root, "copilot"), []string{"Copilot guards: [copilot] refuse_stop = false: the Stop hook never refuses a stop; it says what is undelivered" + broken + ". docs/copilot.md \"What a session costs\" says what each costs."})
}

// What is due in the work: a retro, an overhaul and the fleet's findings, from the cache.

func TestSEsObsCallsUseSEsOwnObsFolderSoTwoSEsNeverReinstallEachOthersComponents(t *testing.T) {
	// SE#1991: an installed SE and its newer checkout locked different obs-html releases in one
	// machine folder, and each start reinstalled the other's, fetch and build included. Every obs
	// call of SE's start now names SE's own folder; the tree placement names none.
	f := setup(t)
	f.loaders.installed, f.loaders.offered = map[string]any{}, []string{"obs-html"}
	f.requiredStart("")
	own := []string{"OBS_LOCAL_FOLDER=" + filepath.Join(f.se, ".se", "obs-local")}
	equal(t, len(f.loaders.envs), len(f.loaders.calls))
	equal(t, f.loaders.envs[0], []string(nil)) // the placement of SE's tree
	for i := range f.loaders.calls[1:] {
		equal(t, f.loaders.envs[i+1], own)
	}
}

func TestTheMachinesObsFolderWinsOverSEsOwn(t *testing.T) {
	f := setup(t)
	f.env["OBS_LOCAL_FOLDER"] = "/machine/obs"
	f.requiredStart("")
	for i, call := range f.loaders.calls {
		if len(f.loaders.envs[i]) != 0 {
			t.Fatalf("%q carries %q", call, f.loaders.envs[i])
		}
	}
}

func TestAWarmStartRunsOnlyItsPlacementProbeAndAdapterHelpNeverAnInstall(t *testing.T) {
	// SE#1991's budget held by the work a start does, not the clock (docs/tests.md "Test budget"):
	// with obs-html installed at SE's lock, a start installs and fetches nothing, one call per
	// required component obs loads and one placement.
	f := setup(t)
	f.requiredStart("")
	if install := filteredCalls(f.loaders.calls, "obs-components"); len(install) != 0 {
		t.Fatalf("a warm start installed: %q", install)
	}
	adapters := 0
	for _, entry := range f.loaders.installed {
		if entry.(map[string]any)["kind"] == "adapter" {
			adapters++
		}
	}
	equal(t, len(f.loaders.calls), 1+1+adapters) // the placement, obs's probe, each adapter's --help
}

func TestAStartInACheckoutOfSENewerThanTheInstalledOneMakesEveryCallToOneRoot(t *testing.T) {
	// SE#1835's rider of 29 Nov: the checkout's start ran with the installed SE as its root, and
	// called scripts the installed SE lacks. A start in a checkout of SE uses it for every call.
	f := setup(t)
	f.requiredSE()
	write(t, filepath.Join(f.se, ".claude-plugin", "plugin.json"), `{"name": "se"}`)
	checkout := filepath.Join(filepath.Dir(f.se), "checkout")
	if err := os.CopyFS(checkout, os.DirFS(f.se)); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(checkout, "se.toml"))
	write(t, filepath.Join(checkout, "se.toml"), strings.Replace(string(data), `version = "1.2.0"`, `version = "1.3.0"`, 1))
	os.MkdirAll(filepath.Join(checkout, "scripts"), 0o755)
	report, session := f.requiredStart(checkout)
	equal(t, report[0], "SE 1.3.0 started")
	lineWith(t, session, "SE root: this checkout of SE (1.3.0), not the installed SE 1.2.0 the host loaded")
	if len(f.loaders.calls) == 0 {
		t.Fatal("the start made no call")
	}
	for _, call := range f.loaders.calls {
		for _, word := range call {
			if strings.Contains(filepath.ToSlash(word), filepath.ToSlash(f.se)) {
				t.Fatalf("%q goes to the installed SE", call)
			}
		}
	}
	equal(t, f.loaders.calls[0][6:9], []string{filepath.ToSlash(filepath.Join(checkout, "scripts", "se_modules.py")), "--root", checkout})
	for _, asked := range f.loaders.asked {
		if strings.Contains(asked[1], f.se) {
			t.Fatalf("the core is asked for the installed SE: %q", asked)
		}
	}
}
