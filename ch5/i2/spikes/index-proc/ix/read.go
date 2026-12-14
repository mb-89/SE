package ix

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ReadTree reads every .md file under root.
func ReadTree(root string) ([]File, error) {
	var out []File
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		out = append(out, File{Path: filepath.ToSlash(rel), Data: b})
		return nil
	})
	return out, err
}
