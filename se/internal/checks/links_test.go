package checks

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/resolve"
)

// doc-001 (C05, IF3): a Markdown link that does not resolve to an existing document is a warning, at its line.
// Links to the web, to an anchor of the same file or to an existing file (with an anchor) are fine.
func TestBrokenLinks(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("docs/b.md", []byte("# B\n"))
	_ = tree.Seed("README.md", []byte("# R\n"))
	_ = tree.Seed("docs/a.md", []byte("# A\n\nSee [the plan](plan.md), [B](b.md#top), [web](https://example.com),\n"+
		"[top](#a), [up](../README.md) and ![pic](img/x.png \"title\").\n"))
	x := sio.IO{Files: tree, VCS: repo(tree), Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}}
	found, _, err := Paths(x, "", []string{"docs/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	var got []Finding
	for _, f := range found {
		if f.Rule == "doc-001" {
			got = append(got, f)
		}
	}
	if len(got) != 2 || got[0].Line != 3 || got[0].Severity != "warning" || got[0].Cause != "the link plan.md does not resolve: no docs/plan.md" ||
		got[1].Line != 4 || got[1].Cause != "the link img/x.png does not resolve: no docs/img/x.png" {
		t.Fatalf("%+v", got)
	}
	if got[0].Remedy != "fix the link, or add docs/plan.md" {
		t.Fatalf("%q", got[0].Remedy)
	}
}
