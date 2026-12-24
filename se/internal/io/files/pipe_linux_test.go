package files

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A pipe in the repository, or a link to one, is refused at once: nobody writes into it, so a read of it waits for ever.
func TestReadOfAPipeIsRefused(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o600); err != nil {
		t.Skip(err)
	}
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
