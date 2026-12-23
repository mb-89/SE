package release

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

func fakeFolder() *files.Fake {
	return files.NewFake(files.Rules{Owners: files.Owners{files.Root: Owner}})
}

func content(t *testing.T, f sio.Files) string {
	t.Helper()
	fs, err := Tree(f, ".")
	if err != nil {
		t.Fatal(err)
	}
	delete(fs, ListFile)
	return listed(fs)
}

// F15.f: a folder gets the release. A file that the new pages do not have goes, an older version stays, and so does a file
// that no release brought.
func TestAFolderGetsTheRelease(t *testing.T) {
	at := fakeFolder()
	for p, b := range map[string]string{"v0.1.0/index.html": "1", "mine.txt": "mine"} {
		_ = at.Seed(p, []byte(b))
	}
	f, err := OpenFolder("../down", at)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Put(DevPages, Files{"old/x.html": []byte("x")}); err != nil { // of the release before
		t.Fatal(err)
	}
	if there, err := f.Has("v0.2.0"); there || err != nil {
		t.Fatalf("before the release: %v %v", there, err)
	}
	for range 2 {
		if err := Publish(f, sample("v0.2.0")); err != nil {
			t.Fatal(err)
		}
		if got := content(t, at); got != strings.Replace(whole, " v0.2.0/a", " mine.txt=mine v0.1.0/index.html=1 v0.2.0/a", 1) {
			t.Errorf("the folder has %s", got)
		}
	}
	if there, err := f.Has("v0.2.0"); !there || err != nil {
		t.Errorf("after the release: %v %v", there, err)
	}
}

// far is a Git remote at url with the files of its branch pages, "" for no such branch; it gives the machine too.
func far(t *testing.T, url string, pages ...string) (*vcs.Fake, *vcs.Bare) {
	t.Helper()
	tree := fakeFolder()
	g := vcs.NewFake(tree)
	bare := g.InitBare(url)
	if err := errors.Join(g.Init("pages"), g.AddRemote("origin", url)); err != nil {
		t.Fatal(err)
	}
	for _, p := range pages {
		_ = tree.Seed(p, []byte("old"))
		if _, err := g.Commit("pages: "+p, nil, []string{p}); err != nil {
			t.Fatal(err)
		}
		if err := g.Push("origin", "pages"); err != nil {
			t.Fatal(err)
		}
	}
	return g, bare
}

// reads gives what the branch pages of the remote holds, as a new clone of it has it.
func reads(t *testing.T, g *vcs.Fake, url string) string {
	t.Helper()
	tree := fakeFolder()
	c := g.Beside(tree)
	b, err := OpenBranch("x", url, "pages", tree, c)
	if err != nil {
		t.Fatal(err)
	}
	tree.Delete(marker)
	return content(t, b.At)
}

// F15.f: a branch of a remote gets the release as one commit, and what it holds beside it stays. A branch that the remote
// lacks is made. The same release again makes no commit.
func TestABranchGetsTheRelease(t *testing.T) {
	const url = "/far.git"
	for _, old := range [][]string{nil, {"v0.1.0/index.html", "a.html"}} {
		g, bare := far(t, url, old...)
		was := bare.Refs["pages"]
		tip := ""
		for n := range 2 {
			tree := fakeFolder()
			b, err := OpenBranch("origin#pages", url, "pages", tree, g.Beside(tree))
			if err != nil {
				t.Fatal(err)
			}
			if there, err := b.Has("v0.2.0"); there != (n == 1) || err != nil {
				t.Errorf("round %d: has %v %v", n, there, err)
			}
			if bare.Refs["pages"] != map[int]string{0: was, 1: tip}[n] {
				t.Fatal("a place that is opened changes nothing on the remote")
			}
			if err := Publish(b, sample("v0.2.0")); err != nil {
				t.Fatal(err)
			}
			if n == 1 && bare.Refs["pages"] != tip {
				t.Error("the same release makes a new commit")
			}
			tip = bare.Refs["pages"]
		}
		want := whole
		if old != nil {
			want = strings.Replace(whole, " v0.2.0/a", " v0.1.0/index.html=old v0.2.0/a", 1)
			want = "a.html=old " + want
		}
		if got := reads(t, g, url); got != want {
			t.Errorf("the branch has\n %s\nwant\n %s", got, want)
		}
	}
}

// moving is a remote whose branch another person pushes to before each of the first n pushes.
type moving struct {
	*vcs.Fake
	n     int
	other func()
}

func (m *moving) Push(remote, ref string) error {
	if m.n > 0 {
		m.n--
		m.other()
	}
	return m.Fake.Push(remote, ref)
}

// F15.f: a branch that moved meanwhile gets the release on top of what came, never by force; after three times SE says so. A
// push that the remote refuses is told in its own words.
func TestABranchThatMovedGetsTheRelease(t *testing.T) {
	const url = "/far.git"
	for moves, want := range map[int]string{1: "", 2: "", 9: "moved 3 times"} {
		g, _ := far(t, url, "a.html")
		i := 0
		other := func() {
			i++
			p := "other" + strings.Repeat("x", i) + ".html"
			tree := g.Tree
			_ = tree.Seed(p, []byte("other"))
			_ = g.Fetch("origin", "pages")
			id, _ := g.Tip("refs/remotes/origin/pages")
			if err := g.Checkout(id); err != nil {
				t.Fatal(err)
			}
			_ = tree.Seed(p, []byte("other"))
			id, err := g.Commit("other", nil, []string{p})
			if err != nil {
				t.Fatal(err)
			}
			if err := g.Push("origin", id+":refs/heads/pages"); err != nil {
				t.Fatal(err)
			}
		}
		tree := fakeFolder()
		b, err := OpenBranch("origin#pages", url, "pages", tree, &moving{g.Beside(tree), moves, other})
		if err != nil {
			t.Fatal(err)
		}
		err = Publish(b, sample("v0.2.0"))
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Fatalf("%d moves: %v; want %q", moves, err, want)
		}
		if got := reads(t, g, url); strings.Count(got, "=other") != min(moves, 3) || strings.Contains(got, "v0.2.0/") != (want == "") {
			t.Errorf("%d moves: the branch has %s", moves, got)
		}
	}
	g, bare := far(t, url)
	tree := fakeFolder()
	b, err := OpenBranch("origin#pages", url, "pages", tree, g.Beside(tree))
	if err != nil {
		t.Fatal(err)
	}
	bare.Refuse("the branch is protected")
	if err := Publish(b, sample("v0.2.0")); err == nil || !strings.Contains(err.Error(), "the notes: remote: the branch is protected") {
		t.Errorf("a refused push: %v", err)
	}
	if _, err := OpenBranch("origin#pages", "/nowhere.git", "pages", fakeFolder(), g.Beside(fakeFolder())); err == nil {
		t.Error("a remote that is not there is opened")
	}
}

// SE_REAL=1 (F15.f): both places on the disk, with a real Git remote.
func TestRealPlaces(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	top := t.TempDir()
	port := func(dir string) sio.Files {
		return files.Real{Root: dir, Rules: files.Rules{Owners: files.Owners{files.Root: Owner}}, Clock: clock.Real{}}
	}
	folder, err := OpenFolder("down", port(filepath.Join(top, "down")))
	if err != nil {
		t.Fatal(err)
	}
	url := filepath.Join(top, "far.git")
	if out, err := exec.Command("git", "init", "-q", "--bare", url).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	env := []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}
	open := func(name string) *OnBranch {
		dir := filepath.Join(top, name)
		g := &vcs.Real{Dir: dir, Env: env}
		t.Cleanup(func() { _ = g.Close() })
		b, err := OpenBranch("origin#pages", url, "pages", port(dir), g)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for i, v := range []string{"v0.1.0", "v0.2.0", "v0.2.0"} {
		b := open("work" + strings.Repeat("x", i))
		for _, p := range []Target{folder, b} {
			if there, err := p.Has(v); there != (i == 2) || err != nil {
				t.Errorf("%s before %s: has %v %v", p.Name(), v, there, err)
			}
			if err := Publish(p, sample(v)); err != nil {
				t.Fatalf("%s to %s: %v", v, p.Name(), err)
			}
		}
	}
	last := open("last")
	if err := last.At.Remove(marker, Owner); err != nil {
		t.Fatal(err)
	}
	got, err := Tree(last.At, ".")
	if err != nil {
		t.Fatal(err)
	}
	for p := range got {
		if strings.HasPrefix(p, ".git/") || p == ListFile {
			delete(got, p)
		}
	}
	if d := content(t, folder.At); d != listed(got) || !strings.Contains(d, "artifacts/v0.1.0/se.zip=zip v0.1.0") || !strings.Contains(d, "v0.2.0/a/b.html=b") {
		t.Errorf("the folder has\n %s\nthe branch has\n %s", d, listed(got))
	}
	if log, err := last.Git.Log("HEAD"); err != nil || len(log) != 2 {
		t.Errorf("%d commits (%v); want one for each version", len(log), err)
	}
}
