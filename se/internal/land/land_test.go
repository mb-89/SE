package land

import (
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/state"
)

// schema is the key schema of the landing: E6's settings.
func schema() state.Schema { return state.NewSchema(checks.Settings()) }

// noUsers is a contracts file with one contract that no element uses: a des-004 error finding.
const noUsers = `{"contracts": {"C1": {"users": []}}}` + "\n"

// world is an SE project with a.md and b.md on main and a work branch, checked out, that adds notes/a.md.
func world(t *testing.T) (sio.IO, *files.Fake, *git.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	seed := func(p, s string) {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	seed("se.toml", "format = \"settings/1\"\n")
	seed("a.md", "a\n")
	seed("b.md", "b\n")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	seed("notes/a.md", "A note.\n")
	if _, err := g.CommitAll("work: add a note", false); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, Git: g, Harness: harness.NewFake(nil), Env: map[string]string{}}, tree, g
}

// Finding 1 of the wave 1 review: a tracked change that is not committed is refused before any checkout, and it
// stays as it was.
func TestDirtyTreeRefused(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("a.md", []byte("changed\n"))
	before, _ := g.Log("main")
	a := Land(x, schema(), nil)
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "a.md") || !strings.Contains(a.Note.Cause, "1 file has uncommitted changes") {
		t.Fatalf("got %+v", a)
	}
	if b, err := g.Branch(); err != nil || b != "work" {
		t.Fatalf("branch %q %v", b, err)
	}
	if after, _ := g.Log("main"); after[0].ID != before[0].ID {
		t.Fatal("main moved")
	}
	if got, _ := tree.Read("a.md"); string(got) != "changed\n" {
		t.Fatalf("a.md is %q", got)
	}
}

// An untracked file takes no part in a landing: no dirty tree, and no check of its findings.
func TestUntrackedIgnored(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("scratch/contracts.json", []byte(noUsers))
	a := Land(x, schema(), nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "landed ") {
		t.Fatalf("got %+v", a)
	}
	if b, _ := g.Branch(); b != "main" {
		t.Fatalf("branch %q", b)
	}
	if got, _ := tree.Read("scratch/contracts.json"); string(got) != noUsers {
		t.Fatal("the untracked file changed")
	}
}

// Finding 5: an open finding on a file the landing does not change does not block it; the findings of a deleted
// file are gone; a committed file with an error finding blocks.
func TestFindingsOfTheLanding(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed(".se/findings.json", []byte(`{"format": "findings/1", "findings": [`+
		`{"rule": "x-001", "path": "b.md", "severity": "error", "cause": "c", "remedy": "r"}]}`))
	if a := Land(x, schema(), nil); a.Kind != cli.Done {
		t.Fatalf("a finding on a file the landing does not change blocked: %+v", a)
	}
	next := func(branch string, change func()) cli.Answer {
		if err := g.CheckoutNew(branch); err != nil {
			t.Fatal(err)
		}
		change()
		if _, err := g.CommitAll(branch, false); err != nil {
			t.Fatal(err)
		}
		return Land(x, schema(), nil)
	}
	if a := next("work2", func() { tree.Delete("b.md") }); a.Kind != cli.Done {
		t.Fatalf("a finding on a deleted file blocked: %+v", a)
	}
	if b, _ := tree.Read(".se/findings.json"); strings.Contains(string(b), "b.md") {
		t.Fatalf("the finding of the deleted file is still open: %s", b)
	}
	a := next("work3", func() { _ = tree.Seed("ch6/contracts.json", []byte(noUsers)) })
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "des-004 in ch6/contracts.json") {
		t.Fatalf("got %+v", a)
	}
}

// Finding 11: the landing line counts what the checks found (a warning does not block, and is counted) and the
// tests of the selection; it is no fixed text.
func TestLandingLineCounts(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.des-004.level = \"warning\"\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.CommitAll("a contract with no users, at warning level", false); err != nil {
		t.Fatal(err)
	}
	a := Land(x, schema(), nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, ": checks 0 error, 1 warning, tests 0/0 (selected), no error finding") {
		t.Fatalf("got %+v", a)
	}
}

// Finding 6 of the wave 2 review (C05, C18 error 2, CR-6 E1): an open critical finding blocks a landing wherever it
// sits, also on a machine-local file the landing does not change; SE is down (C25).
func TestCriticalFindingAnywhereBlocks(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed(".se/findings.json", []byte(`{"format": "findings/1", "findings": [{"rule": "se-003", `+
		`"path": ".se/op.log", "severity": "critical", "cause": "op-log not written since 2026-12-01T10:00:00Z", "remedy": "r"}]}`))
	before, _ := g.Log("main")
	if a := Land(x, schema(), nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "se-003") {
		t.Fatalf("got %+v", a)
	}
	if after, _ := g.Log("main"); after[0].ID != before[0].ID {
		t.Fatal("main moved")
	}
}
