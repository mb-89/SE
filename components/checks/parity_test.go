package checks

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"kern/v4/git"
)

// The fixture of tests/checks_cases.py: a small checkout planting a finding of each check Go
// computes, the parameters both languages run it with, and Python's facts of its Python files.
type fixture struct {
	Files      map[string]string                     `json:"files"`
	Binary     map[string]string                     `json:"binary"`
	Facts      map[string]map[string]json.RawMessage `json:"facts"`
	Parameters struct {
		BinaryAllowed []string       `json:"binary_allowed"`
		LargeAllowed  []string       `json:"large_allowed"`
		LargeLimit    int64          `json:"large_limit"`
		GitAllowed    map[string]int `json:"git_allowed"`
		HomeOwner     string         `json:"home_owner"`
		HomeAllowed   []string       `json:"home_allowed"`
		LongLimit     int            `json:"long_limit"`
		SkillLimit    int            `json:"skill_limit"`
		Facts         map[string]struct {
			Owner    string   `json:"owner"`
			Computes []string `json:"computes"`
			Level    string   `json:"level"`
			What     string   `json:"what"`
		} `json:"facts"`
	} `json:"parameters"`
}

func readJSON(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// tree is a git door backend over one fixture checkout: it answers the reads the checks make.
type tree struct {
	files  []string
	origin string
}

func (b tree) Run(_ context.Context, c git.Command) (string, error) {
	switch strings.Join(c.Args, " ") {
	case "ls-files -z":
		return strings.Join(b.files, "\x00") + "\x00", nil
	case "remote get-url origin":
		if b.origin == "" {
			return "", &git.Error{Command: c, Code: 2, Stderr: "error: No such remote 'origin'"}
		}
		return b.origin + "\n", nil
	}
	return "", fmt.Errorf("the fixture's git answers no %s", c)
}

// pythonFacts answers python_syntax.py from the recorded facts of the paths asked.
func pythonFacts(recorded map[string]map[string]json.RawMessage) Run {
	return func(_ context.Context, _ string, argv []string, stdin string) (string, string, int, error) {
		if !strings.HasSuffix(argv[4], "python_syntax.py") {
			return "", "", -1, fmt.Errorf("the fixture runs no %v", argv)
		}
		files := map[string]any{}
		for _, path := range strings.Fields(stdin) {
			files[path] = recorded[path]
		}
		data, _ := json.Marshal(map[string]any{"files": files})
		return string(data), "", 0, nil
	}
}

// build writes the fixture into a folder of the test's own and answers its hygiene run.
func build(t *testing.T) (*Hygiene, fixture) {
	t.Helper()
	var f fixture
	readJSON(t, "fixture.json", &f)
	root := t.TempDir()
	var files []string
	write := func(name string, data []byte) {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, name)
	}
	for name, text := range f.Files {
		write(name, []byte(text))
	}
	for name, encoded := range f.Binary {
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		write(name, data)
	}
	sort.Strings(files)
	t.Cleanup(git.Use(tree{files: files, origin: "https://example.com/" + f.Parameters.HomeOwner + "/fixture.git"}))
	facts := map[string]KnownFact{}
	for name, fact := range f.Parameters.Facts {
		facts[name] = KnownFact{fact.Owner, fact.Computes, fact.Level, fact.What}
	}
	clean := func(context.Context, string) ([]string, []string, error) { return nil, nil, nil }
	return &Hygiene{Root: root, SE: root, Run: pythonFacts(f.Facts), Facts: facts, Code: clean, PublicCheck: passed}, f
}

func set(names []string) map[string]string {
	m := map[string]string{}
	for _, name := range names {
		m[name] = "the fixture's"
	}
	return m
}

// The words the port renamed: where a Python original's finding named itself, Go names its port.
var renamed = strings.NewReplacer(
	"KNOWN_FACTS (scripts/hygiene.py)", "KnownFacts (components/checks/hygiene.go)",
	"(door_report.py --list names each)", "(se doors --list names each)",
)

// sinceRecording are the findings of rules the Python hygiene gained after the recording, by check:
// each inserted before the recorded finding it names. Rule book tst-007 (#2171): a fact at warn with
// no second computation left is refused, before its owner-gone line.
var sinceRecording = map[string][2]string{
	"spot": {"tally: its owner", `tally: no second computation left at level warn: set its level to "error" in KnownFacts (components/checks/hygiene.go; rule book tst-007)`},
}

func TestEachCheckFindsOnTheFixtureWhatItsPythonOriginalFound(t *testing.T) {
	var recorded struct {
		Findings map[string]struct {
			Findings []string `json:"findings"`
			Printed  []string `json:"printed"`
			Lines    []string `json:"lines"`
			Refused  []string `json:"refused"`
		} `json:"findings"`
	}
	readJSON(t, "python-findings.json", &recorded)
	h, f := build(t)
	p := f.Parameters
	gitAllowed := map[string]Allowance{}
	for name, count := range p.GitAllowed {
		gitAllowed[name] = Allowance{count, "the fixture's"}
	}
	var warned []string
	h.Warn = func(line string) { warned = append(warned, "hygiene: "+line) }
	h.ctx = context.Background()
	checks := map[string]func() ([]string, error){
		"binary":           func() ([]string, error) { return h.binary(set(p.BinaryAllowed)) },
		"large":            func() ([]string, error) { return h.large(set(p.LargeAllowed), p.LargeLimit) },
		"marker":           h.markers,
		"git-door":         func() ([]string, error) { return h.gitDoor(gitAllowed) },
		"neutral-home":     func() ([]string, error) { return h.HomeFindings(set(p.HomeAllowed), p.HomeOwner) },
		"long-files":       func() ([]string, error) { return h.longFiles(p.LongLimit) },
		"skill-lines":      func() ([]string, error) { return h.skillLines(p.SkillLimit) },
		"doors":            h.doors,
		"template-engine":  h.templateEngine,
		"spot":             h.spot,
		"fixed-count":      h.fixedCount,
		"ports":            h.ports,
		"originals":        h.originals,
		"scripts":          h.scripts,
		"scripts-standing": h.scriptsStanding,
	}
	for name, run := range checks {
		want, ok := recorded.Findings[name]
		if !ok {
			t.Errorf("%s: python-findings.json records nothing", name)
			continue
		}
		warned = nil
		found, err := run()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for i := range want.Findings {
			want.Findings[i] = renamed.Replace(want.Findings[i])
		}
		if added, ok := sinceRecording[name]; ok {
			var with []string
			for _, finding := range want.Findings {
				if strings.HasPrefix(finding, added[0]) {
					with = append(with, added[1])
				}
				with = append(with, finding)
			}
			want.Findings = with
		}
		for i := range want.Printed {
			want.Printed[i] = renamed.Replace(want.Printed[i])
		}
		if !reflect.DeepEqual(nonNil(found), nonNil(want.Findings)) {
			t.Errorf("%s:\n Go     %q\n Python %q", name, found, want.Findings)
		}
		if !reflect.DeepEqual(nonNil(warned), nonNil(want.Printed)) {
			t.Errorf("%s printed:\n Go     %q\n Python %q", name, warned, want.Printed)
		}
	}
	source, err := h.Source()
	if err != nil {
		t.Fatal(err)
	}
	doors, err := LoadDeclarations(filepath.Join(h.Root, "scripts", "doors"))
	if err != nil {
		t.Fatal(err)
	}
	for _, listed := range []bool{false, true} {
		name := "door_report"
		if listed {
			name += " --list"
		}
		want := recorded.Findings[name]
		lines, refused := CheckDoors(*source, doors, listed)
		var wantLines []string
		for _, line := range want.Lines {
			wantLines = append(wantLines, renamed.Replace(strings.TrimPrefix(line, "door_report: ")))
		}
		if !reflect.DeepEqual(lines, wantLines) || !reflect.DeepEqual(refused, want.Refused) {
			t.Errorf("%s:\n Go     %q %q\n Python %q %q", name, lines, refused, wantLines, want.Refused)
		}
	}
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}
