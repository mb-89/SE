package testsel

import (
	"cmp"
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
func goModules(x sio.IO, changed []string) []string {
	files, _ := x.VCS.Files("HEAD")
	var dirs []string
	for _, p := range slices.Concat(files, changed) {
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
	for _, m := range goModules(x, s.changed) {
		r, err := goModuleTests(x, s, m)
		if err != nil {
			return ran{}, err
		}
		out.add(r)
	}
	return out, nil
}

// goReach says whether a changed file with no language can touch Go tests: it lies in the folder of a Go module
// (an embedded file, a testdata file; CK3.1 S3). The Go adapter then decides which tests it touches.
func goReach(x sio.IO, changed []string) bool {
	mods := goModules(x, changed)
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

// id is the test's id: "<file>::<Test>".
func (t goTest) id() string { return t.file + "::" + t.name }

// key is the test's key in a goReport: "<import path>.<Test>".
func (t goTest) key() string { return t.pkg + "." + t.name }

// goPkg is a package with tests: its import path, the packages its test binary builds from (itself first) and its
// tests.
type goPkg struct {
	ip    string
	deps  []string
	tests []goTest
}

// runs says whether the package runs a test of the suite file.
func (g goPkg) runs(suite string) bool {
	return slices.ContainsFunc(g.tests, func(t goTest) bool { return t.file == suite })
}

// goPackages reads `go list` of the module in the folder m: its packages as built for use, by import path, the test
// binary of each package with tests, by the package's import path, and the folder of each in the repository.
func goPackages(x sio.IO, m string) (plain, mains map[string]goPackage, dirs map[string]string, err error) {
	r, err := x.Programs.Run("go", inModule(m, goListArgs()), "")
	if err != nil {
		return nil, nil, nil, err
	}
	if r.Exit != 0 {
		return nil, nil, nil, fmt.Errorf("go list: %s", strings.TrimSpace(r.Stderr))
	}
	pkgs, err := decodeAll[goPackage](r.Stdout)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("go list: %w", err)
	}
	plain, mains, dirs = map[string]goPackage{}, map[string]goPackage{}, map[string]string{}
	for _, p := range pkgs {
		under, isMain := strings.CutSuffix(p.ImportPath, ".test")
		switch {
		case p.ForTest != "":
		case isMain:
			mains[under] = p
		case !p.Standard:
			if dir, err := x.Files.Rel(p.Dir); err == nil { // else a package outside the repository (the module cache)
				plain[p.ImportPath], dirs[p.ImportPath] = p, dir
			}
		}
	}
	return plain, mains, dirs, nil
}

// goDeps gives the packages of the module that the test binary of the package ip builds from: itself first.
func goDeps(plain, mains map[string]goPackage, ip string) []string {
	deps := []string{ip}
	for _, d := range mains[ip].Deps {
		d, _, _ = strings.Cut(d, " ")
		if _, ok := plain[d]; ok && !slices.Contains(deps, d) {
			deps = append(deps, d)
		}
	}
	return deps
}

// goModuleTests is goTests for the module in the folder m. The packages of a module's contract suite (modules.yaml)
// run first: a user of the module builds from its suite's result in place of its code (F29: a change that keeps
// the suite's result leaves the users closed). A suite that does not run in this call holds by its kept results
// (CK3.2, keptContracts).
func goModuleTests(x sio.IO, s selection, m string) (ran, error) {
	plain, mains, dirs, err := goPackages(x, m)
	if err != nil {
		return ran{}, err
	}
	every := s.all || slices.ContainsFunc(s.changed, func(c string) bool {
		b := path.Base(c)
		return (b == "go.mod" || b == "go.sum") && path.Dir(c) == m
	})
	modules, err := checks.Modules(x.Files) // for the order of the runs: with no list, all at once
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return ran{}, err
	}
	data := testdata(x, s, dirs)
	out := ran{left: map[string]string{}, skipped: map[string]string{}}
	var todo []goPkg
	built := map[string][]string{} // per package with tests: the files of the repository its test binary builds from
	known := map[string][]goTest{} // per package with tests: its tests
	for _, ip := range slices.Sorted(maps.Keys(plain)) {
		p := plain[ip]
		tests, err := goTestNames(x, ip, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			return ran{}, err
		}
		if len(tests) == 0 {
			continue
		}
		deps := goDeps(plain, mains, ip)
		built[ip], known[ip] = buildFiles(plain, dirs, deps, data[ip]), tests
		touched := every || slices.ContainsFunc(s.changed, func(c string) bool { return slices.Contains(built[ip], c) })
		byID := map[string]goTest{}
		var ids []string
		for _, t := range tests {
			byID[t.id()], ids = t, append(ids, t.id())
			if t.suiteOnly {
				out.suiteOnly = append(out.suiteOnly, t.id())
			}
			if !t.suiteOnly || !s.work { // a work run does not know the suite-only tests
				out.total++
			}
		}
		// The AND of the ask and the touched set, then the suite-only filter of a work run (C6).
		c := Choose(s.ask, ids, func(string) bool { return touched }, func(id string) string {
			if s.work && byID[id].suiteOnly {
				return ReasonSuiteOnly
			}
			return ""
		})
		maps.Copy(out.left, c.Left)
		g := goPkg{ip: ip, deps: deps}
		for _, id := range c.Run {
			g.tests = append(g.tests, byID[id])
		}
		if len(g.tests) > 0 {
			todo = append(todo, g)
		}
	}
	suiteOK := map[string]bool{} // module name -> its suite passes for its inputs now, in this call or kept (absent: not known)
	if err := keptContracts(x, s, m, modules, todo, known, dirs, built, suiteOK); err != nil {
		return ran{}, err
	}
	for len(todo) > 0 {
		group := slices.Clone(goReady(todo, modules, dirs)) // DeleteFunc below clears what it removes
		todo = slices.DeleteFunc(todo, func(g goPkg) bool {
			return slices.ContainsFunc(group, func(r goPkg) bool { return r.ip == g.ip })
		})
		var sel []goTest
		inputs := map[string]string{}
		for _, g := range group {
			sum, contract, err := goInputs(x, m, dirs[g.ip], built[g.ip], modules, suiteOK)
			if err != nil {
				return ran{}, err
			}
			inputs[g.ip] = sum
			for _, t := range g.tests {
				pass := Result{ID: t.id(), Result: "pass", Inputs: sum}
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
		report, err := goRun(x, s, m, sel, modules)
		if err != nil {
			return ran{}, err
		}
		for _, t := range sel {
			res, text := report.of(t)
			if res == "skip" && report.result[t.key()] == "" {
				out.skipped[t.id()] = "go gave no result for it"
			}
			out.tests = append(out.tests, Result{ID: t.id(), Result: res, Inputs: inputs[t.pkg], line: t.line, out: text})
			for id, why := range report.skipped {
				if rest, ok := strings.CutPrefix(id, t.key()); ok && (rest == "" || rest[0] == '/') {
					out.skipped[t.id()+rest] = why
				}
			}
		}
		for _, md := range modules {
			if slices.ContainsFunc(group, func(g goPkg) bool { return g.runs(md.Suite) }) {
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
	var out []goPkg
	for _, g := range todo {
		own, _ := checks.ModuleOf(modules, dirs[g.ip]+"/")
		if !slices.ContainsFunc(g.deps[1:], func(d string) bool {
			md, ok := checks.ModuleOf(modules, dirs[d]+"/")
			return ok && md.Name != own.Name && slices.ContainsFunc(todo, func(g goPkg) bool { return g.runs(md.Suite) })
		}) {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return todo
	}
	return out
}

// RealVar is the variable that asks for the tests of the real modules: "1" for them too. Its tests reach git and the
// network, so with it no test runs sealed.
const RealVar = "SE_REAL"

// maxPattern is the length of the -run pattern after which the next package gets a `go test` of its own: Windows
// takes a command line of at most 32,767 characters.
const maxPattern = 8000

// goRun runs the tests with `go test -json` in the module folder m and gives its report. The suites of the I/O
// modules reach git and the network; every other test runs sealed (C9). Each test runs once: SE does not look for
// flaky tests, a failed test is a failed test (CR-13 #827). In s.dry nothing runs: each test is "pending".
func goRun(x sio.IO, s selection, m string, tests []goTest, modules []checks.Module) (goReport, error) {
	out := newGoReport()
	var reach, sealed []goTest
	for _, t := range tests {
		switch {
		case s.dry:
			out.result[t.key()] = "pending"
		case x.Env[RealVar] == "1" || slices.ContainsFunc(modules, func(md checks.Module) bool { return md.IO && md.Suite == t.file }):
			reach = append(reach, t)
		default:
			sealed = append(sealed, t)
		}
	}
	both := len(reach) > 0 && len(sealed) > 0
	runs := []func(name string, args []string, stdin string) (sio.Result, error){x.Programs.Run, x.Programs.Sealed}
	for i, part := range [][]goTest{reach, sealed} {
		for len(part) > 0 {
			var pkgs, names []string
			size, n := 0, 0
			for ; n < len(part); n++ {
				t := part[n]
				if !slices.Contains(pkgs, t.pkg) {
					if (s.work || both) && size > maxPattern {
						break
					}
					pkgs = append(pkgs, t.pkg)
				}
				if !slices.Contains(names, t.name) {
					names, size = append(names, t.name), size+len(t.name)+1
				}
			}
			part = part[n:]
			args := []string{"test", "-json", "-count=1"}
			if s.work || both {
				args = append(args, "-run", "^("+strings.Join(names, "|")+")$")
			}
			args = append(args, pkgs...)
			if s.update {
				args = append(args, "-args", "-update")
			}
			r, err := runs[i]("go", inModule(m, args), "")
			if err != nil {
				return out, err
			}
			out.read(r)
		}
	}
	return out, nil
}

// goTestNames gives the test functions of a package's test files in the folder dir: `func TestXxx(t *testing.T)`,
// Test or Test and a name that does not start with a lower-case letter (the `go test` rule). A file with the line
// `se: suite-only` holds suite-only tests (C6).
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
			if !ok || fn.Recv != nil || len(fn.Type.Params.List) != 1 {
				continue
			}
			if fn.Name.Name == "TestMain" && takesM(fn) {
				continue
			}
			rest, test := strings.CutPrefix(fn.Name.Name, "Test")
			if r, _ := utf8.DecodeRuneInString(rest); test && (rest == "" || !unicode.IsLower(r)) {
				out = append(out, goTest{pkg, fn.Name.Name, p, fset.Position(fn.Pos()).Line, only})
			}
		}
	}
	slices.SortFunc(out, func(a, b goTest) int { return strings.Compare(a.name, b.name) })
	return out, nil
}

// takesM says whether the function takes a *testing.M: the TestMain of its package, no test.
func takesM(fn *ast.FuncDecl) bool {
	p, _ := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if p == nil {
		return false
	}
	sel, ok := p.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "M"
}

// suiteOnly is the line that marks a test file suite-only (C6).
var suiteOnly = regexp.MustCompile(`(?m)^\s*(//|#)\s*se: suite-only\s*$`)

// goInputs is the hash of the files built, which the test binary of the package in the folder dir builds from: the
// Go files of the module's packages it builds from, the test files and testdata of the package under test, the
// files they embed, and go.mod and go.sum of the module in the folder m. A package of another module of
// modules.yaml whose suite passed counts as that suite's file (F29, DEC-8g): contract says whether one did.
func goInputs(x sio.IO, m, dir string, built []string, modules []checks.Module, suiteOK map[string]bool) (
	sum string, contract bool, err error) {
	files := []string{path.Join(m, "go.mod"), path.Join(m, "go.sum")}
	own, _ := checks.ModuleOf(modules, dir+"/")
	for _, f := range built {
		if md, ok := checks.ModuleOf(modules, f); ok && md.Name != own.Name && suiteOK[md.Name] && !strings.HasPrefix(f, dir+"/") {
			f, contract = md.Suite, true
		}
		files = append(files, f)
	}
	slices.Sort(files)
	sum, err = filesHash(x.Files, slices.Compact(files))
	if v := x.Env[RealVar]; v != "" { // a pass without the real modules is no pass with them
		sum = hash([]byte(sum + " " + RealVar + "=" + v))
	}
	return sum, contract, err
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
	committed, _ := x.VCS.Files("HEAD")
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

// goReport is what `go test -json` says. The keys are "<import path>.<Test>" and "<import path>": result holds pass,
// fail or skip, output what the test printed with its cases. skipped holds the reason of each skipped test and case.
type goReport struct {
	result, skipped map[string]string
	output          map[string][]string
	failed          map[string]bool // the packages with a failed test
	stderr          string
}

func newGoReport() goReport {
	return goReport{map[string]string{}, map[string]string{}, map[string][]string{}, map[string]bool{}, ""}
}

// read adds the answer r of one run, one event a line. A fail stays a fail. A line that is not an event is left out.
func (g *goReport) read(r sio.Result) {
	g.stderr += r.Stderr
	builds := map[string][]string{} // what the build of a package printed
	for _, l := range strings.Split(r.Stdout, "\n") {
		var e struct{ Action, Package, Test, Output, ImportPath, FailedBuild string }
		if json.Unmarshal([]byte(l), &e) != nil {
			continue
		}
		top, _, _ := strings.Cut(e.Test, "/")
		id, key := e.Package+"."+e.Test, strings.TrimSuffix(e.Package+"."+top, ".")
		switch e.Action {
		case "build-output":
			builds[e.ImportPath] = append(builds[e.ImportPath], e.Output)
		case "output":
			g.output[key] = append(g.output[key], e.Output)
			if top != e.Test {
				g.output[id] = append(g.output[id], e.Output)
			}
		case "pass", "fail", "skip":
			if e.Action == "skip" && e.Test != "" {
				g.skipped[id] = skipReason(g.output[id])
			}
			if top != e.Test {
				continue
			}
			if g.result[key] != "fail" {
				g.result[key] = e.Action
			}
			if e.Action == "fail" && e.Test != "" {
				g.failed[e.Package] = true
			} else if e.Action == "fail" {
				g.output[key] = append(g.output[key], builds[e.FailedBuild]...)
			}
		}
	}
}

// of gives the result of the test and, for a fail, what it printed. A failed package fails its test when the test has
// no result (it did not build, or stopped), and when no test of it failed (a TestMain). A test with no result in a
// package that passed did not run: a skip.
func (g goReport) of(t goTest) (result, out string) {
	result, text := g.result[t.key()], g.output[t.key()]
	pkg := cmp.Or(g.result[t.pkg], result, "fail")
	switch {
	case pkg == "fail" && (result == "" || result == "pass" && !g.failed[t.pkg]):
		result, text = "fail", slices.Concat(text, g.output[t.pkg])
	case result == "":
		result = "skip"
	}
	if result != "fail" {
		return result, ""
	}
	return result, cmp.Or(strings.Join(text, ""), g.stderr)
}

// goPlace is the place that go puts before the text of a test: "real_test.go:14: ".
var goPlace = regexp.MustCompile(`^\S+\.go:\d+: `)

// skipReason gives the text of t.Skip from what the test printed: the last text with a place.
func skipReason(lines []string) string {
	for _, l := range slices.Backward(lines) {
		if l = strings.TrimSpace(l); goPlace.MatchString(l) {
			return goPlace.ReplaceAllString(l, "")
		}
	}
	return "no reason given"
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

// The contract shortcut (F29, DEC-8g, CK3.1 S8, CK3.2): a user of a module of modules.yaml builds from the module's
// contract suite in place of its code while the suite holds. Then a change to the module that keeps the suite's
// result leaves its users closed.

// keptContracts sets held for each module whose suite does not run in this call (no package of todo holds it) and
// holds by its kept results (C2): each test of the suite has a kept pass for its inputs now (C5). A suite's inputs
// can go through the contract of another module, so the rule repeats until nothing changes. The suite is never
// added to the ask (C3).
func keptContracts(x sio.IO, s selection, m string, modules []checks.Module, todo []goPkg,
	tests map[string][]goTest, dirs map[string]string, files map[string][]string, held map[string]bool) error {
	for changed := len(s.passed) > 0; changed; {
		changed = false
		for _, md := range modules {
			if held[md.Name] || md.Suite == "" || slices.ContainsFunc(todo, func(g goPkg) bool { return g.runs(md.Suite) }) {
				continue
			}
			for ip, ts := range tests { // the package of the module's suite file
				suite := slices.DeleteFunc(slices.Clone(ts), func(t goTest) bool { return t.file != md.Suite })
				if dirs[ip] != path.Dir(md.Suite) || len(suite) == 0 {
					continue
				}
				sum, _, err := goInputs(x, m, dirs[ip], files[ip], modules, held)
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(suite, func(t goTest) bool { return !s.passed[Result{ID: t.id(), Result: "pass", Inputs: sum}] }) {
					held[md.Name], changed = true, true
				}
				break
			}
		}
	}
	return nil
}
