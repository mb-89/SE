// Package named says which tests the job "real" of .github/workflows/check.yml runs, so that no test
// runs twice on Linux: the job "work" runs all of them with no real program, and "real" only those that ask for one. On Windows
// "real" is the only job, so it runs each test of these packages.
package named

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

// asks is the variable that asks for the real modules, as a test reads it.
const asks = `"SE_REAL"`

// kit is the package of what the tests of the real modules need from the machine. withFaults gives the tests that it runs a short form
// where nobody asks for the real modules.
const (
	kit        = "se/internal/testkit/real"
	withFaults = "se/internal/testkit/faults"
)

// Package is a package with the names of its tests for the job.
type Package struct {
	Dir    string // from the folder of go.mod
	Tests  []string
	Faults []string // those of them with a short form: with the real modules they run all of it and more
}

// Pattern gives the pattern of go test -run, or of its -skip, that takes these tests and no other.
func Pattern(tests []string) string { return "^(" + strings.Join(tests, "|") + ")$" }

// Of gives the packages with a test that asks for the real modules, by folder, from the Go files of the module by their paths.
func Of(files map[string][]byte) ([]Package, error) {
	dirs := map[string]*pkg{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		d := path.Dir(p)
		if dirs[d] == nil {
			dirs[d] = &pkg{decls: map[string][]*decl{}, uses: map[string]bool{}}
		}
		if err := dirs[d].add(p, files[p]); err != nil {
			return nil, err
		}
	}
	helpers := helpersOf(dirs)
	var out []Package
	for _, d := range slices.Sorted(maps.Keys(dirs)) {
		if t := dirs[d].tests(func(x *decl) bool {
			return x.asks || slices.ContainsFunc(x.from, func(p string) bool { return helpers[p] })
		}); len(t) > 0 {
			out = append(out, Package{d, t, dirs[d].tests(func(x *decl) bool { return slices.Contains(x.from, withFaults) })})
		}
	}
	return out, nil
}

// pkg is what the files of a folder declare. The two packages of its tests share it: a name too much finds a test too much.
type pkg struct {
	decls map[string][]*decl // of the test files, by name; a method by "." and its name
	uses  map[string]bool    // what its other files import
	asks  bool               // one of its other files reads the variable
}

// decl is a function, a type, a variable or a constant of a test file.
type decl struct {
	test  bool
	asks  bool     // it reads the variable
	from  []string // the packages that it names
	names []string // the names of this package that it can mean
}

// add reads the file at p.
func (g *pkg) add(p string, b []byte) error {
	f, err := parser.ParseFile(token.NewFileSet(), p, b, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	imports := map[string]string{}
	for _, i := range f.Imports {
		at, _ := strconv.Unquote(i.Path.Value)
		name := path.Base(at)
		if i.Name != nil {
			name = i.Name.Name
		}
		imports[name] = at
	}
	if !strings.HasSuffix(p, "_test.go") {
		for _, at := range imports {
			g.uses[at] = true
		}
		g.asks = g.asks || read(f, nil).asks
		return nil
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			x, name := read(d, imports), d.Name.Name
			if d.Recv != nil {
				name = "." + name
			}
			x.test = d.Recv == nil && Runs(d)
			g.put(name, x)
		case *ast.GenDecl:
			for _, s := range d.Specs {
				x := read(s, imports)
				switch s := s.(type) {
				case *ast.TypeSpec:
					g.put(s.Name.Name, x)
				case *ast.ValueSpec:
					for _, n := range s.Names {
						g.put(n.Name, x)
					}
				}
			}
		}
	}
	return nil
}

func (g *pkg) put(name string, x *decl) { g.decls[name] = append(g.decls[name], x) }

// Runs says whether go test runs the function: TestXxx(t *testing.T) or FuzzXxx(f *testing.F), and no helper with such a name.
func Runs(d *ast.FuncDecl) bool {
	return isA(d, "Test", "T") || isA(d, "Fuzz", "F")
}

func isA(d *ast.FuncDecl, prefix, of string) bool {
	rest, ok := strings.CutPrefix(d.Name.Name, prefix)
	if !ok || rest != "" && rest[0] >= 'a' && rest[0] <= 'z' || len(d.Type.Params.List) != 1 {
		return false
	}
	star, ok := d.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	s, ok := star.X.(*ast.SelectorExpr)
	return ok && s.Sel.Name == of
}

// read gives what the code n names.
func read(n ast.Node, imports map[string]string) *decl {
	x := &decl{}
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if f, ok := n.Fun.(*ast.SelectorExpr); ok && len(n.Args) == 1 && (f.Sel.Name == "Getenv" || f.Sel.Name == "LookupEnv") {
				l, ok := n.Args[0].(*ast.BasicLit)
				x.asks = x.asks || ok && l.Value == asks
			}
		case *ast.SelectorExpr:
			if of, ok := n.X.(*ast.Ident); ok && imports[of.Name] != "" {
				x.from = append(x.from, imports[of.Name])
				return false
			}
			x.names = append(x.names, "."+n.Sel.Name)
		case *ast.Ident:
			x.names = append(x.names, n.Name)
		}
		return true
	})
	return x
}

// tests gives the names of the tests that are such, or that use a declaration that is.
func (g *pkg) tests(such func(*decl) bool) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(g.decls)) {
		if !slices.ContainsFunc(g.decls[name], func(x *decl) bool { return x.test }) {
			continue
		}
		seen, todo := map[string]bool{name: true}, []string{name}
		for len(todo) > 0 {
			at := todo[0]
			todo = todo[1:]
			if slices.ContainsFunc(g.decls[at], such) {
				out = append(out, name)
				break
			}
			for _, x := range g.decls[at] {
				for _, n := range x.names {
					if g.decls[n] != nil && !seen[n] {
						seen[n] = true
						todo = append(todo, n)
					}
				}
			}
		}
	}
	return out
}

// helpersOf gives the packages for tests that ask for the real modules in place of the test, and those that build from one.
func helpersOf(dirs map[string]*pkg) map[string]bool {
	out := map[string]bool{kit: true}
	for more := true; more; {
		more = false
		for d, g := range dirs {
			at := "se/" + d
			if strings.HasPrefix(at, "se/internal/testkit/") && !out[at] && (g.asks || slices.ContainsFunc(slices.Collect(maps.Keys(g.uses)), func(p string) bool { return out[p] })) {
				out[at], more = true, true
			}
		}
	}
	return out
}
