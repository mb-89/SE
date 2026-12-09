package testsel

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
)

// F39: an I/O module is stale when its files differ from the hash of its last real pass; with no pass kept, or
// the same hash, it is not.
func TestIOStale(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("gitio/g.go", []byte("package gitio\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, Git: g}
	if IOStale(x, "gitio", "gitio") {
		t.Fatal("no pass kept")
	}
	h, err := moduleHash(x, "gitio")
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(ioSuitesPath, []byte("format = \"io-suites/1\"\n\n[gitio]\nhash = \""+h+"\"\n"))
	if IOStale(x, "gitio", "gitio") {
		t.Fatal("same hash")
	}
	_ = tree.Seed("gitio/g.go", []byte("package gitio\n\nfunc F() {}\n"))
	if !IOStale(x, "gitio", "gitio/") {
		t.Fatal("changed")
	}
}
