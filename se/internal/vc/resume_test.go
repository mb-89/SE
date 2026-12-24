package vc

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcport"
	"se/internal/io/vcs"
)

// origin gives the fake repository a remote "origin" with a bare repository behind it.
func origin(t *testing.T, f *vcs.Fake) *vcs.Bare {
	t.Helper()
	b := f.InitBare("/remotes/origin.git")
	if err := f.AddRemote("origin", "/remotes/origin.git"); err != nil {
		t.Fatal(err)
	}
	return b
}

func resume(t *testing.T, g vcport.VersionControl) Report {
	t.Helper()
	r, err := Resume(g, true)
	if err != nil {
		t.Fatalf("Resume: %v", err)
	}
	return r
}

func checkpoint(t *testing.T, g vcport.VersionControl, c Checkpoint) string {
	t.Helper()
	r, err := Commit(g, c, owners)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	return r.ID
}

// step33 is the checkpoint after the story's 3.2: step 3.3 owns docs/qualities/.
func step33() Checkpoint {
	return Checkpoint{Step: "3.3", Title: "3.3 qualities", Owns: []string{"docs/qualities/"}, Version: "0.9.0",
		Handover: Handover{Done: "3.1, 3.2, 3.3", Next: "3.4 interfaces"}}
}

// R-1 (card): a checkpoint pushed from another machine is named after the fetch; this clone was behind, so the
// report says to pull first.
func TestResumeNamesLastCheckpointOnAnotherMachine(t *testing.T) {
	f, tree := repo(t)
	bare := origin(t, f)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	if err := f.Push("origin", "wp-3"); err != nil {
		t.Fatal(err)
	}
	// The other machine: it goes on from 3.2, checkpoints 3.3 and pushes the branch.
	if err := f.CheckoutNew("other-machine"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/qualities/Q1.md", "Q1\n")
	bare.Refs["wp-3"] = checkpoint(t, f, step33())
	if err := f.Checkout("wp-3"); err != nil { // this clone: still at 3.2
		t.Fatal(err)
	}
	if err := f.BranchDelete("other-machine"); err != nil {
		t.Fatal(err)
	}
	r := resume(t, f)
	if !r.Found || r.Last.Step != "3.2" || r.Last.Handover.Next != "3.3 qualities" {
		t.Fatalf("last checkpoint: %+v", r)
	}
	if r.Newer == nil || r.Newer.Step != "3.3" || r.Remote != "origin" {
		t.Fatalf("the newer checkpoint on the remote is not named: %+v", r)
	}
	if got := r.Short(); got != "3.2 done, next 3.3; remote has 3.3, pull first" {
		t.Errorf("status bar: %q", got)
	}
	if l := r.Lines(); len(l) != 4 || !strings.Contains(l[3], "pull the branch first") {
		t.Errorf("long form: %q", l)
	}
}

// R-2: after a crash, the files not checkpointed are listed.
func TestAfterCrashListsUncommitted(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	seed(t, tree, "docs/qualities/Q1.md", "half of Q1")
	seed(t, tree, "docs/qualities/Q2.md", "half of Q2")
	r := resume(t, f)
	if !slices.Equal(r.Changed, []string{"docs/qualities/Q1.md", "docs/qualities/Q2.md"}) {
		t.Fatalf("changed: %q", r.Changed)
	}
	if got := r.Short(); got != "3.2 done, next 3.3; after it: 2 files" {
		t.Errorf("status bar: %q", got)
	}
	if l := r.Lines(); len(l) < 3 || !strings.Contains(l[2], "docs/qualities/Q1.md") || !strings.Contains(l[2], "docs/qualities/Q2.md") {
		t.Errorf("long form: %q", l)
	}
}

// R-3: a handover-only checkpoint names its open step from the handover.
func TestHandoverOnlyCheckpoint(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	checkpoint(t, f, Checkpoint{Version: "0.9.0", Handover: Handover{Open: "3.3", Done: "3.1, 3.2", Next: "3.3 qualities"}})
	r := resume(t, f)
	if !r.Found || r.Last.Step != "" || r.Last.Handover.Open != "3.3" {
		t.Fatalf("last checkpoint: %+v", r)
	}
	if got := r.Short(); got != "3.3 open, next 3.3" {
		t.Errorf("status bar: %q", got)
	}
}

// R-4: three commits after the checkpoint: their count and titles.
func TestCommitsAfterCheckpoint(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	for _, n := range []string{"one", "two", "three"} {
		seed(t, tree, "notes/"+n+".md", n)
		if _, err := f.CommitAll("fix "+n, false); err != nil {
			t.Fatal(err)
		}
	}
	r := resume(t, f)
	if !slices.Equal(r.After, []string{"fix three", "fix two", "fix one"}) {
		t.Fatalf("after: %q", r.After)
	}
	if got := r.Short(); got != "3.2 done, next 3.3; after it: 3 commits" {
		t.Errorf("status bar: %q", got)
	}
	if l := r.Lines(); len(l) < 3 || !strings.HasPrefix(l[2], "after it: 3 commits (fix three; fix two; fix one), 0 changed files") {
		t.Errorf("long form: %q", l)
	}
}

// R-5: no checkpoint on the branch is no error.
func TestNoCheckpointYet(t *testing.T) {
	f, tree := repo(t)
	r := resume(t, f)
	if r.Found {
		t.Fatalf("found a checkpoint: %+v", r)
	}
	if got := r.Short(); got != "no checkpoint yet" {
		t.Errorf("status bar: %q", got)
	}
	for _, p := range []string{"a.md", "b.md", "c.md", "d.md"} {
		seed(t, tree, p, p)
	}
	if got := resume(t, f).Short(); got != "no checkpoint yet; 4 files changed" {
		t.Errorf("status bar: %q", got)
	}
	empty := vcs.NewFake(fakefiles.NewFake(filerules.Rules{})) // a new project: no commit at all
	empty.Init("main")
	_ = empty.Tree.Seed("x.md", []byte("x"))
	if got := resume(t, empty).Short(); got != "no checkpoint yet; 1 file changed" {
		t.Errorf("no commit: %q", got)
	}
}

// R-6: a failed fetch is a warning; the local result stands.
func TestFetchFailsLocalStands(t *testing.T) {
	f, tree := repo(t)
	if err := f.AddRemote("origin", "/nowhere.git"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	r := resume(t, f)
	if !r.Found || r.Last.Step != "3.2" || r.Warning == "" {
		t.Fatalf("%+v", r)
	}
	if got := r.Short(); got != "3.2 done, next 3.3; remote not checked" {
		t.Errorf("status bar: %q", got)
	}
	if l := r.Lines(); len(l) != 4 || !strings.HasPrefix(l[3], "remote origin not checked: ") {
		t.Errorf("long form: %q", l)
	}
}

// R-7: the long form has at most four lines, and five commit titles at most.
func TestTextForm(t *testing.T) {
	r := Report{Found: true, ID: "a1b2c3d", Last: step32(), Changed: []string{"x.md"},
		After: []string{"c7", "c6", "c5", "c4", "c3", "c2", "c1"}, Remote: "origin", Warning: "no network"}
	l := r.Lines()
	want := []string{
		"last checkpoint: 3.2 requirements (a1b2c3d)",
		"done: 1.1, 1.2, 2.1, 2.2, 3.1, 3.2 / open: none / next: 3.3 qualities",
		"after it: 7 commits (c7; c6; c5; c4; c3; ...), 1 changed file: x.md",
		"remote origin not checked: no network",
	}
	if !slices.Equal(l, want) {
		t.Errorf("got\n%q\nwant\n%q", l, want)
	}
	if l := (Report{}).Lines(); len(l) > 4 || len(l) == 0 || l[0] != "no checkpoint yet" {
		t.Errorf("no checkpoint: %q", l)
	}
}

// R-8: the words of each case in "Status bar words", with its example.
func TestStatusBarWords(t *testing.T) {
	c32 := step32()
	c33, c34, c64 := step33(), Checkpoint{Step: "3.4", Version: "1"}, Checkpoint{Step: "6.4", Version: "1"}
	handover := Checkpoint{Version: "1", Handover: Handover{Open: "3.3", Next: "3.3 qualities"}}
	for _, c := range []struct {
		r    Report
		want string
	}{
		{Report{Found: true, Last: c32}, "3.2 done, next 3.3"},
		{Report{Found: true, Last: handover}, "3.3 open, next 3.3"},
		{Report{Found: true, Last: c64}, "6.4 done, nothing next"},
		{Report{Found: true, Last: c32, Changed: []string{"a", "b"}}, "3.2 done, next 3.3; after it: 2 files"},
		{Report{Found: true, Last: c32, After: []string{"x"}, Changed: []string{"a"}}, "3.2 done, next 3.3; after it: 1 commit, 1 file"},
		{Report{Found: true, Last: c32, Remote: "origin", Newer: &c34}, "3.2 done, next 3.3; remote has 3.4, pull first"},
		{Report{Found: true, Last: c32, Remote: "origin", Newer: &handover}, "3.2 done, next 3.3; remote has a newer handover, pull first"},
		{Report{Changed: []string{"a", "b", "c", "d"}}, "no checkpoint yet; 4 files changed"},
		{Report{}, "no checkpoint yet"},
		{Report{Found: true, Last: c33, Remote: "origin", Warning: "offline"}, "3.3 done, next 3.4; remote not checked"},
	} {
		if got := c.r.Short(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

// R-1 on the door (SE_REAL=1, DEC-U40): two real clones of one bare repository in a temporary folder.
func TestResumeRealTwoClones(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	env := []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid", "GIT_COMMITTER_NAME=SE Test",
		"GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	d := t.TempDir()
	sh := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, append(os.Environ(), env...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	bare := filepath.Join(d, "origin.git")
	sh(d, "init", "-q", "--bare", "-b", "main", bare)
	a, b := filepath.Join(d, "a"), filepath.Join(d, "b")
	sh(d, "clone", "-q", bare, a)
	sh(a, "commit", "-q", "--allow-empty", "-m", "start")
	sh(a, "push", "-q", "origin", "main")
	sh(a, "checkout", "-q", "-b", "wp-3")
	write := func(dir, p, s string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	open := func(dir string) *vcs.Real {
		g := &vcs.Real{Dir: dir, Env: env}
		t.Cleanup(func() { _ = g.Close() }) // Windows removes no folder that the kept git works in
		return g
	}
	ga := open(a)
	write(a, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, ga, step32())
	sh(a, "push", "-q", "-u", "origin", "wp-3")
	sh(d, "clone", "-q", "-b", "wp-3", bare, b) // the second machine, at 3.2
	write(a, "docs/qualities/Q1.md", "Q1\n")
	checkpoint(t, ga, step33())
	sh(a, "push", "-q", "origin", "wp-3")

	r := resume(t, open(b))
	if !r.Found || r.Last.Step != "3.2" || r.Newer == nil || r.Newer.Step != "3.3" || r.Warning != "" {
		t.Fatalf("%+v", r)
	}
	if got := r.Short(); got != "3.2 done, next 3.3; remote has 3.3, pull first" {
		t.Errorf("status bar: %q", got)
	}
	sh(b, "pull", "-q", "--ff-only")
	if got := resume(t, open(b)).Short(); got != "3.3 done, next 3.4" {
		t.Errorf("after the pull: %q", got)
	}
}

// counting is the version control port that counts and records its fetches.
type counting struct {
	vcport.VersionControl
	fetched []string
}

func (c *counting) Fetch(remote, branch string) error {
	c.fetched = append(c.fetched, remote+" "+branch)
	return c.VersionControl.Fetch(remote, branch)
}

// R-9 (DEC-U60): Resume fetches the branch checked out, by name, and only when the caller asks (session start, after
// a checkpoint). Without fetch it compares with what the last fetch brought and makes no network call.
func TestFetchOnlyTheBranchAndOnlyWhenAsked(t *testing.T) {
	f, tree := repo(t)
	bare := origin(t, f)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	if err := f.Push("origin", "wp-3"); err != nil {
		t.Fatal(err)
	}
	if err := f.CheckoutNew("other-machine"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/qualities/Q1.md", "Q1\n")
	bare.Refs["wp-3"] = checkpoint(t, f, step33())
	bare.Refs["bench-results"] = bare.Refs["wp-3"]
	if err := f.Checkout("wp-3"); err != nil {
		t.Fatal(err)
	}
	g := &counting{VersionControl: f}
	r, err := Resume(g, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.fetched) != 0 || r.Newer != nil {
		t.Fatalf("without fetch: fetched %q, newer %+v", g.fetched, r.Newer)
	}
	if r, _ = Resume(g, true); !slices.Equal(g.fetched, []string{"origin wp-3"}) || r.Newer == nil {
		t.Fatalf("with fetch: fetched %q, newer %+v", g.fetched, r.Newer)
	}
	if _, ok := f.Refs()["refs/remotes/origin/bench-results"]; ok {
		t.Error("the fetch brought another branch")
	}
	if r, _ = Resume(g, false); len(g.fetched) != 1 || r.Short() != "3.2 done, next 3.3; remote has 3.3, pull first" {
		t.Errorf("the next refresh: fetched %q, %q", g.fetched, r.Short())
	}
}

// R-10: a branch that is not on the remote yet is no warning.
func TestBranchNotPushedYet(t *testing.T) {
	f, tree := repo(t)
	origin(t, f)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	checkpoint(t, f, step32())
	if r := resume(t, f); r.Warning != "" || r.Short() != "3.2 done, next 3.3" {
		t.Errorf("%q, warning %q", r.Short(), r.Warning)
	}
}
