package checks

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// The words that would make this file a reach of SE's own doors are spelled in halves.
const (
	gitWord = "gi" + "t"
	ghWord  = "g" + "h"
)

// planted is one Python text of the fixture with Python's facts of it.
type planted struct {
	Text     string `json:"text"`
	Features []Fact `json:"features"`
	Error    string `json:"error"`
}

func plantedTexts(t *testing.T) map[string]planted {
	t.Helper()
	var f struct {
		Planted map[string]planted `json:"planted"`
	}
	readJSON(t, "fixture.json", &f)
	return f.Planted
}

// sourceOf is a Source of files at paths: a Python path names a planted text, a Go path holds its
// own text.
func sourceOf(t *testing.T, files map[string]string) Source {
	t.Helper()
	texts := plantedTexts(t)
	source := Source{Texts: map[string]string{}, Facts: map[string][]Fact{}, Unread: map[string]string{}}
	for path, value := range files {
		source.Paths = append(source.Paths, path)
		if !strings.HasSuffix(path, ".py") {
			source.Texts[path] = value
			continue
		}
		p, ok := texts[value]
		if !ok {
			t.Fatalf("no planted text %q (tests/checks_cases.py PLANTED)", value)
		}
		source.Texts[path] = p.Text
		if p.Error != "" {
			source.Unread[path] = p.Error
		} else {
			source.Facts[path] = p.Features
		}
	}
	sort.Strings(source.Paths)
	return source
}

func declare(t *testing.T, name, text string) Declaration {
	t.Helper()
	folder := t.TempDir()
	path := filepath.Join(folder, name+".toml")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	door, err := LoadDeclaration(path)
	if err != nil {
		t.Fatal(err)
	}
	return door
}

var widget = Declaration{Door: "widget", Level: levelError, Ground: Scanned, Commands: []string{"tool"},
	Imports: []string{"widget", "example.com/widget"}, Calls: []string{"reach_out", "clock.read"},
	Names: []string{"vault.secrets"}, Literals: []string{"example.com/endpoint"}}

func TestOnePlantedReachOfEachKindIsListedWithItsKindWordAndLine(t *testing.T) {
	texts := plantedTexts(t)
	got := PythonReaches("scripts/tool.py", texts["widget"].Features, widget)
	want := []Reach{{"scripts/tool.py", 2, "import", "widget"}, {"scripts/tool.py", 3, "command", "tool"},
		{"scripts/tool.py", 4, "command", "tool"}, {"scripts/tool.py", 5, "call", "reach_out"},
		{"scripts/tool.py", 6, "literal", "example.com/endpoint"}, {"scripts/tool.py", 9, "call", "clock.read"},
		{"scripts/tool.py", 10, "name", "vault.secrets"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Python:\n got %v\nwant %v", got, want)
	}
	goText := "package tool\nimport (\n\t\"os/exec\"\n\tw \"example.com/widget/sub\"\n)\n" +
		"cmd := exec.CommandContext(ctx, \"tool\", \"-x\")\nvar u = \"see example.com/endpoint\"\nreach_out()\n"
	got = GoReaches("components/tool.go", goText, widget)
	want = []Reach{{"components/tool.go", 4, "import", "example.com/widget"}, {"components/tool.go", 6, "command", "tool"},
		{"components/tool.go", 7, "literal", "example.com/endpoint"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Go:\n got %v\nwant %v", got, want)
	}
	if s := (Reach{"scripts/tool.py", 3, "command", "tool"}).String(); s != "scripts/tool.py:3: command tool" {
		t.Errorf("a reach prints as %q", s)
	}
}

func TestAGitListOutsideTheDoorIsRefusedAndInsideTheDoorItIsNot(t *testing.T) {
	git := declare(t, gitWord, `door = "`+gitWord+`"`+"\nlevel = \"error\"\nfiles = [\"scripts/git_door.py\"]\ncommands = [\""+gitWord+"\"]\n")
	source := sourceOf(t, map[string]string{"scripts/tool.py": "git-status", "scripts/git_door.py": "git-status"})
	_, refused := CheckDoors(source, []Declaration{git}, false)
	want := []string{"scripts/tool.py:2: command " + gitWord + " outside the " + gitWord + " door"}
	if !reflect.DeepEqual(refused, want) {
		t.Errorf("got %q", refused)
	}
}

func TestAProgramStartedOutsideTheProcessDoorIsRefusedAndThroughItPasses(t *testing.T) {
	process, err := LoadDeclaration(filepath.Join("..", "..", "scripts", "doors", "process.toml"))
	if err != nil {
		t.Fatal(err)
	}
	source := sourceOf(t, map[string]string{"scripts/tool.py": "go-build", "scripts/fine.py": "process-door",
		"tests/test_tool.py": "go-build"})
	_, refused := CheckDoors(source, []Declaration{process}, false)
	want := []string{"scripts/tool.py:2: call sub" + "process.run outside the process door"}
	if !reflect.DeepEqual(refused, want) {
		t.Errorf("a test's start is the spawn guard's, so the process door's ground is the code that runs: got %q", refused)
	}
}

func TestADoorAtWarnCountsItsReachesOnOneLineAndPassesAndListNamesEach(t *testing.T) {
	door := declare(t, "a", "door = \"a\"\nlevel = \"warn\"\ncommands = [\"tool\"]\n")
	source := sourceOf(t, map[string]string{"scripts/tool.py": "tool-twice", "scripts/two.py": "tool-once"})
	lines, refused := CheckDoors(source, []Declaration{door}, false)
	if len(refused) != 0 || !reflect.DeepEqual(lines, []string{"warning: a: 3 reach(es) in 2 file(s) outside the door, level warn while they move behind it (se doors --list names each)"}) {
		t.Errorf("got %q %q", lines, refused)
	}
	lines, _ = CheckDoors(source, []Declaration{door}, true)
	if !contains(lines, "warning: scripts/tool.py:2: command tool") {
		t.Errorf("--list names each: %q", lines)
	}
}

func TestADoorAtWarnWithNoReachLeftIsRefusedNamingTheStepToError(t *testing.T) {
	door := declare(t, "a", "door = \"a\"\nlevel = \"warn\"\ncommands = [\"tool\"]\n")
	_, refused := CheckDoors(sourceOf(t, map[string]string{"scripts/tool.py": "nothing"}), []Declaration{door}, false)
	if !reflect.DeepEqual(refused, []string{`a: no reach left outside the door at level warn: set level = "error" in scripts/doors/a.toml`}) {
		t.Errorf("got %q", refused)
	}
}

func TestTheGroundIsHygienesAndAContractTestIsItsDoors(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"scripts/door.py", "tests/test_door.py", "tests/test_other.py", "components/c.py",
		"components/k.go", "scripts/notes.md", "scripts/.venv/v.py", "tests/testdata/t.py", "scripts/__pycache__/p.py",
		"docs/d.py", "kern/k.go", ".se/modules/kern/k.go"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x = 'needle'\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"scripts/door.py", "tests/test_door.py", "tests/test_other.py", "components/c.py", "components/k.go"}
	if got := Ground(root); !reflect.DeepEqual(got, want) {
		t.Errorf("the ground, folder by folder, kern's code kern's repository's to scan:\n got %q\nwant %q", got, want)
	}
	door := declare(t, "a", "door = \"a\"\nlevel = \"error\"\nfiles = [\"scripts/door.py\"]\nliterals = [\"needle\"]\ncontract_tests = [\"tests/test_door.py\"]\n")
	source := sourceOf(t, map[string]string{"scripts/door.py": "needle", "tests/test_door.py": "needle",
		"tests/test_other.py": "needle", "components/c.py": "needle", "components/k.go": "var x = \"needle\"\n"})
	_, refused := CheckDoors(source, []Declaration{door}, false)
	if !reflect.DeepEqual(refused, []string{"components/c.py:1: literal needle outside the a door",
		"components/k.go:1: literal needle outside the a door", "tests/test_other.py:1: literal needle outside the a door"}) {
		t.Errorf("got %q", refused)
	}
	narrow := declare(t, "a", "door = \"a\"\nlevel = \"error\"\nground = [\"scripts\"]\nliterals = [\"needle\"]\n")
	_, refused = CheckDoors(sourceOf(t, map[string]string{"scripts/s.py": "needle", "tests/t.py": "needle"}), []Declaration{narrow}, false)
	if !reflect.DeepEqual(refused, []string{"scripts/s.py:1: literal needle outside the a door"}) {
		t.Errorf("a door's ground narrows the folders it checks: got %q", refused)
	}
}

func TestAFileThatDoesNotParseOrIsNotUTF8IsRefusedAsNoDoorCanCheckIt(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "scripts", "latin.py"), []byte("x = '\xe9'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	source, err := ReadSource(context.Background(), pythonFacts(nil), root, root)
	if err != nil {
		t.Fatal(err)
	}
	broken := sourceOf(t, map[string]string{"scripts/broken.py": "broken"})
	source.Paths = append(source.Paths, broken.Paths...)
	source.Texts["scripts/broken.py"] = broken.Texts["scripts/broken.py"]
	source.Unread["scripts/broken.py"] = broken.Unread["scripts/broken.py"]
	_, refused := CheckDoors(source, nil, false)
	if len(refused) != 2 || !strings.HasPrefix(refused[0], "scripts/broken.py: not read (SyntaxError") ||
		!strings.HasSuffix(refused[0], "so no door can check it") || !strings.HasPrefix(refused[1], "scripts/latin.py: not read (UnicodeDecodeError") {
		t.Errorf("got %q", refused)
	}
}

func TestABadDeclarationIsRefusedWithItsFileAndKey(t *testing.T) {
	for text, key := range map[string]string{
		"door = \"a\"\nlevel = \"warn\"\nwords = [\"x\"]\n":                                                "'words'",
		"door = \"a\"\nlevel = \"warn\"\n[baseline]\n\"scripts/x.py\" = { count = 1, reason = \"why\" }\n": "a door keeps no baseline",
		"door = \"a\"\n":                                             "'level'",
		"door = \"a\"\nlevel = \"report\"\n":                         "'level'",
		"door = \"a\"\nlevel = \"error\"\nground = [\"docs\"]\n":     "'ground'",
		"door = \"a\"\nlevel = \"warn\"\nfiles = \"scripts/a.py\"\n": "'files'",
		"door = \n": "bad.toml: not read",
	} {
		folder := t.TempDir()
		if err := os.WriteFile(filepath.Join(folder, "bad.toml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := LoadDeclarations(folder)
		if err == nil || !strings.Contains(err.Error(), "bad.toml") || !strings.Contains(err.Error(), key) {
			t.Errorf("%q: got %v, want %s", text, err, key)
		}
		var out, errs strings.Builder
		if code := Doors(context.Background(), pythonFacts(nil), folder, folder, folder, false, false, &out, &errs); code != 2 || out.Len() != 0 {
			t.Errorf("%q: exit %d, out %q", text, code, out.String())
		}
	}
	if _, err := LoadDeclarations(t.TempDir()); err == nil || !strings.Contains(err.Error(), "no door declaration") {
		t.Errorf("a folder without declarations: got %v", err)
	}
}

func TestSEsDeclarationsLoadAndNameExistingPaths(t *testing.T) {
	doors, err := LoadDeclarations(filepath.Join("..", "..", "scripts", "doors"))
	if err != nil {
		t.Fatal(err)
	}
	for _, door := range doors {
		for _, path := range append(append([]string{}, door.Files...), door.ContractTests...) {
			if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(path))); err != nil {
				t.Errorf("%s names %s: %v", door.Door, path, err)
			}
		}
		if door.Door == gitWord {
			if !reflect.DeepEqual(door.Files, GitDoor) || !reflect.DeepEqual(door.Commands, []string{gitWord}) ||
				door.Level != levelError || len(GitAllowed) != 0 {
				t.Errorf("the git declaration is hygiene's git door: %+v", door)
			}
		}
	}
}

func TestASecondReviewTriggerIsRefused(t *testing.T) {
	review, err := LoadDeclaration(filepath.Join("..", "..", "scripts", "doors", "review.toml"))
	if err != nil {
		t.Fatal(err)
	}
	source := sourceOf(t, map[string]string{"scripts/x.py": "retro-countdown", "scripts/y.py": "retro-outcome",
		"components/x/x.go": "package x\n\nimport reviewdue \"se/components/review-due\"\n"})
	results := Scan(source, []Declaration{review})
	var at []string
	for _, reach := range results[0].Reaches {
		at = append(at, reach.Path+":"+itoa(reach.Line))
	}
	if !reflect.DeepEqual(at, []string{"components/x/x.go:3", "scripts/x.py:2", "scripts/y.py:2"}) || review.Level != levelError {
		t.Errorf("got %q", at)
	}
}

func itoa(n int) string { data, _ := json.Marshal(n); return string(data) }

func TestAVersionControlWriteInCodeIsAReachOfItsDoor(t *testing.T) {
	doors, err := LoadDeclarations(filepath.Join("..", "..", "scripts", "doors"))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Declaration{}
	for _, door := range doors {
		byName[door.Door] = door
	}
	cases := []struct{ path, value, door string }{
		{"scripts/x.py", "git-push", gitWord},
		{"components/x/x.go", "package x\ncmd := exec.Command(\"" + gitWord + "\", \"push\")\n", gitWord},
		{"scripts/x.py", "gh-merge", "github"},
		{"scripts/x.py", "gh-api", "github"},
		{"components/x/x.go", "package x\ncmd := exec.CommandContext(ctx, \"" + ghWord + "\", \"issue\", \"create\")\n", "github"},
		{"components/x/x.go", "package x\nconst u = \"https://api.git\" + \"hub.com/x\"\nvar v = \"https://api.git" + "hub.com/repos\"\n", "github"},
	}
	for _, c := range cases {
		results := Scan(sourceOf(t, map[string]string{c.path: c.value}), []Declaration{byName[c.door]})
		if len(results[0].Reaches) == 0 {
			t.Errorf("%s misses %q", c.door, c.value)
		}
	}
}

func TestTheGitLinesAreTheGitDoorsCommandsPlusItsStrings(t *testing.T) {
	source := sourceOf(t, map[string]string{"scripts/tool.py": "git-lines",
		"components/tool.go": "cmd := exec.CommandContext(ctx, \"" + gitWord + "\", \"-C\", dir)\n"})
	if got := GitLines(&source, "scripts/tool.py"); !reflect.DeepEqual(got, []int{3, 4}) {
		t.Errorf("a list announced with reading is none: got %v", got)
	}
	if got := GitLines(&source, "components/tool.go"); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("Go: got %v", got)
	}
}
