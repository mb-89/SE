package part

import (
	"errors"
	"testing"

	"se/internal/io/files"
	"se/internal/io/vcs"
)

// The sentinel lets a push by hand to main through only where se push cannot do it: to another repository than the one of se push.
//
// serves: F26.d
func TestAPushThatSePushCannotDo(t *testing.T) {
	for line, want := range map[string]string{"git push origin main": "", "git push": "", "git push mirror main": "", "git push far main": "to far, and se push goes to origin"} {
		tree := files.NewFake(files.Rules{})
		g := vcs.NewFake(tree)
		_ = tree.Seed("a.md", []byte("a\n"))
		if err := g.Init("main"); err != nil {
			t.Fatal(err)
		}
		if _, err := g.CommitAll("start", false); err != nil {
			t.Fatal(err)
		}
		if got := beyond(g, line); got != "" {
			t.Errorf("%s with no remote: %q", line, got)
		}
		if err := errors.Join(g.AddRemote("origin", "/o"), g.AddRemote("mirror", "/o"), g.AddRemote("far", "/f")); err != nil {
			t.Fatal(err)
		}
		if got := beyond(g, line); got != "main follows none of the remotes, so se push has none" {
			t.Errorf("%s with no remote of main: %q", line, got)
		}
		g.SetConfig("branch.main.remote", "origin")
		if got := beyond(g, line); got != want {
			t.Errorf("%s: %q; want %q", line, got, want)
		}
	}
}
