package wholefile

import (
	"os"
	"path/filepath"
	"testing"

	"se/internal/io/files/filerules"
)

// A write goes through a temp file: a watcher of the files must know its name.
func TestATempFileIsKnownByItsName(t *testing.T) {
	name, err := tempFile(filepath.Join(t.TempDir(), "status.json"), "x", 0o600)
	if err != nil || !filerules.IsTemp(filepath.ToSlash(name)) {
		t.Errorf("%q, %v: want a temp name", name, err)
	}
	for _, p := range []string{".se/status.json", "a.tmp-1", ".tmp-1", ".a.tmp-x", "notes/.a.tmp-1/b"} {
		if filerules.IsTemp(p) {
			t.Errorf("%s is no temp name", p)
		}
	}
}

// A read of a folder fails at once: SE reads a path of Git to learn that it is a folder. The error is not that of a file
// that another program holds, which a read on Windows waits for.
func TestRealReadOfAFolderDoesNotWait(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if b, err := ReadWhole(t.TempDir()); err == nil || busy(err) {
		t.Fatalf("%q %v; want an error that no read waits for", b, err)
	}
}
