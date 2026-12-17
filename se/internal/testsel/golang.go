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
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"se/internal/checks"
	sio "se/internal/io"
)

// goPackage is one package as `go list -json` gives it.
type goPackage struct {
	ImportPath, Dir, ForTest                    string
	Standard                                    bool
	Deps, GoFiles, TestGoFiles, XTestGoFiles    []string
	EmbedFiles, TestEmbedFiles, XTestEmbedFiles []string
}

// goListArgs list every package of the module with its tests and what each test binary builds from (C19: `go list
// -deps`).
func goListArgs() []string {
	return []string{"list", "-deps", "-test", "-json=ImportPath,Dir,Standard,ForTest,Deps,GoFiles,TestGoFiles,XTestGoFiles,EmbedFiles,TestEmbedFiles,XTestEmbedFiles", "./..."}
}

// inModule gives the go command's arguments run in the module folder dir (`go -C <dir>`; "." runs in the root).
func inModule(dir string, args []string) []string {
	if dir == "." {
		return args
	}
	return append([]string{"-C", dir}, args...)
}

// goModules gives the folders of the Go modules of the repository: each folder with a go.mod, committed or changed,
// but under vendor/ or testdata/ (Go reads no module there). None: the root, where go names the missing go.mod.
func goModules(x sio.IO, s selection) []string {
	files, _ := x.Git.Files("HEAD")
	var dirs []string
	for _, p := range slices.Concat(files, s.changed) {
		if path.Base(p) != "go.mod" || slices.ContainsFunc(strings.Split(p, "/"), func(e string) bool { return e == "vendor" || e == "testdata" }) {
			continue
		}
		if _, err := x.Files.Read(p); err == nil {
			dirs = append(dirs, path.Dir(p))
		}
	}
	slices.Sort(dirs)
	if dirs = slices.Compact(dirs); len(dirs) == 0 {
		return []string{"."}
	}
	return dirs
}

// goTests is the Go adapter (C19 standard: `go test` with `go list -deps`): a package's tests are affected when a
// changed Go file is in a package its test binary builds from (the module's go.mod or go.sum changed: every
// package of the module). It runs the selected tests of each module of the repository with `go test -json`, in
// the module's folder, and keeps per test the hash of the files it builds from.
func goTests(x sio.IO, s selection) (ran, error) {
	var out ran
	for _, m := range goModules(x, s) {
		r, err := goModuleTests(x, s, m)
		if err != nil {
			return ran{}, err
		}
		out.total += r.total
		out.reused += r.reused
		out.suiteOnly = append(out.suiteOnly, r.suiteOnly...)
		out.tests = append(out.tests, r.tests...)
		if out.left == nil {
			out.left = map[string]string{}
		}
		maps.Copy(out.left, r.left)
	}
	return out, nil
}

// goReach says whether a changed file with no language can touch Go tests: it lies in the folder of a Go module
// (an embedded file, a testdata file; CK3.1 S3). The Go adapter then decides which tests it touches.
func goReach(x sio.IO, changed []string) bool {
	mods := goModules(x, selection{changed: changed})
	return slices.ContainsFunc(changed, func(c string) bool {
		return language(c) == "" && slices.ContainsFunc(mods, func(m string) bool {
			_, err := x.Files.Read(path.Join(m, "go.mod"))
			return err == nil && (m == "." || strings.HasPrefix(c, m+"/"))
		})
	})
}

// goTest is one test function: its package, name, file and line, and whether its file is suite-only (C6).
type goTest struct {
	pkg, name, file string
	line            int
	suiteOnly       bool
}

// goPkg is a package with tests: its import path, the packages its test binary builds from (itself first) and its
// tests.
type goPkg struct {
	ip    string
	deps  []string
	tests []goTest
}

// goModuleTests is goTests for the module in the folder m. The packages of a module's contract suite (modules.yaml)
// run first: a user of the module builds from its suite's result in place of its code (F29: a change that keeps
// the suite's result leaves the users closed).
func goModuleTests(x sio.IO, s selection, m string) (ran, error) {
	r, err := x.Programs.Run("go", inModule(m, goListArgs()), "")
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
	every := s.all || slices.ContainsFunc(s.changed, func(c string) bool {
		b := path.Base(c)
		return (b == "go.mod" || b == "go.sum") && path.Dir(c) == m
	})
	modules, _ := checks.Modules(x.Files)
	var ioSuites []string
	for _, md := range modules {
		if md.IO {
			ioSuites = append(ioSuites, md.Suite)
		}
	}
	data := testdata(x, s, dirs)
	out := ran{left: map[string]string{}}
	var todo []goPkg
	built := map[string][]string{} // per package in todo: the files of the repository its test binary builds from
	for _, ip := range slices.Sorted(maps.Keys(plain)) {
		p := plain[ip]
		tests, err := goTestNames(x, ip, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			return ran{}, err
		}
		for _, t := range tests {
			if t.suiteOnly {
				out.suiteOnly = append(out.suiteOnly, t.file+"::"+t.name)
			}
		}
		if len(tests) == 0 {
			continue
		}
		deps := []string{ip}
		for _, d := range mains[ip].Deps {
			d, _, _ = strings.Cut(d, " ")
			if _, ok := plain[d]; ok && !slices.Contains(deps, d) {
				deps = append(deps, d)
			}
		}
		files := buildFiles(plain, dirs, deps, data[ip])
		touched := every || slices.ContainsFunc(s.changed, func(c string) bool { return slices.Contains(files, c) })
		byID := map[string]goTest{}
		var ids []string
		for _, t := range tests {
			id := t.file + "::" + t.name
			byID[id] = t
			ids = append(ids, id)
		}
		// The AND of the ask and the touched set, then the suite-only filter of a work run (C6).
		c := Choose(s.ask, ids, func(string) bool { return touched }, func(id string) string {
			if s.work && byID[id].suiteOnly {
				return ReasonSuiteOnly
			}
			return ""
		})
		for id, why := range c.Left {
			out.left[id] = why
		}
		var keep []goTest
		for _, id := range c.Run {
			keep = append(keep, byID[id])
		}
		out.total += len(tests)
		if s.work {
			out.total -= len(slices.DeleteFunc(slices.Clone(tests), func(t goTest) bool { return !t.suiteOnly }))
		}
		if len(keep) > 0 {
			todo, built[ip] = append(todo, goPkg{ip, deps, keep}), files
		}
	}
	suiteOK := map[string]bool{} // module name -> its suite passed with its inputs now (absent: not known)
	for len(todo) > 0 {
		group := slices.Clone(goReady(todo, modules, dirs)) // DeleteFunc below clears what it removes
		todo = slices.DeleteFunc(todo, func(g goPkg) bool {
			return slices.ContainsFunc(group, func(r goPkg) bool { return r.ip == g.ip })
		})
		var sel []goTest
		inputs := map[string]string{}
		for _, g := range group {
			var contract bool
			if inputs[g.ip], contract, err = goInputs(x, m, dirs[g.ip], built[g.ip], modules, suiteOK); err != nil {
				return ran{}, err
			}
			for _, t := range g.tests {
				pass := Result{ID: t.file + "::" + t.name, Result: "pass", Inputs: inputs[g.ip]}
				switch {
				case !s.passed[pass]:
					sel = append(sel, t)
				case s.reuse:
					out.tests, out.reused = append(out.tests, pass), out.reused+1
				case !s.fresh:
					sel = append(sel, t)
				case contract: // the ripple stops at a passing contract (DEC-8g, CK3.1 S8)
					out.left[pass.ID] = ReasonContract
				default:
					out.left[pass.ID] = ReasonPassed
				}
			}
		}
		results, took, err := goRun(x, s, m, sel, ioSuites)
		if err != nil {
			return ran{}, err
		}
		for _, t := range sel {
			res := results[t.pkg+"."+t.name]
			if res == "" {
				res = results[t.pkg] // the package did not build, or stopped: its result stands for each test
			}
			if res == "" {
				res = "fail"
			}
			out.tests = append(out.tests, Result{ID: t.file + "::" + t.name, Result: res, Inputs: inputs[t.pkg],
				line: t.line, took: took[t.pkg+"."+t.name]})
		}
		for _, md := range modules {
			if slices.ContainsFunc(group, func(g goPkg) bool {
				return slices.ContainsFunc(g.tests, func(t goTest) bool { return t.file == md.Suite })
			}) {
				suiteOK[md.Name] = !slices.ContainsFunc(out.tests, func(r Result) bool {
					return strings.HasPrefix(r.ID, md.Suite+"::") && r.Result != "pass"
				})
			}
		}
	}
	return out, nil
}

// goReady gives the packages of todo whose test binaries build from no package of another module whose suite is
// still to run: a user runs after the suites it builds from (F29). With none ready (a loop), all of todo.
func goReady(todo []goPkg, modules []checks.Module, dirs map[string]string) []goPkg {
	pending := func(md checks.Module) bool {
		return slices.ContainsFunc(todo, func(g goPkg) bool {
			return slices.ContainsFunc(g.tests, func(t goTest) bool { return t.file == md.Suite })
		})
	}
	var out []goPkg
	for _, g := range todo {
		own, _ := checks.ModuleOf(modules, dirs[g.ip]+"/")
		if !slices.ContainsFunc(g.deps[1:], func(d string) bool {
			md, ok := checks.ModuleOf(modules, dirs[d]+"/")
			return ok && md.Name != own.Name && pending(md)
		}) {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return todo
	}
	return out
}

// goRun runs the tests with `go test -json` in the module folder m and gives the result of each ("<import
// path>.<test>") and of each package. The suites of the I/O modules (ioSuites) reach git and the network; every
// other test runs sealed (C9). Each test runs once: SE does not look for flaky tests, a failed test is a failed
// test (CR-13 #827). In s.dry nothing runs: each test is "pending".
func goRun(x sio.IO, s selection, m string, tests []goTest, ioSuites []string) (map[string]string, map[string]float64,
	error) {
	out, took := map[string]string{}, map[string]float64{}
	if s.dry {
		for _, t := range tests {
			out[t.pkg+"."+t.name] = "pending"
		}
		return out, took, nil
	}
	reach, sealed := []goTest{}, []goTest{}
	for _, t := range tests {
		if slices.Contains(ioSuites, t.file) {
			reach = append(reach, t)
		} else {
			sealed = append(sealed, t)
		}
	}
	both := len(reach) > 0 && len(sealed) > 0
	for _, part := range []struct {
		tests []goTest
		run   func(name string, args []string, stdin string) (sio.Result, error)
	}{{reach, x.Programs.Run}, {sealed, x.Programs.Sealed}} {
		if len(part.tests) == 0 {
			continue
		}
		var pkgs, names []string
		for _, t := range part.tests {
			if !slices.Contains(pkgs, t.pkg) {
				pkgs = append(pkgs, t.pkg)
			}
			if !slices.Contains(names, t.name) {
				names = append(names, t.name)
			}
		}
		args := []string{"test", "-json", "-count=1"}
		if s.work || both {
			args = append(args, "-run", runOnly(names))
		}
		r, err := part.run("go", inModule(m, append(args, pkgs...)), "")
		if err != nil {
			return nil, nil, err
		}
		res, secs := goResults(r.Stdout)
		maps.Copy(out, res)
		maps.Copy(took, secs)
	}
	return out, took, nil
}

// runOnly is the -run pattern of go test for the tests named.
func runOnly(names []string) string { return "^(" + strings.Join(names, "|") + ")$" }

// goTestNames gives the test functions of a package's test files in the folder dir: `func TestXxx(t *testing.T)`.
// A file with the line `se: suite-only` holds suite-only tests (C6).
func goTestNames(x sio.IO, pkg, dir string, files []string) ([]goTest, error) {
	var out []goTest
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
		only := suiteOnly.Match(b)
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if ok && fn.Recv == nil && isTestName(fn.Name.Name) && len(fn.Type.Params.List) == 1 {
				out = append(out, goTest{pkg, fn.Name.Name, p, fset.Position(fn.Pos()).Line, only})
			}
		}
	}
	slices.SortFunc(out, func(a, b goTest) int { return strings.Compare(a.name, b.name) })
	return out, nil
}

// suiteOnly is the line that marks a test file suite-only (C6).
var suiteOnly = regexp.MustCompile(`(?m)^\s*(//|#)\s*se: suite-only\s*$`)

// isTestName: Test, or Test and a name that does not start with a lower-case letter (the `go test` rule).
func isTestName(n string) bool {
	rest, ok := strings.CutPrefix(n, "Test")
	if !ok {
		return false
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(r)
}

// goInputs is the hash of the files built, which the test binary of the package in the folder dir builds from: the Go files of the module's packages it
// builds from, the test files and testdata of the package under test, the files they embed, and go.mod and go.sum
// of the module in the folder m. A package of another module of modules.yaml whose suite passed counts as that
// suite's file (F29, DEC-8g): contract says whether one did.
func goInputs(x sio.IO, m, dir string, built []string, modules []checks.Module, suiteOK map[string]bool) (
	sum string, contract bool, err error) {
	files := []string{path.Join(m, "go.mod"), path.Join(m, "go.sum")}
	own, _ := checks.ModuleOf(modules, dir+"/")
	for _, f := range built {
		md, ok := checks.ModuleOf(modules, f)
		if ok && md.Name != own.Name && suiteOK[md.Name] && !strings.HasPrefix(f, dir+"/") {
			files, contract = append(files, md.Suite), true
			continue
		}
		files = append(files, f)
	}
	slices.Sort(files)
	var b strings.Builder
	for _, p := range slices.Compact(files) {
		data, err := x.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return "", false, err
		}
		fmt.Fprintf(&b, "%s\x00%s\x00", p, hash(data))
	}
	return hash([]byte(b.String())), contract, nil
}

// buildFiles gives the files of the repository the test binary of deps[0] builds from or reads: the Go files and
// embedded files of the packages deps, and the test files, test embeds and testdata files of the package under
// test (CK3.1 S3: a change among them touches its tests).
func buildFiles(plain map[string]goPackage, dirs map[string]string, deps []string, testdata []string) []string {
	var out []string
	for i, d := range deps {
		p := plain[d]
		names := slices.Concat(p.GoFiles, p.EmbedFiles)
		if i == 0 {
			names = slices.Concat(names, p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles)
		}
		for _, n := range names {
			out = append(out, path.Join(dirs[d], n))
		}
	}
	return append(out, testdata...)
}

// testdata gives per package the files of its testdata folder: committed at HEAD, or changed.
func testdata(x sio.IO, s selection, dirs map[string]string) map[string][]string {
	committed, _ := x.Git.Files("HEAD")
	out := map[string][]string{}
	for _, f := range slices.Concat(committed, s.changed) {
		for ip, dir := range dirs {
			if strings.HasPrefix(f, path.Join(dir, "testdata")+"/") && !slices.Contains(out[ip], f) {
				out[ip] = append(out[ip], f)
			}
		}
	}
	return out
}

// goResults reads `go test -json`, one event a line: the result of each top-level test ("<import path>.<test>")
// and of each package ("<import path>"): pass, fail or skip; a fail stays a fail. A line that is not an event is left out.
// took gives the seconds of each top-level test (Elapsed).
func goResults(stdout string) (out map[string]string, took map[string]float64) {
	out, took = map[string]string{}, map[string]float64{}
	for _, l := range strings.Split(stdout, "\n") {
		var e struct {
			Action, Package, Test string
			Elapsed               float64
		}
		if json.Unmarshal([]byte(l), &e) != nil || e.Action != "pass" && e.Action != "fail" && e.Action != "skip" ||
			strings.Contains(e.Test, "/") {
			continue
		}
		id := e.Package
		if e.Test != "" {
			id += "." + e.Test
		}
		if out[id] != "fail" {
			out[id] = e.Action
		}
		took[id] += e.Elapsed
	}
	return out, took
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
