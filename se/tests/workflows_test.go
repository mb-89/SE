package tests

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/testkit/real"
)

// se: reads ../../.github/workflows/*

// goRun finds each go test of a step that names its tests: the names, and the rest of the line with the packages.
var goRun = regexp.MustCompile(`go test\b[^\n|&;]*?\s-run[= ]['"]?([^'"\s]+)['"]?([^\n|&;]*)`)

// emptyRuns gives each go test -run in the workflow b that finds no test on a system of its job. Go ends such a run
// with success, so the step stays green when somebody removes or renames its test. module is the folder of se's go.mod.
func emptyRuns(b []byte, module string) (empty []string, seen int, err error) {
	var w struct {
		Jobs map[string]struct {
			On       any `yaml:"runs-on"`
			Strategy struct {
				Matrix struct{ OS []string }
			}
			Steps []struct{ Run string }
		}
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		return nil, 0, err
	}
	for _, job := range w.Jobs {
		systems := job.Strategy.Matrix.OS
		if s, ok := job.On.(string); ok && !strings.Contains(s, "matrix.os") {
			systems = []string{s}
		}
		for _, step := range job.Steps {
			for _, m := range goRun.FindAllStringSubmatch(step.Run, -1) {
				seen++
				name, err := regexp.Compile(strings.Split(m[1], "/")[0])
				if err != nil {
					return nil, seen, err
				}
				for _, system := range systems {
					found := false
					for _, word := range strings.Fields(m[2]) {
						if strings.HasPrefix(word, "./") && hasTest(filepath.Join(module, word), system, name) {
							found = true
						}
					}
					if !found {
						empty = append(empty, system+": "+m[0])
					}
				}
			}
		}
	}
	return empty, seen, nil
}

// hasTest says whether the package in dir has a test that name matches, in a file for the runner's system.
func hasTest(dir, system string, name *regexp.Regexp) bool {
	ctx := build.Default
	ctx.GOOS = "linux"
	if strings.HasPrefix(system, "windows") {
		ctx.GOOS = "windows"
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	for _, p := range files {
		if ok, err := ctx.MatchFile(dir, filepath.Base(p)); err != nil || !ok {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && strings.HasPrefix(fn.Name.Name, "Test") && name.MatchString(fn.Name.Name) {
				return true
			}
		}
	}
	return false
}

// Each go test -run in the workflows of this repository runs a test.
func TestEachRunOfTheWorkflowsHasItsTest(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.y*ml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflow file: %v", err)
	}
	all := 0
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		empty, seen, err := emptyRuns(b, "..")
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		all += seen
		for _, e := range empty {
			t.Errorf("%s: this step runs no test, and is green: %s; name the test that took its place", filepath.Base(p), e)
		}
	}
	if all == 0 {
		t.Error("no go test -run found in the workflows: this rule checks nothing")
	}
}

// The rule finds a test that is gone and a test of another system, in each form of the flag.
func TestAnEmptyRunIsFound(t *testing.T) {
	for _, c := range []struct {
		on, run string
		empty   int
	}{
		{"ubuntu-latest", "go test -v -run TestEachRunOf ./tests/", 0},
		{"ubuntu-latest", "go test -run='TestEachRunOf' ./tests/ && go test -run TestThatIsGone ./tests/", 1},
		{"ubuntu-latest", "go test ./tests/", 0},
		{"windows-latest", "go test -run TestFilesDoor ./internal/io/osdoor/", 0},
		{"ubuntu-latest", "go test -run TestFilesDoor ./internal/io/osdoor/", 1},
	} {
		b, err := yaml.Marshal(map[string]any{"jobs": map[string]any{"a": map[string]any{"runs-on": c.on,
			"steps": []any{map[string]any{"run": c.run}}}}})
		if err != nil {
			t.Fatal(err)
		}
		if got, _, err := emptyRuns(b, ".."); err != nil || len(got) != c.empty {
			t.Errorf("%s on %s: %q, %v; want %d", c.run, c.on, got, err, c.empty)
		}
	}
}

// The job "real" fails when a test skips itself for want of SE_REAL=1. A test that starts a paid session skips itself there on purpose, and
// says so with both names: such a skip made each run of the job red.
func TestRealAPaidTestThatSkipsItselfFailsNoCheck(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the step runs in bash: SE_REAL=1")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../.github/workflows/battery.yml")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`(?m)^ +(! grep .*skipped\.txt.*)$`).FindSubmatch(b)
	if line == nil {
		t.Fatal("battery.yml looks no more for a test that wants SE_REAL=1")
	}
	dir := t.TempDir()
	for _, c := range []struct {
		skips string
		ok    bool
	}{{"TestPaid: " + real.PaidSkip + "\n", true}, {"", true}, {"TestReal: the real daemon: SE_REAL=1\nTestPaid: " + real.PaidSkip + "\n", false}} {
		if err := os.WriteFile(filepath.Join(dir, "skipped.txt"), []byte(c.skips), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bash, "-eo", "pipefail", "-c", string(line[1])) // as GitHub starts it
		cmd.Env = append(os.Environ(), "RUNNER_TEMP="+filepath.ToSlash(dir))
		if err := cmd.Run(); (err == nil) != c.ok {
			t.Errorf("after the skips %q the step ends with %v; want it to pass: %v", c.skips, err, c.ok)
		}
	}
}
