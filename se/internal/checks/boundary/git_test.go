package boundary

import (
	"os"
	"path/filepath"
	"se/internal/msg/kit"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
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

// tree gives an in-memory module with the files given (path -> source).
func tree(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{"go.mod": {Data: []byte("module se\n")}}
	for p, src := range files {
		m[p] = &fstest.MapFile{Data: []byte(src)}
	}
	return m
}

// run runs the check on files with no doors.
func run(t *testing.T, files map[string]string) []msg.Finding {
	t.Helper()
	fs, err := Git(tree(files), nil)
	if err != nil {
		t.Fatalf("Git: %v", err)
	}
	return fs
}

const planted = `package plant

import "os/exec"

func f() error {
	return exec.Command("git", "status").Run()
}
`

// B1: SE's own tree keeps the rule.
func TestGitOnTodaysTree(t *testing.T) {
	doors, err := GitDoors(os.DirFS(module(t)))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := Git(os.DirFS(module(t)), doors)
	if err != nil {
		t.Fatalf("Git: %v", err)
	}
	for _, f := range fs {
		t.Errorf("%s:%d %s", f.Path, f.Line, f.Cause)
	}
	if len(doors) == 0 {
		t.Errorf("no door: the OS door's git --version probe is expected on the list")
	}
}

// B2, Q11.f: a file outside the Git boundary that runs git directly gets an error finding.
func TestPlantedGitCallIsAnError(t *testing.T) {
	fs := run(t, map[string]string{"internal/plant/p.go": planted})
	if len(fs) != 1 {
		t.Fatalf("%d findings, want 1: %+v", len(fs), fs)
	}
	f := fs[0]
	if f.Severity != "error" || f.Rule != "boundary.git" || f.Path != "internal/plant/p.go" || f.Line != 6 {
		t.Fatalf("finding %+v; want an error of rule boundary.git at internal/plant/p.go:6", f)
	}
	if f.ID != "boundary.git@internal/plant/p.go:6" {
		t.Errorf("id %q", f.ID)
	}
	f.Type, f.V = "finding", 1
	if err := kit.Check(t, &f); err != nil {
		t.Errorf("the finding breaks its type: %v", err)
	}
	for _, s := range []string{f.Cause, f.Expectation, f.Remedy} {
		if s == "" {
			t.Errorf("the finding lacks cause, expectation or remedy (Q5): %+v", f)
		}
	}
	if !strings.Contains(f.Expectation, VCSPort) {
		t.Errorf("the expectation does not name the port: %q", f.Expectation)
	}
}

// B3: each sign of a Git call.
func TestEachSign(t *testing.T) {
	for name, src := range map[string]string{
		"go-git":         "package a\nimport _ \"github.com/go-git/go-git/v5\"\n",
		"old go-git":     "package a\nimport _ \"gopkg.in/src-d/go-git.v4\"\n",
		"git2go":         "package a\nimport git \"github.com/libgit2/git2go/v34\"\nvar _ = git.X\n",
		"exec.Command":   planted,
		"CommandContext": "package a\nimport (\"context\"; \"os/exec\")\nfunc f() { exec.CommandContext(context.TODO(), \"git\") }\n",
		"a path":         "package a\nimport \"os/exec\"\nfunc f() { exec.Command(\"/usr/bin/git\") }\n",
		"git.exe":        "package a\nimport \"os/exec\"\nfunc f() { exec.Command(`C:\\Git\\bin\\git.exe`) }\n",
		"LookPath":       "package a\nimport \"os/exec\"\nfunc f() { exec.LookPath(\"git\") }\n",
		"door Run":       "package a\nfunc f(p interface{ Run(string, ...string) }) { p.Run(\"git\", \"status\") }\n",
		"door Start":     "package a\nfunc f(o interface{ Start(string, []string) }) { o.Start(\"git\", nil) }\n",
		"door Sealed":    "package a\nfunc f(p interface{ Sealed(string) }) { p.Sealed(\"git\") }\n",
		"a variable":     "package a\nimport \"os/exec\"\nvar prog = \"git\"\nfunc f() { exec.Command(prog) }\n",
		"a map":          "package a\nimport \"os\"\nvar m = map[string]int{\"git\": 1}\nfunc f() { os.StartProcess(\"x\", nil, nil) }\n",
	} {
		if fs := run(t, map[string]string{"internal/a/a.go": src}); len(fs) == 0 {
			t.Errorf("%s: no finding", name)
		}
	}
}

// B4: no finding where no git runs.
func TestNoFalseAlarm(t *testing.T) {
	for name, src := range map[string]string{
		"a comment":      "package a\n// exec.Command(\"git\")\nimport \"os/exec\"\nvar _ = exec.Command\n",
		"a longer text":  "package a\nimport \"os/exec\"\nvar s = \"git is the version control door's\"\nvar _ = exec.Command\n",
		"no start":       "package a\nvar m = map[string]string{\"git\": \"Git.Git\"}\nfunc f(a []string) bool { return a[0] == \"git\" }\n",
		"git-cliff":      "package a\nimport \"os/exec\"\nfunc f() { exec.Command(\"git-cliff\") }\n",
		"another prog":   "package a\nimport \"os/exec\"\nfunc f() { exec.Command(\"go\", \"version\") }\n",
		"a parsed word":  "package a\nimport \"path\"\nfunc f(a []string) bool { return path.Base(a[0]) == \"git\" }\n",
		"a contextgit":   "package a\nfunc f(p interface{ Run(string) }) { p.Run(\"contextgit\") }\n",
		"an other Start": "package a\nfunc f(s interface{ Start(string) }) { s.Start(\"github\") }\n",
	} {
		if fs := run(t, map[string]string{"internal/a/a.go": src}); len(fs) != 0 {
			t.Errorf("%s: findings %+v", name, fs)
		}
	}
	if fs := run(t, map[string]string{"internal/a/a_test.go": planted}); len(fs) != 0 {
		t.Errorf("a test file: findings %+v", fs)
	}
}

// B5: the port runs git.
func TestInsideThePortIsAllowed(t *testing.T) {
	if fs := run(t, map[string]string{VCSPort + "real.go": planted, VCSPort + "sub/x.go": planted}); len(fs) != 0 {
		t.Errorf("findings in the port: %+v", fs)
	}
}

// B6: a door may run git; a door that runs no git any more is an error.
func TestDoors(t *testing.T) {
	files := map[string]string{"internal/door/d.go": planted, "internal/old/o.go": "package o\n"}
	fs, err := Git(tree(files), map[string]string{"internal/door/d.go": "a reason", "internal/old/o.go": "a reason"})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Path != "internal/old/o.go" || fs[0].Severity != "error" {
		t.Fatalf("findings %+v; want one error for the stale door internal/old/o.go", fs)
	}
	fs, err = Git(tree(files), map[string]string{"internal/gone/g.go": "a reason"})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 2 {
		t.Fatalf("findings %+v; want the planted call and the missing door", fs)
	}
}

// B7: folders the check skips.
func TestSkippedFolders(t *testing.T) {
	for _, p := range []string{"internal/a/testdata/p.go", "vendor/x/p.go", ".cache/p.go", "internal/.x/p.go"} {
		if fs := run(t, map[string]string{p: planted}); len(fs) != 0 {
			t.Errorf("%s: findings %+v", p, fs)
		}
	}
}

// A file that does not parse is an error of the check, not a silent pass.
func TestBrokenFile(t *testing.T) {
	if _, err := Git(tree(map[string]string{"internal/a/a.go": "package a\nfunc {"}), nil); err == nil {
		t.Fatal("a broken file passed")
	}
}
