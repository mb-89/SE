package process_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/process"
)

// namesModelFolder says whether the expression e names the folder of a project's process model, or a path in it.
func namesModelFolder(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			found = found || slices.Contains([]string{"ModelDir", "processDir", "ModelPath"}, x.Name)
		case *ast.BasicLit:
			v, _ := strconv.Unquote(x.Value)
			found = found || v == "process" || strings.HasPrefix(v, "process/")
		}
		return !found
	})
	return found
}

// T1 of PS1.6 (card, F4.g): one function of SE reads the process model files of a project, so a change of which files
// make the model reaches every reader.
func TestOneModelReader(t *testing.T) {
	var got []string
	err := filepath.WalkDir("../..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			reads := false
			ast.Inspect(fn, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 1 {
					s, ok := c.Fun.(*ast.SelectorExpr)
					reads = reads || ok && (s.Sel.Name == "List" || s.Sel.Name == "Read") && namesModelFolder(c.Args[0])
				}
				return !reads
			})
			if reads {
				got = append(got, f.Name.Name+"."+fn.Name.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"process.ModelFiles"}; !slices.Equal(got, want) {
		t.Errorf("the functions that read the process model files of a project: %v; want %v", got, want)
	}
}

// T2 of PS1.6: the model files are the .cue files directly in process/, by their paths in the project; a missing
// folder has none.
func TestModelFiles(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
	if got, err := process.ModelFiles(tree); err != nil || len(got) != 0 {
		t.Errorf("no process/: %v %v; want no files and no error", got, err)
	}
	for p, text := range map[string]string{"process/a.cue": "a", "process/b.md": "b", "process/sub/c.cue": "c"} {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := process.ModelFiles(tree)
	if names := slices.Sorted(maps.Keys(got)); err != nil || !slices.Equal(names, []string{"process/a.cue"}) {
		t.Fatalf("files %v %v; want only process/a.cue", names, err)
	}
	if string(got["process/a.cue"].Data) != "a" {
		t.Errorf("process/a.cue holds %q; want its bytes", got["process/a.cue"].Data)
	}
}
