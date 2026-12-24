package takes

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// SE_REAL=1: the way out that the refusal of a push gives works as it stands, or changes nothing. The work stays, also what is not committed; with
// a join in between SE gives no command, for that one would take the join away.
func TestRealTheWayOutOfAPush(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	for name, c := range map[string]struct {
		work    string // the commits, on the branch work
		command bool   // SE gives one
		fails   bool   // and it stops with nothing changed
		dirty   string // git status --porcelain after it
	}{
		"it came first and went":    {work: "echo x > 'my docs/handover.md'; echo b > b; C both; echo c > c; C more; git rm -q 'my docs/handover.md'; C gone; echo d > d; C last", command: true},
		"it is there still":         {work: "echo x > 'my docs/handover.md'; echo b > b; C both; echo c > c; echo d > d; C more", command: true, dirty: "?? \"my docs/handover.md\"\n"},
		"it changed twice":          {work: "echo b > b; echo c > c; echo d > d; echo x > 'my docs/handover.md'; C one; echo y > 'my docs/handover.md'; C two; git rm -q 'my docs/handover.md'; C gone", command: true},
		"a change is not committed": {work: "echo x > 'my docs/handover.md'; echo b > b; echo c > c; C both; echo d > d; C last; git rm -q 'my docs/handover.md'; C gone; echo z >> a", command: true, dirty: " M a\n"},
		"a change is staged":        {work: "echo x > 'my docs/handover.md'; echo b > b; echo c > c; echo d > d; C both; echo z >> a; git add a", command: true, fails: true, dirty: "M  a\n"},
		"a join brought it":         {work: "echo b > b; C b; git checkout -q -b side; echo x > 'my docs/handover.md'; echo c > c; C side; git checkout -q work; echo d > d; C d; git merge -q --no-edit side; git rm -q 'my docs/handover.md'; C gone"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "proj")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			sh := func(line string) (string, bool) {
				cmd := exec.Command("sh", "-c", "C() { git add -A && git commit -qm $1; }; "+line)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "HOME="+filepath.Dir(dir), "GIT_CONFIG_NOSYSTEM=1", "GIT_EDITOR=false", "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.invalid")
				out, err := cmd.CombinedOutput()
				return string(out), err == nil
			}
			must := func(line string) string {
				t.Helper()
				out, ok := sh(line)
				if !ok {
					t.Fatalf("%s: %s", line, out)
				}
				return out
			}
			must("git init -q -b main . && git init -q --bare ../far.git && git remote add origin ../far.git && mkdir 'my docs' && echo n > 'my docs/n.md' && echo a > a && C start && git push -q origin main && git checkout -q -b work")
			must("set -e; " + c.work)
			g := vcs.At(dir)
			defer g.Close()
			look := func() []Taken {
				t.Helper()
				id, err := g.Tip("HEAD")
				if err != nil {
					t.Fatal(err)
				}
				s, err := PushTakes(sio.IO{Files: files.Real{Root: filepath.ToSlash(dir)}, VCS: g}, "origin", id, "", "")
				if err != nil || !s.All || len(s.Maybe) > 0 {
					t.Fatal(s, err)
				}
				return s.Taken
			}
			got := look()
			if len(got) != 1 || got[0].Rule != HandoverName {
				t.Fatalf("%+v; want the handover", got)
			}
			_, line, is := strings.Cut(got[0].Remedy, ": ")
			if is != c.command {
				t.Fatalf("the way out: %s; want a command: %v", got[0].Remedy, c.command)
			}
			if !is {
				return
			}
			before := must("git rev-parse HEAD")
			out, ok := sh(line)
			if s := must("git status --porcelain -uall"); s != c.dirty {
				t.Errorf("git status after it: %q; want %q", s, c.dirty)
			}
			if c.fails {
				if ok || must("git rev-parse HEAD") != before {
					t.Errorf("it went on with staged changes: %s", out)
				}
				return
			}
			if left := look(); !ok || len(left) != 0 {
				t.Errorf("after it: %+v; it worked: %v: %s", left, ok, out)
			}
			if fs := strings.Join(strings.Fields(must("git ls-tree -r --name-only HEAD -- a b c d")), " "); fs != "a b c d" {
				t.Errorf("the work after it: %s", fs)
			}
		})
	}
}

// tooMany is a repository whose push has more commits than SE reads.
type tooMany struct{ sio.VersionControl }

func (tooMany) Carries(string, string, string, int) (sio.Cargo, error) {
	return sio.Cargo{Known: true, Files: []sio.Carried{{Commit: "1234567890", Path: "a/HANDOVER.md", Blob: "1", Size: 3, Was: -1}}}, nil
}

// Where a push has more commits than SE reads, the look says so, and what it found in the others counts.
func TestAPushWithTooManyCommitsIsNotSilent(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	g := vcs.NewFake(tree)
	_ = g.Init("main")
	_ = tree.Seed("docs/a.md", []byte("# A\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: tooMany{g}}
	id, _ := x.VCS.Tip("HEAD")
	s, err := PushTakes(x, "origin", id, "", "")
	if err != nil || len(s.Taken) != 1 || !strings.Contains(s.Taken[0].Cause, "a/HANDOVER.md in the commit 1234567") {
		t.Errorf("%+v, %v", s, err)
	}
	if cause, remedy := s.Doubt(); !strings.HasPrefix(cause, "not checked: ") || remedy == "" {
		t.Errorf("%q %q", cause, remedy)
	}
}

// smallObjects is a repository as the real one gives it: Object has no text of a file that is very large.
type smallObjects struct{ sio.VersionControl }

func (g smallObjects) Object(name string, most int) (int64, []byte, error) {
	n, b, err := g.VersionControl.Object(name, most)
	if n > 1<<10 {
		b = nil
	}
	return n, b, err
}

// A derived page stops a push also when it is so large that Object gives no text of it.
func TestAPushSeesALargeDerivedPage(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	g := vcs.NewFake(tree)
	_ = g.Init("main")
	_ = tree.Seed("docs/a.md", []byte("---\nse-derived: a@b\n---\n\n"+strings.Repeat("A long page.\n", 200)))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: smallObjects{g}}
	id, _ := x.VCS.Tip("HEAD")
	s, err := PushTakes(x, "origin", id, "", "")
	if all := append(s.Taken, s.Maybe...); err != nil || !slices.ContainsFunc(all, func(e Taken) bool { return e.Rule == HomeName }) {
		t.Errorf("%+v, %v; want %s", s, err, HomeName)
	}
}
