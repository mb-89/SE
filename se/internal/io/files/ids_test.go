package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A folder keeps its number when it moves, and another folder at its old path has another one.
func TestIDs(t *testing.T) {
	top := t.TempDir()
	a, b := filepath.Join(top, "a"), filepath.Join(top, "b")
	id := IDs()
	if id(a) != -1 {
		t.Error("a path with no folder has a number")
	}
	if err := os.Mkdir(a, 0o700); err != nil {
		t.Fatal(err)
	}
	was := id(a)
	if err := errors.Join(os.Rename(a, b), os.Mkdir(a, 0o700)); err != nil {
		t.Fatal(err)
	}
	if id(b) != was || id(a) == was || id(a) == -1 {
		t.Errorf("a was %d; after the move b is %d and the new a %d", was, id(b), id(a))
	}
}
