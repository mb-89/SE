package logfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"se/internal/io/osdoor"
)

const head = "# format: test/1"

// door is what the suite drives: the door, the bytes of a session's file, and a cut write.
type door struct {
	append func(session, line string) error
	file   func(session string) string
	tear   func(session, part string)
	read   func(session string) (string, error)
}

// suite is the door suite, run on the fake always and on the real module when SE_REAL=1.
func suite(t *testing.T, make func(t *testing.T) door) {
	t.Run("D1 append adds lines in order", func(t *testing.T) {
		d := make(t)
		for _, l := range []string{"one", "two", "three"} {
			if err := d.append("s-41", l); err != nil {
				t.Fatal(err)
			}
		}
		if got, want := d.file("s-41"), head+"\none\ntwo\nthree\n"; got != want {
			t.Errorf("the file:\n%q\nwant\n%q", got, want)
		}
		if got := d.file("s-42"); got != "" {
			t.Errorf("another session's file: %q", got)
		}
	})
	t.Run("D2 a cut line loses only itself", func(t *testing.T) {
		d := make(t)
		if err := d.append("s-41", "one"); err != nil {
			t.Fatal(err)
		}
		d.tear("s-41", "tw")
		if err := d.append("s-41", "three"); err != nil {
			t.Fatal(err)
		}
		if got, want := d.file("s-41"), head+"\none\ntw\nthree\n"; got != want {
			t.Errorf("the file after a cut write:\n%q\nwant\n%q", got, want)
		}
	})
	t.Run("D6 read gives the file", func(t *testing.T) {
		d := make(t)
		if _, err := d.read("s-41"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Read of a missing file: %v; want fs.ErrNotExist", err)
		}
		for _, l := range []string{"one", "two"} {
			if err := d.append("s-41", l); err != nil {
				t.Fatal(err)
			}
		}
		d.tear("s-41", "thr")
		if got, err := d.read("s-41"); err != nil || got != head+"\none\ntwo\nthr" || got != d.file("s-41") {
			t.Errorf("Read: %q %v; want the file", got, err)
		}
		for _, s := range []string{"../x", "a/b", ""} {
			if _, err := d.read(s); err == nil {
				t.Errorf("Read(%q): no refusal of a session that is no file name", s)
			}
		}
	})
	t.Run("D4 appends at the same time lose and mix no line", func(t *testing.T) {
		d := make(t)
		var wg sync.WaitGroup
		for w := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 50 {
					if err := d.append("s-41", fmt.Sprintf("w%d-%03d-%s", w, i, strings.Repeat("x", 200))); err != nil {
						t.Error(err)
					}
				}
			}()
		}
		wg.Wait()
		lines := strings.Split(strings.TrimSuffix(d.file("s-41"), "\n"), "\n")
		if len(lines) != 1+8*50 || lines[0] != head {
			t.Fatalf("%d lines, first %q; want %d and the format line", len(lines), lines[0], 1+8*50)
		}
		for _, l := range lines[1:] {
			if len(l) != len("w0-000-")+200 {
				t.Fatalf("a mixed line: %q", l)
			}
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) door {
		f := NewFake(head)
		return door{append: f.Append, file: f.File, tear: f.Tear, read: f.Read}
	})
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) door {
		dir := filepath.Join(t.TempDir(), "state", "se", "ws", "sessions")
		r, err := Open(dir, filepath.Join(t.TempDir(), "repo"), head)
		if err != nil {
			t.Fatal(err)
		}
		path := func(s string) string { return filepath.Join(dir, s+".log") }
		return door{append: r.Append, read: r.Read,
			file: func(s string) string { b, _ := os.ReadFile(path(s)); return string(b) },
			tear: func(s, part string) {
				f, err := os.OpenFile(path(s), os.O_WRONLY|os.O_APPEND, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				_, _ = f.WriteString(part)
			}}
	})
}

// D3: nothing inside the repository. Open refuses a folder in the repository before it touches the disk.
func TestOpenRefusesTheRepository(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	for _, dir := range []string{repo, filepath.Join(repo, ".se", "log"), repo + "/../repo/x"} {
		if _, err := Open(dir, repo, head); err == nil || !strings.Contains(err.Error(), "repository") {
			t.Errorf("Open(%s) in the repository %s: %v; want a refusal that names the repository", dir, repo, err)
		}
	}
	for _, dir := range []string{"", "state/se"} {
		if _, err := Open(dir, repo, head); err == nil {
			t.Errorf("Open(%q): no refusal of a folder that is not absolute", dir)
		}
	}
}

// D3 on disk: the real module writes no file under the repository.
func TestRealWritesNothingInTheRepository(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repo, filepath.Join(root, "link")); err == nil {
		if _, err := Open(filepath.Join(root, "link", "log"), repo, head); err == nil {
			t.Error("Open through a link into the repository: no refusal")
		}
	}
	r, err := Open(filepath.Join(root, "state"), repo, head)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Append("s-41", "one"); err != nil {
		t.Fatal(err)
	}
	_ = filepath.WalkDir(repo, func(p string, d fs.DirEntry, err error) error {
		if p != repo {
			t.Errorf("a file in the repository: %s", p)
		}
		return err
	})
	info, err := os.Stat(filepath.Join(root, "state", "s-41.log"))
	if err != nil {
		t.Fatal(err)
	}
	if m := info.Mode().Perm(); m&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("the log is readable by others: %v", m)
	}
}

// A store error reaches the caller.
func TestFakeFails(t *testing.T) {
	f := NewFake(head)
	boom := errors.New("disk full")
	f.Fail(boom)
	if err := f.Append("s-41", "one"); !errors.Is(err, boom) {
		t.Errorf("Append on a failing fake: %v", err)
	}
	f.Fail(nil)
	if err := f.Append("s-41", "two"); err != nil || f.File("s-41") != head+"\ntwo\n" {
		t.Errorf("Append after heal: %v %q", err, f.File("s-41"))
	}
}

// D5: the state folder of each system, through the OS door.
func TestStateDir(t *testing.T) {
	cases := []struct {
		os   string
		env  map[string]string
		want string
	}{
		{"linux", map[string]string{"XDG_STATE_HOME": "/x/state", "HOME": "/home/p"}, "/x/state/se/ws-1/sessions"},
		{"linux", map[string]string{"HOME": "/home/p"}, "/home/p/.local/state/se/ws-1/sessions"},
		{"windows", map[string]string{"LOCALAPPDATA": `C:\Users\p\AppData\Local`}, `C:\Users\p\AppData\Local\se\ws-1\sessions`},
	}
	for _, c := range cases {
		o := osdoor.NewFake(c.os)
		for k, v := range c.env {
			o.SetEnv(k, v)
		}
		if got, err := StateDir(o, "ws-1"); err != nil || got != c.want {
			t.Errorf("%s %v: %q %v; want %q", c.os, c.env, got, err, c.want)
		}
	}
	for _, c := range []struct{ os, ws string }{{"linux", "ws-1"}, {"windows", "ws-1"}, {"linux", "../x"}} {
		o := osdoor.NewFake(c.os)
		if c.ws != "ws-1" {
			o.SetEnv("HOME", "/home/p")
		}
		if got, err := StateDir(o, c.ws); err == nil {
			t.Errorf("%s with no home or a bad workspace %q: %q, no error", c.os, c.ws, got)
		}
	}
}
