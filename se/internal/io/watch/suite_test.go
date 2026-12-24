package watch

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"
	"time"

	sio "se/internal/io/port"
)

// disk is what the suite does to the tree: the real file system, or the fake's report of it.
type disk interface {
	sio.Watcher
	write(t *testing.T, p string)
	remove(t *testing.T, p string)
	rename(t *testing.T, from, to string)
	replace(t *testing.T) // deletes the root, and makes it again once the watcher let it go
}

// within is how long the suite waits for an event. The real watcher must report within half of Q21.d's second.
const within = 500 * time.Millisecond

// next gives the paths reported until want is among them, or fails after within. Lost events fail the test.
func next(t *testing.T, d disk, want string) []string {
	t.Helper()
	var got []string
	deadline := time.After(within)
	for {
		select {
		case c, ok := <-d.Changes():
			if !ok {
				t.Fatalf("the channel closed; got %v, want %s", got, want)
			}
			if c.Lost {
				t.Fatalf("events lost: %v", c.Err)
			}
			got = append(got, c.Path)
			if c.Path == want {
				return got
			}
		case <-deadline:
			t.Fatalf("no event for %s within %v; got %v", want, within, got)
		}
	}
}

func suite(t *testing.T, open func(t *testing.T) disk) {
	t.Run("D1 a write gives its path", func(t *testing.T) {
		d := open(t)
		d.write(t, "docs/a.md")
		next(t, d, "docs/a.md")
		d.write(t, "docs/a.md")
		next(t, d, "docs/a.md")
	})
	t.Run("D2 a new file in a new folder gives its path", func(t *testing.T) {
		d := open(t)
		d.write(t, "new/deep/b.md")
		next(t, d, "new/deep/b.md")
		d.write(t, "new/deep/c.md")
		next(t, d, "new/deep/c.md")
	})
	t.Run("D3 a remove and a rename give the paths", func(t *testing.T) {
		d := open(t)
		d.write(t, "docs/a.md")
		next(t, d, "docs/a.md")
		d.remove(t, "docs/a.md")
		next(t, d, "docs/a.md")
		d.write(t, "docs/b.md")
		next(t, d, "docs/b.md")
		d.rename(t, "docs/b.md", "docs/c.md")
		got := next(t, d, "docs/c.md")
		got = append(got, drain(d)...)
		if !contains(got, "docs/b.md") {
			t.Errorf("a rename gave %v; want the old path docs/b.md too", got)
		}
	})
	t.Run("D4 nothing under .git is reported", func(t *testing.T) {
		d := open(t)
		d.write(t, ".git/index")
		d.write(t, ".git/refs/heads/main")
		d.write(t, "docs/a.md")
		for _, p := range next(t, d, "docs/a.md") {
			if p == ".git" || filepath.Dir(p) == ".git" || len(p) > 5 && p[:5] == ".git/" {
				t.Errorf("reported %s", p)
			}
		}
	})
	t.Run("D6 a mark comes after each change that was made before it", func(t *testing.T) {
		d := open(t)
		for n := uint64(1); n <= 30; n++ {
			p := fmt.Sprintf("docs/f%d.md", n)
			d.write(t, p)
			if got := until(t, d, n); !slices.ContainsFunc(got, func(c sio.Change) bool { return c.Path == p }) {
				t.Fatalf("the changes before mark %d: %v; want %s", n, got, p)
			}
		}
	})
	t.Run("D7 a moved folder: its files are named, or the reader is told to rescan", func(t *testing.T) {
		d := open(t)
		d.write(t, "old/deep/a.md")
		until(t, d, 1)
		d.rename(t, "old", "new")
		if got := until(t, d, 2); !slices.ContainsFunc(got, func(c sio.Change) bool { return c.Lost || c.Path == "old/deep/a.md" }) {
			t.Errorf("a moved folder gave %v; want its old file or Lost", got)
		}
		d.write(t, "new/deep/a.md")
		if got := until(t, d, 3); !slices.ContainsFunc(got, func(c sio.Change) bool { return c.Path == "new/deep/a.md" }) {
			t.Errorf("a write in the moved folder gave %v; want new/deep/a.md", got)
		}
	})
	t.Run("D8 a root that was deleted and made again is another folder", func(t *testing.T) {
		d := open(t)
		d.write(t, "docs/a.md")
		until(t, d, 1)
		if !d.Here() {
			t.Error("the watched folder is not here, and nobody touched it")
		}
		d.replace(t)
		if d.Here() {
			t.Error("the new folder counts as the watched one")
		}
	})
	t.Run("D5 Close closes the channel", func(t *testing.T) {
		d := open(t)
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
		deadline := time.After(within)
		for {
			select {
			case _, ok := <-d.Changes():
				if !ok {
					return
				}
			case <-deadline:
				t.Fatal("the channel is open after Close")
			}
		}
	})
}

// until gives the changes up to the mark n, or fails after within.
func until(t *testing.T, d disk, n uint64) (got []sio.Change) {
	t.Helper()
	if err := d.Mark(n); err != nil {
		t.Fatalf("Mark: %v", err)
	}
	deadline := time.After(within)
	for {
		select {
		case c, ok := <-d.Changes():
			if !ok {
				t.Fatalf("the channel closed before the mark %d; got %v", n, got)
			}
			if c.Mark == n {
				return got
			}
			got = append(got, c)
		case <-deadline:
			t.Fatalf("no mark %d within %v; got %v", n, within, got)
		}
	}
}

// drain gives the events that are ready now, and those that come within a short time on the real watcher.
func drain(d disk) []string {
	var out []string
	for {
		select {
		case c, ok := <-d.Changes():
			if !ok {
				return out
			}
			out = append(out, c.Path)
		case <-time.After(50 * time.Millisecond):
			return out
		}
	}
}

func contains(ps []string, p string) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}

// fakeDisk drives the fake.
type fakeDisk struct{ *Fake }

func (f fakeDisk) write(_ *testing.T, p string)  { f.Write(p) }
func (f fakeDisk) remove(_ *testing.T, p string) { f.Remove(p) }
func (f fakeDisk) rename(_ *testing.T, from, to string) {
	if path.Ext(from) == "" { // a folder: the real watcher watches again
		f.Lose(nil)
		return
	}
	f.Rename(from, to)
}
func (f fakeDisk) replace(t *testing.T) {
	f.Replace(true)
	ends(t, f)
}

// ends waits until the channel of d closes.
func ends(t *testing.T, d disk) {
	t.Helper()
	for end := time.After(within); ; {
		select {
		case _, open := <-d.Changes():
			if !open {
				return
			}
		case <-end:
			t.Fatal("the watched folder went, and the channel is open: a reader hears nothing more and does not know it")
		}
	}
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) disk {
		f := NewFake()
		t.Cleanup(func() { _ = f.Close() })
		return fakeDisk{f}
	})
}

func TestFakeLose(t *testing.T) {
	f := NewFake()
	defer f.Close()
	f.Lose(os.ErrClosed)
	select {
	case c := <-f.Changes():
		if !c.Lost || c.Err == nil {
			t.Errorf("Lose gave %+v; want Lost with its error", c)
		}
	default:
		t.Error("Lose gave no change")
	}
}

// realDisk drives the real watcher on a temp folder.
type realDisk struct {
	*Real
	root string
}

func (r realDisk) abs(p string) string { return filepath.Join(r.root, filepath.FromSlash(p)) }

func (r realDisk) write(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(r.abs(p)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r.abs(p), []byte(p+time.Now().String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (r realDisk) remove(t *testing.T, p string) {
	t.Helper()
	if err := os.Remove(r.abs(p)); err != nil {
		t.Fatal(err)
	}
}

func (r realDisk) rename(t *testing.T, from, to string) {
	t.Helper()
	if err := os.Rename(r.abs(from), r.abs(to)); err != nil {
		t.Fatal(err)
	}
}

func (r realDisk) replace(t *testing.T) {
	t.Helper()
	if err := os.RemoveAll(r.root); err != nil {
		t.Fatal(err)
	}
	ends(t, r)
	_ = r.Close() // Windows keeps the path of a folder that a program holds
	r.write(t, "docs/a.md")
}

// A folder that moved is no more at its path, and the one that comes there is another, also when no event told it.
func TestRealMovedRoot(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	above := filepath.Join(t.TempDir(), "above")
	d := openAt(t, filepath.Join(above, "w"), "docs").(realDisk)
	if err := os.Rename(d.root, d.root+"2"); err != nil {
		t.Fatal(err)
	}
	d.write(t, "docs/a.md")
	if d.Here() {
		t.Error("the folder at the path counts as the one that moved")
	}
	e := openAt(t, d.root, "docs").(realDisk)
	if err := os.Rename(above, above+"2"); err != nil { // Windows lets nobody move a folder with a watched one in it
		if _, there := os.Stat(d.root); there != nil {
			t.Fatal(err)
		}
		return
	}
	e.write(t, "docs/a.md")
	if err := e.Mark(1); err == nil {
		t.Error("a mark in the watch of a folder that moved gave no error: its reader takes the index for fresh")
	}
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	suite(t, func(t *testing.T) disk { return openAt(t, t.TempDir(), "docs", ".git/refs/heads") })
}

// The .git of a linked worktree and of a submodule is a file: the folders after it are watched too.
func TestRealGitFile(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: ../main/.git/worktrees/w\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := openAt(t, root, "docs/deep", ".se")
	d.write(t, "docs/deep/a.md")
	next(t, d, "docs/deep/a.md")
	d.write(t, "docs/deep/b.md")
	if got := until(t, d, 1); slices.ContainsFunc(got, func(c sio.Change) bool { return c.Lost }) {
		t.Errorf("the changes before a mark: %v; want none lost, for each Lost reads the whole tree again", got)
	}
}

// The watched folder has no .git and no .se, and it goes: a mark after that gives an error or nothing, and no panic.
func TestRealMarkAfterTheRootWent(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	root := filepath.Join(t.TempDir(), "w")
	d := openAt(t, root, ".")
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	for open, end := true, time.After(within); open; {
		select {
		case _, open = <-d.Changes():
		case <-end: // this system's watcher stays open
			open = false
		}
	}
	_ = d.Mark(1)
}

// openAt watches the folder root once it has dirs.
func openAt(t *testing.T, root string, dirs ...string) disk {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Open(root)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return realDisk{r, root}
}

// TestOpenMissing: a root that is not a folder is refused.
func TestOpenMissing(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	if _, err := Open(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("Open of a missing folder: no error")
	}
}
