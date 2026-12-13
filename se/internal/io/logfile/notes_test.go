package logfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"se/internal/io/osdoor"
	"se/internal/io/statedir"
)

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

// D8 and D9 on disk (LOG1.3 card): the notes door is statedir on NotesDir. A note survives a restart (a new door on
// the folder reads it); no file lands in the repository, not even through a link; the note is not readable by
// others; no temp file stays.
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
		if _, err := statedir.Open(filepath.Join(root, "link", "notes"), repo); err == nil {
			t.Error("Open through a link into the repository: no refusal")
		}
	}
	o := osdoor.NewFake("linux")
	o.SetEnv("XDG_STATE_HOME", filepath.Join(root, "state"))
	dir, err := NotesDir(o, "ws")
	if err != nil {
		t.Fatal(err)
	}
	first, err := statedir.Open(dir, repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Write("n-1.json", []byte(`{"id":"n-1"}`)); err != nil {
		t.Fatal(err)
	}
	again, err := statedir.Open(dir, repo)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := again.Read("n-1.json"); err != nil || string(b) != `{"id":"n-1"}` {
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
