package settings

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// T1 (ST1.5, DEC-U57, DEC-U66): SE has no TOML library: go.mod does not name it and no Go file imports it.
func TestNoTOMLLibrary(t *testing.T) {
	lib := "github.com/" + "BurntSushi/toml"
	root := filepath.Join("..", "..")
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), lib) {
		t.Errorf("go.mod names %s", lib)
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		if src, _ := os.ReadFile(p); strings.Contains(string(src), `"`+lib+`"`) {
			t.Errorf("%s imports %s", p, lib)
		}
		return nil
	})
}
