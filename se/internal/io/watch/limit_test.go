package watch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	sio "se/internal/io"
)

// At the system's limit of watches each mark comes after a Lost that names the limit and the remedy. Once there is room
// again, one more Lost brings what changed meanwhile, and then the folder is watched as any other.
func TestRealAtTheLimitOfWatches(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	if !eachFolder {
		t.Skip("one watch follows the whole tree here, so there is no such limit")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	var full atomic.Bool
	full.Store(true)
	r, err := open(root, func(dir string) error {
		if full.Load() && strings.Contains(dir, "docs") {
			return syscall.ENOSPC
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	// lost gives the errors of the Lost ones before the mark n.
	lost := func(n uint64) (out []error) {
		t.Helper()
		if err := r.Mark(n); err != nil {
			t.Fatal(err)
		}
		for end := time.After(5 * time.Second); ; { // a hang guard only
			select {
			case c := <-r.Changes():
				if c.Mark == n {
					return out
				}
				if c.Lost {
					out = append(out, c.Err)
				}
			case <-end:
				t.Fatal("no mark")
			}
		}
	}
	for n := range uint64(2) {
		var u *sio.Unwatched
		if got := lost(n + 1); len(got) != 1 || !errors.As(got[0], &u) || !strings.Contains(u.Remedy, "fs.inotify.max_user_watches") {
			t.Fatalf("a mark at the limit came after %v; want one Lost with the remedy", got)
		}
	}
	full.Store(false)
	var u *sio.Unwatched
	if got := lost(3); len(got) != 1 || errors.As(got[0], &u) {
		t.Errorf("the mark after the limit went came after %v; want one Lost that does not stay", got)
	}
	if got := lost(4); len(got) != 0 {
		t.Errorf("the next mark came after %v; want none lost", got)
	}
	d := realDisk{r, root}
	d.write(t, "docs/deep/a.md")
	next(t, d, "docs/deep/a.md")
}
