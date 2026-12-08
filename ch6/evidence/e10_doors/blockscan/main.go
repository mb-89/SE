// Command blockscan: sketch of the F38 check. It reads block lists (owner folder -> blocked imports and calls) and
// reports each use of a blocked entry in a Go file outside the owner's folder.
// Usage: blockscan ROOT   (block lists below; in SE they come from the contracts' notes)
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type list struct {
	owner   string   // folder of the I/O module
	imports []string // blocked import paths
	calls   []string // blocked package.Func
}

var lists = []list{
	{"io/files", nil, []string{"os.ReadFile", "os.WriteFile", "os.Create", "os.Open", "os.OpenFile", "os.Remove", "os.RemoveAll", "os.Rename", "os.Mkdir", "os.MkdirAll", "os.ReadDir", "os.Stat"}},
	{"io/programs", []string{"os/exec"}, []string{"os.StartProcess", "syscall.Exec"}},
	{"io/clock", nil, []string{"time.Now", "time.Since", "time.Until", "time.Sleep", "time.After", "time.Tick", "time.NewTimer", "time.NewTicker"}},
}

func main() {
	root := os.Args[1]
	var finds []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, p, nil, 0)
		if err != nil {
			finds = append(finds, fmt.Sprintf("%s: parse error: %v", rel, err))
			return nil
		}
		alias := map[string]string{} // local name -> import path
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			name := filepath.Base(path)
			if im.Name != nil {
				name = im.Name.Name
			}
			alias[name] = path
			for _, l := range lists {
				if inside(rel, l.owner) {
					continue
				}
				for _, b := range l.imports {
					if path == b {
						finds = append(finds, fmt.Sprintf("%s:%d: import %q is on the block list of %s", rel, fs.Position(im.Pos()).Line, path, l.owner))
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			call := filepath.Base(alias[id.Name]) + "." + sel.Sel.Name
			for _, l := range lists {
				if inside(rel, l.owner) {
					continue
				}
				for _, b := range l.calls {
					if call == b && alias[id.Name] != "" {
						finds = append(finds, fmt.Sprintf("%s:%d: %s is on the block list of %s", rel, fs.Position(sel.Pos()).Line, b, l.owner))
					}
				}
			}
			return true
		})
		return nil
	})
	sort.Strings(finds)
	for _, x := range finds {
		fmt.Println(x)
	}
	fmt.Printf("%d findings\n", len(finds))
}

func inside(rel, owner string) bool { return strings.HasPrefix(rel, owner+"/") }
