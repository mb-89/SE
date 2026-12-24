package files

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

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
		if err := f.Write("modules.yaml", []byte(`[]`), "sentinel"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("modules.yaml"); err != nil || string(b) != "[]" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("read of a missing file is not found", func(t *testing.T) {
		f, _ := make(t)
		if _, err := f.Read("se.yaml"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("list", func(t *testing.T) {
		f, _ := make(t)
		for _, p := range []string{".se/sessions/b.yaml", ".se/sessions/4f2a.yaml"} {
			if err := f.Write(p, nil, "settings"); err != nil {
				t.Fatal(err)
			}
		}
		if l, err := f.List(".se/sessions/"); err != nil || len(l) != 2 || l[0] != "4f2a.yaml" {
			t.Fatalf("%v %v", l, err)
		}
		if _, err := f.List("nope"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("list of a missing folder: %v", err)
		}
		const below = ".se/sessions/b.yaml/x" // Git tells of such a file as gone, when its folder became a file
		_, read := f.Read(below)
		_, _, look := f.Look(below, 0)
		_, list := f.List(below)
		for what, err := range map[string]error{"read": read, "look": look, "list": list} {
			if !errors.Is(err, sio.ErrNotFound) {
				t.Errorf("%s of a path below a file: %v", what, err)
			}
		}
	})
	t.Run("append: one line per append, never a rewrite (C36 use 4)", func(t *testing.T) {
		f, _ := make(t)
		for _, l := range []string{"# format: op-log/1", "2026-12-08T19:27:20Z\tcli\tse push\tok"} {
			if err := f.Append(".se/op.log", l, "learn"); err != nil {
				t.Fatal(err)
			}
		}
		want := "# format: op-log/1\n2026-12-08T19:27:20Z\tcli\tse push\tok\n"
		if b, err := f.Read(".se/op.log"); err != nil || string(b) != want {
			t.Fatalf("%q %v", b, err)
		}
		// An append keeps what is there, even what another writer put there since.
		if err := f.Write(".se/op.log", []byte("first\n"), "learn"); err != nil {
			t.Fatal(err)
		}
		if err := f.Append(".se/op.log", "second", "learn"); err != nil {
			t.Fatal(err)
		}
		if b, _ := f.Read(".se/op.log"); string(b) != "first\nsecond\n" {
			t.Fatalf("%q", b)
		}
		if err := f.Append(".se/op.log", "x", "work"); err == nil || err.Error() != ".se/op.log is owned by learn" {
			t.Fatalf("append by another element: %v", err)
		}
		if err := f.Append(".se/op.log", "two\nlines", "learn"); err == nil {
			t.Fatal("an append of two lines passed")
		}
		if b, _ := f.Read(".se/op.log"); string(b) != "first\nsecond\n" {
			t.Fatalf("a refused append changed the file: %q", b)
		}
	})
	t.Run("write to a path another element owns is refused with the owner", func(t *testing.T) {
		f, _ := make(t)
		err := f.Write("modules.yaml", []byte(`x`), "work")
		if err == nil || err.Error() != "modules.yaml is owned by sentinel" {
			t.Fatalf("got %v", err)
		}
		if _, err := f.Read("modules.yaml"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("the refused write left a file: %v", err)
		}
	})
	t.Run("write to a path no element owns is refused", func(t *testing.T) {
		f, _ := make(t)
		err := f.Write("main.go", nil, "sentinel")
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
		if err := f.Write(p, []byte("a"), "process"); err == nil {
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
		if err := f.Write(p, []byte("{}"), "work"); err == nil {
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
		p := r.Install + "/README.md"
		if err := f.Write(p, []byte("x"), Installer); err != nil {
			t.Fatal(err)
		}
		if err := f.Remove(p, "work"); err == nil {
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
	t.Run("remove all: the folder goes with all in it; the same owners; no folder of the repository, no home", func(t *testing.T) {
		f, r := make(t)
		for _, p := range []string{"/a/b.md", "/a/c/d.md", "/ab.md"} {
			if err := f.Write(r.Install+p, []byte("x"), Installer); err != nil {
				t.Fatal(err)
			}
		}
		if err := f.RemoveAll(r.Install+"/a", "work"); err == nil {
			t.Error("the folder of the installation went by E2")
		}
		for _, dir := range []string{"docs", ".", r.Home, "/"} {
			if err := f.RemoveAll(dir, Installer); err == nil {
				t.Errorf("remove all of %q was not refused", dir)
			}
		}
		for range 2 { // a missing folder is no error
			if err := f.RemoveAll(r.Install+"/a", Installer); err != nil {
				t.Fatal(err)
			}
		}
		if names, err := f.List(r.Install); err != nil || !slices.Equal(names, []string{"ab.md"}) {
			t.Errorf("left: %v %v; want ab.md", names, err)
		}
	})
	t.Run("a folder of the repository: its own paths, the same rules", func(t *testing.T) {
		f, _ := make(t)
		in, err := f.In("demo")
		if err != nil {
			t.Fatal(err)
		}
		if err := in.Write("se.yaml", []byte("s"), "settings"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("demo/se.yaml"); err != nil || string(b) != "s" {
			t.Fatalf("%q %v", b, err)
		}
		if l, err := in.List("."); err != nil || len(l) != 1 || l[0] != "se.yaml" {
			t.Fatalf("%v %v", l, err)
		}
		if err := in.Write("main.go", nil, "sentinel"); err == nil {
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
		if err := f.Write(r.Repo+"/se.yaml", []byte("s"), "settings"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("se.yaml"); err != nil || string(b) != "s" {
			t.Fatalf("%q %v", b, err)
		}
		if err := f.Write(r.Repo+"/main.go", nil, "sentinel"); err == nil || err.Error() != "main.go is owned by no element" {
			t.Fatalf("owner check: %v", err)
		}
		for p, want := range map[string]string{r.Repo + "/docs/a.md": "docs/a.md", "a/../se.yaml": "se.yaml", r.Repo: "."} {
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
		if err := f.Write("se.yaml", []byte("s"), "settings"); err != nil {
			t.Fatal(err)
		}
		// The event's folder names the repository through a link (macOS /tmp and /var, a linked home folder).
		via := path.Dir(r.Repo) + "/via"
		link(t, f, via, r.Repo)
		for p, want := range map[string]string{via + "/notes/new.md": "notes/new.md", via: ".", via + "/se.yaml": "se.yaml"} {
			if got, err := f.Rel(p); err != nil || got != want {
				t.Errorf("Rel(%q) = %q %v", p, got, err)
			}
		}
		if err := f.Write(via+"/docs/decisions/0001-a.md", []byte("d"), "process"); err != nil {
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
	t.Run("look: the size of a file and its first bytes", func(t *testing.T) {
		f, _ := make(t)
		if err := f.Write("docs/decisions/0001-a.md", []byte("abcdef"), "process"); err != nil {
			t.Fatal(err)
		}
		for most, want := range map[int]string{0: "", 3: "abc", 9: "abcdef"} {
			if size, start, err := f.Look("docs/decisions/0001-a.md", most); err != nil || size != 6 || string(start) != want {
				t.Errorf("Look(%d) = %d %q %v; want 6 %q", most, size, start, err, want)
			}
		}
		for _, most := range []int{0, 3} {
			if _, _, err := f.Look("nosuch", most); !errors.Is(err, sio.ErrNotFound) {
				t.Errorf("a missing file: %v", err)
			}
			if _, _, err := f.Look("docs", most); err == nil {
				t.Error("a folder has a size")
			}
		}
	})
	t.Run("stamp: each change gives another one, also what came and went", func(t *testing.T) {
		f, _ := make(t)
		const p = "docs/decisions/0001-a.md"
		write := func(p, s string) {
			t.Helper()
			if err := f.Write(p, []byte(s), "process"); err != nil {
				t.Fatal(err)
			}
		}
		stamp := func(p string) string {
			s, err := f.Stamp(p)
			if (s == "") != (err != nil) {
				t.Errorf("%s has the stamp %q and the error %v", p, s, err)
			}
			return s
		}
		write(p, "abcdef")
		file, folder := stamp(p), stamp("docs/decisions")
		if file == "" || folder == "" || stamp(p) != file || stamp("docs/decisions") != folder {
			t.Fatalf("nothing changed: %q and %q, then %q and %q", file, folder, stamp(p), stamp("docs/decisions"))
		}
		write(p, "fedcba")
		write(p, "abcdef")
		if s := stamp(p); s == "" || s == file {
			t.Errorf("a change that was put back: %q; it was %q", s, file)
		}
		folder = stamp("docs/decisions")
		write("docs/decisions/0002-b.md", "b")
		if err := f.Remove("docs/decisions/0002-b.md", "process"); err != nil {
			t.Fatal(err)
		}
		if s := stamp("docs/decisions"); s == "" || s == folder {
			t.Errorf("a file that came and went: %q; it was %q", s, folder)
		}
		if s, err := f.Stamp("docs/nosuch"); s != "" || !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("nothing is there: %q, %v", s, err)
		}
	})
	t.Run("look: a link is no file", func(t *testing.T) {
		f, r := make(t)
		if err := f.Write("docs/decisions/0001-a.md", []byte("abcdef"), "process"); err != nil {
			t.Fatal(err)
		}
		link(t, f, r.Repo+"/l", r.Repo+"/docs/decisions/0001-a.md")
		for _, most := range []int{0, 3} {
			if size, _, err := f.Look("l", most); err == nil {
				t.Errorf("Look(%d) of a link: %d; want a refusal", most, size)
			}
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
				first, err := f.Head(".se/op.log", "# format: op-log/1", "learn")
				if err == nil && first != "# format: op-log/1" {
					err = fmt.Errorf("first line %q", first)
				}
				errs[i] = errors.Join(err, f.Append(".se/op.log", fmt.Sprint(i), "learn"))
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
		if first, err := f.Head(".se/op.log", "other", "learn"); err != nil || first != "# format: op-log/1" {
			t.Fatalf("an existing file: %q %v", first, err)
		}
		if _, err := f.Head(".se/op.log", "x", "work"); err == nil {
			t.Fatal("head by another element passed")
		}
		if _, err := f.Head(".se/op.log", "two\nlines", "learn"); err == nil {
			t.Fatal("a first line of two lines passed")
		}
		if err := f.Write(".se/op.log", nil, "learn"); err != nil {
			t.Fatal(err)
		}
		if first, err := f.Head(".se/op.log", "other", "learn"); err != nil || first != "" {
			t.Fatalf("a file with nothing in it: %q %v", first, err)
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
				errs[i] = f.Update("modules.yaml", "sentinel", func(old []byte) ([]byte, error) {
					return fmt.Appendf(old, "%d\n", i), nil
				})
			}()
		}
		wg.Wait()
		if err := errors.Join(errs[:]...); err != nil {
			t.Fatal(err)
		}
		if b, _ := f.Read("modules.yaml"); strings.Count(string(b), "\n") != n {
			t.Fatalf("%d of %d changes kept: %q", strings.Count(string(b), "\n"), n, b)
		}
		if err := f.Update("modules.yaml", "work", func([]byte) ([]byte, error) { return nil, nil }); err == nil ||
			err.Error() != "modules.yaml is owned by sentinel" {
			t.Fatalf("update by another element: %v", err)
		}
		stop := errors.New("stop")
		if err := f.Update("modules.yaml", "sentinel", func([]byte) ([]byte, error) { return []byte("x"), stop }); err != stop {
			t.Fatalf("a failed change: %v", err)
		}
		if err := f.Update("modules.yaml", "sentinel", func([]byte) ([]byte, error) { return nil, nil }); err != nil {
			t.Fatal(err)
		}
		if b, _ := f.Read("modules.yaml"); strings.Count(string(b), "\n") != n {
			t.Fatalf("a change that failed or gave nil wrote: %q", b)
		}
		// Finding 14 of the wave 4 review (C43: a refusal changes nothing): an update that writes nothing makes no
		// folder.
		if err := f.Update(".se/bench/x/a.json", "learn", func([]byte) ([]byte, error) { return nil, stop }); err != stop {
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
		if err := f.Write(r.Temp+"/x", []byte("t"), "sentinel"); err != nil {
			t.Fatal(err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) (sio.Files, Rules) {
		r := Rules{Owners: owned(), Install: "/opt/se", Temp: "/tmp/se", Repo: "/w/repo", Home: "/home/p"}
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
		r := Rules{Owners: owned(), Install: filepath.ToSlash(filepath.Join(d, "install")), Temp: filepath.ToSlash(filepath.Join(d, "tmp")),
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
	open := Real{Root: filepath.Join(filepath.Dir(dir), "project"), Rules: Rules{Owners: owned()}} // a file of the project is for all
	if err := open.Write("modules.yaml", nil, "sentinel"); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(open.Root, "modules.yaml")); err != nil || st.Mode().Perm() != 0o644 {
		t.Errorf("a file of the project: %v %v", st, err)
	}
}

// SE_REAL=1: a file above the repository is seen in each folder above it, and one in the repository, or a folder, is none.
func TestRealAbove(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	top := t.TempDir()
	root := filepath.Join(top, "a", "b")
	if err := errors.Join(os.MkdirAll(root, 0o755), os.WriteFile(filepath.Join(top, "x.work"), nil, 0o600), os.WriteFile(filepath.Join(root, "y.work"), nil, 0o600), os.Mkdir(filepath.Join(top, "z.work"), 0o755)); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"x.work": true, "y.work": false, "z.work": false, "none.work": false} {
		if got := (Real{Root: root}).Above(name); got != want {
			t.Errorf("%s above: %v; want %v", name, got, want)
		}
	}
}

// The fake has folders too: a write where a folder is fails, as on the disk.
func TestFakeFolder(t *testing.T) {
	f := NewFake(Rules{Owners: owned()})
	_ = f.Mkdir(".se/op.log")
	if err := f.Write(".se/op.log", []byte("x"), "learn"); err == nil {
		t.Fatal("write onto a folder passed")
	}
}

// Finding 3 of the wave 2 review: a write replaces the file whole, so a reader at the same time sees the old or the
// new bytes, never a part.
func TestRealWriteIsWhole(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	f := Real{Root: t.TempDir(), Rules: Rules{Owners: owned()}}
	a, b := []byte(strings.Repeat("a", 1<<16)), []byte(strings.Repeat("b", 1<<17))
	if err := f.Write("modules.yaml", a, "sentinel"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error)
	go func() {
		for i := range 200 {
			if err := f.Write("modules.yaml", [][]byte{a, b}[i%2], "sentinel"); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for range 200 {
		if got, err := f.Read("modules.yaml"); err != nil || string(got) != string(a) && string(got) != string(b) {
			t.Fatalf("read %d bytes (%v)", len(got), err)
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if l, err := f.List("."); err != nil || len(l) != 1 {
		t.Fatalf("left %v (%v), want modules.yaml only", l, err)
	}
}

// Finding 19 of the wave 3 review (C40): the lock waits by the module's clock, so a test never waits. A lock has no
// age: however long its holder works, another se waits and then refuses; it never takes the lock over.
func TestRealLockByTheClock(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	root := t.TempDir()
	full := filepath.Join(root, "f")
	a := Real{Root: root, Rules: Rules{Owners: owned()}}
	unlockA, err := a.lock(full)
	if err != nil {
		t.Fatal(err)
	}
	c := clock.NewFake(time.Now().Add(time.Hour)) // an hour after the lock was taken
	b := Real{Root: root, Rules: Rules{Owners: owned()}, Clock: c}
	if _, err := b.lock(full); err == nil || !strings.Contains(err.Error(), "locked for 30s") {
		t.Fatalf("a held lock: %v", err)
	}
	unlockA()
	unlockB, err := b.lock(full)
	if err != nil {
		t.Fatalf("a free lock: %v", err)
	}
	unlockB()
}

// The lock of a file is one lock for every process, also for a shell whose environment names a temp folder of its own.
func TestRealLockIsOneForEachTempFolder(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	root := t.TempDir()
	r := Real{Root: root, Rules: Rules{Owners: owned()}, Clock: clock.NewFake(time.Now())}
	t.Setenv("TMPDIR", t.TempDir())
	unlock, err := r.lock(filepath.Join(root, "f"))
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	t.Setenv("TMPDIR", t.TempDir())
	if _, err := r.lock(filepath.Join(root, "f")); err == nil || !strings.Contains(err.Error(), "locked for 30s") {
		t.Fatalf("a shell with another temp folder: %v; want the lock held", err)
	}
}

// The state of files outside is another one when one of them changed, came or went, also when its text was put back.
func TestFakeOutside(t *testing.T) {
	f := NewFake(Rules{})
	was, err := f.Outside([]string{"/bin/go", "/x"}, time.Time{})
	if now, _ := f.Outside([]string{"/bin/go", "/x"}, time.Time{}); err != nil || now != was {
		t.Errorf("nothing changed: %q %v, was %q", now, err, was)
	}
	f.Touch("/x")
	if now, _ := f.Outside([]string{"/bin/go", "/x"}, time.Time{}); now == was {
		t.Error("a file changed, and the state is the same")
	}
}

func TestRealOutside(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	p := filepath.ToSlash(filepath.Join(dir, "env"))
	r := Real{Root: t.TempDir()}
	began := time.Now()
	state := func() string {
		t.Helper()
		s, err := r.Outside([]string{p}, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	put := func(s string) func() {
		return func() {
			if err := os.WriteFile(filepath.FromSlash(p), []byte(s), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	none := state()
	seen := map[string]string{none: "at the start"}
	for _, c := range []struct {
		what string
		do   func()
	}{{"it came", put("A=1")}, {"it changed", put("A=2")}, {"it was put back", put("A=1")}} {
		time.Sleep(30 * time.Millisecond)
		c.do()
		s := state()
		if was := seen[s]; was != "" || state() != s {
			t.Errorf("%s: the state is that of %q, or no state stays", c.what, was)
		}
		seen[s] = c.what
	}
	if _, err := r.Outside([]string{p}, began); err == nil {
		t.Error("the file changed since the time that the asker names; want an error")
	}
	if _, err := r.Outside([]string{p}, time.Now().Add(time.Second)); err != nil {
		t.Errorf("no file changed since: %v", err)
	}
	if err := os.Remove(filepath.FromSlash(p)); err != nil {
		t.Fatal(err)
	}
	if state() != none {
		t.Error("the file is gone as at the start; want that state")
	}
}
