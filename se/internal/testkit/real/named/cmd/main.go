// Command real-tests writes the tests of the job "real" of .github/workflows/check.yml, from the folder of go.mod: a line for each
// package, with the pattern of go test -run after a tab. With the argument "faults" it writes one pattern for go test -skip: the tests that the
// job "work" leaves to "real".
package main

import (
	"fmt"
	"io/fs"
	"os"
	"strings"

	"se/internal/testkit/real/named"
)

func main() {
	files := map[string][]byte{}
	tree := os.DirFS(".")
	err := fs.WalkDir(tree, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "testdata" {
			return fs.SkipDir
		}
		if err == nil && strings.HasSuffix(p, ".go") {
			files[p], err = fs.ReadFile(tree, p)
		}
		return err
	})
	var pkgs []named.Package
	if err == nil {
		pkgs, err = named.Of(files)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "faults" {
		var all []string
		for _, p := range pkgs {
			all = append(all, p.Faults...)
		}
		fmt.Println(named.Pattern(all))
		return
	}
	for _, p := range pkgs {
		fmt.Printf("./%s\t%s\n", p.Dir, named.Pattern(p.Tests))
	}
}
