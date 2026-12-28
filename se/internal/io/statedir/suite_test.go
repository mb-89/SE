package statedir

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/osdoor"
)

// door is what the suite drives.
type door interface {
	Read(name string) ([]byte, error)
	Write(name string, data []byte) error
	Delete(name string) error
	List() ([]string, error)
}

// suite is the door suite, run on the fake always and on the real module when SE_REAL=1.
func suite(t *testing.T, make func(t *testing.T) door) {
	t.Run("S2 a write then a read gives the bytes", func(t *testing.T) {
		d := make(t)
		if _, err := d.Read("index.json"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("Read of a missing file: %v; want ErrNotFound", err)
		}
		if err := d.Write("index.json", []byte("one")); err != nil {
			t.Fatal(err)
		}
		if got, err := d.Read("index.json"); err != nil || string(got) != "one" {
			t.Errorf("Read: %q %v; want \"one\"", got, err)
		}
	})
	t.Run("S4 a write replaces the file whole", func(t *testing.T) {
		d := make(t)
		for _, s := range []string{"a long first text", "short"} {
			if err := d.Write("index.json", []byte(s)); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := d.Read("index.json"); err != nil || string(got) != "short" {
			t.Errorf("Read after two writes: %q %v; want \"short\"", got, err)
		}
	})
	t.Run("S7 a delete removes one file (LOG1.3)", func(t *testing.T) {
		d := make(t)
		if err := d.Delete("n-1.json"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("Delete of a missing file: %v; want ErrNotFound", err)
		}
		for _, n := range []string{"n-1.json", "n-2.json"} {
			if err := d.Write(n, []byte(n)); err != nil {
				t.Fatal(err)
			}
		}
		if err := d.Delete("n-1.json"); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Read("n-1.json"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("Read after Delete: %v; want ErrNotFound", err)
		}
		if got, err := d.Read("n-2.json"); err != nil || string(got) != "n-2.json" {
			t.Errorf("the other file: %q %v", got, err)
		}
	})
	t.Run("S8 a list gives the names of the files, sorted (LN1.6)", func(t *testing.T) {
		d := make(t)
		if got, err := d.List(); err != nil || len(got) != 0 {
			t.Errorf("List of an empty folder: %v %v; want none", got, err)
		}
		for _, n := range []string{"n-2.json", "n-1.json"} {
			if err := d.Write(n, []byte(n)); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := d.List(); err != nil || strings.Join(got, ",") != "n-1.json,n-2.json" {
			t.Errorf("List: %v %v; want n-1.json, n-2.json", got, err)
		}
	})
	t.Run("a bad name is refused", func(t *testing.T) {
		d := make(t)
		for _, n := range []string{"", ".", "..", "../x", "a/b", `a\b`} {
			if err := d.Write(n, []byte("x")); err == nil {
				t.Errorf("Write(%q): no error", n)
			}
			if err := d.Delete(n); err == nil {
				t.Errorf("Delete(%q): no error", n)
			}
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) door { return NewFake() })
}

func TestFakeFails(t *testing.T) {
	f := NewFake()
	f.Fail(errors.New("disk full"))
	if err := f.Write("x", []byte("1")); err == nil {
		t.Error("Write on a failing fake: no error")
	}
	f.Fail(nil)
	if err := f.Write("x", []byte("1")); err != nil {
		t.Errorf("Write after heal: %v", err)
	}
}

func real(t *testing.T) (*Real, string) {
	t.Helper()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := Open(filepath.Join(root, "state", "se", "ws", "items"), repo)
	if err != nil {
		t.Fatal(err)
	}
	return r, root
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real door runs with SE_REAL=1")
	}
	suite(t, func(t *testing.T) door { r, _ := real(t); return r })
	t.Run("S4 no temp file stays", func(t *testing.T) {
		r, root := real(t)
		for range 3 {
			if err := r.Write("index.json", []byte("x")); err != nil {
				t.Fatal(err)
			}
		}
		es, _ := os.ReadDir(filepath.Join(root, "state", "se", "ws", "items"))
		if len(es) != 1 {
			t.Errorf("the folder holds %d files, want 1: %v", len(es), es)
		}
	})
}

// S3: Open refuses a folder in the repository, also through a link.
func TestOpenRefusesTheRepository(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{repo, filepath.Join(repo, ".se", "state")} {
		if _, err := Open(dir, repo); err == nil || !strings.Contains(err.Error(), "repository") {
			t.Errorf("Open(%s) in the repository %s: %v; want a refusal that names the repository", dir, repo, err)
		}
	}
	link := filepath.Join(root, "link") // leads into the repository, as the function says: no link is made
	leads := func(p string) (string, error) {
		if rest, ok := strings.CutPrefix(p, link); ok {
			p = repo + rest
		}
		return filepath.EvalSymlinks(p)
	}
	through := filepath.Join(link, "state")
	if err := outsideBy(through, repo, "the state folder", leads); err == nil || !strings.Contains(err.Error(), "repository") {
		t.Errorf("%s leads into the repository %s: %v; want a refusal that names the repository", through, repo, err)
	}
	if _, err := os.Stat(filepath.Join(repo, "state")); err == nil {
		t.Error("Open made a folder in the repository")
	}
	if _, err := Open("rel/state", repo); err == nil {
		t.Error("Open of a relative folder: no error")
	}
	if err := Outside(filepath.Join(root, "state"), repo, "the index folder"); err != nil {
		t.Errorf("Outside of a folder beside the repository: %v", err)
	}
}

// S1: the state folder of each system, through the OS door.
func TestRoot(t *testing.T) {
	cases := []struct {
		os   string
		env  map[string]string
		want string
	}{
		{"linux", map[string]string{"XDG_STATE_HOME": "/x/state", "HOME": "/home/p"}, "/x/state/se/ws-1"},
		{"linux", map[string]string{"HOME": "/home/p"}, "/home/p/.local/state/se/ws-1"},
		{"windows", map[string]string{"LOCALAPPDATA": `C:\Users\p\AppData\Local`}, `C:\Users\p\AppData\Local\se\ws-1`},
	}
	for _, c := range cases {
		o := osdoor.NewFake(c.os)
		for k, v := range c.env {
			o.SetEnv(k, v)
		}
		if got, err := Root(o, "ws-1"); err != nil || got != c.want {
			t.Errorf("%s %v: %q %v; want %q", c.os, c.env, got, err, c.want)
		}
	}
	for _, c := range []struct{ os, ws string }{{"linux", "ws-1"}, {"windows", "ws-1"}, {"linux", "../x"}} {
		o := osdoor.NewFake(c.os)
		if c.ws != "ws-1" {
			o.SetEnv("HOME", "/home/p")
		}
		if got, err := Root(o, c.ws); err == nil {
			t.Errorf("%s with no home or a bad workspace %q: %q, no error", c.os, c.ws, got)
		}
	}
}
