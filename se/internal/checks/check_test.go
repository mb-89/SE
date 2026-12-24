package checks

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// C17: --changed checks the files changed since the last checkpoint (with none, since the last push), --all
// every file of the tree, --release with the project settings only; a path outside the repository is refused.
func TestCheckForms(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("a/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil),
		Env: map[string]string{"SE_CHAT": "c1"}}
	_ = tree.Seed("notes.txt", []byte("one line\n"))
	if a := Check(x, []string{"--changed"}); a.Kind != cli.Done || a.Result != "checked 1 files: 0 findings" {
		t.Errorf("one changed file that no check reads: %+v", a)
	}
	tree.Delete("notes.txt")
	_ = tree.Seed("b/contracts.json", []byte(`{"contracts": {"C2": {"users": []}}}`))
	if a := Check(x, []string{"--changed"}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "checked 1 files: 1 finding\nb/contracts.json") {
		t.Fatalf("since the last push: %+v", a)
	}
	if _, err := g.CommitEmpty("step 6.1", sio.Trailers{{Key: "SE-Step", Value: "6.1"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"--changed"}); a.Kind != cli.Done || a.Result != "checked 1 files: 1 finding\n"+
		"b/contracts.json:1: chk-029 error (C2 has no users); remedy: name the elements that use C2 in its users, or remove C2" {
		t.Fatalf("since the checkpoint: %+v", a)
	}
	if a := Check(x, []string{"chk-047", "b"}); !strings.Contains(a.Result, "0 findings\nnot checked here, for it reads the whole project: chk-047; se check chk-047 does") {
		t.Errorf("a rule of the whole project in a folder: %+v", a)
	}
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-029.level: \"off\"\n")) // a release reads no chat layer (Q9)
	if a := Check(x, []string{"--all", "--release"}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "checked 3 files: 2 findings") {
		t.Fatalf("all: %+v", a)
	}
	for args, cause := range map[string]string{"/etc/hostname": "/etc/hostname is outside the repository",
		"--fast": "unknown option --fast", "--all a.md": "name the files to check once"} {
		if a := Check(x, strings.Fields(args)); a.Kind != cli.Refusal || a.Note.Cause != cause {
			t.Errorf("%s: %+v", args, a)
		}
	}
	tree.Delete(".se/sessions/c1.yaml") // the chat layer applies outside a release
	if a := Check(x, []string{"/r/b/contracts.json"}); a.Kind != cli.Done || !strings.Contains(a.Result, "C2 has no users") {
		t.Fatalf("an absolute path in the repository: %+v", a)
	}
}

// Finding 8 of the wave 3 review (C05: a checker closes its own finding when the cause is gone): `se check --all`
// closes the findings of a file that is gone and was never committed; another reporter's finding stays.
func TestCheckAllClosesGoneFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{},
		Hub: kvHub(t)}
	if err := Apply(x, []Finding{
		{Rule: "chk-029", Path: "ch6/contracts.json", Line: 1, Severity: "error", Cause: "c", Remedy: "r"},
		{Rule: "chk-038", Path: "docs/decisions/0001-b.md", Severity: "error", Cause: "c", Remedy: "r"},
		{Rule: "chk-035", Path: "x/y.py", Severity: "error", Cause: "c", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	o, _ := Open(x)
	open := o.Findings
	if len(open) != 1 || open[0].Path != "x/y.py" {
		t.Fatalf("open: %+v", open)
	}
}

// Finding 5 of the wave 3 review (C17 use 1): a relative path is the working folder's, not the repository root's;
// a path that is not there is a refusal with the closest names; a gone file with findings closes them.
func TestCheckRelativePaths(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`))
	x := sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}, Dir: "/r/ch6", Hub: kvHub(t)}
	for _, p := range []string{"contracts.json", "./contracts.json", "../ch6/contracts.json", "/r/ch6/contracts.json"} {
		if a := Check(x, []string{p}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "1 finding\nch6/contracts.json:1: chk-029") {
			t.Errorf("%s: %+v", p, a)
		}
	}
	if a := Check(x, []string{"../x"}); a.Kind != cli.Refusal || a.Note.Cause != "no file x" {
		t.Errorf("../x: %+v", a)
	}
	if a := Check(x, []string{"../../x"}); a.Kind != cli.Refusal || a.Note.Cause != "/x is outside the repository" {
		t.Errorf("../../x: %+v", a)
	}
	if a := Check(x, []string{"contract.json"}); a.Kind != cli.Refusal || a.Note.Cause != "no file ch6/contract.json" ||
		a.Note.Remedy != "se check contracts.json" {
		t.Errorf("a misspelled path: %+v", a)
	}
	// Finding 58 of the prose review: a far name is no help; the usage is.
	if a := Check(x, []string{"nofile.md"}); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Remedy, "se check <path>") {
		t.Errorf("a far path: %+v", a)
	}
	tree.Delete("ch6/contracts.json")
	if a := Check(x, []string{"contracts.json"}); a.Kind != cli.Done || a.Result != "0 findings" {
		t.Errorf("a gone file with findings: %+v", a)
	}
	if open, _ := Open(x); len(open.Findings) != 0 {
		t.Errorf("open: %+v", open)
	}
}

// PS2.8 (F44.d): chk-116 names what is wrong in an entry of the RAID register, and closes when the file is right. A file with the name
// of an entry is one also without a template line. A draft can lack a field. A page of another template, or with no front matter, is no entry.
func TestARiskAgainstItsTemplate(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	x := sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}, Hub: kvHub(t)}
	const head = "---\nid: R1\ntemplate: \"se-std/item/raid\"\ntype: risk\nprobability: 2\n"
	for _, c := range []struct {
		text string
		want string // "" for no finding
	}{
		{head + "impact: 5\n---\n\nIt breaks\n", "raid/R1.md:1: chk-116 error (the entry has no tripwire)"},
		{head + "impact: 9\ntripwire: a sign\n---\n\nIt breaks\n", "raid/R1.md:6: chk-116 error (the field impact is 9)"},
		{head + "impact: 5\ntripwire: a sign\n---\n\nIt breaks\n", ""},
		{"---\ntype: Risk\nprobability: 2\nimpact: high\n---\n\nMine\n", "raid/R1.md:2: chk-116 error (the field type is \"Risk\")"},
		{"---\ntemplate: page\ntype: rsk\n---\n\nMine\n", ""},
		{"---\ntemplate: se-std/item/raid\ntype: risk\nse-state: draft\n---\n\nIt breaks\n", ""},
		{"# Mine\n", ""},
		{"---\n---\n\nMine\n", "raid/R1.md:1: chk-116 error (the entry has no type)"},
		{"---\n# later\n---\n\nMine\n", "raid/R1.md:1: chk-116 error (the entry has no type)"},
	} {
		_ = tree.Seed("raid/R1.md", []byte(c.text))
		a := Check(x, []string{"raid/R1.md"})
		if a.Kind != cli.Done || c.want != "" && !strings.Contains(a.Result, "\n"+c.want) || c.want == "" && strings.Contains(a.Result, "chk-116") {
			t.Errorf("%+v; want %q", a, c.want)
		}
		o, _ := Open(x)
		if slices.ContainsFunc(o.Findings, func(f Finding) bool { return f.Rule == "chk-116" }) != (c.want != "") {
			t.Errorf("open: %+v; want them to follow the file", o.Findings)
		}
	}
}
