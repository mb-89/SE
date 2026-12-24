package vcs

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/watch"
)

// followed gives a repository with a commit, a Real of it with a memory whose looks a watcher follows, and what the reader of the
// watcher gets.
func followed(t *testing.T) (r *Real, dir string, got func() []string) {
	t.Helper()
	first, dir := indexRepo(t)
	r = real(t, &Real{Dir: dir, Env: first.Env, Local: []string{".se/log"}, Memory: files.NewMemory()})
	src, err := watch.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	w := r.Follow(src)
	t.Cleanup(func() { _ = w.Close() })
	return r, dir, func() []string {
		if err := w.Mark(7); err != nil {
			t.Fatal(err)
		}
		var out []string
		for {
			select {
			case c := <-w.Changes():
				if c.Mark == 7 {
					return out
				}
				if c.Mark > 0 {
					t.Errorf("the reader got the mark %d of the looks", c.Mark)
				}
				out = append(out, c.Path)
			case <-time.After(5 * time.Second):
				t.Fatal("no mark in 5 s")
			}
		}
	}
}

// Q21: while nothing changed, the parts of a process use one look at the tree; an edit just before a look is always in it.
func TestALookCountsUntilSomethingChanges(t *testing.T) {
	r, dir, got := followed(t)
	other := real(t, &Real{Dir: dir, Env: r.Env, Local: r.Local, Memory: r.Memory})
	look := func(p *Real) []string {
		t.Helper()
		ps, err := p.Changed("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		return ps
	}
	look(r)
	n := counted(t)
	for range 3 {
		look(r)
		look(other)
	}
	if ls := n(); len(ls) > 0 {
		t.Errorf("%d starts of git, and nothing changed:\n%s", len(ls), strings.Join(ls, "\n"))
	}
	if err := os.MkdirAll(filepath.Join(dir, ".se"), 0o700); err != nil {
		t.Fatal(err)
	}
	look(r)
	n()
	if err := os.WriteFile(filepath.Join(dir, ".se", "log"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if look(r); len(n()) > 0 {
		t.Error("a local file of SE, which no look sees, made git look again")
	}
	door := files.Real{Root: dir, Rules: filerules.Rules{Owners: filerules.Owners{filerules.Root: "x"}}}
	if err := door.Write(".se/log", []byte("y"), "x"); err != nil { // through a temp file beside it
		t.Fatal(err)
	}
	if look(r); len(n()) > 0 {
		t.Error("the temp file of a write of SE made git look again")
	}
	for i := range 30 {
		name := fmt.Sprint("new", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if ps := look([]*Real{r, other}[i%2]); !slices.Contains(ps, name) {
			t.Fatalf("%v lacks %s, which was written just before", ps, name)
		}
	}
	if ps := got(); !slices.Contains(ps, "new29") {
		t.Errorf("the reader of the watcher got %v", ps)
	}
	if f := r.facts(); f.last == nil {
		t.Fatal("no look was kept")
	} else {
		for _, s := range f.last {
			s.at = s.at.Add(-lookLife)
		}
	}
	n()
	if look(r); len(n()) != 1 {
		t.Error("a look that is older than its life was used again")
	}
}

// The look of the parts says what a new git says, whatever was done to the tree, the index and the history.
func TestALookIsWhatGitSaysNow(t *testing.T) {
	r, dir, _ := followed(t)
	at := func(p string) string { return filepath.Join(dir, p) }
	saved, steps, n := 0, 0, counted(t)
	for seed := range uint64(4) {
		rnd := rand.New(rand.NewPCG(seed, 3))
		pick := func() string { return fmt.Sprintf("d%d/f%d", rnd.IntN(3), rnd.IntN(4)) }
		for range 60 {
			p, did := pick(), ""
			switch rnd.IntN(15) {
			case 0, 1, 2:
				did = "write " + p
				_ = os.MkdirAll(filepath.Dir(at(p)), 0o700)
				_ = os.WriteFile(at(p), []byte(fmt.Sprint(rnd.IntN(3))), 0o600)
			case 3:
				did = "remove " + p
				_ = os.Remove(at(p))
			case 4:
				q := pick()
				did = "rename " + p + " " + q
				_ = os.Rename(at(p), at(q))
			case 5:
				did = "ignore"
				_ = os.WriteFile(at(".gitignore"), []byte(fmt.Sprintf("f%d\n", rnd.IntN(4))), 0o600)
			case 6:
				did = "add"
				gitOut(t, dir, "add", "-A")
			case 7:
				did = "commit"
				gitOut(t, dir, "add", "-A")
				gitOut(t, dir, "commit", "--allow-empty", "-qm", "x")
			case 8:
				did = "empty commit"
				gitOut(t, dir, "commit", "--allow-empty", "-qm", "x")
			case 9:
				did = "soft reset" // HEAD alone changes
				if strings.TrimSpace(gitOut(t, dir, "rev-list", "--count", "HEAD")) != "1" {
					gitOut(t, dir, "reset", "-q", "--soft", "HEAD~1")
				}
			case 10:
				a, b := fmt.Sprintf("d%d", rnd.IntN(3)), fmt.Sprintf("d%d", rnd.IntN(3))
				did = "rename folder " + a + " " + b
				_ = os.Rename(at(a), at(b))
			case 11:
				did = "remove folder"
				_ = os.RemoveAll(at(filepath.Dir(p)))
			case 12:
				did = "nothing"
			case 13:
				did = "add ignored " + p // the index alone changes
				if _, err := os.Stat(at(p)); err == nil {
					gitOut(t, dir, "add", "-f", p)
				}
			case 14:
				did = "take out of the index " + p
				gitOut(t, dir, "rm", "-q", "--cached", "--ignore-unmatch", "-f", p)
			}
			steps++
			n()
			has, err := r.Changed("HEAD")
			if err != nil {
				t.Fatal(did, err)
			}
			if len(n()) == 0 {
				saved++
			}
			if want, err := real(t, &Real{Dir: dir, Env: r.Env, Local: r.Local}).Changed("HEAD"); err != nil || !slices.Equal(has, want) {
				t.Fatalf("seed %d, after %s: %v; git says %v %v", seed, did, has, want, err)
			}
		}
	}
	if saved == 0 {
		t.Errorf("no look was used again in %d steps", steps)
	}
}

// A watcher that lost events, or that ended, holds no look.
func TestALookEndsWithItsWatcher(t *testing.T) {
	r, dir, _ := followed(t)
	f := watch.NewFake()
	w := r.Follow(f)
	look := func() []string { ps, _ := r.Changed("HEAD"); return ps }
	look()
	if err := os.WriteFile(filepath.Join(dir, "a-new-one"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(look(), "a-new-one") {
		t.Fatal("the fake watcher told nothing, and the look saw the file: this test proves nothing")
	}
	f.Lose(os.ErrClosed)
	if !slices.Contains(look(), "a-new-one") {
		t.Error("a look from before the watcher lost events")
	}
	if err := os.Remove(filepath.Join(dir, "a-new-one")); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	if slices.Contains(look(), "a-new-one") {
		t.Error("a look from before the end of the watcher")
	}
}
