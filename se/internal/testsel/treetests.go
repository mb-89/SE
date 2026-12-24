package testsel

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
)

// A test that walks a folder outside its own package reads files that no build names, so its result can change when a file
// comes or goes there. The code of its package says which folder: a path that climbs out of the package.

// walksFolder is a sign in a test's code that it reads whatever a folder holds. A door on the tree (files.Real) is none,
// on purpose: such a test names the files that it reads. TestCases of se/tests is one: it runs for minutes, and it reads only
// its own tables, which its package holds.
var walksFolder = regexp.MustCompile(`\bWalkDir\(|\bfilepath\.Walk\(|\bCopyFS\(|\bGlob\(|\bReadDir\(|"ls-files"`)

// climbs is a path in the code that leads out of its folder: "../../stories", "testdata/../../x", or the parts of a Join: "..", "stories".
var climbs = regexp.MustCompile("[\"`](?:[^\"`\n]*/)?\\.\\.(?:/[^\"`\n]*)?[\"`](?:\\s*,\\s*[\"`][^\"`\n]*[\"`])*")

var aText = regexp.MustCompile("[\"`]([^\"`\n]*)[\"`]")

// outside gives the folders outside its own, and the patterns of files, that the code b of the file p names, from the top of the
// repository; "." is the whole tree.
func outside(p string, b []byte) []string {
	var out []string
	for _, l := range climbs.FindAllString(string(b), -1) {
		var parts []string
		for _, m := range aText.FindAllStringSubmatch(l, -1) {
			parts = append(parts, m[1])
		}
		to := parts[0]
		if to == ".." {
			to = path.Join(parts...)
		}
		if to = path.Join(path.Dir(p), to); to != ".." && !strings.HasPrefix(to, "../") && !slices.Contains(out, to) {
			out = append(out, to)
		}
	}
	return out
}

// aTest is a test in a Go file.
var aTest = regexp.MustCompile(`(?m)^func Test`)

// foldersRead gives for each test file of a package that walks a folder what it can walk. The files of a package share their
// names: one holds the walk and another the path. So a file that walks can walk each folder that the package names, and where
// a file with no test walks, each test of the package can.
func foldersRead(pkg map[string][]byte) map[string][]string {
	var folders []string
	shared := false
	for _, p := range slices.Sorted(maps.Keys(pkg)) {
		for _, d := range outside(p, pkg[p]) {
			if !slices.Contains(folders, d) {
				folders = append(folders, d)
			}
		}
		shared = shared || walksFolder.Match(pkg[p]) && !aTest.Match(pkg[p])
	}
	out := map[string][]string{}
	for p, b := range pkg {
		if len(folders) > 0 && aTest.Match(b) && (shared || walksFolder.Match(b)) {
			out[p] = folders
		}
	}
	return out
}

// walked gives the Go test files that the changed files reach though no build says so: those that walk a folder in which one came
// or went, and those that the list of the project names.
func walked(x sio.IO, base string, changed []string) (map[string]bool, error) {
	if len(changed) == 0 {
		return nil, nil
	}
	had, err := x.VCS.Files(base)
	if err != nil {
		return nil, err
	}
	out, err := treeTests(x, slices.DeleteFunc(slices.Clone(changed), func(p string) bool {
		_, err := x.Files.Read(p)
		return err == nil && slices.Contains(had, p)
	}))
	if err != nil {
		return nil, err
	}
	maps.Copy(out, readers(x, changed))
	return out, nil
}

// anywhere is a sign in a test's code that it finds its files with no path that climbs: from the place it runs in, or through a program of
// go, which reads what it builds.
var anywhere = regexp.MustCompile("\\bGetwd\\b|\\bruntime\\.Caller|\\bAbs\\([\"`]\\.?[\"`]\\)|\\bPWD\\b|--show-(toplevel|cdup)|[\"`]:(/|\\(top)|\\bCommand\\(\"go\"")

// readers puts into out the ids of the tests of the package ip that can read one of the texts from the disk (reading). A text that the test
// binary builds from does not count: it is one of its inputs. The packages of a test kit are not looked at: TestNoTestKitReadsTheTree holds them.
func (g *goModule) readers(ip string, texts []string, out map[string]bool) error {
	built := map[string]bool{}
	if len(texts) > 0 {
		for _, f := range g.built[ip] {
			built[f] = true
		}
	}
	beside := slices.DeleteFunc(slices.Clone(texts), func(c string) bool { return built[c] })
	if len(beside) == 0 {
		return nil
	}
	code := map[string][]byte{}
	for _, f := range slices.Concat(g.Plain[ip].TestGoFiles, g.Plain[ip].XTestGoFiles) {
		at := path.Join(g.Dirs[ip], f)
		b, err := g.x.Files.Read(at)
		if err != nil {
			return err
		}
		code[at] = b
	}
	return reading(g.Dirs[ip], code, beside, out)
}

// reading puts into out the id of each test in the code of the package in the folder dir that can read one of the texts. It is on the strict
// side: a test counts when a text lies below the folder, or when its code, or code of its package that it names, step by step, has a path that
// climbs to the text or to a folder that holds it, or can be anywhere. What stands in init, TestMain and a variable with no name counts for each
// test.
func reading(dir string, code map[string][]byte, texts []string, out map[string]bool) error {
	names, reads := map[string][]string{}, map[string]bool{} // by the name of what stands at the top of a file: the names in it, and whether it can read a text
	var ids []string
	for at, b := range code {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, at, b, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, d := range file.Decls {
			part := b[fset.Position(d.Pos()).Offset:fset.Position(d.End()).Offset]
			can := holds(dir, texts) || anywhere.Match(part) || slices.ContainsFunc(outside(at, part), func(to string) bool { return holds(to, texts) })
			var in []string
			ast.Inspect(d, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					in = append(in, id.Name)
				}
				return true
			})
			for _, name := range tops(d) {
				names[name], reads[name] = append(names[name], in...), reads[name] || can
				ids = append(ids, at+"::"+name)
			}
		}
	}
	for _, id := range ids {
		_, name, _ := strings.Cut(id, "::")
		met := map[string]bool{}
		for todo := []string{name, "init", "TestMain", "_"}; len(todo) > 0 && !out[id]; todo = todo[1:] {
			if n := todo[0]; !met[n] {
				met[n], out[id] = true, reads[n]
				todo = append(todo, names[n]...)
			}
		}
	}
	return nil
}

// tops gives the names that the declaration d gives: its function or method, or its constants and variables.
func tops(d ast.Decl) (out []string) {
	if fn, ok := d.(*ast.FuncDecl); ok {
		return []string{fn.Name.Name}
	}
	for _, spec := range d.(*ast.GenDecl).Specs {
		switch v := spec.(type) {
		case *ast.TypeSpec:
			out = append(out, v.Name.Name)
		case *ast.ValueSpec:
			for _, n := range v.Names {
				out = append(out, n.Name)
			}
		}
	}
	return out
}

// holds says whether one of the files is the place at, lies below it, or has its pattern; "." is the whole tree.
func holds(at string, files []string) bool {
	return slices.ContainsFunc(files, func(f string) bool {
		like, _ := path.Match(at, f)
		return like || under(f, at)
	})
}

// treeTests gives the Go test files that walk a folder in which one of the files came or went.
func treeTests(x sio.IO, moved []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(moved) == 0 {
		return out, nil
	}
	files, err := inTree(x, moved)
	if err != nil {
		return nil, err
	}
	pkgs := map[string]map[string][]byte{}
	for _, p := range files {
		if !strings.HasSuffix(p, "_test.go") || slices.Contains(strings.Split(p, "/"), "testdata") {
			continue
		}
		b, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		d := path.Dir(p)
		if pkgs[d] == nil {
			pkgs[d] = map[string][]byte{}
		}
		pkgs[d][p] = b
	}
	for _, pkg := range pkgs {
		for p, folders := range foldersRead(pkg) {
			if slices.ContainsFunc(folders, func(dir string) bool { return holds(dir, moved) }) {
				out[p] = true
			}
		}
	}
	return out, nil
}
