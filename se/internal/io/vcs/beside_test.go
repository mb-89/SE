package vcs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"se/internal/io/files"
	"se/internal/io/files/filerules"
)

// SE writes beside the person's git add. git lists the files first and opens them then, and it fails for one that went
// meanwhile. So git does not see the temp file of a write, nor what SE keeps on this machine only, from the first write on:
// also in a project with no .gitignore, and in a linked worktree of it.
func TestAGitAddBesideAWriteOfSESucceeds(t *testing.T) {
	r := keptRepo(t)
	mine := "# mine\n*.log"
	if err := os.WriteFile(filepath.Join(r.Dir, ".git", "info", "exclude"), []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(t.TempDir(), "wt")
	git := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, append(os.Environ(), author...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git(r.Dir, "worktree", "add", "-q", "-b", "wt", linked)
	for _, dir := range []string{linked, r.Dir} {
		fs := files.Real{Root: dir, Memory: files.NewMemory(), Rules: filerules.Rules{Local: []string{".se/results/", "se.local.yaml"}}}
		write := func(p string) {
			if err := fs.Write(p, []byte(p), ""); err != nil {
				t.Error(err)
			}
		}
		write("docs/manifest.md")
		write(".se/results/first.txt")
		write("se.local.yaml")
		put(t, dir, "docs/.manifest.md.tmp-3928378416", "a write that is not done yet")
		git(dir, "add", "-A")
		if got := strings.Fields(git(dir, "diff", "--cached", "--name-only")); strings.Join(got, " ") != "docs/manifest.md" {
			t.Errorf("git add -A took %v; want docs/manifest.md alone", got)
		}
		func() {
			var busy sync.WaitGroup
			defer busy.Wait()
			stop := make(chan struct{})
			defer close(stop)
			busy.Go(func() {
				for {
					select {
					case <-stop:
						return
					default:
						write(".se/results/again.txt")
					}
				}
			})
			for range 40 {
				git(dir, "add", "-A")
			}
		}()
	}
	b, err := os.ReadFile(filepath.Join(r.Dir, ".git", "info", "exclude"))
	if err != nil || !strings.HasPrefix(string(b), mine+"\n") || strings.Count(string(b), "/.se/results/") != 1 {
		t.Errorf("the person's list of ignored files is %q %v; want their lines first, and each line of SE once", b, err)
	}
}
