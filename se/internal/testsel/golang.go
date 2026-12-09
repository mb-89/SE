package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	sio "se/internal/io"
)

// goPackage is one package as `go list -json` gives it.
type goPackage struct {
	ImportPath, Dir, ForTest                 string
	Standard                                 bool
	Deps, GoFiles, TestGoFiles, XTestGoFiles []string
}

// goListArgs list every package of the module with its tests and what each test binary builds from (C19: `go list
// -deps`).
func goListArgs() []string {
	return []string{"list", "-deps", "-test", "-json=ImportPath,Dir,Standard,ForTest,Deps,GoFiles,TestGoFiles,XTestGoFiles", "./..."}
}

// goTests is the Go adapter (C19 standard: `go test` with `go list -deps`): a package's tests are affected when a
// changed Go file is in a package its test binary builds from (go.mod or go.sum changed: every package). It runs
// the affected packages with `go test -json` and keeps per test the hash of the files it builds from.
func goTests(x sio.IO, s selection) (ran, error) {
	r, err := x.Programs.Run("go", goListArgs(), "")
	if err != nil {
		return ran{}, err
	}
	if r.Exit != 0 {
		return ran{}, fmt.Errorf("go list: %s", strings.TrimSpace(r.Stderr))
	}
	pkgs, err := decodeAll[goPackage](r.Stdout)
	if err != nil {
		return ran{}, fmt.Errorf("go list: %w", err)
	}
	plain := map[string]goPackage{} // the module's packages as built for use, by import path
	dirs := map[string]string{}     // import path -> folder in the repository
	for _, p := range pkgs {
		if !p.Standard && p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			dir, err := x.Files.Rel(p.Dir)
			if err != nil {
				continue // a package outside the repository (the module cache)
			}
			plain[p.ImportPath], dirs[p.ImportPath] = p, dir
		}
	}
	mains := map[string]goPackage{} // the test binary of each package with tests, by the package's import path
	for _, p := range pkgs {
		if under, ok := strings.CutSuffix(p.ImportPath, ".test"); ok && p.ForTest == "" {
			mains[under] = p
		}
	}
	every := s.all || slices.ContainsFunc(s.changed, func(c string) bool { b := path.Base(c); return b == "go.mod" || b == "go.sum" })
	var out ran
	var run []string
	names := map[string][]string{}
	inputs := map[string]string{}
	for _, ip := range slices.Sorted(maps.Keys(plain)) {
		p := plain[ip]
		tests, err := goTestNames(x, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			return ran{}, err
		}
		if len(tests) == 0 {
			continue
		}
		out.total += len(tests)
		deps := []string{ip}
		for _, d := range mains[ip].Deps {
			d, _, _ = strings.Cut(d, " ")
			if _, ok := plain[d]; ok && !slices.Contains(deps, d) {
				deps = append(deps, d)
			}
		}
		if !every && !slices.ContainsFunc(s.changed, func(c string) bool {
			return path.Ext(c) == ".go" && slices.ContainsFunc(deps, func(d string) bool { return path.Dir(c) == dirs[d] })
		}) {
			continue
		}
		run, names[ip] = append(run, ip), tests
		if inputs[ip], err = goInputs(x, plain, dirs, deps); err != nil {
			return ran{}, err
		}
	}
	if len(run) == 0 {
		return out, nil
	}
	r, err = x.Programs.Run("go", append([]string{"test", "-json", "-count=1"}, run...), "")
	if err != nil {
		return ran{}, err
	}
	results := goResults(r.Stdout)
	for _, ip := range run {
		for _, n := range names[ip] {
			res := results[ip+"."+n]
			if res == "" {
				res = results[ip] // the package did not build, or stopped: its result stands for each test
			}
			if res == "" {
				res = "fail"
			}
			out.tests = append(out.tests, Result{ID: ip + "." + n, Result: res, Inputs: inputs[ip]})
		}
	}
	return out, nil
}

// goTestNames gives the test functions of a package's test files in the folder dir: `func TestXxx(t *testing.T)`.
func goTestNames(x sio.IO, dir string, files []string) ([]string, error) {
	var names []string
	fset := token.NewFileSet()
	for _, f := range files {
		p := path.Join(dir, f)
		b, err := x.Files.Read(p)
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(fset, p, b, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if ok && fn.Recv == nil && isTestName(fn.Name.Name) && len(fn.Type.Params.List) == 1 {
				names = append(names, fn.Name.Name)
			}
		}
	}
	slices.Sort(names)
	return names, nil
}

// isTestName: Test, or Test and a name that does not start with a lower-case letter (the `go test` rule).
func isTestName(n string) bool {
	rest, ok := strings.CutPrefix(n, "Test")
	if !ok {
		return false
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(r)
}

// goInputs is the hash of the files a test binary builds from: the Go files of the module's packages deps, the
// test files of the package under test (the first), go.mod and go.sum.
func goInputs(x sio.IO, plain map[string]goPackage, dirs map[string]string, deps []string) (string, error) {
	files := []string{"go.mod", "go.sum"}
	for i, d := range deps {
		names := plain[d].GoFiles
		if i == 0 {
			names = slices.Concat(names, plain[d].TestGoFiles, plain[d].XTestGoFiles)
		}
		for _, n := range names {
			files = append(files, path.Join(dirs[d], n))
		}
	}
	slices.Sort(files)
	var b strings.Builder
	for _, p := range slices.Compact(files) {
		data, err := x.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return "", err
		}
		fmt.Fprintf(&b, "%s\x00%s\x00", p, hash(data))
	}
	return hash([]byte(b.String())), nil
}

// goResults reads `go test -json`, one event a line: the result of each top-level test ("<import path>.<test>")
// and of each package ("<import path>"): pass, fail or skip. A line that is not an event is left out.
func goResults(stdout string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(stdout, "\n") {
		var e struct{ Action, Package, Test string }
		if json.Unmarshal([]byte(l), &e) != nil || e.Action != "pass" && e.Action != "fail" && e.Action != "skip" ||
			strings.Contains(e.Test, "/") {
			continue
		}
		id := e.Package
		if e.Test != "" {
			id += "." + e.Test
		}
		out[id] = e.Action
	}
	return out
}

// decodeAll reads a stream of JSON values.
func decodeAll[T any](s string) ([]T, error) {
	var out []T
	d := json.NewDecoder(strings.NewReader(s))
	for {
		var v T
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
