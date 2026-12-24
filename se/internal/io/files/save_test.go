package files

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	sio "se/internal/io/port"
)

// busyBox is a folder in which another process writes the kept memory before each write of this one.
type busyBox struct {
	sio.Files
	n int
}

func (b *busyBox) Read(string) ([]byte, error) { return fmt.Append(nil, b.n), nil }

func (b *busyBox) Update(_, _ string, change func([]byte) ([]byte, error)) error {
	if b.n++; b.n > 100 { // else a write that never ends would hang the test
		return os.ErrDeadlineExceeded
	}
	_, err := change(fmt.Append(nil, b.n))
	return err
}

// A command keeps what it read at its end. Where other processes write the kept memory all the time, it gives up: the memory
// only spares the next command its reads.
func TestAKeptMemoryThatOthersWriteHoldsNoCommand(t *testing.T) {
	top := t.TempDir()
	full := filepath.Join(top, "a.md")
	if err := os.WriteFile(full, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, box := NewMemory(), &busyBox{}
	s, _, err := stamp(full)
	if err != nil {
		t.Fatal(err)
	}
	m.files[full] = Known{Stamp: s, At: s.Time + int64(1e12), Data: []byte("a")}
	err = m.save(place{box: box, top: top, name: "m"}, nil)
	if err != nil || box.n > 5 || box.n < 2 {
		t.Errorf("the save wrote %d times, %v; want a few times and no error", box.n, err)
	}
}
