package checks

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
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
		script := filepath.Base(argv[3])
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
		"hygiene: originals: warning: scripts/tool.py:old_function: the Python original of components/alpha; route its callers through the Go port (scripts/go_door.py) and delete it, with no fallback",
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
	if !strings.HasPrefix(last, "hygiene: refused by binary, large, marker, git-door, neutral-home, generated, readme, long-files, doors, spot, fixed-count, ports, scripts (") {
		t.Errorf("the refusal names each check at error, not one at warn: %q", last)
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
	h := &Hygiene{Root: root, SE: root, Run: scripted(t, nil), ctx: context.Background()}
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
	results, err := h.RunChecks(context.Background(), "template-engine")
	if err != nil || len(results) != 1 || len(results[0].Findings) == 0 {
		t.Fatalf("the fixture plants an import of the engine: %v %v", results, err)
	}
	before := Levels["template-engine"]
	Levels["template-engine"] = levelError
	defer func() { Levels["template-engine"] = before }()
	var out strings.Builder
	if code := Report(context.Background(), h, []string{"template-engine"}, &out); code != 1 ||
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
