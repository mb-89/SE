package tests

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/testsel"
)

// goRun finds each go test of a step that names its tests: the names, and the rest of the line with the packages.
var goRun = regexp.MustCompile(`go test\b[^\n|&;]*?\s-run[= ]['"]?([^'"\s]+)['"]?([^\n|&;]*)`)

// emptyRuns gives each go test -run in the workflow b that finds no test on a system of its job. Go ends such a run
// with success, so the step stays green when somebody removes or renames its test. module is the folder of se's go.mod.
func emptyRuns(b []byte, module string) (empty []string, seen int, err error) {
	var w struct {
		Jobs map[string]struct {
			On       any `yaml:"runs-on"`
			Strategy struct {
				Matrix struct{ OS any }
			}
			Steps []struct{ Run string }
		}
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		return nil, 0, err
	}
	for _, job := range w.Jobs {
		var systems []string
		switch os := job.Strategy.Matrix.OS.(type) {
		case []any:
			for _, s := range os {
				systems = append(systems, fmt.Sprint(s))
			}
		case string: // another job names the systems: each of them can come
			systems = []string{"ubuntu-latest", "windows-latest"}
		}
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

// fromCode is the program that gives a step the names of its tests from the code: such a name has its test.
const fromCode = "./internal/testkit/parts/cmd"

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
		all += seen + strings.Count(string(b), fromCode)
		for _, e := range empty {
			t.Errorf("%s: this step runs no test, and is green: %s; name the test that took its place", filepath.Base(p), e)
		}
	}
	steps := []any{} // the runs of the list are runs of the workflow
	for _, c := range theChecks(t) {
		steps = append(steps, map[string]any{"run": c.Run})
	}
	job, err := yaml.Marshal(map[string]any{"jobs": map[string]any{"work": map[string]any{"runs-on": "ubuntu-latest", "steps": steps}}})
	if err != nil {
		t.Fatal(err)
	}
	empty, seen, err := emptyRuns(job, "..")
	if err != nil {
		t.Fatal(err)
	}
	all += seen
	for _, e := range empty {
		t.Errorf("%s: this check runs no test, and is green: %s; name the test that took its place", testsel.ListPath, e)
	}
	if all == 0 {
		t.Error("no go test -run and no " + fromCode + " found in the workflows: this rule checks nothing")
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

// aCheck is one entry of the list of checks, as this test needs it.
type aCheck struct {
	Name, Run, With string
	Touches, Tests  []string
}

// theChecks gives the list that the job "work", se test and se push share.
func theChecks(t *testing.T) []aCheck {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, testsel.ListPath))
	if err != nil {
		t.Fatal(err)
	}
	var list struct{ Checks []aCheck }
	if err := yaml.Unmarshal(b, &list); err != nil || len(list.Checks) == 0 {
		t.Fatalf("%s: %d checks, %v", testsel.ListPath, len(list.Checks), err)
	}
	return list.Checks
}

// The job "still" runs the checks of the one list and none of its own: a check that stands in the workflow alone is one that nobody
// hears of before the push. The step with se check --all is no such check: se push runs it itself.
func TestTheJobStillRunsTheOneList(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "check.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Jobs map[string]struct {
			Steps []struct{ Name, Run string }
		}
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	runs := 0
	for _, s := range w.Jobs["still"].Steps {
		if strings.Contains(s.Run, "test --checks") {
			runs++
		} else if s.Run != "" && !strings.HasPrefix(s.Run, "git remote set-head ") && !strings.Contains(s.Run, "check --all") {
			t.Errorf("the job still has the step %q of its own; write it into %s, which the job runs", s.Name, testsel.ListPath)
		}
	}
	if runs != 1 {
		t.Errorf("the job still runs the list %d times; want once", runs)
	}
}

// Each file that the list names is there: a name that is gone would leave its check out without a word.
func TestTheListNamesWhatIsThere(t *testing.T) {
	var all []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".se" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(root, p)
		all = append(all, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	there := func(name string) bool {
		for _, p := range all {
			if !strings.Contains(strings.TrimSuffix(name, "/"), "/") && !strings.HasSuffix(name, "/") {
				p = path.Base(p)
			}
			if ok, _ := path.Match(strings.TrimSuffix(name, "/"), p); ok {
				return true
			}
		}
		return false
	}
	for _, c := range theChecks(t) {
		for _, name := range append(c.Touches, c.Tests...) {
			if !there(name) {
				t.Errorf("%s: the check %s names %s, which is not there", testsel.ListPath, c.Name, name)
			}
		}
	}
}

// namedPath finds each path of SE's code that a workflow names, from the top or from se/.
var namedPath = regexp.MustCompile(`(?:^|[\s'"(\[:])(?:\./)?((?:se/)?(?:internal|cmd|tests|std|process)/[\w./-]*\w)`)

// goneFrom gives each path that the workflow b names and the repository at top does not have. Such a step ends every job, and
// no test in the code shows it.
func goneFrom(b []byte, top string) (gone []string, seen int) {
	for _, m := range namedPath.FindAllSubmatch(b, -1) {
		seen++
		p := strings.TrimPrefix(string(m[1]), "se/")
		if _, err := os.Stat(filepath.Join(top, "se", filepath.FromSlash(p))); err != nil {
			gone = append(gone, string(m[1]))
		}
	}
	return gone, seen
}

// Each path of the code that a file of GitHub's checks names is there.
func TestTheWorkflowsNameWhatIsThere(t *testing.T) {
	top, seen := filepath.Join("..", ".."), 0
	err := filepath.WalkDir(filepath.Join(top, ".github"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		gone, n := goneFrom(b, top)
		seen += n
		for _, g := range gone {
			t.Errorf("%s names %s, which is gone", p, g)
		}
		return err
	})
	if err != nil || seen < 10 {
		t.Errorf("%d paths found: %v", seen, err)
	}
	if gone, _ := goneFrom([]byte("key: ${{ hashFiles('se/internal/no/such.go') }}\nrun: go test ./cmd/none\n"), top); len(gone) != 2 {
		t.Errorf("two paths that are gone: %v", gone)
	}
}
