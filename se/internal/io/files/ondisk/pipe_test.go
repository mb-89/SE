package ondisk

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// A pipe in the repository, or a link to one, is refused at once: nobody writes into it, so a read of it waits for ever.
func TestRealReadOfAPipeIsRefused(t *testing.T) {
	dir := t.TempDir()
	real.Hold(t, filepath.Join(dir, "pipe")) // nobody writes into it
	if err := os.Symlink("pipe", filepath.Join(dir, "l")); err != nil {
		t.Fatal(err)
	}
	f := Real{Root: dir, Memory: NewMemory()}
	for _, p := range []string{"pipe", "l"} {
		done := make(chan error, 2)
		go func() { _, err := f.Read(p); done <- err }()
		go func() { _, _, err := f.Look(p, 9); done <- err }()
		for range 2 {
			select {
			case err := <-done:
				if err == nil {
					t.Errorf("a read of %s gave no error; want a refusal", p)
				}
			case <-time.After(10 * time.Second):
				t.Fatalf("a read of %s waits for ever", p)
			}
		}
	}
}

// A file that is too large to keep in the memory is a file: it is read.
func TestRealReadOfALargeFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "large"), make([]byte, biggest+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := (Real{Root: dir, Memory: NewMemory()}).Read("large"); err != nil || len(b) != biggest+1 {
		t.Errorf("a read of a large file gives %d bytes, %v", len(b), err)
	}
}
