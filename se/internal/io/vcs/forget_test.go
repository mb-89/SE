package vcs

import (
	"os"
	"path/filepath"
	"testing"

	"se/internal/io/files"
)

// A project whose folder is gone leaves nothing in the memory of the process, and the project beside it keeps what is known of it.
func TestAProjectThatIsGoneIsForgotten(t *testing.T) {
	mem, top := files.NewMemory(), t.TempDir()
	gone, stays := filepath.Join(top, "a"), filepath.Join(top, "ab")
	kept := map[string]*facts{}
	for _, d := range []string{gone, stays} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "x.md"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := (files.Real{Root: d, Memory: mem}).Read("x.md"); err != nil {
			t.Fatal(err)
		}
		kept[d] = (&Real{Dir: d, Memory: mem}).facts()
	}
	Forget(mem, gone)
	for d, want := range map[string]int{gone: 0, stays: 1} {
		if n := len(files.Opened(files.Real{Root: d, Memory: mem})); n != want {
			t.Errorf("the memory holds %d files of %s; want %d", n, filepath.Base(d), want)
		}
		if same := (&Real{Dir: d, Memory: mem}).facts() == kept[d]; same != (want == 1) {
			t.Errorf("what git said of %s is still there: %v", filepath.Base(d), same)
		}
	}
}
