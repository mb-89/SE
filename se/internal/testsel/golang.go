package testsel

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	sio "se/internal/io"
)

// goPackage is one package as `go list -json` gives it.
type goPackage struct {
	ImportPath, Name, Dir, ForTest              string
	Standard                                    bool
	Deps, GoFiles, TestGoFiles, XTestGoFiles    []string
	Imports, TestImports, XTestImports          []string
	EmbedFiles, TestEmbedFiles, XTestEmbedFiles []string
	// What the //go:embed lines name.
	EmbedPatterns, TestEmbedPatterns, XTestEmbedPatterns []string
	Error                                                *struct{ Err string }
	DepsErrors                                           []struct{ Err string }
	// The other files of its folder that a build can take: cgo, C and assembler, and the Go files that this system or
	// its cgo leaves out (a sealed run has no cgo, go list has).
	CgoFiles, IgnoredGoFiles, CFiles, CXXFiles, MFiles, HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles []string
}

// sources gives the names of the files that a build of the package takes.
func (p goPackage) sources() []string {
	return slices.Concat(p.GoFiles, p.EmbedFiles, p.CgoFiles, p.IgnoredGoFiles, p.CFiles, p.CXXFiles, p.MFiles, p.HFiles,
		p.FFiles, p.SFiles, p.SwigFiles, p.SwigCXXFiles, p.SysoFiles)
}

// goListArgs list every package of the module with its tests and what each test binary builds from (C19: `go list
// -deps`). Go must not ask git for the state of the repository: nothing here reads it.
func goListArgs() []string {
	return []string{"list", "-buildvcs=false", "-deps", "-test", "-json=ImportPath,Name,Dir,Standard,ForTest,Deps,Imports,TestImports,XTestImports,GoFiles,TestGoFiles,XTestGoFiles," +
		"EmbedFiles,TestEmbedFiles,XTestEmbedFiles,EmbedPatterns,TestEmbedPatterns,XTestEmbedPatterns,CgoFiles,IgnoredGoFiles,CFiles,CXXFiles,MFiles,HFiles,FFiles,SFiles," +
		"SwigFiles,SwigCXXFiles,SysoFiles", "./..."}
}

// goBuildArgs compile the packages and their tests, and give the error of each one that does not build.
func goBuildArgs(pkgs []string) []string {
	return append([]string{"list", "-e", "-export", "-test", "-json=ImportPath,ForTest,Error"}, pkgs...)
}

// inModule gives the go command's arguments run in the module folder dir (`go -C <dir>`; "." runs in the root).
func inModule(dir string, args []string) []string {
	if dir == "." {
		return args
	}
	return append([]string{"-C", dir}, args...)
}

// goListAllArgs is goListArgs for a module that go does not list whole: each package that go can list, with the faults.
func goListAllArgs() []string {
	args := slices.Insert(goListArgs(), 1, "-e")
	i := slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "-json=") })
	args[i] += ",Error,DepsErrors"
	return args
}

// goModules gives the folders of the Go modules of the repository: each folder with a go.mod, committed or changed,
// but under vendor/ or testdata/ (Go reads no module there). None: the root, where go names the missing go.mod. An error: git lists no
// file, or a go.mod does not read, so nobody knows the modules.
func goModules(x sio.IO, changed []string) ([]string, error) {
	files, err := x.VCS.Files("HEAD")
	if err != nil {
		if _, none := x.VCS.Tip("HEAD"); !errors.Is(none, sio.ErrNotFound) { // else there is no commit yet
			return nil, err
		}
	}
	var dirs []string
	for _, p := range slices.Concat(files, changed) {
		if path.Base(p) != "go.mod" || oneOff(p) || slices.ContainsFunc(strings.Split(p, "/"), func(e string) bool { return e == "vendor" || e == "testdata" }) {
			continue
		}
		switch there, err := isModule(x, path.Dir(p)); {
		case err != nil:
			return nil, err
		case there:
			dirs = append(dirs, path.Dir(p))
		}
	}
	slices.Sort(dirs)
	if dirs = slices.Compact(dirs); len(dirs) == 0 {
		return []string{"."}, nil
	}
	return dirs, nil
}

// moduleOf gives the folder of the Go module that holds the folder dir: the deepest of mods above it; "." when none is.
func moduleOf(mods []string, dir string) string {
	best := "."
	for _, m := range mods {
		if (dir == m || strings.HasPrefix(dir, m+"/")) && (best == "." || len(m) > len(best)) {
			best = m
		}
	}
	return best
}

// noRead is the error of a file that is there and does not read.
type noRead struct {
	file string
	error
}

func (e noRead) Error() string { return "cannot read " + e.file + ": " + e.error.Error() }

func (e noRead) Unwrap() error { return e.error }

// isModule says whether the folder m has a go.mod that SE may read. An error: it does not read, which is not the same as none.
func isModule(x sio.IO, m string) (bool, error) {
	p := path.Join(m, "go.mod")
	_, err := x.Files.Read(p)
	if err == nil || errors.Is(err, sio.ErrNotFound) || errors.As(err, new(*sio.Refused)) {
		return err == nil, nil
	}
	return false, noRead{p, err}
}

// moduleFiles gives the paths of the files that rule the build of every package of the module in the folder m: its
// go.mod and go.sum, and a go.work of its folder or of one above.
func moduleFiles(m string) []string {
	out := []string{path.Join(m, "go.mod"), path.Join(m, "go.sum")}
	for d := m; ; d = path.Dir(d) {
		out = append(out, path.Join(d, "go.work"), path.Join(d, "go.work.sum"))
		if d == "." {
			return out
		}
	}
}

// goTests is the Go adapter (C19 standard: `go test` with `go list -deps`): a package's tests are affected when a
// declaration that it uses changed (reached; one of moduleFiles changed: every test of the module).
// It runs the selected tests of each module of the repository with `go test -json`, in the module's folder, and keeps
// per test the hash of the files it builds from. A file that changes meanwhile takes from a result what it says of the
// files (goModuleTests, and here of the rest of the tree): nobody knows which content the test read.
func goTests(x sio.IO, s selection) (ran, error) {
	var out ran
	if !s.dry {
		s.loose, s.whole = treeHashes(x)
		defer func() {
			loose, whole := treeHashes(x)
			for i, r := range out.tests {
				if r.Rest != loose && r.Rest != whole {
					out.tests[i].Rest = ""
				}
			}
		}()
	}
	mods, err := goModules(x, s.changed)
	if err != nil {
		return out, err
	}
	var failed failures
	for _, m := range mods { // one that go cannot list hides no test of another one
		r, err := goModuleTests(x, s, m, mods)
		out.add(r)
		if err != nil {
			failed = append(failed, err)
		}
		if errors.As(err, new(noStart)) || errors.Is(err, sio.ErrNotInstalled) || errors.Is(err, sio.ErrNotImplemented) || errors.As(err, new(Broke)) {
			break // nor does it for another one
		}
	}
	switch len(failed) {
	case 0:
		return out, nil
	case 1:
		return out, failed[0]
	}
	return out, failed
}

// failures are the errors of several modules.
type failures []error

func (f failures) Error() string {
	var out []string
	for _, e := range f {
		out = append(out, e.Error())
	}
	return strings.Join(out, "; ")
}

func (f failures) Unwrap() []error { return f }

// loud gives the error without what only says that the tree is in the middle of an edit (unlisted): the edits after an edit bring that in
// order. nil: it says no more.
func loud(err error) error {
	if f := (failures{}); errors.As(err, &f) {
		var out failures
		for _, e := range f {
			if loud(e) != nil {
				out = append(out, e)
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}
	if errors.As(err, new(unlisted)) {
		return nil
	}
	return err
}

// goReach says whether a changed file that is not Go's can touch Go tests: it lies in the folder of a Go module (an
// embedded file, a testdata file, a C file; CK3.1 S3), or a Go test names it, wherever it lies. The Go adapter then decides which
// tests it touches. An error: git lists no file, or a go.mod does not read, so nobody knows whether there is a module.
func goReach(x sio.IO, changed []string) (bool, error) {
	in, err := anyModule(x, changed, func(m string) bool {
		return slices.ContainsFunc(changed, func(c string) bool { return m == "." || strings.HasPrefix(c, m+"/") })
	})
	if in || err != nil {
		return in, err
	}
	if there, err := anyModule(x, changed, func(string) bool { return true }); !there || err != nil {
		return false, err
	}
	return testsName(x, changed)
}

// testsName says whether a Go test can name one of the changed files: its text has the name of the file, a line "se: reads" covers
// it, or its code names a folder that holds it (opened).
func testsName(x sio.IO, changed []string) (bool, error) {
	tests, err := x.VCS.Files("HEAD")
	if err != nil {
		if _, none := x.VCS.Tip("HEAD"); errors.Is(none, sio.ErrNotFound) { // there is no commit yet
			return false, nil
		}
		return false, err
	}
	for _, p := range tests {
		if !strings.HasSuffix(p, "_test.go") || oneOff(p) {
			continue
		}
		b, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue
		}
		if err != nil {
			return false, err
		}
		reads := readsOf(p, b)
		if bytes.Contains(b, []byte(`"..`)) {
			if f, err := parser.ParseFile(token.NewFileSet(), p, b, parser.SkipObjectResolution); err == nil {
				if named := opened(path.Dir(p), f, reads); slices.ContainsFunc(changed, func(c string) bool {
					return slices.ContainsFunc(named, func(n string) bool { return names(n, c) })
				}) {
					return true, nil
				}
			}
		}
		for _, c := range changed {
			if bytes.Contains(b, []byte(path.Base(c))) || slices.ContainsFunc(reads, func(r string) bool { return covers(r, c) }) {
				return true, nil
			}
		}
	}
	return false, nil
}

// anyModule says whether one of the Go modules of the repository is one that is wanted.
func anyModule(x sio.IO, changed []string, wanted func(m string) bool) (bool, error) {
	mods, err := goModules(x, changed)
	if err != nil {
		return false, err
	}
	for _, m := range mods { // the root stands there also with no go.mod
		if there, err := isModule(x, m); err != nil || there && wanted(m) {
			return err == nil, err
		}
	}
	return false, nil
}

// goTest is one test function (a Test, a Fuzz function, or an Example with an output): its package, name, file and line, and whether its file is suite-only (C6).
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

// runs says whether the package runs a test of one of the suite files.
func (g goPkg) runs(suites ...string) bool {
	return slices.ContainsFunc(g.tests, func(t goTest) bool { return slices.Contains(suites, t.file) })
}

// noStart is the error of a program that did not start: another tree would not help.
type noStart struct{ error }

func (e noStart) Unwrap() error { return e.error }

// unlisted is the error of a tree that go cannot list, as in the middle of an edit: an import of a package that comes next.
type unlisted struct{ said string }

func (u unlisted) Error() string { return "go list: " + u.said }

// inCode is a place in a Go file, as go names it before what is wrong there. Any other error of go list is none of an edit that goes on,
// as a go.mod that needs an update, or a crash with its trace: no edit of a Go file ends it.
var inCode = regexp.MustCompile(`(?m)^\S.*\.go:\d+(:\d+)?: `)

// goPackages reads `go list` of the module in the folder m: its packages as built for use, by import path, the test
// binary of each package with tests, by the package's import path, and the folder of each in the repository.
func goPackages(x sio.IO, m string) (plain, mains map[string]goPackage, dirs map[string]string, err error) {
	r, err := x.Programs.Run("go", inModule(m, goListArgs()), "")
	if err != nil {
		return nil, nil, nil, noStart{err}
	}
	var fault error = unlisted{strings.TrimSpace(r.Stderr)}
	if !inCode.MatchString(r.Stderr) {
		fault = errors.New(fault.Error())
	}
	asked := r.Exit != 0 && slices.ContainsFunc(below(x.Files, sio.ScriptsDir, maxDepth), func(p string) bool { return path.Ext(p) == ".go" })
	if asked { // the fault can be of a one-off script: go has no word that leaves out a folder
		if r, err = x.Programs.Run("go", inModule(m, goListAllArgs()), ""); err != nil {
			return nil, nil, nil, noStart{err}
		}
	}
	if r.Exit != 0 {
		return nil, nil, nil, fault
	}
	pkgs, err := decodeAll[goPackage](r.Stdout)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("go list: %w", err)
	}
	if asked && slices.ContainsFunc(pkgs, func(p goPackage) bool {
		dir, err := x.Files.Rel(p.Dir)
		return p.Dir != "" && err == nil && !oneOff(dir+"/") && (p.Error != nil || len(p.DepsErrors) > 0)
	}) {
		return nil, nil, nil, fault
	}
	plain, mains, dirs = map[string]goPackage{}, map[string]goPackage{}, map[string]string{}
	for _, p := range pkgs {
		under, isMain := strings.CutSuffix(p.ImportPath, ".test")
		switch {
		case p.ForTest != "":
		case isMain:
			mains[under] = p
		case !p.Standard:
			if dir, err := x.Files.Rel(p.Dir); err == nil && !oneOff(dir+"/") { // else a package outside the repository (the module cache)
				plain[p.ImportPath], dirs[p.ImportPath] = p, dir
			}
		}
	}
	return plain, mains, dirs, nil
}

// goDeps gives the packages of the module that the package ip and its test binary build from: itself first.
func goDeps(plain, mains map[string]goPackage, ip string) []string {
	deps := []string{ip}
	for _, d := range slices.Concat(plain[ip].Deps, mains[ip].Deps) {
		d, _, _ = strings.Cut(d, " ")
		if _, ok := plain[d]; ok && !slices.Contains(deps, d) {
			deps = append(deps, d)
		}
	}
	return deps
}

// goneFiles gives, for each changed file that is gone, the folder of the package it was part of: the nearest one at
// or above it, for go list names only the files that are there.
func goneFiles(x sio.IO, changed []string, dirs map[string]string) map[string]string {
	folders := slices.Collect(maps.Values(dirs))
	out := map[string]string{}
	for _, c := range changed {
		if _, err := x.Files.Read(c); !errors.Is(err, sio.ErrNotFound) {
			continue
		}
		d := path.Dir(c)
		for d != "." && !slices.Contains(folders, d) {
			d = path.Dir(d)
		}
		out[c] = d
	}
	return out
}

// goModuleTests is goTests for the module in the folder m. The packages of a module's contract suite (partsOf)
// run first: a change that keeps the suite's result leaves the users of the module closed (F29.c). A suite that does not
// run in this call holds by its kept results (CK3.2, keptContracts). mods are all module folders: with a go.work, go list -deps
// also gives the packages of the other modules that m builds from. They count as built, and their tests run in their own module only.
func goModuleTests(x sio.IO, s selection, m string, mods []string) (ran, error) {
	list := goPackages
	if s.kept != nil {
		list = func(x sio.IO, m string) (_, _ map[string]goPackage, _ map[string]string, _ error) {
			return s.kept.packages(x, m, s.changed)
		}
	}
	plain, mains, dirs, err := list(x, m)
	if err != nil {
		return ran{}, err
	}
	every := s.all && len(s.ask.Names) == 0 || slices.ContainsFunc(s.changed, func(c string) bool {
		return slices.Contains(moduleFiles(m), c)
	})
	modules, err := partsOf(x, s.changed) // for the order of the runs: with none, all at once
	if err != nil {
		return ran{}, err
	}
	data, gone := testdata(x, s, dirs), goneFiles(x, s.changed, dirs)
	out := ran{left: map[string]string{}, skipped: map[string]string{}}
	var todo []goPkg
	built := map[string][]string{} // per package with tests: the files of the repository its test binary builds from
	known := map[string][]goTest{} // per package with tests: its tests
	touch := map[string][]string{} // per package: the changed files that it is built from
	var cs []candidate             // the packages with tests
	rest := map[string]string{}    // per package with tests: the hash of what its tests can read beside those files
	leaving := map[string]bool{}   // per package that only a test builds from: whether its code leaves the folder
	var build []string             // the packages to compile, because no test does
	order := slices.DeleteFunc(slices.Sorted(maps.Keys(plain)), func(ip string) bool { return moduleOf(mods, dirs[ip]) != m })
	for _, ip := range order {
		p := plain[ip]
		tests, leaves, reads, err := goTestNames(x, ip, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			return ran{}, err
		}
		deps := goDeps(plain, mains, ip)
		files := buildFiles(plain, dirs, deps, data[ip])
		for _, c := range s.changed {
			was, isGone := gone[c]
			if slices.Contains(files, c) || isGone && (was == dirs[ip] || !strings.HasSuffix(c, "_test.go") &&
				slices.ContainsFunc(deps, func(d string) bool { return dirs[d] == was })) {
				touch[ip] = append(touch[ip], c)
			}
		}
		if len(tests) == 0 {
			continue
		}
		cs = append(cs, candidate{ip, dirs[ip], deps, tests, touch[ip], reads})
		built[ip], known[ip], rest[ip] = files, tests, s.loose
		for _, d := range deps[1:] {
			if leaves || s.dry {
				break
			}
			if slices.Contains(p.Deps, d) {
				continue // the package's own code: the test names the folder it works on
			}
			if _, met := leaving[d]; !met {
				leaving[d] = slices.ContainsFunc(plain[d].GoFiles, func(f string) bool {
					b, err := x.Files.Read(path.Join(dirs[d], f))
					return err != nil || leavesFolder.Match(b)
				})
			}
			leaves = leaving[d]
		}
		if leaves {
			rest[ip] = s.whole
		}
	}
	touches, uses, broke := reasonsOf(x, s, m, every, plain, dirs, cs)
	if files, folders := filesOf(x, s.ask); broke != nil && s.all && len(files) > 0 { // tests named by their files run without the choice
		if len(folders) == 0 {
			broke = nil
		}
	} else if broke != nil {
		return ran{}, broke
	}
	for _, ip := range order {
		p, tests, deps := plain[ip], known[ip], goDeps(plain, mains, ip)
		wanted := slices.ContainsFunc(append(p.GoFiles, "."), func(f string) bool {
			id := path.Join(dirs[ip], f) + "::" + buildName
			return s.ask.Wants(id) && (f != "." && s.exact(id) || every || uses(ip, touch[ip])) // "." is the folder
		})
		if len(tests) == 0 {
			if wanted {
				build = append(build, ip)
			}
			continue
		}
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
		// The AND of the ask and the touched set (a test named by its id or file counts as touched), then the suite-only filter of a work run (C6).
		c := Choose(s.ask, ids, func(id string) bool { return every || len(touches[id]) > 0 || s.exact(id) }, func(id string) string {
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
		switch {
		case len(g.tests) > 0:
			todo = append(todo, g)
		case wanted && (len(s.ask.Names) > 0 || uses(ip, touch[ip])): // its code is named or changed, and no test of it
			build = append(build, ip)
		}
	}
	// A pass is kept. For every test, and for one that reads a changed file which it is not built from, it holds only with the same
	// rest of the tree: the inputs do not know that file.
	kept := func(ip, id, inputs string) bool {
		r := Result{ID: id, Result: "pass", Inputs: inputs}
		beside := slices.ContainsFunc(touches[id], func(c reason) bool { return !slices.Contains(built[ip], c.file) })
		if s.all && (len(s.ask.Names) == 0 || s.exact(id)) || beside {
			r.Rest = rest[ip]
		}
		return s.passed[r]
	}
	skipsItself := map[string]bool{} // the tests that skipped themselves, as a test of the real system does without SE_REAL
	partly := map[string]bool{}      // the tests with a case that skipped itself
	suiteOK := map[string]bool{}     // module name -> its suite passes for its inputs now, in this call or kept (absent: not known)
	if err := keptContracts(x, s, m, modules, todo, known, built, suiteOK, kept); err != nil {
		return ran{}, err
	}
	// closed says whether each change that touches the test lies in another module whose contract did not change, uses what
	// changed and passes (F29.c): then the change does not reach the test, whether it has a pass or not.
	closed := func(ip, id string) bool {
		own, _ := partOf(modules, dirs[ip]+"/")
		return !every && !s.reuse && !s.exact(id) && len(touches[id]) > 0 && !slices.ContainsFunc(touches[id], func(c reason) bool {
			md, ok := partOf(modules, c.file)
			return !ok || md.name == own.name || !suiteOK[md.name] || strings.HasPrefix(c.file, dirs[ip]+"/") ||
				slices.ContainsFunc(md.contract, func(f string) bool { return slices.Contains(s.changed, f) }) ||
				slices.ContainsFunc(cs, func(k candidate) bool { // so did what it expects
					return slices.ContainsFunc(k.tests, func(t goTest) bool {
						return slices.Contains(md.suites, t.file) && slices.ContainsFunc(touches[t.id()], func(r reason) bool { return expects(r.file) })
					})
				}) ||
				!slices.ContainsFunc(cs, func(k candidate) bool {
					return slices.ContainsFunc(k.tests, func(t goTest) bool {
						return slices.Contains(md.suites, t.file) && slices.Contains(touches[t.id()], c) && !skipsItself[t.id()] && !partly[t.id()]
					})
				})
		})
	}
	for len(todo) > 0 {
		group := slices.Clone(goReady(todo, modules, dirs)) // DeleteFunc below clears what it removes
		todo = slices.DeleteFunc(todo, func(g goPkg) bool {
			return slices.ContainsFunc(group, func(r goPkg) bool { return r.ip == g.ip })
		})
		var sel []goTest
		inputs := map[string]string{}
		for _, g := range group {
			sum, err := goInputs(x, m, built[g.ip])
			if err != nil {
				return ran{}, err
			}
			inputs[g.ip] = sum
			for _, t := range g.tests {
				pass := Result{ID: t.id(), Result: "pass", Inputs: sum, Rest: rest[g.ip]}
				holds := kept(g.ip, pass.ID, sum)
				switch {
				case !holds && !slices.Contains(s.red, pass.ID) && closed(g.ip, pass.ID): // the ripple stops at a passing contract (F29.c), but a failure counts
					out.left[pass.ID] = ReasonContract
					if !slices.Contains(build, g.ip) {
						build = append(build, g.ip) // the contract stands for what the module does, not for its names and types
					}
				case !holds:
					sel = append(sel, t)
				case s.reuse:
					out.tests, out.reused = append(out.tests, pass), out.reused+1
				case !s.fresh || s.rerun && s.exact(pass.ID):
					sel = append(sel, t)
				default:
					out.left[pass.ID] = ReasonPassed
				}
			}
		}
		report, err := goRun(x, s, m, sel, modules)
		if err != nil {
			return ran{}, err
		}
		for _, g := range group { // a -run pattern of several packages can match a test that nobody asked for
			for _, t := range known[g.ip] {
				if report.result[t.key()] == "fail" && !slices.Contains(sel, t) {
					sel = append(sel, t)
					delete(out.left, t.id())
				}
			}
		}
		report.explain(sel)
		for ip, before := range inputs {
			if now, err := goInputs(x, m, built[ip]); !s.dry && (err != nil || now != before) {
				inputs[ip] = ""
			}
		}
		for _, ip := range slices.Sorted(maps.Keys(report.stopped)) {
			out.overTime = append(out.overTime, report.overTime(ip, dirs[ip], sel))
		}
		for _, t := range sel {
			res, text := report.of(t)
			switch {
			case res == "skip" && report.result[t.key()] == "skip" && inputs[t.pkg] != "":
				skipsItself[t.id()] = true
			case res == "skip" && report.result[t.key()] == "":
				out.skipped[t.id()] = "go gave no result for it"
			case res == "pass" && inputs[t.pkg] == "":
				res, out.skipped[t.id()] = "skip", "a file it builds from or reads changed while it ran"
			}
			r := Result{ID: t.id(), Result: res, Inputs: inputs[t.pkg], Rest: rest[t.pkg], line: t.line, out: slashed(text), took: report.took[t.key()]}
			for id, why := range report.skipped {
				if rest, ok := strings.CutPrefix(id, t.key()); ok && (rest == "" || rest[0] == '/') {
					partly[t.id()] = true
					out.skipped[t.id()+rest] = why
					if strings.HasPrefix(why, notMeasured) {
						r.Rest = "" // the pass counts for a change, and never for a run of every test: a release measures
					}
				}
			}
			out.tests = append(out.tests, r)
		}
		for _, md := range modules {
			if slices.ContainsFunc(group, func(g goPkg) bool { return g.runs(md.suites...) }) {
				passed := 0 // in this run, or before on the same files
				suiteOK[md.name] = md.holds(known, func(_ string, t goTest) bool {
					i := slices.IndexFunc(out.tests, func(r Result) bool { return r.ID == t.id() })
					if i < 0 && (out.left[t.id()] == ReasonPassed || out.left[t.id()] == ReasonContract) || i >= 0 && out.tests[i].Result == "pass" {
						if !partly[t.id()] { // the case that uses the change can be the one that did not run
							passed++
						}
						return true
					}
					return i >= 0 && md.manifest && skipsItself[t.id()] ||
						out.left[t.id()] == ReasonNotTouched && !slices.Contains(s.red, t.id()) // the change leaves its result as it was
				}) && passed > 0
			}
		}
	}
	return out, cmp.Or(goBuild(x, s, m, build, plain, dirs, &out), broke)
}

// goBuild compiles the packages, which no test of this call compiles, and adds to out the folder of each one that
// builds, and a failed result "<file>::build" for each one that does not. It is sealed as the tests are, so that it
// shares their build cache.
func goBuild(x sio.IO, s selection, m string, pkgs []string, plain map[string]goPackage, dirs map[string]string, out *ran) error {
	if s.dry || s.update {
		return nil
	}
	for part := range slices.Chunk(pkgs, maxBuild) {
		r, err := x.Programs.Sealed("go", inModule(m, goBuildArgs(part)), "")
		if err != nil {
			return err
		}
		if r.Exit != 0 {
			return fmt.Errorf("go list -export: %s", strings.TrimSpace(r.Stderr))
		}
		answers, err := decodeAll[goPackage](r.Stdout)
		if err != nil {
			return fmt.Errorf("go list -export: %w", err)
		}
		broken := map[string]string{}
		for _, p := range answers {
			if ip := cmp.Or(p.ForTest, p.ImportPath); p.Error != nil && broken[ip] == "" {
				broken[ip] = p.Error.Err
			}
		}
		for _, ip := range part {
			text, dir := slashed(broken[ip]), dirs[ip]
			switch {
			case text == "":
				out.built = append(out.built, dir)
				continue
			case strings.Contains(text, "build constraints exclude all Go files"): // it needs cgo, which is off here
				out.skipped[dir+"::build"] = firstLine(text)
				continue
			}
			file, line := path.Join(dir, append(plain[ip].GoFiles, "go.mod")[0]), 1
			if at := buildPlace.FindStringSubmatch(text); at != nil {
				file = path.Join(m, at[1])
				line, _ = strconv.Atoi(at[2])
			}
			out.total++
			out.tests = append(out.tests, Result{ID: file + "::" + buildName, Result: "fail", line: line, out: text})
		}
	}
	return nil
}

// windowsPlace is a place that the compiler names on Windows: "a\\a.go:4:11: ".
var windowsPlace = regexp.MustCompile(`(?m)^(\s*)((?:[\w.+-]+\\)+[\w.+-]+\.go):(\d+)`)

// slashed gives the text of the compiler with its places as every other path of SE: with slashes.
func slashed(text string) string {
	return windowsPlace.ReplaceAllStringFunc(text, func(m string) string { return strings.ReplaceAll(m, `\`, "/") })
}

// buildName is the name of the result of a package that does not build, in the place of a test's name.
const buildName = "build"

// maxBuild is the number of packages one command compiles: Windows takes a command line of at most 32,767 characters.
const maxBuild = 200

// buildPlace is the first place that the compiler names: "a/a.go:4:11: ".
var buildPlace = regexp.MustCompile(`(?m)^(\S+\.go):(\d+)(?::\d+)?: `)

// firstLine is the first line of s that is not blank.
func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

// goReady gives the packages of todo whose test binaries build from no package of another module whose suite is
// still to run: a user runs after the suites it builds from (F29). With none ready (a loop), the packages with a suite,
// so that their results can still close the users.
func goReady(todo []goPkg, modules []part, dirs map[string]string) []goPkg {
	var out []goPkg
	for _, g := range todo {
		own, _ := partOf(modules, dirs[g.ip]+"/")
		if !slices.ContainsFunc(g.deps[1:], func(d string) bool {
			md, ok := partOf(modules, dirs[d]+"/")
			return ok && md.name != own.name && slices.ContainsFunc(todo, func(g goPkg) bool { return g.runs(md.suites...) })
		}) {
			out = append(out, g)
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, g := range todo {
		if slices.ContainsFunc(modules, func(md part) bool { return g.runs(md.suites...) }) {
			out = append(out, g)
		}
	}
	return out
}

// RealVar is the variable that asks for the tests of the real modules: "1" for them too. Its tests reach git and the
// network, so with it no test runs sealed.
const RealVar = "SE_REAL"

// paidVar lets a test start the real agent, beside RealVar (internal/testkit/real). Without it a stand-in answers.
const paidVar = "SE_PAID"

// realLimit is the time limit of go for one package in such a run. These tests start git, the hub and a browser, so on a
// slow machine they need more than the 10 minutes of go. The job "real" of battery.yml reads it here.
const realLimit = "30m"

// maxPattern is the length of the -run pattern after which the next package gets a `go test` of its own: Windows
// takes a command line of at most 32,767 characters.
const maxPattern = 8000

// goRun runs the tests with `go test -json` in the module folder m and gives its report. The suites of the I/O
// modules reach git and the network; every other test runs sealed (C9). Each test runs once: SE runs none
// again to find a flaky one: the kept results show it (markFlaky). In s.dry nothing runs: each test is "pending".
func goRun(x sio.IO, s selection, m string, tests []goTest, modules []part) (goReport, error) {
	out := newGoReport()
	var reach, sealed []goTest
	for _, t := range tests {
		switch {
		case s.dry:
			out.result[t.key()] = "pending"
		case x.Env[RealVar] == "1" || slices.ContainsFunc(modules, func(md part) bool { return md.io && slices.Contains(md.suites, t.file) }):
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
			if x.Env[RealVar] == "1" && !strings.Contains(x.Env["GOFLAGS"], "-timeout") {
				args = append(args, "-timeout="+realLimit)
			}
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

// leavesFolder is a sign in a test's code that it reads or runs code outside its folder: a path that leads out of the
// folder, or through a tree of packages ("..", "../x", "a/../b", "./..."), the place it runs in, to climb from, or
// a program that it starts, as go is.
var leavesFolder = regexp.MustCompile("[\"`/\\\\]\\.\\.\\.?[\"`/\\\\]|\\b(Getwd|runtime\\.Caller)\\b|\"(os/exec|go)\"")

// goTestNames gives the functions that `go test` runs of a package's test files in the folder dir: `func TestXxx(t
// *testing.T)`, `func FuzzXxx(f *testing.F)` with its seeds, and an Example with an output. A name is the prefix, or
// the prefix and a name that does not start with a lower-case letter (the `go test` rule). A file with the line
// `se: suite-only` holds suite-only tests (C6). leaves says whether a file reads outside the folder (leavesFolder).
func goTestNames(x sio.IO, pkg, dir string, files []string) (out []goTest, leaves bool, reads map[string][]string, err error) {
	fset, reads := token.NewFileSet(), map[string][]string{}
	for _, f := range files {
		p := path.Join(dir, f)
		b, err := x.Files.Read(p)
		if err != nil {
			return nil, false, nil, err
		}
		file, err := parser.ParseFile(fset, p, b, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return nil, false, nil, unlisted{err.Error()}
		}
		leaves = leaves || leavesFolder.Match(b)
		if ps := readsOf(p, b); len(ps) > 0 {
			reads[p] = ps
		}
		only := suiteOnly.Match(b)
		add := func(name string, at token.Pos) {
			out = append(out, goTest{pkg, name, p, fset.Position(at).Line, only})
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || len(fn.Type.Params.List) != 1 {
				continue
			}
			if fn.Name.Name == "TestMain" && takesM(fn) {
				continue
			}
			rest, test := strings.CutPrefix(fn.Name.Name, "Test")
			if !test {
				rest, test = strings.CutPrefix(fn.Name.Name, "Fuzz")
			}
			if r, _ := utf8.DecodeRuneInString(rest); test && (rest == "" || !unicode.IsLower(r)) {
				add(fn.Name.Name, fn.Pos())
			}
		}
		for _, e := range doc.Examples(file) {
			if e.Output != "" || e.EmptyOutput { // go only compiles the others
				add("Example"+e.Name, e.Code.Pos())
			}
		}
	}
	slices.SortFunc(out, func(a, b goTest) int { return strings.Compare(a.name, b.name) })
	return out, leaves, reads, nil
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

// goInputs is the hash of the files built, which the test binary of a package builds from: the Go files of the module's
// packages it builds from, the test files and testdata of the package under test, the files they embed, and the
// moduleFiles of the module in the folder m. A contract changes nothing here: a result is one of the code (F29.c).
func goInputs(x sio.IO, m string, built []string) (string, error) {
	files := slices.Sorted(slices.Values(slices.Concat(moduleFiles(m), built)))
	sum, err := filesHash(x.Files, slices.Compact(files))
	if v := x.Env[RealVar]; v != "" { // a pass without the real modules is no pass with them
		sum = hash([]byte(sum + " " + RealVar + "=" + v))
		if v := x.Env[paidVar]; v != "" { // nor is one with the stand-in a pass with the real agent
			sum = hash([]byte(sum + " " + paidVar + "=" + v))
		}
	}
	return sum, err
}

// buildFiles gives the files of the repository the test binary of deps[0] builds from or reads: the sources and
// embedded files of the packages deps, and the test files, test embeds and testdata files of the package under
// test (CK3.1 S3: a change among them touches its tests).
func buildFiles(plain map[string]goPackage, dirs map[string]string, deps []string, testdata []string) []string {
	var out []string
	for i, d := range deps {
		p := plain[d]
		names := p.sources()
		if i == 0 {
			names = slices.Concat(names, p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles)
		}
		for _, n := range names {
			out = append(out, path.Join(dirs[d], n))
		}
	}
	return append(out, testdata...)
}

// treeHashes gives two hashes of the files of the tree, committed at HEAD or changed: of the loose ones, which are not
// Go's and which any test can read; and of all, for the tests that leave their folder (leavesFolder). Both hold the
// settings of go. SE's own files in .se/ are not the project's. A file that cannot be read counts as its error.
func treeHashes(x sio.IO) (loose, whole string) {
	committed, _ := x.VCS.Files("HEAD")
	changed, _ := x.VCS.Changed("HEAD")
	var a, b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(x.Env)) {
		if strings.HasPrefix(k, "GO") || strings.HasPrefix(k, "CGO") {
			fmt.Fprintf(&a, "%s=%s\x00", k, x.Env[k])
		}
	}
	for _, p := range slices.Compact(slices.Sorted(slices.Values(slices.Concat(committed, changed)))) {
		if strings.HasPrefix(p, ".se/") || oneOff(p) {
			continue
		}
		data, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue
		}
		sum := hash(data)
		if err != nil {
			sum = err.Error()
		}
		to := &a
		if path.Ext(p) == ".go" {
			to = &b
		}
		fmt.Fprintf(to, "%s\x00%s\x00", p, sum)
	}
	loose = hash([]byte(a.String()))
	return loose, hash([]byte(loose + b.String()))
}

// testdata gives per package the files of its testdata folder: committed at HEAD, changed, or in the folder though Git
// ignores them.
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
	for ip, dir := range dirs {
		for _, f := range below(x.Files, path.Join(dir, "testdata"), maxDepth) {
			if slices.Contains(out[ip], f) {
				continue
			}
			if _, err := x.Files.Read(f); err == nil {
				out[ip] = append(out[ip], f)
			}
		}
	}
	return out
}

// maxDepth is the number of folders below each other that below reads: a link to its own parent has no end.
const maxDepth = 10

// below gives the paths of the files in the folder dir and in its folders, down to depth; none for no such folder.
func below(f sio.Files, dir string, depth int) []string {
	names, err := f.List(dir)
	if err != nil || depth == 0 {
		return nil
	}
	var out []string
	for _, n := range names {
		p := path.Join(dir, n)
		if _, err := f.List(p); err != nil { // no folder
			out = append(out, p)
		} else {
			out = append(out, below(f, p, depth-1)...)
		}
	}
	return out
}

// goReport is what `go test -json` says. The keys are "<import path>.<Test>" and "<import path>": result holds pass,
// fail or skip, output what the test printed with its cases. skipped holds the reason of each skipped test and case.
type goReport struct {
	result, skipped map[string]string
	output          map[string][]string
	failed          map[string]bool // the packages with a failed test that the answer names (explain)
	stderr          string
	took            map[string]float64 // the seconds of each test
	stopped         map[string]string  // each package that go stopped at its time limit -> the limit
	running         map[string]string  // each test that ran then, by its key -> how long
}

func newGoReport() goReport {
	return goReport{map[string]string{}, map[string]string{}, map[string][]string{}, map[string]bool{}, "", map[string]float64{},
		map[string]string{}, map[string]string{}}
}

// read adds the answer r of one run, one event a line. A fail stays a fail. A line that is not an event is left out.
func (g *goReport) read(r sio.Result) {
	g.stderr += r.Stderr
	builds := map[string][]string{} // what the build of a package printed
	for _, l := range strings.Split(r.Stdout, "\n") {
		var e struct {
			Action, Package, Test, Output, ImportPath, FailedBuild string
			Elapsed                                                float64
		}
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
			if m := timeLimit.FindStringSubmatch(e.Output); m != nil {
				g.stopped[e.Package] = m[1]
			} else if m := runningTest.FindStringSubmatch(e.Output); m != nil && g.stopped[e.Package] != "" {
				g.running[e.Package+"."+m[1]] = m[2]
			}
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
			g.took[key] = e.Elapsed
			if g.result[key] != "fail" {
				g.result[key] = e.Action
			}
			if e.Action == "fail" && e.Test == "" {
				g.output[key] = append(g.output[key], builds[e.FailedBuild]...)
			}
		}
	}
}

// timeLimit is the line of a test binary that reached its time limit, or of go when it had to end the binary.
var timeLimit = regexp.MustCompile(`^(?:panic: test timed out after |\*\*\* Test killed .*: ran too long \()([\d.hms]+)`)

// runningTest is a line under it: a test that ran, with its time. A case has a slash.
var runningTest = regexp.MustCompile(`^\t\t([^\s/]+) \(([\d.hms]+)\)\n?$`)

// overTime tells that go stopped the package ip, in the folder dir, and which tests of sel had not finished.
func (g goReport) overTime(ip, dir string, sel []goTest) string {
	var ids, running []string
	for _, t := range sel {
		if res, _ := g.of(t); t.pkg != ip || res != "stopped" {
			continue
		}
		ids = append(ids, t.name)
		if d := g.running[t.key()]; d != "" {
			running = append(running, t.name+" for "+d)
		}
	}
	s := fmt.Sprintf("the package %s was stopped after %s; ", dir, strings.TrimSuffix(g.stopped[ip], "0s"))
	if len(ids) == 0 {
		return s + "each test had finished"
	}
	s += fmt.Sprintf("%d %s had not finished: %s", len(ids), plural(len(ids), "test"), Brief(ids))
	if len(running) > 0 {
		s += "; then ran " + Brief(running)
	}
	return s
}

// explain notes the packages where a test of sel failed: only a test that the answer names explains the fail of its
// package.
func (g goReport) explain(sel []goTest) {
	for _, t := range sel {
		g.failed[t.pkg] = g.failed[t.pkg] || g.result[t.key()] == "fail"
	}
}

// of gives the result of the test and, for a fail, what it printed. A failed package fails its test when the test has
// no result (it did not build, or stopped), and when no test of it failed (a TestMain). At the time limit of the package,
// a test with no result is "stopped": it has no fault that anybody knows, and the others keep their result. A test with
// no result in a package that passed did not run: a skip.
func (g goReport) of(t goTest) (result, out string) {
	result, text := g.result[t.key()], g.output[t.key()]
	pkg := cmp.Or(g.result[t.pkg], result, "fail")
	switch {
	case pkg == "fail" && result == "" && g.stopped[t.pkg] != "":
		return "stopped", strings.Join(text, "")
	case pkg == "fail" && g.stopped[t.pkg] != "":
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

// keptContracts sets held for each module whose suite does not run in this call (no package of todo holds it) and
// holds by its kept results (CK3.2 C2): each test of the suite has a kept pass for its code now (C5). The suite is never
// added to the ask (C3).
func keptContracts(x sio.IO, s selection, m string, modules []part, todo []goPkg, tests map[string][]goTest,
	files map[string][]string, held map[string]bool, kept func(ip, id, inputs string) bool) error {
	if len(s.passed) == 0 {
		return nil
	}
	sums := map[string]string{}
	for _, md := range modules {
		if slices.ContainsFunc(todo, func(g goPkg) bool { return g.runs(md.suites...) }) {
			continue
		}
		var no error
		held[md.name] = md.holds(tests, func(ip string, t goTest) bool {
			if sums[ip] == "" && no == nil {
				sums[ip], no = goInputs(x, m, files[ip])
			}
			return no == nil && kept(ip, t.id(), sums[ip])
		})
		if no != nil {
			return no
		}
	}
	return nil
}
