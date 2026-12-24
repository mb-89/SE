package checks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// many is a repository whose push has more commits than SE reads.
type many struct{ sio.VersionControl }

func (many) Carries(string, string, []string, int) ([]sio.Carried, bool, error) {
	return []sio.Carried{{Commit: "1234567890", Path: "a/HANDOVER.md", Size: 3}}, false, nil
}

// Where a push has more commits than SE reads, the look says so, and what it found in the others counts.
func TestAPushWithTooManyCommitsIsNotSilent(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n")
	x.VCS = many{x.VCS}
	id, _ := x.VCS.Tip("HEAD")
	taken, all, err := PushTakes(x, "origin", id, nil, "")
	if err != nil || all || len(taken) != 1 || taken[0].Rule != GuardHandover || !strings.Contains(taken[0].Cause, "a/HANDOVER.md in the commit 1234567") {
		t.Errorf("%+v, all %v, %v", taken, all, err)
	}
	if cause, remedy := Unread(); !strings.HasPrefix(cause, "not checked: ") || remedy == "" {
		t.Errorf("%q %q", cause, remedy)
	}
}

// SE_REAL=1: the way out that the refusal gives works as it stands, also for a name with a space and an older commit than the last, and
// the other commits stay.
func TestRealTheWayOutOfTheHistoryWorks(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir := t.TempDir()
	sh := func(line string) string {
		t.Helper()
		c := exec.Command("sh", "-c", line)
		c.Dir = dir
		c.Env = append(os.Environ(), "HOME="+dir, "GIT_CONFIG_NOSYSTEM=1", "GIT_EDITOR=false", "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.invalid")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", line, err, out)
		}
		return string(out)
	}
	sh("git init -q -b main . && git init -q --bare ../far.git && git remote add origin ../far.git && echo a > a && git add a && git commit -qm start && git push -q origin main && git checkout -qb work")
	sh("mkdir 'my docs' && echo x > 'my docs/handover.md' && echo b > b && git add -A && git commit -qm both && echo c > c && git add c && git commit -qm more")
	sh("git rm -q 'my docs/handover.md' && git commit -qm 'take it out' && echo d > d && git add d && git commit -qm last")
	g := vcs.At(dir)
	defer g.Close()
	x := sio.IO{Files: files.Real{Root: filepath.ToSlash(dir)}, VCS: g}
	look := func() []string {
		t.Helper()
		id, err := g.Tip("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		taken, all, err := Passed(x, "origin", id, RemoteHas(x, "origin", ""), Allowed{Size: 1 << 20})
		if err != nil || !all {
			t.Fatal(all, err)
		}
		var out []string
		for _, e := range taken {
			out = append(out, e.Remedy)
		}
		return out
	}
	way := look()
	if len(way) != 1 {
		t.Fatalf("the ways out: %q; want one", way)
	}
	_, line, _ := strings.Cut(way[0], ": ")
	line, seq, _ := strings.Cut(line, ", then ")
	sh(line + " && " + strings.ReplaceAll(seq, ", ", " && "))
	if left := look(); len(left) != 0 {
		t.Errorf("after it: %q", left)
	}
	if got := strings.Fields(sh("git log --format=%s --reverse main..HEAD; git ls-files")); fmt.Sprint(got) != "[both more last a b c d]" && fmt.Sprint(got) != "[both more take it out last a b c d]" {
		t.Errorf("the work after it: %v", got)
	}
	if s := sh("git status --porcelain --untracked-files=no"); s != "" {
		t.Errorf("the tree after it: %s", s)
	}
}
