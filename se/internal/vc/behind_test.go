package vc

import (
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
)

// Story 3: a clone that lacks the newer work of a colleague says so from what the last fetch brought, and asks no remote.
func TestBehindIsSaidFromTheLastFetch(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
	g := vcs.NewFake(tree)
	g.Init("main")
	says := func(when, want string) {
		t.Helper()
		if got, err := Behind(g); err != nil || !strings.HasPrefix(got, want) || (want == "") != (got == "") {
			t.Errorf("%s: %q, %v; want %q", when, got, err, want)
		}
	}
	says("no commit and no remote", "")
	if _, err := g.CommitEmpty("one", nil); err != nil {
		t.Fatal(err)
	}
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	says("level", "")
	if err := g.CheckoutNew("mine"); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"two", "three"} {
		_ = g.Checkout("main")
		if _, err := g.CommitEmpty(m, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("mine")
	says("the colleague's two commits", "behind: origin/main has 2 commits that are not here, as the last git fetch saw it")
}
