package deps

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io/port"
	"se/internal/io/programs"
)

// module gives the folder of se's go.mod.
func module(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err != nil || !strings.HasPrefix(string(b), "module se\n") {
		t.Fatalf("no go.mod of se in %s: %v", dir, err)
	}
	return dir
}

// T1: on SE's own module, go mod tidy -diff gives nothing. It runs the real Go, against the module cache.
// With a module missing there it can say nothing; a step before the tests fetches each one in CI and in the cloud setup, so it runs there.
func TestTidyLeavesNoChange(t *testing.T) {
	r, env := programs.Real{Dir: module(t)}, map[string]string{"PATH": os.Getenv("PATH")}
	if !r.OnPath("go", env) {
		t.Skip("no Go on this machine")
	}
	fs, err := Tidy(r, env)
	if err != nil && strings.Contains(err.Error(), "dial tcp "+strings.TrimPrefix(programs.NoRoute, "http://")+":") { // a sealed run has no network
		t.Skip("the module cache of this machine lacks a module that go mod tidy reads: run go mod tidy -diff in se once")
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("go mod tidy would change go.mod: %+v", fs)
	}
}

const unusedDiff = `diff current/go.mod tidy/go.mod
--- current/go.mod
+++ tidy/go.mod
@@ -3,5 +3,4 @@
 go 1.26.0
 
 require (
-	github.com/google/uuid v1.6.0
 	golang.org/x/text v0.44.0
 )
`

// T2: a module that nothing imports gives one chk-007.
func TestUnusedModuleFinding(t *testing.T) {
	f := programs.NewFake()
	f.Teach("go mod tidy -diff", sio.Result{Exit: 1, Stdout: unusedDiff})
	got, err := Tidy(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want one finding, got %+v", got)
	}
	g := got[0]
	if g.Rule != TidyRule || g.Severity != "error" || g.Path != "go.mod" || !strings.Contains(g.Cause, "github.com/google/uuid") ||
		!strings.Contains(g.Cause, "unused") || !strings.Contains(g.Remedy, "go mod tidy") {
		t.Fatalf("finding %+v", g)
	}
	if len(f.SealedLines) != 1 {
		t.Fatalf("the check runs Go sealed, once: %v", f.SealedLines)
	}
}

// A line that moves between direct and indirect, and a module tidy adds, are one finding each.
func TestTidyMarksAndAdditions(t *testing.T) {
	f := programs.NewFake()
	f.Teach("go mod tidy -diff", sio.Result{Exit: 1, Stdout: `--- current/go.mod
+++ tidy/go.mod
@@ -1,4 +1,4 @@
-	github.com/a/a v1.0.0 // indirect
+	github.com/a/a v1.0.0
+	github.com/b/b v2.0.0
`})
	got, err := Tidy(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !strings.Contains(got[0].Cause, "github.com/a/a") || !strings.Contains(got[0].Cause, "direct") ||
		!strings.Contains(got[1].Cause, "github.com/b/b") || !strings.Contains(got[1].Cause, "missing") {
		t.Fatalf("findings %+v", got)
	}
}

// A Go that fails for another cause is an error, not a finding; no Go is a note, not a failure.
func TestTidyFailureAndNoGo(t *testing.T) {
	f := programs.NewFake()
	f.Teach("go mod tidy -diff", sio.Result{Exit: 2, Stderr: "go: no go.mod"})
	if _, err := Tidy(f, nil); err == nil || !strings.Contains(err.Error(), "no go.mod") {
		t.Fatalf("want the error of go, got %v", err)
	}
	f = programs.NewFake()
	f.Missing("go")
	got, err := Tidy(f, nil)
	if err != nil || len(got) != 1 || got[0].Severity != "information" || !strings.Contains(got[0].Cause, "skipped") {
		t.Fatalf("want one note, got %+v, %v", got, err)
	}
}

// T3: a module that requires gopkg.in/yaml.v3 and go.yaml.in/yaml/v3 directly gives one chk-008.
func TestDuplicateJobFinding(t *testing.T) {
	got := Duplicates([]byte(`module m

go 1.26.0

require (
	go.yaml.in/yaml/v3 v3.0.6
	gopkg.in/yaml.v3 v3.0.1
)

require github.com/goccy/go-yaml v1.19.3 // indirect
`))
	if len(got) != 1 {
		t.Fatalf("want one finding, got %+v", got)
	}
	g := got[0]
	if g.Rule != DuplicateRule || g.Severity != "error" || g.Path != "go.mod" ||
		!strings.Contains(g.Cause, "gopkg.in/"+"yaml.v3") || !strings.Contains(g.Cause, "go.yaml.in/yaml/v3") ||
		strings.Contains(g.Cause, "goccy") || !strings.Contains(g.Cause, "YAML") {
		t.Fatalf("finding %+v", g)
	}
}

// Only direct requirements count: CUE's two YAML libraries are indirect. One module per job is no finding.
func TestDuplicateIgnoresIndirectAndSingles(t *testing.T) {
	got := Duplicates([]byte(`module m

require go.yaml.in/yaml/v3 v3.0.6
require github.com/goccy/go-yaml v1.19.3 // indirect
require github.com/spf13/cobra v1.10.2
require github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
`))
	if len(got) != 0 {
		t.Fatalf("no finding expected: %+v", got)
	}
	got = Duplicates([]byte("module m\nrequire (\n\tgithub.com/spf13/cobra v1\n\tgithub.com/urfave/cli/v2 v2.0.0\n)\n"))
	if len(got) != 1 || !strings.Contains(got[0].Cause, "CLI flags") {
		t.Fatalf("two CLI modules: %+v", got)
	}
}

// T4: no SE file imports gopkg.in/yaml.v3.
func TestNoOldYAML(t *testing.T) {
	dir := module(t)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), `"gopkg.in/`+`yaml.v3"`) {
			t.Errorf("%s imports gopkg.in/yaml.v3: use go.yaml.in/yaml/v3", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The diff go prints for a one-line require holds the word require, and blank lines that are no change.
func TestTidyOneLineRequire(t *testing.T) {
	f := programs.NewFake()
	f.Teach("go mod tidy -diff", sio.Result{Exit: 1, Stdout: "diff current/go.mod tidy/go.mod\n--- current/go.mod\n+++ tidy/go.mod\n" +
		"@@ -1,5 +1,3 @@\n module seed\n \n go 1.26.0\n-\n-require github.com/google/uuid v1.6.0\n"})
	got, err := Tidy(f, nil)
	if err != nil || len(got) != 1 || !strings.Contains(got[0].Cause, "github.com/google/uuid is unused") {
		t.Fatalf("got %+v, %v", got, err)
	}
}
