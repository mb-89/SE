// Package golist reads what Go says of a package: the answer of go list, and the tests and functions in its files.
package golist

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	sio "se/internal/io"
)

// Package is one package as `go list -json` gives it.
type Package struct {
	ImportPath, Name, Dir, ForTest              string
	Standard                                    bool
	Deps, GoFiles, TestGoFiles, XTestGoFiles    []string
	Imports, TestImports, XTestImports          []string
	EmbedFiles, TestEmbedFiles, XTestEmbedFiles []string
	// What the //go:embed lines name.
	EmbedPatterns, TestEmbedPatterns, XTestEmbedPatterns []string
	Error                                                *struct{ Err string }
	// The other files of its folder that a build can take: cgo, C and assembler, and the Go files that this system or
	// its cgo leaves out (a sealed run has no cgo, go list has).
	CgoFiles, IgnoredGoFiles, CFiles, CXXFiles, MFiles, HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles []string
}

// Sources gives the names of the files that a build of the package takes.
func (p Package) Sources() []string {
	return slices.Concat(p.GoFiles, p.EmbedFiles, p.CgoFiles, p.IgnoredGoFiles, p.CFiles, p.CXXFiles, p.MFiles, p.HFiles,
		p.FFiles, p.SFiles, p.SwigFiles, p.SwigCXXFiles, p.SysoFiles)
}

// Embeds says whether the package or its tests embed files.
func (p Package) Embeds() bool {
	return len(p.EmbedFiles)+len(p.TestEmbedFiles)+len(p.XTestEmbedFiles) > 0
}

// Same says whether the Go file c of the package in the folder dir gives go list what it gave before: the package's name,
// no build line, and with the files beside it the same imports and the same lines of embedded files.
func (p Package) Same(files sio.Files, dir, c string) bool {
	name, beside, imports, patterns := p.Name, p.GoFiles, p.Imports, p.EmbedPatterns
	switch f := path.Base(c); {
	case slices.Contains(p.TestGoFiles, f):
		beside, imports, patterns = p.TestGoFiles, p.TestImports, p.TestEmbedPatterns
	case slices.Contains(p.XTestGoFiles, f):
		name, beside, imports, patterns = p.Name+"_test", p.XTestGoFiles, p.XTestImports, p.XTestEmbedPatterns
	case !slices.Contains(beside, f):
		return false // cgo's, or left out by a build line
	}
	var now, embeds []string
	for _, f := range beside {
		b, err := files.Read(path.Join(dir, f))
		if err != nil {
			return false
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, b, parser.ImportsOnly)
		if err != nil || file.Name.Name != name {
			return false
		}
		if head := b[:file.Name.Pos()-1]; f == path.Base(c) && (bytes.Contains(head, []byte("//go:build")) ||
			bytes.Contains(head, []byte("+build"))) {
			return false
		}
		for l := range strings.Lines(string(b)) {
			if names, ok := strings.CutPrefix(strings.TrimLeft(l, " \t"), "//go:embed"); ok { // a quoted name is another one here: then go is asked
				embeds = append(embeds, strings.Fields(names)...)
			}
		}
		for _, i := range file.Imports {
			ip, _ := strconv.Unquote(i.Path.Value)
			now = append(now, ip)
		}
	}
	slices.Sort(now)
	slices.Sort(embeds)
	return slices.Equal(slices.Compact(now), imports) && slices.Equal(slices.Compact(embeds), patterns)
}

// Decode reads what go list prints: one JSON value for each package.
func Decode(s string) ([]Package, error) {
	var out []Package
	d := json.NewDecoder(strings.NewReader(s))
	for {
		var v Package
		err := d.Decode(&v)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
}

// Test is a function that `go test` runs: its name, the line it begins at, and whether its file is suite-only (C6).
type Test struct {
	Name      string
	Line      int
	SuiteOnly bool
}

// Tests gives the functions that `go test` runs of the test file p with the text b: `func TestXxx(t *testing.T)`,
// `func FuzzXxx(f *testing.F)` with its seeds, and an Example with an output. A name is the prefix, or the prefix and a
// name that does not start with a lower-case letter (the `go test` rule). A file with the line `se: suite-only` holds
// suite-only tests (C6). kinds are more prefixes to take, such as Benchmark.
func Tests(p string, b []byte, kinds ...string) (out []Test, err error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, p, b, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	add := func(name string, at token.Pos) {
		out = append(out, Test{name, fset.Position(at).Line, suiteOnly.Match(b)})
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || len(fn.Type.Params.List) != 1 {
			continue
		}
		if fn.Name.Name == "TestMain" && strings.HasSuffix(types.ExprString(fn.Type.Params.List[0].Type), ".M") {
			continue // no test
		}
		for _, k := range append([]string{"Test", "Fuzz"}, kinds...) {
			rest, is := strings.CutPrefix(fn.Name.Name, k)
			if r, _ := utf8.DecodeRuneInString(rest); is && (rest == "" || !unicode.IsLower(r)) {
				add(fn.Name.Name, fn.Pos())
				break
			}
		}
	}
	for _, e := range doc.Examples(file) {
		if e.Output != "" || e.EmptyOutput { // go only compiles the others
			add("Example"+e.Name, e.Code.Pos())
		}
	}
	return out, nil
}

// suiteOnly is the line that marks a test file suite-only (C6).
var suiteOnly = regexp.MustCompile(`(?m)^\s*(//|#)\s*se: suite-only\s*$`)

// FuncName gives "Name", or "Type.Name" of a method.
func FuncName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	t, _, _ := strings.Cut(strings.TrimLeft(types.ExprString(fn.Recv.List[0].Type), "*("), "[") // a type with parameters: W[T]
	return strings.TrimRight(t, ")") + "." + fn.Name.Name
}

// Touched gives the functions of the file p that differ between two sources, as "<file>::<Func>".
func Touched(p string, before, now []byte) map[string]bool {
	out, old := map[string]bool{}, funcTexts(p, before)
	for name, text := range funcTexts(p, now) {
		if old[name] != text {
			out[p+"::"+name] = true
		}
	}
	return out
}

// funcTexts gives the source of each function of the file, by its name; nil when it does not read.
func funcTexts(p string, src []byte) map[string]string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			out[FuncName(fn)] += string(src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset])
		}
	}
	return out
}

// PackageName gives the name in the package line of the source.
func PackageName(p string, src []byte) (string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), p, src, parser.PackageClauseOnly)
	if err != nil {
		return "", err
	}
	return f.Name.Name, nil
}
