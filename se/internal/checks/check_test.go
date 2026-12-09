package checks

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// C17: --changed checks the files changed since the last checkpoint (with none, since the first commit), --all
// every file of the tree, --release with the project settings only; a path outside the repository is refused.
func TestCheckForms(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default(), Repo: "/r"})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	_ = tree.Seed("a/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, Git: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil),
		Env: map[string]string{"SE_CHAT_ID": "c1"}}
	_ = tree.Seed("b/contracts.json", []byte(`{"contracts": {"C2": {"users": []}}}`))
	if a := Check(x, []string{"--changed"}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "checked 1 files: 1 finding\nb/contracts.json") {
		t.Fatalf("since the first commit: %+v", a)
	}
	if _, err := g.CommitEmpty("step 6.1", sio.Trailers{{Key: "SE-Step", Value: "6.1"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"--changed"}); a.Kind != cli.Done || a.Result != "checked 1 files: 1 finding\n"+
		"b/contracts.json:1: des-004 error (C2 has no users); remedy: name the elements that use C2 in its users, or remove C2" {
		t.Fatalf("since the checkpoint: %+v", a)
	}
	_ = tree.Seed(".se/sessions/c1.toml", []byte("rule.des-004.on = false\n")) // a release reads no chat layer (Q9)
	if a := Check(x, []string{"--all", "--release"}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "checked 3 files: 2 findings") {
		t.Fatalf("all: %+v", a)
	}
	for args, cause := range map[string]string{"/etc/hostname": "/etc/hostname is outside the repository",
		"--fast": "unknown option --fast", "--all a.md": "name the files to check once"} {
		if a := Check(x, strings.Fields(args)); a.Kind != cli.Refusal || a.Note.Cause != cause {
			t.Errorf("%s: %+v", args, a)
		}
	}
	if a := Check(x, []string{"/r/b/contracts.json"}); a.Kind != cli.Done || !strings.Contains(a.Result, "C2 has no users") {
		t.Fatalf("an absolute path in the repository: %+v", a)
	}
}

// Finding 8 of the wave 3 review (C05: a checker closes its own finding when the cause is gone): `se check --all`
// closes the findings of a file that is gone and was never committed; another reporter's finding stays.
func TestCheckAllClosesGoneFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(findingsPath, []byte(`{"format": "findings/1", "findings": [`+
		`{"rule": "des-004", "path": "ch6/contracts.json", "line": 1, "severity": "error", "cause": "c", "remedy": "r"},`+
		`{"rule": "se-002", "path": "docs/raid.md", "severity": "error", "cause": "c", "remedy": "r"},`+
		`{"rule": "tst-002", "path": "x/y.py", "severity": "error", "cause": "c", "remedy": "r"}]}`))
	x := sio.IO{Files: tree, Git: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}}
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	open, _ := Open(x)
	if len(open) != 1 || open[0].Path != "x/y.py" {
		t.Fatalf("open: %+v", open)
	}
}
