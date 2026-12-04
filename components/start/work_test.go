package start_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/components/start"
)

// What is due in the work, the components offered and the skills a role lacks, in the greeting (status_test.go holds the fixture).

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

func (f *fixture) workStatus() []string { return workLines(strings.Split(f.status(f.request("")), "\n")) }

const retroRun = "; the next issue SE files (work_tickets.py file) files it first, and a retro agent runs it in its own session: "

func retroLine(se string) string {
	return "Retro due: 12 came back since the last retro (due at 10)" + retroRun + "uv run --no-project python " + filepath.ToSlash(se) + "/scripts/retro.py collect <retro issue> --out <draft>"
}

func overhaulLine(se string) string {
	return "Overhaul due: 3 retros closed since the last overhaul (due at 3)" + retroRun + "uv run --no-project python " + filepath.ToSlash(se) + "/scripts/overhaul.py read <overhaul issue> --out <draft>"
}

func (f *fixture) fleetLine(head string) string {
	return head + "; see each with its remedy: uv run --no-project python " + filepath.ToSlash(f.se) + "/scripts/work_tickets.py fleet-check --worktree " + filepath.ToSlash(f.project)
}

func TestWithTheOverhaulCountdownOffTheGreetingIsUnchanged(t *testing.T) {
	// A cache from a work check with the countdown off holds no overhaul part: the retro and the
	// fleet lines alone.
	f := setup(t)
	work := due()
	delete(work, "overhaul")
	f.seedWork(work)
	equal(t, f.workStatus(), []string{retroLine(f.se), f.fleetLine("Fleet: 3 findings (failed check #7; stray branch #3, #5)")})
}

func TestADueRetroOverhaulAndTheFleetsFindingsAppearFromASeededCache(t *testing.T) {
	f := setup(t)
	f.seedWork(due())
	expected := []string{retroLine(f.se), overhaulLine(f.se), f.fleetLine("Fleet: 3 findings (failed check #7; stray branch #3, #5)")}
	equal(t, workLines(f.said()), []string(nil))
	equal(t, f.workStatus(), expected)
	equal(t, len(f.spawned), 0)
}

func TestThePartsKernHoldsLiveReplaceTheCachedOnesAndSaySo(t *testing.T) {
	f := setup(t)
	f.seedWork(due())
	num := func(n int) json.Number { return json.Number(fmt.Sprint(n)) }
	f.live = start.Object{"fleet": map[string]any{"findings": []any{map[string]any{"kind": "conflict", "issue": num(9)}}, "issues": num(14), "from": "kern"}}
	equal(t, f.workStatus(), []string{retroLine(f.se), overhaulLine(f.se),
		f.fleetLine("Fleet: 1 finding (conflict #9), live from kern over 14 issues read")})
	f.live["retro"] = map[string]any{"count": num(3), "due_after": num(3), "due": true, "open": []any{},
		"reason": "3 came back since the last retro (due at 3)", "issues": num(14), "from": "kern"}
	if line := f.workStatus()[0]; !strings.HasPrefix(line, "Retro due: 3 came back since the last retro (due at 3), live from kern; ") {
		t.Fatal(line)
	}
	f.live["overhaul"] = map[string]any{"count": num(4), "due_after": num(3), "due": true, "open": []any{}, "issues": num(14),
		"reason": "4 retros closed since the last overhaul (due at 3)", "from": "kern"}
	if line := f.workStatus()[1]; !strings.HasPrefix(line, "Overhaul due: 4 retros closed since the last overhaul (due at 3), live from kern; ") {
		t.Fatal(line)
	}
	f.live["overhaul"] = map[string]any{"count": num(2), "due_after": num(3), "due": false, "open": []any{}, "reason": "", "issues": num(14), "from": "kern"}
	if len(filtered(f.workStatus(), "Overhaul")) > 0 {
		t.Fatal("an overhaul not due is no line")
	}
	// An open run is named while it is open, due or not: it holds back SE's filing.
	retro := f.live["retro"].(map[string]any)
	retro["due"], retro["open"] = false, []any{num(41)}
	equal(t, f.workStatus()[0], "Retro open: #41, live from kern; SE files no new issue until the person has decided its findings in an SE session; a retro agent runs it in its own session: uv run --no-project python "+filepath.ToSlash(f.se)+"/scripts/retro.py collect <retro issue> --out <draft>")
	equal(t, workLines(f.said()), []string(nil))
}

func TestWithoutACoreTheLiveReadAnswersNoneAndTheCacheStands(t *testing.T) {
	root := t.TempDir()
	equal(t, start.CoreWork(ctx, root), start.Object(nil))
	write(t, filepath.Join(root, ".se", ".runtime", "standing.json"), `{"bus": "nats://127.0.0.1:9", "users": {"client": "x"}}`)
	equal(t, start.CoreWork(ctx, root), start.Object(nil)) // a standing file whose bus is gone
	equal(t, start.CoreWork(ctx, ""), start.Object(nil))
	f := setup(t)
	f.seedWork(due())
	equal(t, len(f.workStatus()), 3)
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
	equal(t, f.workStatus(), []string{"Retro check not done: gh api failed: HTTP 502; run it by hand to see the cause: se start-check --se " + filepath.ToSlash(f.se)})
	equal(t, workLines(f.said()), []string(nil))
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
	if len(f.spawned) != 1 || f.spawned[0][1] != "start-check" {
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
	equal(t, componentLines(lines), []string{"Component check not done: obs-components failed; run it by hand to see the cause: se start-check --se " + filepath.ToSlash(f.se)})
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

func TestTheLeftoversFromASeededCacheAreOneLineByKindWithTheCommandThatListsThem(t *testing.T) {
	f := setup(t)
	f.seedWork(map[string]any{"leftovers": map[string]any{"found": []any{
		map[string]any{"kind": "unmerged branch", "name": "feat/y"},
		map[string]any{"kind": "integrated worktree", "name": "/w/a"},
		map[string]any{"kind": "unmerged branch", "name": "feat/z"}}}})
	want := "Leftovers: 2 unmerged branches (feat/y, feat/z); 1 integrated worktree (/w/a); see each with its last " +
		"commit and age, and the one ref-maintenance run that deletes the branches: uv run --no-project python " +
		filepath.ToSlash(f.se) + "/scripts/work_tickets.py leftovers --worktree " + filepath.ToSlash(f.project)
	equal(t, filtered(strings.Split(f.status(f.request("")), "\n"), "Leftovers"), []string{want})
	equal(t, filtered(f.said(), "Leftovers"), []string(nil))
	f.seedWork(map[string]any{"leftovers": map[string]any{"error": "gh api failed: HTTP 502"}})
	if got := filtered(strings.Split(f.status(f.request("")), "\n"), "Leftovers"); len(got) != 1 || !strings.HasPrefix(got[0], "Leftovers not read: gh api failed: HTTP 502; ") {
		t.Fatalf("got %q", got)
	}
}

func TestTheLeftoverKindsAreWorkTicketsOwn(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "..", "scripts", "work_tickets.py"))
	if err != nil {
		t.Fatal(err)
	}
	block := string(text)
	block = block[strings.Index(block, "LEFTOVER_KINDS = {"):]
	block = block[:strings.Index(block, "}")]
	found := map[string]string{}
	for _, pair := range strings.Split(block[strings.Index(block, "{")+1:], ",") {
		k, v, ok := strings.Cut(pair, ":")
		if ok {
			found[strings.Trim(strings.TrimSpace(k), `"`)] = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	equal(t, found, start.LeftoverKinds)
}

// The work queue's head for SE comes from a complete read of the queue only.
func TestTheStatusNamesTheWorkQueuesHeadForSE(t *testing.T) {
	n := func(v int) json.Number { return json.Number(fmt.Sprint(v)) }
	queue := map[string]any{"complete": false, "entries": []any{
		map[string]any{"role": "worker", "place": "Next", "repo": "alice/app", "number": n(3), "title": "w", "step": "work it"},
		map[string]any{"role": "se", "place": "Escalations", "repo": "alice/app", "number": n(2), "title": "decide", "step": "present it"}}}
	names := start.Object{"work-queue/queue": queue}
	if start.LiveWork(names) != nil {
		t.Fatal("a partial queue names a head")
	}
	queue["complete"] = true
	head := map[string]any{"place": "Escalations", "repo": "alice/app", "number": n(2), "title": "decide", "step": "present it", "from": "kern"}
	equal(t, start.LiveWork(names)["queue"], head)
	f := setup(t)
	f.seedWork(map[string]any{"queue": head})
	equal(t, filtered(strings.Split(f.status(f.request("")), "\n"), "Next for SE"), []string{
		"Next for SE: Escalations: alice/app#2 decide, live from kern; present it; the queue: se work-queue --role se"})
	equal(t, filtered(f.said(), "Next for SE"), []string(nil))
}
