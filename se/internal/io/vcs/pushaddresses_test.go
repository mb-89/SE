package vcs

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The addresses of a push are those that git gives, whatever the settings say. Where nothing changes the URLs of the
// remote, SE starts no git for them: it holds the settings.
func TestPushAddressesAreThoseOfGit(t *testing.T) {
	r := keptRepo(t)
	path := os.Getenv("PATH")
	check := func(what string, still bool) {
		t.Helper()
		out, err := r.git("", "remote", "get-url", "--push", "--all", "origin")
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Fields(out)
		got, known, err := r.pushAddresses("origin")
		if err != nil || !slices.Equal(got, want) || !slices.Equal(known, []string{"origin"}) {
			t.Errorf("%s: SE says %v %v %v, git says %v", what, got, known, err, want)
		}
		t.Setenv("PATH", "")
		got, _, err = r.pushAddresses("origin")
		t.Setenv("PATH", path)
		if still && !slices.Equal(got, want) {
			t.Errorf("%s: SE needs git: %v %v", what, got, err)
		}
		if !still && err == nil {
			t.Errorf("%s: SE answers %v and asks no git", what, got)
		}
	}
	run(t, r.Dir, "remote", "add", "origin", "https://example.invalid/a.git")
	check("one URL", true)
	run(t, r.Dir, "remote", "set-url", "--add", "origin", "https://example.invalid/b.git")
	check("two URLs", true)
	run(t, r.Dir, "config", "url.https://example.invalid/new/.insteadOf", "https://example.invalid/")
	check("insteadOf", false)
	run(t, r.Dir, "config", "--unset", "url.https://example.invalid/new/.insteadOf")
	check("taken back", true)
	run(t, r.Dir, "config", "url.https://example.invalid/push/.pushInsteadOf", "https://example.invalid/")
	check("pushInsteadOf", false)
	run(t, r.Dir, "config", "--unset", "url.https://example.invalid/push/.pushInsteadOf")
	run(t, r.Dir, "remote", "set-url", "--push", "origin", "https://example.invalid/c.git")
	check("pushurl", false)
}
