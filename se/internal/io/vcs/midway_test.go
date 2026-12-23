package vcs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A new file is in the answer, whenever somebody adds and commits it while SE asks: SE asks git in several starts, and
// the file goes from the untracked ones to the index and to HEAD between them. The test adds it before each of the starts,
// and commits it before each one after that. Who misses the file does not ask again, for no edit of it follows.
func TestAFileCommittedMidwayIsNotMissed(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil || os.PathListSeparator != ':' {
		t.Skip("the git of this test is a shell script")
	}
	r := keptRepo(t)
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	base, err := r.id("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := `#!/bin/sh
d=` + dir + `; echo x >> $d/starts; n=$(wc -l < $d/starts)
other() { env -u GIT_INDEX_FILE ` + git + ` -C ` + r.Dir + ` -c user.name=a -c user.email=a@example.invalid "$@" >&2; }
if [ $n = $(cat $d/add) ]; then other add -A; fi
if [ $n = $(cat $d/commit) ]; then other commit -q -m more; fi
exec ` + git + ` "$@"
`
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write("git", script)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	starts := func() int {
		b, _ := os.ReadFile(filepath.Join(dir, "starts"))
		return strings.Count(string(b), "\n")
	}
	lists := map[string]func(q *Real) ([]string, error){
		"the files changed since the base": func(q *Real) ([]string, error) { return q.Changed(base) },
		"the files of the tree": func(q *Real) ([]string, error) {
			c, err := q.Changed("HEAD")
			if err != nil {
				return nil, err
			}
			fs, err := q.Files("HEAD")
			return append(fs, c...), err
		},
	}
	n := 0
	for what, list := range lists {
		most := 2
		for add := 1; add <= most; add++ {
			for commit := add; commit <= most+1; commit++ {
				n++
				p := fmt.Sprintf("new%d.md", n)
				put(t, r.Dir, p, p)
				q := real(t, &Real{Dir: r.Dir, Env: r.Env})
				if _, err := q.where(); err != nil { // the daemon knows its repository
					t.Fatal(err)
				}
				write("starts", "")
				write("add", strconv.Itoa(add))
				write("commit", strconv.Itoa(commit))
				got, err := list(q)
				if err != nil || !slices.Contains(got, p) {
					t.Errorf("%s, with the add before start %d of git and the commit before start %d: %v %v; want %s in it", what, add, commit, got, err, p)
				}
				most = max(most, starts())
			}
		}
	}
}

// In a repository with no commit every file is new, also one that somebody added already: the index of the items and the
// checks read it before the first commit comes.
func TestAFileAddedBeforeTheFirstCommitIsNew(t *testing.T) {
	r := keptRepo(t)
	for _, args := range [][]string{{"update-ref", "-d", "HEAD"}, {"add", "-A"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	put(t, r.Dir, "b.md", "b")
	if got, err := r.Untracked(); err != nil || !slices.Equal(got, []string{"a.md", "b.md"}) {
		t.Errorf("the new files are %v %v; want the added one too", got, err)
	}
}
