package checks

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/vc"
)

// VC2.5 U-T7: after a merge, two items with one ID give ids-001 (error) on the newer one only.
func TestDuplicateIDAfterMerge(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("docs/a.md", []byte("---\nid: REQ-AAAAA\n---\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("other"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/b.md", []byte("---\nid: req-aaaaa\n---\n")) // one ID in any case (U1)
	if _, err := g.CommitAll("b", false); err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	if _, c, err := g.Merge("other", "merge other", nil); err != nil || len(c) != 0 {
		t.Fatalf("merge: %v, %v", c, err)
	}
	x := withIndex(t, sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil),
		Env: map[string]string{"SE_CHAT": "c1"}})
	a := Check(x, []string{"docs/a.md", "docs/b.md"})
	if a.Kind != cli.Done || !strings.Contains(a.Result, "docs/b.md:0: ids-001 error (REQ-AAAAA is the ID of docs/a.md too)") ||
		strings.Contains(a.Result, "docs/a.md:0: ids-001") {
		t.Fatalf("check: %+v; want ids-001 on docs/b.md only", a)
	}
}

// VC2.6 T3 (card): a changed requirement whose ID the ledger does not hold gives one ids-002 warning; one taken
// through the ID service gives none.
func TestHandMadeIDFinding(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	ids, err := vc.Take(vc.Workspace{Files: tree, VCS: g, By: "settings", Used: func(string, []string) ([]string, int, error) { return nil, 0, nil }}, "REQ", 1, "")
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/taken.md", []byte("---\nid: "+ids[0]+"\n---\n"))
	_ = tree.Seed("docs/hand.md", []byte("---\nid: REQ-ABCDE\n---\n"))
	x := withIndex(t, sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil),
		Env: map[string]string{"SE_CHAT": "c1"}})
	a := Check(x, []string{"docs/taken.md", "docs/hand.md"})
	if !strings.Contains(a.Result, "docs/hand.md:0: ids-002 warning (REQ-ABCDE was not taken from the ID service") ||
		strings.Contains(a.Result, "docs/taken.md:0: ids-002") || strings.Count(a.Result, "ids-002") != 1 {
		t.Fatalf("check: %+v; want one ids-002 on docs/hand.md", a)
	}
}
