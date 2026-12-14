package files

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"crypto/sha256"
	"encoding/hex"
	sio "se/internal/io"
	"se/internal/io/clock"
	"time"
)

// The contract suite of C36: one set of cases, run against the fake always and against the real module when
// SE_REAL=1 (C9). make returns a new empty module and the rules it was built with; link makes the absolute path
// link a symbolic link to the absolute path target, as the world does.
func suite(t *testing.T, make func(t *testing.T) (sio.Files, Rules), link func(t *testing.T, f sio.Files, link, target string)) {
	t.Run("write then read", func(t *testing.T) {
		f, _ := make(t)
		if err := f.Write(".se/findings.json", []byte(`[]`), "E6 Checks"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read(".se/findings.json"); err != nil || string(b) != "[]" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("read of a missing file is not found", func(t *testing.T) {
		f, _ := make(t)
		if _, err := f.Read("se.toml"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("list", func(t *testing.T) {
		f, _ := make(t)
		for _, p := range []string{".se/sessions/b.toml", ".se/sessions/4f2a.toml"} {
			if err := f.Write(p, nil, "E2 Session and state"); err != nil {
				t.Fatal(err)
			}
		}
		if l, err := f.List(".se/sessions/"); err != nil || len(l) != 2 || l[0] != "4f2a.toml" {
			t.Fatalf("%v %v", l, err)
		}
		if _, err := f.List("nope"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("list of a missing folder: %v", err)
		}
	})
	t.Run("append: one line per append, never a rewrite (C36 use 4)", func(t *testing.T) {
		f, _ := make(t)
		for _, l := range []string{"# format: op-log/1", "2026-12-08T19:27:20Z\tcli\tse push dev\tok"} {
			if err := f.Append(".se/op.log", l, "E9 Learning"); err != nil {
				t.Fatal(err)
			}
		}
		want := "# format: op-log/1\n2026-12-08T19:27:20Z\tcli\tse push dev\tok\n"
		if b, err := f.Read(".se/op.log"); err != nil || string(b) != want {
			t.Fatalf("%q %v", b, err)
		}
		// An append keeps what is there, even what another writer put there since.
		if err := f.Write(".se/op.log", []byte("first\n"), "E9 Learning"); err != nil {
			t.Fatal(err)
		}
		if err := f.Append(".se/op.log", "second", "E9 Learning"); err != nil {
			t.Fatal(err)
		}
		if b, _ := f.Read(".se/op.log"); string(b) != "first\nsecond\n" {
			t.Fatalf("%q", b)
		}
		if err := f.Append(".se/op.log", "x", "E2 Session and state"); err == nil || err.Error() != ".se/op.log is owned by E9 Learning" {
			t.Fatalf("append by another element: %v", err)
		}
		if err := f.Append(".se/op.log", "two\nlines", "E9 Learning"); err == nil {
			t.Fatal("an append of two lines passed")
		}
		if b, _ := f.Read(".se/op.log"); string(b) != "first\nsecond\n" {
			t.Fatalf("a refused append changed the file: %q", b)
		}
	})
	t.Run("write to a path another element owns is refused with the owner", func(t *testing.T) {
		f, _ := make(t)
		err := f.Write(".se/findings.json", []byte(`x`), "E2 Session and state")
		if err == nil || err.Error() != ".se/findings.json is owned by E6 Checks" {
			t.Fatalf("got %v", err)
		}
		if _, err := f.Read(".se/findings.json"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("the refused write left a file: %v", err)
		}
	})
	t.Run("write to a path no element owns is refused", func(t *testing.T) {
		f, _ := make(t)
		err := f.Write("main.go", nil, "E6 Checks")
		if err == nil || err.Error() != "main.go is owned by no element" {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("path outside the three areas is refused", func(t *testing.T) {
		f, r := make(t)
		// an absolute path that leaves the repository through ".." is outside too (RQ.json Q16.v)
		for _, p := range []string{"../x", "/etc/passwd", r.Repo + "/../outside.txt"} {
			var r *sio.Refused
			if _, err := f.Read(p); !errors.As(err, &r) {
				t.Errorf("read %s: %v", p, err)
			}
			if err := f.Write(p, nil, Installer); !errors.As(err, &r) {
				t.Errorf("write %s: %v", p, err)
			}
		}
	})
	t.Run("installation is read-only but for the installer", func(t *testing.T) {
		f, r := make(t)
		p := r.Install + "/skills/a.md"
		if err := f.Write(p, []byte("a"), "E3 Guidance"); err == nil {
			t.Fatal("write by E3 into the installation was not refused")
		}
		if err := f.Write(p, []byte("a"), Installer); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read(p); err != nil || string(b) != "a" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("the home folder: only the installer writes the harness files there (C23)", func(t *testing.T) {
		f, r := make(t)
		p := r.Home + "/.claude/settings.json"
		if err := f.Write(p, []byte("{}"), "E2 Session and state"); err == nil {
			t.Fatal("write by E2 into the home folder was not refused")
		}
		if err := f.Write(p, []byte("{}"), Installer); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read(p); err != nil || string(b) != "{}" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("remove: the file is gone; a missing file is no error; the same owners", func(t *testing.T) {
		f, r := make(t)
		p := r.Install + "/hooks/pre.sh"
		if err := f.Write(p, []byte("x"), Installer); err != nil {
			t.Fatal(err)
		}
		if err := f.Remove(p, "E2 Session and state"); err == nil {
			t.Fatal("remove by E2 in the installation was not refused")
		}
		if err := f.Remove(p, Installer); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Read(p); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("read after remove: %v", err)
		}
		if err := f.Remove(p, Installer); err != nil {
			t.Fatalf("remove of a missing file: %v", err)
		}
	})
	t.Run("a folder of the repository: its own paths, the same rules", func(t *testing.T) {
		f, _ := make(t)
		in, err := f.In("demo")
		if err != nil {
			t.Fatal(err)
		}
		if err := in.Write("se.toml", []byte("s"), "E2 Session and state"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("demo/se.toml"); err != nil || string(b) != "s" {
			t.Fatalf("%q %v", b, err)
		}
		if l, err := in.List("."); err != nil || len(l) != 1 || l[0] != "se.toml" {
			t.Fatalf("%v %v", l, err)
		}
		if err := in.Write("main.go", nil, "E6 Checks"); err == nil {
			t.Fatal("a write no element owns passed")
		}
		for _, dir := range []string{"..", ".", "/etc"} {
			if _, err := f.In(dir); err == nil {
				t.Errorf("In(%q) passed", dir)
			}
		}
	})
	t.Run("an absolute path in the repository is a path of the repository", func(t *testing.T) {
		f, r := make(t)
		if err := f.Write(r.Repo+"/se.toml", []byte("s"), "E2 Session and state"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("se.toml"); err != nil || string(b) != "s" {
			t.Fatalf("%q %v", b, err)
		}
		if err := f.Write(r.Repo+"/main.go", nil, "E6 Checks"); err == nil || err.Error() != "main.go is owned by no element" {
			t.Fatalf("owner check: %v", err)
		}
		for p, want := range map[string]string{r.Repo + "/docs/a.md": "docs/a.md", "a/../se.toml": "se.toml", r.Repo: "."} {
			if got, err := f.Rel(p); err != nil || got != want {
				t.Errorf("Rel(%q) = %q %v", p, got, err)
			}
		}
		for _, p := range []string{"/etc/passwd", "../x", r.Temp + "/x", r.Repo + "x/a.md"} {
			if _, err := f.Rel(p); err == nil || err.Error() != p+" is outside the repository" {
				t.Errorf("Rel(%q): %v", p, err)
			}
		}
	})
	t.Run("symbolic links: the real paths are compared (finding 4 of the wave 3 review)", func(t *testing.T) {
		f, r := make(t)
		if err := f.Write("se.toml", []byte("s"), "E2 Session and state"); err != nil {
			t.Fatal(err)
		}
		// The event's folder names the repository through a link (macOS /tmp and /var, a linked home folder).
		via := path.Dir(r.Repo) + "/via"
		link(t, f, via, r.Repo)
		for p, want := range map[string]string{via + "/notes/new.md": "notes/new.md", via: ".", via + "/se.toml": "se.toml"} {
			if got, err := f.Rel(p); err != nil || got != want {
				t.Errorf("Rel(%q) = %q %v", p, got, err)
			}
		}
		if err := f.Write(via+"/docs/decisions/0001-a.md", []byte("d"), "E3 Guidance"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("docs/decisions/0001-a.md"); err != nil || string(b) != "d" {
			t.Fatalf("%q %v", b, err)
		}
		// A link in the repository to a folder outside it leads outside.
		link(t, f, r.Repo+"/out", path.Dir(r.Repo)+"/elsewhere")
		if _, err := f.Rel(r.Repo + "/out/a.md"); err == nil || err.Error() != r.Repo+"/out/a.md is outside the repository" {
			t.Errorf("Rel through a link to outside: %v", err)
		}
	})
	t.Run("head: a new file gets its first line once, before every appended line (finding 17)", func(t *testing.T) {
		f, _ := make(t)
		const n = 30
		var wg sync.WaitGroup
		var errs [n]error
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				first, err := f.Head(".se/op.log", "# format: op-log/1", "E9 Learning")
				if err == nil && first != "# format: op-log/1" {
					err = fmt.Errorf("first line %q", first)
				}
				errs[i] = errors.Join(err, f.Append(".se/op.log", fmt.Sprint(i), "E9 Learning"))
			}()
		}
		wg.Wait()
		if err := errors.Join(errs[:]...); err != nil {
			t.Fatal(err)
		}
		b, _ := f.Read(".se/op.log")
		if ls := strings.Split(string(b), "\n"); len(ls) != n+2 || ls[0] != "# format: op-log/1" || strings.Count(string(b), "# format") != 1 {
			t.Fatalf("%q", b)
		}
		if first, err := f.Head(".se/op.log", "other", "E9 Learning"); err != nil || first != "# format: op-log/1" {
			t.Fatalf("an existing file: %q %v", first, err)
		}
		if _, err := f.Head(".se/op.log", "x", "E2 Session and state"); err == nil {
			t.Fatal("head by another element passed")
		}
	})
	t.Run("update: updates at the same time lose no change", func(t *testing.T) {
		f, _ := make(t)
		const n = 30
		var wg sync.WaitGroup
		var errs [n]error
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = f.Update(".se/findings.json", "E6 Checks", func(old []byte) ([]byte, error) {
					return fmt.Appendf(old, "%d\n", i), nil
				})
			}()
		}
		wg.Wait()
		if err := errors.Join(errs[:]...); err != nil {
			t.Fatal(err)
		}
		if b, _ := f.Read(".se/findings.json"); strings.Count(string(b), "\n") != n {
			t.Fatalf("%d of %d changes kept: %q", strings.Count(string(b), "\n"), n, b)
		}
		if err := f.Update(".se/findings.json", "E2 Session and state", func([]byte) ([]byte, error) { return nil, nil }); err == nil ||
			err.Error() != ".se/findings.json is owned by E6 Checks" {
			t.Fatalf("update by another element: %v", err)
		}
		stop := errors.New("stop")
		if err := f.Update(".se/findings.json", "E6 Checks", func([]byte) ([]byte, error) { return []byte("x"), stop }); err != stop {
			t.Fatalf("a failed change: %v", err)
		}
		if err := f.Update(".se/findings.json", "E6 Checks", func([]byte) ([]byte, error) { return nil, nil }); err != nil {
			t.Fatal(err)
		}
		if b, _ := f.Read(".se/findings.json"); strings.Count(string(b), "\n") != n {
			t.Fatalf("a change that failed or gave nil wrote: %q", b)
		}
		// Finding 14 of the wave 4 review (C43: a refusal changes nothing): an update that writes nothing makes no
		// folder.
		if err := f.Update("docs/raid.md", "E9 Learning", func([]byte) ([]byte, error) { return nil, stop }); err != stop {
			t.Fatalf("a refused change: %v", err)
		}
		if l, err := f.List("docs"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("a refused change made the folder docs: %v %v", l, err)
		}
	})
	t.Run("within: the temp folder and the named folders, as real paths (CR-7 G3)", func(t *testing.T) {
		f, r := make(t)
		home := path.Dir(r.Repo) + "/home"
		for p, want := range map[string]bool{r.Temp + "/x/y": true, r.Temp: true, home + "/.claude/plans/p.md": true,
			home + "/.claudex/a": false, r.Repo + "/a.md": false, "/etc/passwd": false, "a.md": false, r.Temp + "x": false,
			// a path that leaves a folder through ".." is not in it (C36 use 8: the real path; RQ.json Q16.v)
			r.Temp + "/../outside.txt": false, home + "/.claude/../outside.txt": false} {
			if got := f.Within(p, []string{home + "/.claude", ""}); got != want {
				t.Errorf("Within(%q) = %v", p, got)
			}
		}
		via := path.Dir(r.Repo) + "/tmplink"
		link(t, f, via, r.Temp)
		if !f.Within(via+"/x", nil) {
			t.Errorf("Within through a link to the temp folder: false")
		}
	})
	t.Run("remove: an empty folder goes; a folder with a file stays (PG1.1 vault, AT1.5)", func(t *testing.T) {
		f, r := make(t)
		dir := r.Temp + "/vault"
		if err := f.Write(dir+"/a/b.md", []byte("x"), "pages"); err != nil {
			t.Fatal(err)
		}
		if err := f.Remove(dir+"/a", "pages"); err == nil {
			t.Fatal("a folder with a file in it was removed")
		}
		for _, p := range []string{dir + "/a/b.md", dir + "/a", dir} {
			if err := f.Remove(p, "pages"); err != nil {
				t.Fatalf("remove %s: %v", p, err)
			}
		}
		if _, err := f.List(r.Temp); !errors.Is(err, sio.ErrNotFound) {
			if names, _ := f.List(r.Temp); len(names) != 0 {
				t.Fatalf("left in the temp folder: %v", names)
			}
		}
	})
	t.Run("temp folder is open to every element", func(t *testing.T) {
		f, r := make(t)
		if err := f.Write(r.Temp+"/x", []byte("t"), "E7 Test selection"); err != nil {
			t.Fatal(err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) (sio.Files, Rules) {
		r := Rules{Owners: Default(), Install: "/opt/se", Temp: "/tmp/se", Repo: "/w/repo", Home: "/home/p"}
		return NewFake(r), r
	}, func(t *testing.T, f sio.Files, link, target string) { f.(*Fake).Link(link, target) })
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) (sio.Files, Rules) {
		d := t.TempDir()
		root := filepath.Join(d, "repo")
		r := Rules{Owners: Default(), Install: filepath.ToSlash(filepath.Join(d, "install")), Temp: filepath.ToSlash(filepath.Join(d, "tmp")),
			Repo: filepath.ToSlash(root), Home: filepath.ToSlash(filepath.Join(d, "home"))}
		return Real{Root: root, Rules: r}, r
	}, func(t *testing.T, _ sio.Files, link, target string) {
		if err := os.Symlink(filepath.FromSlash(target), filepath.FromSlash(link)); err != nil {
			t.Skip("no symbolic links here: " + err.Error())
		}
	})
}

// A private module makes folders that only the user opens and files that only the user reads (the hub's runtime
// folder, AT1.5).
func TestRealPrivateModes(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if !ModesHold {
		t.Skip("file modes do not guard files on this system")
	}
	dir := filepath.Join(t.TempDir(), "run")
	f := Private(dir, map[string]string{"a.json": "hub", "b": "hub"})
	if err := f.Write("a.json", []byte("{}"), "hub"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Head("b", "one", "hub"); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]os.FileMode{"": 0o700, "a.json": 0o600, "b": 0o600} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || st.Mode().Perm() != want {
			t.Errorf("%q: %v, %v; want mode %o", name, st.Mode().Perm(), err, want)
		}
	}
	if err := f.Write("c", []byte("x"), "hub"); err == nil {
		t.Error("a file nobody owns was written")
	}
}

// The fake has folders too: a write where a folder is fails, as on the disk.
func TestFakeFolder(t *testing.T) {
	f := NewFake(Rules{Owners: Default()})
	_ = f.Mkdir(".se/op.log")
	if err := f.Write(".se/op.log", []byte("x"), "E9 Learning"); err == nil {
		t.Fatal("write onto a folder passed")
	}
}

// Finding 3 of the wave 2 review: a write replaces the file whole, so a reader at the same time sees the old or the
// new bytes, never a part.
func TestRealWriteIsWhole(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	f := Real{Root: t.TempDir(), Rules: Rules{Owners: Default()}}
	a, b := []byte(strings.Repeat("a", 1<<16)), []byte(strings.Repeat("b", 1<<17))
	if err := f.Write(".se/findings.json", a, "E6 Checks"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error)
	go func() {
		for i := range 200 {
			if err := f.Write(".se/findings.json", [][]byte{a, b}[i%2], "E6 Checks"); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for range 200 {
		if got, err := f.Read(".se/findings.json"); err != nil || string(got) != string(a) && string(got) != string(b) {
			t.Fatalf("read %d bytes (%v)", len(got), err)
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if l, _ := f.List(".se"); len(l) != 1 {
		t.Fatalf("left %v", l)
	}
}

// Finding 19 of the wave 3 review (C40, C36): the lock waits and ages by the module's clock, so a test never waits;
// a stale lock is taken over, and its old holder's unlock leaves the new holder's lock alone.
func TestRealLockByTheClock(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	root := t.TempDir()
	full := filepath.Join(root, "f")
	a := Real{Root: root, Rules: Rules{Owners: Default()}}
	unlockA, err := a.lock(full)
	if err != nil {
		t.Fatal(err)
	}
	defer unlockA()
	l := lockFile(t, full)
	st, err := os.Stat(l)
	if err != nil {
		t.Fatal(err)
	}
	// a clock an hour before the lock was taken: never stale, so the wait ends after 30 s of the clock
	c := clock.NewFake(st.ModTime().Add(-time.Hour))
	b := Real{Root: root, Rules: Rules{Owners: Default()}, Clock: c}
	if _, err := b.lock(full); err == nil || !strings.Contains(err.Error(), "locked for 30s") {
		t.Fatalf("a held lock: %v", err)
	}
	// at the lock's time the lock gets stale after 10 s of the clock, and b takes it over
	c.Set(st.ModTime())
	unlockB, err := b.lock(full)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Now().Sub(st.ModTime()); got <= staleLock || got > staleLock+time.Second {
		t.Fatalf("taken over after %v", got)
	}
	unlockA()
	if _, err := os.Stat(l); err != nil {
		t.Fatalf("the old holder removed the new holder's lock: %v", err)
	}
	unlockB()
	if _, err := os.Stat(l); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unlock left the lock: %v", err)
	}
}

// lockFile gives the lock file of the file full.
func lockFile(t *testing.T, full string) string {
	abs, err := filepath.Abs(full)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(abs))
	return filepath.Join(os.TempDir(), "se-lock-"+hex.EncodeToString(h[:12]))
}
