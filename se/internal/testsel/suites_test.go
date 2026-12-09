package testsel

import (
	"testing"

	"se/internal/checks"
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

// F29: a user's package runs after the suites of the other modules it builds from; with a loop, all at once.
func TestGoReady(t *testing.T) {
	ms := []checks.Module{{Name: "help", Folder: "help", Suite: "help/c_test.go"}, {Name: "user", Folder: "user", Suite: "user/u_test.go"}}
	dirs := map[string]string{"m/help": "help", "m/user": "user"}
	help := goPkg{"m/help", []string{"m/help"}, []goTest{{file: "help/c_test.go"}}}
	user := goPkg{"m/user", []string{"m/user", "m/help"}, []goTest{{file: "user/u_test.go"}}}
	if g := goReady([]goPkg{user, help}, ms, dirs); len(g) != 1 || g[0].ip != "m/help" {
		t.Fatalf("%+v", g)
	}
	help.deps = []string{"m/help", "m/user"}
	if g := goReady([]goPkg{user, help}, ms, dirs); len(g) != 2 {
		t.Fatalf("loop: %+v", g)
	}
}

// F30: after a change, the affected tests with no pass are findings; with tests.background on they start in the
// background, and the answer says so.
func TestAfterChange(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	if found, line := AfterChange(x, "", "c/c.go"); len(found) != 1 || found[0].Path != "b/b_test.go" || line != "" || len(p.Detached) != 0 {
		t.Fatalf("off: %+v %q", found, line)
	}
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n\n[tests]\nbackground = true\n"))
	if found, line := AfterChange(x, "", "c/c.go"); len(found) != 1 || line != "tests: 1 selected, running in the background" ||
		len(p.Detached) != 1 || p.Detached[0][0] != "test" {
		t.Fatalf("on: %+v %q %v", found, line, p.Detached)
	}
}
