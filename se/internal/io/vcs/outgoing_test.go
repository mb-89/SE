package vcs

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
)

// WQ4.4: a push sends more than what git log shows by itself: a text that git calls binary, as one of UTF-16 or one with -diff, the name of
// an empty file, and, to an address of its own for a push, what stands at the address for a fetch.
func TestOutgoingReadsWhatGitHides(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.org",
			"GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.org")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "log.showRoot", "false")
	var wide []byte
	for _, c := range []byte("a word\n") {
		wide = append(wide, c, 0)
	}
	for name, b := range map[string][]byte{"wide.txt": wide, ".gitattributes": []byte("*.lock -diff\n"), "x.lock": []byte("a lock\n"), "empty name.md": nil, "bin": {0x7f, 0, 1, 2, 3, 4, 5, 6, 7, 8, '\n'}} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("commit", "-qm", "first")
	git("remote", "add", "origin", "https://git.example.org/o/r.git")
	git("update-ref", "refs/remotes/origin/main", "HEAD") // it is there already
	r := At(dir)
	if _, sent, err := r.Outgoing("origin", "HEAD", 0, nil); err != nil || len(sent) != 0 {
		t.Fatalf("to the same place: %+v %v", sent, err)
	}
	git("remote", "set-url", "--push", "origin", "https://github.com/o/r.git")
	at, sent, err := r.Outgoing("origin", "HEAD", 0, nil)
	if err != nil || len(sent) != 1 || !slices.Equal(at, []string{"https://github.com/o/r.git"}) {
		t.Fatalf("to another place: %v %+v %v; want the whole history", at, sent, err)
	}
	for path, text := range map[string]string{"wide.txt": "a word", "x.lock": "a lock", "empty name.md": "", "bin": ""} {
		if !slices.ContainsFunc(sent[0].Adds, func(a sio.Added) bool { return a.Path == path && strings.TrimSpace(a.Text) == text }) {
			t.Errorf("no %s with %q in %+v", path, text, sent[0].Adds)
		}
	}
}
