package settings

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// T1 (ST1.9, DEC-U57, DEC-U66): SE reads no .toml file: no non-test Go file holds a string that names one.
func TestNoTOMLRead(t *testing.T) {
	root := filepath.Join("..", "..")
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") ||
			strings.Contains(p, "testdata") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, _ := strconv.Unquote(lit.Value)
			if s == "Cargo.toml" && strings.HasSuffix(filepath.ToSlash(p), "checks/languages.go") {
				return true // its name says that a project needs Rust; SE does not read it
			}
			if strings.Contains(s, ".toml") {
				t.Errorf("%s names a TOML file: %q", p, s)
			}
			return true
		})
		return nil
	})
}
