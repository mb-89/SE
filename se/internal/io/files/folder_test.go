package files

import (
	"os"
	"testing"
)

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
