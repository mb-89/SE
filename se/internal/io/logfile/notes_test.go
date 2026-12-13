package logfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/osdoor"
)

// notesDoor is the notes door the suite drives.
type notesDoor interface {
	Put(id string, data []byte) error
	Get(id string) ([]byte, error)
	Delete(id string) error
}

// notesSuite is the notes door suite, run on the fake always and on the real module when SE_REAL=1.
func notesSuite(t *testing.T, make func(t *testing.T) notesDoor) {
	t.Run("D7 put, get and delete", func(t *testing.T) {
		d := make(t)
		if _, err := d.Get("n-1"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Get of a missing note: %v; want fs.ErrNotExist", err)
		}
		if err := d.Delete("n-1"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Delete of a missing note: %v; want fs.ErrNotExist", err)
		}
		for _, v := range []string{`{"a":1}`, `{"a":2}`} {
			if err := d.Put("n-1", []byte(v)); err != nil {
				t.Fatal(err)
			}
		}
		if err := d.Put("n-2", []byte(`{"b":1}`)); err != nil {
			t.Fatal(err)
		}
		if b, err := d.Get("n-1"); err != nil || string(b) != `{"a":2}` {
			t.Errorf("Get n-1: %q %v", b, err)
		}
		if err := d.Delete("n-1"); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Get("n-1"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Get after Delete: %v", err)
		}
		if b, err := d.Get("n-2"); err != nil || string(b) != `{"b":1}` {
			t.Errorf("Get n-2: %q %v", b, err)
		}
		for _, id := range []string{"../x", "a/b", `a\b`, "", ".", ".."} {
			if err := d.Put(id, []byte("{}")); err == nil {
				t.Errorf("Put(%q): no refusal of an id that is no file name", id)
			}
			if _, err := d.Get(id); err == nil {
				t.Errorf("Get(%q): no refusal", id)
			}
			if err := d.Delete(id); err == nil {
				t.Errorf("Delete(%q): no refusal", id)
			}
		}
	})
}

func TestFakeNotes(t *testing.T) {
	notesSuite(t, func(t *testing.T) notesDoor { return NewFakeNotes() })
}

func TestRealNotes(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	notesSuite(t, func(t *testing.T) notesDoor {
		r, err := OpenNotes(filepath.Join(t.TempDir(), "state", "se", "ws", "notes"), filepath.Join(t.TempDir(), "repo"))
		if err != nil {
			t.Fatal(err)
		}
		return r
	})
}

// D8: nothing inside the repository. OpenNotes refuses a folder in the repository, or one that is not absolute.
func TestOpenNotesRefusesTheRepository(t *testing.T) {
	for _, dir := range []string{"/w/repo", "/w/repo/.se/notes", "/w/repo/../repo/x"} {
		if _, err := OpenNotes(dir, "/w/repo"); err == nil || !strings.Contains(err.Error(), "repository") {
			t.Errorf("OpenNotes(%s) in the repository /w/repo: %v; want a refusal that names the repository", dir, err)
		}
	}
	for _, dir := range []string{"", "state/se"} {
		if _, err := OpenNotes(dir, "/w/repo"); err == nil {
			t.Errorf("OpenNotes(%q): no refusal of a folder that is not absolute", dir)
		}
	}
}

// D8 and D9 on disk: a note survives a restart (a new door on the folder reads it); no file lands in the
// repository, not even through a link; the note is not readable by others; no temp file stays.
func TestRealNoteSurvivesARestartOutsideTheRepository(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repo, filepath.Join(root, "link")); err == nil {
		if _, err := OpenNotes(filepath.Join(root, "link", "notes"), repo); err == nil {
			t.Error("OpenNotes through a link into the repository: no refusal")
		}
	}
	dir := filepath.Join(root, "state", "notes")
	first, err := OpenNotes(dir, repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Put("n-1", []byte(`{"id":"n-1"}`)); err != nil {
		t.Fatal(err)
	}
	again, err := OpenNotes(dir, repo)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := again.Get("n-1"); err != nil || string(b) != `{"id":"n-1"}` {
		t.Errorf("the note after a restart: %q %v", b, err)
	}
	_ = filepath.WalkDir(repo, func(p string, d fs.DirEntry, err error) error {
		if p != repo {
			t.Errorf("a file in the repository: %s", p)
		}
		return err
	})
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "n-1.json" {
		t.Errorf("the notes folder: %v; want only n-1.json", entries)
	}
	info, err := os.Stat(filepath.Join(dir, "n-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if m := info.Mode().Perm(); m&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("the note is readable by others: %v", m)
	}
}

// D10: the notes folder lies beside the session logs.
func TestNotesDir(t *testing.T) {
	o := osdoor.NewFake("linux")
	o.SetEnv("HOME", "/home/p")
	if got, err := NotesDir(o, "ws-1"); err != nil || got != "/home/p/.local/state/se/ws-1/notes" {
		t.Errorf("NotesDir: %q %v", got, err)
	}
	w := osdoor.NewFake("windows")
	w.SetEnv("LOCALAPPDATA", `C:\L`)
	if got, err := NotesDir(w, "ws-1"); err != nil || got != `C:\L\se\ws-1\notes` {
		t.Errorf("NotesDir on Windows: %q %v", got, err)
	}
	if _, err := NotesDir(o, "../x"); err == nil {
		t.Error("NotesDir of a bad workspace: no refusal")
	}
}
