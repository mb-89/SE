// needsbuild stands before each tool of the Go build (go build -toolexec): it refuses to compile a package that uses, itself, more
// of the outside world than its line //se:needs says.
package main

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var world = map[string]string{"os/exec": "programs", "net": "net", "net/http": "net", "os": "files"}

func main() {
	tool, args := os.Args[1], os.Args[2:]
	if strings.TrimSuffix(filepath.Base(tool), ".exe") == "compile" {
		if len(args) > 0 && strings.HasPrefix(args[0], "-V") { // the key of Go's build cache holds this answer: a new checker builds anew
			out, err := exec.Command(tool, args...).Output()
			if err != nil {
				os.Exit(1)
			}
			self, _ := os.Executable()
			b, _ := os.ReadFile(self)
			fmt.Printf("%s +needs%x\n", strings.TrimSpace(string(out)), sha256.Sum256(b))
			return
		}
		if bad := check(args); len(bad) > 0 {
			fmt.Fprintln(os.Stderr, strings.Join(bad, "\n"))
			os.Exit(1)
		}
	}
	c := exec.Command(tool, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		os.Exit(1)
	}
}

func check(args []string) (bad []string) {
	fset := token.NewFileSet()
	var files []*ast.File
	says, declared := false, ""
	for _, a := range args {
		if !strings.HasSuffix(a, ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, a, nil, parser.ParseComments|parser.ImportsOnly)
		if err != nil {
			return nil // the compiler says it better
		}
		files = append(files, f)
		for _, g := range f.Comments {
			for _, c := range g.List {
				if to, ok := strings.CutPrefix(c.Text, "//se:needs"); ok {
					says, declared = true, declared+" "+to
				}
			}
		}
	}
	if !says {
		return nil
	}
	for _, f := range files {
		for _, i := range f.Imports {
			p := strings.Trim(i.Path.Value, `"`)
			if w := world[p]; w != "" && !strings.Contains(declared, w) {
				bad = append(bad, fmt.Sprintf("%s: %s reaches %s, which this package does not declare", fset.Position(i.Pos()), p, w))
			}
		}
	}
	return bad
}
