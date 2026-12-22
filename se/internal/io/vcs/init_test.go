package vcs

import (
	"os"
	"strings"
	"testing"
)

// VC1.4 N5: Init makes the working folder a repository on the branch, with no commit; AddRemote names a remote
// once. The real adapter runs with SE_REAL=1 in a temporary folder; no GitHub call.
func TestInitAndAddRemoteReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	g := &Real{Dir: t.TempDir(), Env: append([]string{}, author...)}
	if _, err := g.Branch(); err == nil {
		t.Fatal("an empty folder is no repository")
	}
	if err := g.Init("main"); err != nil {
		t.Fatal(err)
	}
	if b, err := g.Branch(); err != nil || b != "main" {
		t.Fatalf("branch %q, %v", b, err)
	}
	if err := g.AddRemote("origin", "https://github.com/acme/rig.git"); err != nil {
		t.Fatal(err)
	}
	rs, err := g.Remotes()
	if err != nil || len(rs) != 1 || rs[0].Name != "origin" || rs[0].URL != "https://github.com/acme/rig.git" {
		t.Fatalf("%v, %v", rs, err)
	}
	if err := g.AddRemote("origin", "x"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("a second origin: %v", err)
	}
}
