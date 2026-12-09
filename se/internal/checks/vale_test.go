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

// valeOut is what `vale --output=JSON docs/a.md` (Vale 3) writes for two alerts: a map of path to alerts.
const valeOut = `{
  "docs/a.md": [
    {"Action": {"Name": "suggest", "Params": ["spellings"]}, "Suggestions": ["the"], "Span": [9, 11],
     "Check": "Vale.Spelling", "Description": "", "Link": "", "Message": "Did you really mean 'teh'?",
     "Severity": "error", "Match": "teh", "Line": 3},
    {"Action": {"Name": "remove", "Params": null}, "Span": [6, 10], "Check": "Vale.Repetition", "Description": "",
     "Link": "https://vale.sh/docs", "Message": "'is' is repeated!", "Severity": "warning", "Match": "is is", "Line": 4}
  ]
}
`

// valeWorld is an SE project with the prose file docs/a.md; Vale answers as taught.
func valeWorld(t *testing.T, settings string, vale sio.Result) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"+settings))
	_ = tree.Seed("docs/a.md", []byte("# A\n\nThis is teh text.\nIt is is long.\n"))
	if _, err := g.CommitAll("start\n\nSE-Setting: x=y", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Teach("vale --output=JSON docs/a.md", vale)
	return sio.IO{Files: tree, Git: g, Programs: p, Harness: harness.NewFake(nil), Env: map[string]string{}}, tree
}

// Finding 2 of the wave 3 review (C17, C38, F32, CR-4 I-2): Vale's alerts are findings of the prose rules it serves,
// at their level in force (warnings now), with path, line, cause and remedy; they replace the file's earlier ones.
func TestValeFindings(t *testing.T) {
	x, _ := valeWorld(t, "", sio.Result{Exit: 1, Stdout: valeOut})
	want := "2 findings\n" +
		`docs/a.md:3: doc-003 warning (Vale.Spelling: Did you really mean 'teh'?); remedy: replace "teh" with "the"` + "\n" +
		`docs/a.md:4: doc-003 warning (Vale.Repetition: 'is' is repeated!); remedy: remove "is is" (https://vale.sh/docs)`
	if a := Check(x, []string{"docs/a.md"}); a.Kind != cli.Done || a.Result != want {
		t.Fatalf("got %+v\nwant %q", a, want)
	}
	if open, _ := Open(x); len(open) != 2 || open[0].Rule != "doc-003" || open[0].Line != 3 || open[1].Severity != "warning" {
		t.Fatalf("open: %+v", open)
	}
	x.Programs.(*programs.Fake).Teach("vale --output=JSON docs/a.md", sio.Result{Stdout: `{}` + "\n"})
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done || a.Result != "checked 2 files: 0 findings" {
		t.Fatalf("fixed: %+v", a)
	}
	if open, _ := Open(x); len(open) != 0 {
		t.Fatalf("open after the fix: %+v", open)
	}
	// The person's level of the rule applies; a rule switched off finds nothing.
	x, _ = valeWorld(t, "rule.doc-003.level = \"error\"\n", sio.Result{Exit: 1, Stdout: valeOut})
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "doc-003 error") {
		t.Fatalf("level error: %+v", a)
	}
	x, _ = valeWorld(t, "rule.doc-003.on = false\n", sio.Result{Exit: 1, Stdout: valeOut})
	if a := Check(x, []string{"docs/a.md"}); a.Result != "0 findings" {
		t.Fatalf("off: %+v", a)
	}
}

// CR-7 G7 (C38, C05): Vale that did not run (missing, or a runtime error: exit 2 with its error on stderr) is se-001
// at the strictest level in force of the rules it serves.
func TestValeDidNotRun(t *testing.T) {
	stderr := `{"Line": 0, "Path": "", "Text": "StylesPath 'styles' does not exist", "Code": "E201", "Span": 0}` + "\n"
	x, _ := valeWorld(t, "", sio.Result{Exit: 2, Stderr: stderr})
	if a := Check(x, []string{"docs/a.md"}); a.Result != "1 finding\ndocs/a.md:0: se-001 warning (vale did not run "+
		"(E201 StylesPath 'styles' does not exist)); remedy: se install --repair" {
		t.Fatalf("runtime error: %+v", a)
	}
	x, _ = valeWorld(t, "rule.doc-003.level = \"error\"\n", sio.Result{Exit: 1, Stdout: "not json"})
	if a := Check(x, []string{"docs/a.md"}); !strings.HasPrefix(a.Result, "1 finding\ndocs/a.md:0: se-001 error (vale did not run (cannot read its output") {
		t.Fatalf("bad output: %+v", a)
	}
	x.Programs.(*programs.Fake).Missing("vale")
	if err := Apply(x, []Finding{{Rule: "doc-003", Path: "docs/a.md", Line: 1, Severity: "warning", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "se-001 error (vale did not run (vale is not installed; run se install --repair))") {
		t.Fatalf("missing: %+v", a)
	}
	// A Vale that did not run leaves the open prose findings as they are (C32.e1).
	if open, _ := Open(x); len(open) != 2 || open[0].Rule != "doc-003" {
		t.Fatalf("open: %+v", open)
	}
}
