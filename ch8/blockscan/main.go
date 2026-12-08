// Command blockscan: the bootstrap F38 check for the chapter 8 build (E6 replaces it). It reads the block lists of
// the I/O contracts (C36 to C40, the "Block list:" line of their notes in ch6/contracts.json) and reports each use of
// a blocked import or call in a Go file outside the module that owns it.
// Usage: blockscan CONTRACTS.json SE-ROOT     Exit 1 when there is a finding.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var folder = map[string]string{"C36": "internal/io/files", "C37": "internal/io/git", "C38": "internal/io/programs", "C39": "internal/io/harness", "C40": "internal/io/clock"}

// Exempt: the composition root builds the real modules; real mode and its harness stand-in are the integration test.
var exempt = []string{"cmd/se/", "tests/real_test.go", "tests/fake/"}

func main() {
	var doc struct {
		Contracts map[string]struct{ Notes string } `json:"contracts"`
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		panic(err)
	}
	owners := map[string][]string{} // entry -> owner folders
	tick := regexp.MustCompile("`([^`]+)`")
	for c, dir := range folder {
		n := doc.Contracts[c].Notes
		i := strings.Index(n, "Block list:")
		if i < 0 {
			continue
		}
		for _, m := range tick.FindAllStringSubmatch(n[i:], -1) {
			e := m[1]
			if strings.Contains(e, "/") || strings.Contains(e, ".") || strings.HasPrefix(e, "go-") {
				owners[e] = append(owners[e], dir)
			}
		}
	}
	root := os.Args[2]
	var finds []string
	allowed := func(rel, entry string) bool {
		// E10 is one element: its I/O modules may use each other's entries (the harness module reads transcripts).
		if strings.HasPrefix(rel, "internal/io/") {
			return true
		}
		// A test may print to its own output.
		if strings.HasSuffix(rel, "_test.go") && (entry == "os.Stdout" || entry == "os.Stderr") {
			return true
		}
		for _, o := range owners[entry] {
			if strings.HasPrefix(rel, o+"/") {
				return true
			}
		}
		return false
	}
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		for _, x := range exempt {
			if strings.HasPrefix(rel, x) {
				return nil
			}
		}
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, p, nil, 0)
		if err != nil {
			finds = append(finds, fmt.Sprintf("%s: parse error: %v", rel, err))
			return nil
		}
		alias := map[string]string{}
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			name := filepath.Base(path)
			if im.Name != nil {
				name = im.Name.Name
			}
			alias[name] = path
			for e := range owners {
				if (path == e || (strings.HasPrefix(e, "go-") && strings.Contains(path, e))) && !allowed(rel, e) {
					finds = append(finds, fmt.Sprintf("%s:%d: import %q is on the block list of %s", rel, fs.Position(im.Pos()).Line, path, strings.Join(owners[e], ", ")))
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || alias[id.Name] == "" {
				return true
			}
			call := alias[id.Name] + "." + sel.Sel.Name
			if _, ok := owners[call]; ok && !allowed(rel, call) {
				finds = append(finds, fmt.Sprintf("%s:%d: %s is on the block list of %s", rel, fs.Position(sel.Pos()).Line, call, strings.Join(owners[call], ", ")))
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
	if len(finds) > 0 {
		os.Exit(1)
	}
}
