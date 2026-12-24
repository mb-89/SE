package filerules

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Folder reads the files of a folder of this machine, and nothing above it.
func TestRealFolderReadsTheFolder(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "events.jsonl"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := Folder(dir)
	if b, err := fs.ReadFile(f, "events.jsonl"); err != nil || string(b) != "{}\n" {
		t.Fatalf("%q %v; want the file", b, err)
	}
	if _, err := fs.ReadFile(f, "../x"); err == nil {
		t.Fatal("a path above the folder was read")
	}
}
