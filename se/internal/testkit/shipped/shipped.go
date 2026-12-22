// Package shipped gives a test SE's own modules as installed module folders (MOD1.11), as RUNME setup writes them to
// ~/.se/modules: in memory for the memory suites, and on the disk for a real se.
package shipped

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"se/internal/resolve"
)

// FS gives the installed module folders in memory.
func FS() fs.FS {
	files, err := resolve.Shipped()
	if err != nil {
		panic("SE's own modules do not load: " + err.Error())
	}
	out := fstest.MapFS{}
	for p, b := range files {
		out[p] = &fstest.MapFile{Data: b}
	}
	return out
}

// Env writes the installed module folders into a folder of the test and gives the variable that names it to se.
func Env(t testing.TB) string {
	t.Helper()
	return "SE_MODULES=" + Folder(t)
}

// Folder writes the installed module folders into a folder of the test and gives that folder.
func Folder(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	files, err := resolve.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	for p, b := range files {
		f := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
