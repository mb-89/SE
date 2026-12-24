package testsel

import (
	"strings"
	"testing"

	"se/internal/checks/worktree"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// F39: an I/O module is stale when its files differ from the hash of its last real pass; with the same hash it is not;
// with no pass kept, nobody knows, and that is said.
func TestIOStale(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("gitio/g.go", []byte("package gitio\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g}
	if _, err := IOStale(x, "gitio", "gitio"); err == nil || err.Error() != "not checked: .se/io-suites.yaml is missing" {
		t.Fatalf("no pass kept: %v", err)
	}
	h, err := moduleHash(x, "gitio")
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(ioSuitesPath, []byte("format: io-suites/1\nsuite:\n  gitio:\n    hash: \""+h+"\"\n"))
	if stale, err := IOStale(x, "gitio", "gitio"); stale || err != nil {
		t.Fatal("same hash", stale, err)
	}
	if _, err := IOStale(x, "netio", "netio"); err == nil || !strings.Contains(err.Error(), "the pass of netio") {
		t.Fatalf("a module with no pass in the file: %v", err)
	}
	_ = tree.Seed("gitio/g.go", []byte("package gitio\n\nfunc F() {}\n"))
	if stale, err := IOStale(x, "gitio", "gitio/"); !stale || err != nil {
		t.Fatal("changed", err)
	}
}

// F29: a user's package runs after the suites of the other modules it builds from; with a loop, all at once.
func TestGoReady(t *testing.T) {
	g := &goModule{listing: listing{Dirs: map[string]string{"m/help": "help", "m/user": "user"}},
		modules: []worktree.Module{{Name: "help", Folder: "help", Suite: "help/c_test.go"}, {Name: "user", Folder: "user", Suite: "user/u_test.go"}},
		deps:    map[string][]string{"m/help": {"m/help"}, "m/user": {"m/user", "m/help"}}}
	todo := []goPkg{{"m/user", []goTest{{file: "user/u_test.go"}}}, {"m/help", []goTest{{file: "help/c_test.go"}}}}
	if r := g.ready(todo); len(r) != 1 || r[0].ip != "m/help" {
		t.Fatalf("%+v", r)
	}
	g.deps["m/help"] = []string{"m/help", "m/user"}
	if r := g.ready(todo); len(r) != 2 {
		t.Fatalf("loop: %+v", r)
	}
}
