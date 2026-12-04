package checks

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	publiccheck "se/components/public-check"
	"sort"
	"strings"
	"testing"

	"kern/v4/git"
)

// scripted answers SE's Python checks by script name: its stdout and exit code; python_syntax.py
// from the fixture's facts.
func scripted(t *testing.T, answers map[string]struct {
	out  string
	code int
}) Run {
	t.Helper()
	var f fixture
	readJSON(t, "fixture.json", &f)
	facts := pythonFacts(f.Facts)
	return func(ctx context.Context, dir string, argv []string, stdin string) (string, string, int, error) {
		script := filepath.Base(argv[4])
		if script == "python_syntax.py" {
			return facts(ctx, dir, argv, stdin)
		}
		answer, ok := answers[script]
		if !ok {
			return "", "", 0, nil
		}
		return answer.out, "", answer.code, nil
	}
}

type answer = struct {
	out  string
	code int
}

func TestTheReportNamesEachFindingWithItsCheckAndAWarnLevelPasses(t *testing.T) {
	h, _ := build(t)
	h.Run = scripted(t, map[string]answer{
		"rule_of_five.py": {"rule_of_five.py: warning: the root is crowded\nrule_of_five.py: passed at level warn in x\n", 0},
		"readme.py":       {"README.md: no command first\n", 1},
		"generated.py":    {"generated.py: x: unmarked\ngenerated.py: 1 finding(s) in /r (the guidance note)\n", 1},
	})
	var out strings.Builder
	code := Report(context.Background(), h, nil, &out)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if code != 1 {
		t.Errorf("exit %d", code)
	}
	for _, want := range []string{
		"hygiene: rule-of-five: warning: the root is crowded",
		"hygiene: readme: README.md: no command first",
		"hygiene: generated: x: unmarked",
		"hygiene: marker: scripts/tool.py:6: names no issue; write the issue that owns it, #<n>",
		"hygiene: originals: scripts/tool.py:old_function: the Python original of components/alpha; route its callers through the Go port (scripts/go_door.py) and delete it, with no fallback",
	} {
		if !contains(lines, want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
	for _, line := range lines {
		if strings.Contains(line, "finding(s) in /r") || strings.Contains(line, "passed at level warn") {
			t.Errorf("a script's own summary is no finding: %q", line)
		}
	}
	last := lines[len(lines)-1]
	if !strings.HasPrefix(last, "hygiene: refused by binary, marker, git-door, neutral-home, generated, readme, doors, template-engine, spot, fixed-count, ports, originals, scripts, windows-parity (") {
		t.Errorf("the refusal names each check at error, not one at warn: %q", last)
	}
}

func TestLandingHygieneOverSizeAndCountBudgetsIsNotRefused(t *testing.T) {
	h, _ := build(t)
	var out strings.Builder
	if code := Report(context.Background(), h, []string{"large", "long-files", "skill-lines"}, &out); code != 0 {
		t.Fatalf("budget advice refused the landing: %d\n%s", code, out.String())
	}
	for _, name := range []string{"large", "long-files"} {
		if !strings.Contains(out.String(), "hygiene: "+name+": recorded budget advice:") {
			t.Errorf("missing budget report for %s:\n%s", name, out.String())
		}
	}
	if strings.Contains(out.String(), "warning:") || strings.Contains(out.String(), "refused by") {
		t.Fatal(out.String())
	}
}
func TestACheckSEsPythonOwnsThatCannotRunStopsTheRun(t *testing.T) {
	h, _ := build(t)
	h.Run = scripted(t, map[string]answer{"enums.py": {"enums.py: settings unreadable\n", 2}})
	var out strings.Builder
	if code := Report(context.Background(), h, []string{"enums"}, &out); code != 2 ||
		!strings.Contains(out.String(), "hygiene: could not run: enums: enums.py exited with 2: settings unreadable") {
		t.Errorf("exit %d: %s", code, out.String())
	}
}

func TestOneCheckRunsAloneAndAPassNamesHowManyRan(t *testing.T) {
	h, _ := build(t)
	h.Run = scripted(t, nil)
	var out strings.Builder
	if code := Report(context.Background(), h, []string{"enums", "references"}, &out); code != 0 ||
		out.String() != fmt.Sprintf("hygiene: passed (2 checks) in %s\n", h.Root) {
		t.Errorf("exit %d: %q", code, out.String())
	}
}

func TestWithoutAnOriginTheNeutralHomeCheckIsSkippedWithItsReason(t *testing.T) {
	h, _ := build(t)
	t.Cleanup(git.Use(tree{files: h.tracked}))
	h.Run = scripted(t, nil)
	var out strings.Builder
	Report(context.Background(), h, []string{"neutral-home"}, &out)
	if !strings.HasPrefix(out.String(), "hygiene: neutral-home: skipped: "+h.Root+" has no origin remote") ||
		!strings.Contains(out.String(), "hygiene: passed (1 checks)") {
		t.Errorf("got %q", out.String())
	}
}

func TestACheckoutWithoutAReadmeOrDoorsOrInventoryIsToldSo(t *testing.T) {
	root := t.TempDir()
	t.Cleanup(git.Use(tree{}))
	h := &Hygiene{Root: root, SE: root, Run: scripted(t, nil), PublicCheck: passed, ctx: context.Background()}
	if found, _ := h.readme(); !reflect.DeepEqual(found, []string{"README.md: missing; every project opens with its one-page README"}) {
		t.Errorf("readme: %q", found)
	}
	if h.DoorsSkip() != "the checkout declares no door in scripts/doors" {
		t.Errorf("doors: %q", h.DoorsSkip())
	}
	if found, _ := h.scripts(); found != nil {
		t.Errorf("a checkout without the inventory skips the scripts check: %q", found)
	}
	if found, _ := h.ports(); found != nil {
		t.Errorf("a checkout without components/go.mod skips the ports check: %q", found)
	}
}

func TestTheAllowListsSayWhyAndSEsNamesNoHome(t *testing.T) {
	for name, list := range map[string]map[string]string{"BinaryAllowed": BinaryAllowed, "LargeAllowed": LargeAllowed, "HomeAllowed": HomeAllowed} {
		for entry, why := range list {
			if strings.TrimSpace(why) == "" {
				t.Errorf("%s %s says not why", name, entry)
			}
		}
	}
	for entry, allowance := range GitAllowed {
		if strings.TrimSpace(allowance.Why) == "" {
			t.Errorf("GitAllowed %s says not why", entry)
		}
	}
	if len(HomeAllowed) != 0 || len(GitAllowed) != 0 {
		t.Errorf("no file may name the home or run git outside its door: %v %v", HomeAllowed, GitAllowed)
	}
	for name, fact := range KnownFacts {
		if fact.Owner == "" || len(fact.Computes) == 0 || (fact.Level != levelWarn && fact.Level != levelError) {
			t.Errorf("KnownFacts %s: %+v", name, fact)
		}
	}
}

func TestAWarnLevelBecomesARefusalAtError(t *testing.T) {
	for name, level := range Levels {
		if level != levelWarn && level != levelError {
			t.Errorf("%s at %q", name, level)
		}
	}
	h, _ := build(t)
	h.Run = scripted(t, nil)
	results, err := h.RunChecks(context.Background(), "originals")
	if err != nil || len(results) != 1 || len(results[0].Findings) == 0 {
		t.Fatalf("the fixture plants a standing original: %v %v", results, err)
	}
	before := Levels["originals"]
	Levels["originals"] = levelError
	defer func() { Levels["originals"] = before }()
	var out strings.Builder
	if code := Report(context.Background(), h, []string{"originals"}, &out); code != 1 ||
		!strings.Contains(out.String(), "hygiene: refused by originals (") {
		t.Errorf("exit %d: %s", code, out.String())
	}
}

// An import of a Python template engine refuses from the first, in a script and in a test alike
// (work issue go-template-engine-only): the Go engine is the only one.
func TestAnImportOfAPythonTemplateEngineRefuses(t *testing.T) {
	if _, warns := Levels["template-engine"]; warns {
		t.Fatalf("template-engine is at %q, not error", Levels["template-engine"])
	}
	h, _ := build(t)
	h.Run = scripted(t, nil)
	var out strings.Builder
	if code := Report(context.Background(), h, []string{"template-engine"}, &out); code != 1 ||
		!strings.Contains(out.String(), "hygiene: template-engine: scripts/tool.py:3: imports the Python template engine") ||
		!strings.Contains(out.String(), "hygiene: refused by template-engine (") {
		t.Errorf("exit %d: %s", code, out.String())
	}
}

func TestSEsOwnPortsDeclareEveryGoPackage(t *testing.T) {
	h := &Hygiene{Root: filepath.Join("..", ".."), ctx: context.Background()}
	found, err := h.ports()
	if err != nil || len(found) != 0 {
		t.Errorf("%q %v", found, err)
	}
}

func TestTheLongFilesVerbAnswersEachFileWithItsReason(t *testing.T) {
	h, f := build(t)
	long, err := h.LongFiles(f.Parameters.LongLimit)
	if err != nil {
		t.Fatal(err)
	}
	reasons, err := h.LongReasons()
	if err != nil {
		t.Fatal(err)
	}
	if long["docs/long.md"] != 8 || longReason("docs/long.md", reasons) != "a fixture's long page" || longReason("docs/unreasoned.md", reasons) != "" {
		t.Errorf("%v %v", long, reasons)
	}
	if _, generated := long["docs/gen.md"]; generated {
		t.Errorf("a generated file is left out: %v", long)
	}
}

func TestARunOfAnSEScriptInTheProjectsEnvironmentFails(t *testing.T) {
	old := "uv run " + "python" // written split, so this file names no old form itself
	files := map[string]string{
		"docs/a.md": "Run `" + old + " <se>/scripts/work_tickets.py sync`.\n" +
			"Run `uv run --no-project python <se>/scripts/work_tickets.py sync`.\n" +
			"In SE: `" + old + " scripts/hygiene.py`, `" + old + " tests/go_answers.py record`.\n" +
			"A project's own: `" + old + " inspect.py`, `" + old + " -c 1`.\n",
		"scripts/b.py": "#!/usr/bin/env -S " + old + "\n" +
			"LINE = f\"" + old + " {HERE / 'x.py'}\"\n" +
			"WRAPPED = (\"run: " + old + " \"\n",
		"components/c.go":          "line := \"" + old + " \" + se + \"/scripts/retro.py\"\nfmt.Sprintf(\"" + old + " %s/scripts\")\n",
		"tests/d.py":               "\"" + old + " /x/se/scripts/work_tickets.py\", \"" + old + " ~/.claude/skills/se/scripts/x.py\"\n",
		"docs/retro-2026-01-01.md": "`" + old + " <se>/scripts/retro.py collect`\n",
	}
	root := t.TempDir()
	var names []string
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	t.Cleanup(git.Use(tree{files: names}))
	h := &Hygiene{Root: root, ctx: context.Background()}
	remedy := "`uv run python` runs SE's script in the project's environment, which it syncs and writes into; write `uv run --no-project python` (scripts/se_script.py RUN)"
	found, err := h.RunForm(map[string]string{"docs/retro-*.md": "a record"})
	want := []string{"components/c.go:1: " + remedy, "components/c.go:2: " + remedy, "docs/a.md:1: " + remedy,
		"scripts/b.py:2: " + remedy, "scripts/b.py:3: " + remedy, "tests/d.py:1: " + remedy}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Errorf("%v\n got %q\nwant %q", err, found, want)
	}
	h.tracked = nil
	all, _ := h.RunForm(map[string]string{})
	if !contains(all, "docs/retro-2026-01-01.md:1: "+remedy) {
		t.Errorf("a record outside the skipped files is one: %q", all)
	}
}

func TestASpotFactLeftAtWarnOnceNoSecondComputationStandsIsRefused(t *testing.T) {
	h, _ := build(t)
	h.Run = scripted(t, nil)
	h.Facts = map[string]KnownFact{"acceptance": {"scripts/tool.py:other", []string{"none.computes"}, levelWarn, "a fact"}}
	found, err := h.spot()
	want := []string{`acceptance: no second computation left at level warn: set its level to "error" in KnownFacts (components/checks/hygiene.go; rule book tst-007)`}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Errorf("%v %q", err, found)
	}
}

func TestACheckLeftAtWarnWithNothingFoundIsRefusedNamingTheStepToError(t *testing.T) {
	levels := map[string]string{"moving": levelWarn, "moved": levelWarn, "strict": levelError}
	results := []Result{{"moving", []string{"scripts/a.py: still the old way"}}, {"moved", nil}, {"strict", nil}}
	want := map[string]string{"moved": `no finding left at level warn: set its level to "error" in Levels (components/checks/hygiene.go; rule book tst-007)`}
	if got := WarnLeftBehind(results, levels); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	// On SE's own checkout (Root is SE) the report refuses it; on a project, whose levels SE's
	// migrations are not, it does not.
	h, _ := build(t)
	h.Run = scripted(t, nil)
	var out strings.Builder
	h.Facts = map[string]KnownFact{}
	if code := Report(context.Background(), h, []string{"enums"}, &out); code != 0 {
		t.Errorf("a check that did not run is not left behind: %s", out.String())
	}
	Levels["enums"] = levelWarn
	defer delete(Levels, "enums")
	out.Reset()
	if code := Report(context.Background(), h, []string{"enums"}, &out); code != 1 || !strings.Contains(out.String(), "hygiene: enums: no finding left at level warn") {
		t.Errorf("exit %d: %s", code, out.String())
	}
	h.SE = t.TempDir()
	out.Reset()
	if code := Report(context.Background(), h, []string{"enums"}, &out); code != 0 {
		t.Errorf("a project's checkout: exit %d: %s", code, out.String())
	}
}

func TestATrackedDependencyLockFileFailsNamingItsRemedy(t *testing.T) {
	root := t.TempDir()
	files := []string{"app/uv.lock", "go.sum", "se.lock"}
	for _, name := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(git.Use(tree{files: files, origin: "https://example.com/alice/fixture.git"}))
	found, err := (&Hygiene{Root: root, SE: root}).lockFiles()
	want := []string{"app/uv.lock, se.lock: a dependency lock file is an ignored local cache that every suite run " +
		"resolves again, never committed (docs/modules.md \"The lock\"); run `git rm --cached app/uv.lock` and " +
		"`git rm --cached se.lock`, and ignore it in .gitignore. Every commit is refused while the tree tracks one, a repair of a base that tracks it included: untrack it on that same branch"}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Errorf("%v %q", err, found)
	}
}

// passed stands in for the public check, which the component's own tests hold
// (components/public-check): it passes.
func passed(*publiccheck.Options, io.Writer) int { return 0 }

// The check public reads the public check's refusal: its hit lines, without the check's warnings
// and summary of a pass; a check that cannot run is a check that could not run.
func TestThePublicCheckIsTheComponentsOverSesOwnLine(t *testing.T) {
	var asked *publiccheck.Options
	h := &Hygiene{Root: "repo", SE: "se", PublicCheck: func(o *publiccheck.Options, out io.Writer) int {
		asked = o
		io.WriteString(out, "public-check: warning: no local list\nx.txt:1:1: user-profile-path\npublic-check: FAILED with 1 hit(s)\n")
		return 1
	}}
	found, err := h.public()
	if err != nil || len(found) != 2 || found[0] != "x.txt:1:1: user-profile-path" {
		t.Fatalf("found %q, %v", found, err)
	}
	if !asked.OwnLine || asked.Repo != "repo" || asked.SE != "se" {
		t.Fatalf("asked %+v", asked)
	}
	h.PublicCheck = func(*publiccheck.Options, io.Writer) int { return 2 }
	if _, err := h.public(); err == nil {
		t.Fatal("a check that cannot run passes")
	}
}
