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
	_ = tree.Seed("docs/b.md", []byte("---\nid: REQ-AAAAA\n---\n"))
	if _, err := g.CommitAll("b", false); err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	if _, c, err := g.Merge("other", "merge other", nil); err != nil || len(c) != 0 {
		t.Fatalf("merge: %v, %v", c, err)
	}
	x := sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil),
		Env: map[string]string{"SE_CHAT": "c1"}}
	a := Check(x, []string{"docs/a.md", "docs/b.md"})
	if a.Kind != cli.Done || !strings.Contains(a.Result, "docs/b.md:0: ids-001 error (REQ-AAAAA is the ID of docs/a.md too)") ||
		strings.Contains(a.Result, "docs/a.md:0: ids-001") {
		t.Fatalf("check: %+v; want ids-001 on docs/b.md only", a)
	}
}
