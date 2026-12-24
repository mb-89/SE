package testsel

import (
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

	"se/internal/atonce"
	"se/internal/checks"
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

// GoList runs go list for the module in the folder m.
func GoList(x sio.IO, m string) (sio.Result, error) {
	return x.Programs.Run("go", inModule(m, goListArgs()), "")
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

// GoModules gives the folders of the Go modules of the repository: each folder with a go.mod, committed or changed,
// but under vendor/ or testdata/ (Go reads no module there). None: the root, where go names the missing go.mod.
func GoModules(x sio.IO, changed []string) ([]string, error) {
	files, err := inTree(x, changed)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, p := range files {
		if path.Base(p) != "go.mod" || slices.ContainsFunc(strings.Split(p, "/"), func(e string) bool { return e == "vendor" || e == "testdata" }) {
			continue
		}
		if _, err := x.Files.Read(p); !errors.Is(err, sio.ErrNotFound) { // go says why it cannot read one
			dirs = append(dirs, path.Dir(p))
		}
	}
	slices.Sort(dirs)
	if dirs = slices.Compact(dirs); len(dirs) == 0 {
		return []string{"."}, nil
	}
	return dirs, nil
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
// changed file is in a package its test binary builds from (one of moduleFiles changed: every package of the module),
// or in the contract of another module that it builds from.
// It runs the selected tests of each module of the repository with `go test -json`, in the module's folder, and keeps
// per test the hash of the files it builds from. A file that changes meanwhile takes from a result what it says of the
// files (goModuleTests, and here of the rest of the tree): nobody knows which content the test read.
func goTests(x sio.IO, s selection) (out Outcome, err error) {
	if s.kept == nil { // else it is the view of an edit already
		x.Files = sio.Still(x.Files) // each package builds from hundreds of files, and most of them share these
	}
	if !s.dry {
		if s.treeSum, err = treeHashes(x); err != nil {
			return out, err
		}
		defer func() {
			if !out.started {
				return // no program ran since: the tree of before is that of now
			}
			after := x
			after.Files, after.VCS = sio.Still(x.Files), sio.OneLook(x.VCS) // a test can write a file that is new
			out.after = after.VCS
			now, err := treeHashes(after)
			for i, r := range out.Tests {
				if err != nil || r.Rest != now.loose && r.Rest != now.whole {
					out.Tests[i].Rest = ""
				}
			}
		}()
	}
	mods, err := GoModules(x, s.changed)
	if err != nil {
		return out, err
	}
	lists, errs := make([]listing, len(mods)), make([]error, len(mods))
	list := func(i int) {
		switch {
		case s.kept != nil:
			lists[i], errs[i] = s.kept.packages(x, mods[i], s.changed)
		case s.whole != "":
			lists[i], errs[i] = s.listed(x, mods[i])
		default:
			lists[i], errs[i] = goPackages(x, mods[i])
		}
	}
	if s.kept == nil { // go lists every module at the same time
		atonce.Each(len(mods), list)
	}
	for i, m := range mods {
		if s.kept != nil {
			list(i)
		}
		if errs[i] != nil {
			return out, errs[i]
		}
		r, err := goModuleTests(x, s, m, lists[i])
		if r.started {
			x.Files = sio.Still(x.Files) // the tests of the module ran meanwhile
		}
		out.add(r)
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

// goReach says whether a changed file that is not Go's can touch Go tests: it lies in the folder of a Go module (an
// embedded file, a testdata file, a C file; CK3.1 S3). The Go adapter then decides which tests it touches.
func goReach(x sio.IO, changed []string) (bool, error) {
	mods, err := GoModules(x, changed)
	if err != nil {
		return false, err
	}
	for _, m := range mods {
		if _, err := x.Files.Read(path.Join(m, "go.mod")); errors.Is(err, sio.ErrNotFound) {
			continue
		} else if err != nil {
			return false, err
		}
		if m == "." && len(changed) > 0 || slices.ContainsFunc(changed, func(c string) bool { return strings.HasPrefix(c, m+"/") }) {
			return true, nil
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

// goPkg is a package with tests to run: its import path and these tests.
type goPkg struct {
	ip    string
	tests []goTest
}

// runs says whether the package runs a test of the suite file.
func (g goPkg) runs(suite string) bool {
	return slices.ContainsFunc(g.tests, func(t goTest) bool { return t.file == suite })
}

// noStart is the error of a program that did not start: another tree would not help.
type noStart struct{ error }

func (e noStart) Unwrap() error { return e.error }

// goPackages reads `go list` of the module in the folder m. Of what a package builds from it takes the packages of the project only: those of
// go itself are most of them, and nobody asks for them.
func goPackages(x sio.IO, m string) (l listing, err error) {
	r, err := GoList(x, m)
	if err != nil {
		return l, noStart{err}
	}
	if r.Exit != 0 {
		return l, fmt.Errorf("go list: %s", strings.TrimSpace(r.Stderr))
	}
	pkgs, err := decodeAll[goPackage](r.Stdout)
	if err != nil {
		return l, fmt.Errorf("go list: %w", err)
	}
	l = listing{Plain: map[string]goPackage{}, Mains: map[string]goPackage{}, Dirs: map[string]string{}}
	for _, p := range pkgs {
		under, isMain := strings.CutSuffix(p.ImportPath, ".test")
		switch {
		case p.ForTest != "":
		case isMain:
			l.Mains[under] = goPackage{Deps: p.Deps}
		case !p.Standard:
			if dir, err := x.Files.Rel(p.Dir); err == nil { // else a package outside the repository (the module cache)
				l.Plain[p.ImportPath], l.Dirs[p.ImportPath] = p, dir
			}
		}
	}
	for _, ps := range []map[string]goPackage{l.Plain, l.Mains} {
		for ip, p := range ps {
			p.Deps = slices.DeleteFunc(p.Deps, func(d string) bool {
				d, _, _ = strings.Cut(d, " ")
				return l.Dirs[d] == ""
			})
			ps[ip] = p
		}
	}
	return l, nil
}

// depsOf gives the packages of the module that the package ip and its test binary build from: itself first.
func (l listing) depsOf(ip string) []string {
	deps := []string{ip}
	for _, d := range slices.Concat(l.Plain[ip].Deps, l.Mains[ip].Deps) {
		d, _, _ = strings.Cut(d, " ")
		if _, ok := l.Plain[d]; ok && !slices.Contains(deps, d) {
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

// goModule is what SE knows of one Go module of the repository, in the folder m.
type goModule struct {
	x sio.IO
	m string
	listing
	modules     []checks.Module     // of modules.yaml
	deps, built map[string][]string // per package: the packages, and the files of the repository, that its test binary builds from
	tests       map[string][]goTest // per package with tests
	leaves      map[string]bool     // the packages with a test that reads outside its folder
	suiteOK     map[string]bool     // per module of modules.yaml: its suite passes for its inputs now (absent: not known)
}

// moduleOf reads the module in the folder m, whose packages l names. kinds are more prefixes of tests (goTestNames).
func moduleOf(x sio.IO, m string, l listing, changed []string, kinds ...string) (*goModule, error) {
	modules, err := checks.Modules(x.Files)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	data, err := testdata(x, changed, l.Dirs)
	if err != nil {
		return nil, err
	}
	g := &goModule{x: x, m: m, listing: l, modules: modules, deps: map[string][]string{}, built: map[string][]string{},
		tests: map[string][]goTest{}, leaves: map[string]bool{}, suiteOK: map[string]bool{}}
	ips := slices.Sorted(maps.Keys(l.Plain))
	names := make([]struct {
		tests  []goTest
		leaves bool
		err    error
	}, len(ips))
	atonce.Each(len(ips), func(i int) {
		p, n := l.Plain[ips[i]], &names[i]
		n.tests, n.leaves, n.err = goTestNames(x, ips[i], l.Dirs[ips[i]], slices.Concat(p.TestGoFiles, p.XTestGoFiles), kinds...)
	})
	for i, ip := range ips {
		if names[i].err != nil {
			return nil, names[i].err
		}
		if len(names[i].tests) > 0 {
			g.tests[ip], g.leaves[ip] = names[i].tests, names[i].leaves
		}
		g.deps[ip] = l.depsOf(ip)
		g.built[ip] = buildFiles(l, g.deps[ip], data[ip])
	}
	return g, nil
}

// goModuleTests is goTests for the module in the folder m. The packages of a module's contract suite (modules.yaml)
// run first: a user of the module builds from its suite's result in place of its code (F29: a change that keeps
// the suite's result leaves the users closed). A suite that does not run in this call holds by its kept results
// (CK3.2, keptContracts).
func goModuleTests(x sio.IO, s selection, m string, l listing) (Outcome, error) {
	g, err := moduleOf(x, m, l, s.changed, s.kinds()...)
	if err != nil {
		return Outcome{}, err
	}
	every := s.all || slices.ContainsFunc(s.changed, func(c string) bool {
		return slices.Contains(moduleFiles(m), c)
	})
	gone := goneFiles(x, s.changed, g.Dirs)
	var contracts map[string]string
	if !s.dry { // the hook after an edit opens no test of a user
		contracts = contractsOf(x.Files, g.modules, s.changed)
	}
	out := Outcome{Left: map[string]string{}, skipped: map[string]string{}, listed: []listing{l}}
	var todo []goPkg
	rest := map[string]string{}  // per package with tests: the hash of what its tests can read beside the files it builds from
	leaving := map[string]bool{} // per package that only a test builds from: whether its code leaves the folder
	var build []string           // the packages to compile, because no test does
	for _, ip := range slices.Sorted(maps.Keys(g.Plain)) {
		p, tests, deps, leaves := g.Plain[ip], g.tests[ip], g.deps[ip], g.leaves[ip]
		for c, folder := range contracts { // it is part of the tests of a user (Q11.e): a pass from before says nothing of it
			if !under(g.Dirs[ip], folder) && slices.ContainsFunc(deps, func(d string) bool { return under(g.Dirs[d], folder) }) && !slices.Contains(g.built[ip], c) {
				g.built[ip] = append(g.built[ip], c)
			}
		}
		touched := every || slices.ContainsFunc(s.changed, func(c string) bool {
			was, isGone := gone[c]
			return slices.Contains(g.built[ip], c) || isGone && (was == g.Dirs[ip] || !strings.HasSuffix(c, "_test.go") &&
				slices.ContainsFunc(deps, func(d string) bool { return g.Dirs[d] == was }))
		})
		wanted := slices.ContainsFunc(append(p.GoFiles, "."), func(f string) bool {
			return s.ask.Wants(path.Join(g.Dirs[ip], f) + "::" + buildName)
		})
		if len(tests) == 0 {
			if touched && wanted {
				build = append(build, ip)
			}
			continue
		}
		for _, d := range deps[1:] {
			if leaves || s.dry {
				break
			}
			if slices.Contains(p.Deps, d) {
				continue // the package's own code: the test names the folder it works on
			}
			if _, met := leaving[d]; !met {
				leaving[d] = slices.ContainsFunc(g.Plain[d].GoFiles, func(f string) bool {
					b, err := x.Files.Read(path.Join(g.Dirs[d], f))
					return err != nil || leavesFolder.Match(b)
				})
			}
			leaves = leaving[d]
		}
		if rest[ip] = s.loose; leaves {
			rest[ip] = s.whole
		}
		run := goPkg{ip: ip}
		for _, t := range tests {
			if t.suiteOnly {
				out.SuiteOnly = append(out.SuiteOnly, t.id())
			}
			if !t.suiteOnly || !s.work { // a work run does not know the suite-only tests
				out.Total++
			}
			// The AND of the ask and the touched set, then the suite-only filter of a work run (C6).
			if why := s.ask.leaves(t.id(), touched || s.walk[t.file], s.work && t.suiteOnly); why != "" {
				out.Left[t.id()] = why
			} else {
				run.tests = append(run.tests, t)
			}
		}
		switch {
		case len(run.tests) > 0:
			todo = append(todo, run)
		case wanted && len(s.ask.Names) > 0: // its code is named, and no test of it
			build = append(build, ip)
		}
	}
	kept := func(ip string, t goTest, inputs string) bool { // a pass is kept; for every test, and for one that walks the tree, it holds for the rest of the tree too
		p := pass{id: t.id(), inputs: inputs}
		if s.all || s.walk[t.file] {
			p.rest = rest[ip]
		}
		return s.passed[p]
	}
	if len(s.passed) > 0 {
		if err := g.keptContracts(todo, kept); err != nil {
			return Outcome{}, err
		}
	}
	for len(todo) > 0 {
		group := slices.Clone(g.ready(todo)) // DeleteFunc below clears what it removes
		todo = slices.DeleteFunc(todo, func(p goPkg) bool {
			return slices.ContainsFunc(group, func(r goPkg) bool { return r.ip == p.ip })
		})
		var sel []goTest
		inputs := map[string]string{}
		for _, p := range group {
			sum, contract, err := g.inputs(p.ip)
			if err != nil {
				return Outcome{}, err
			}
			inputs[p.ip] = sum
			for _, t := range p.tests {
				holds := kept(p.ip, t, sum)
				if holds && contract && !slices.Contains(build, p.ip) {
					build = append(build, p.ip) // the suite stands for what the module does, not for its names and types
				}
				switch {
				case !holds || !s.reuse && !s.fresh:
					sel = append(sel, t)
				case s.reuse:
					out.Tests, out.Reused = append(out.Tests, Result{ID: t.id(), Result: "pass", Inputs: sum, Rest: rest[p.ip]}), out.Reused+1
				case contract: // the ripple stops at a passing contract (DEC-8g, CK3.1 S8)
					out.Left[t.id()] = ReasonContract
				default:
					out.Left[t.id()] = ReasonPassed
				}
			}
		}
		out.started = out.started || len(sel) > 0 && !s.dry
		report, err := g.run(s, sel)
		if len(sel) > 0 && !s.dry {
			g.x.Files = sio.Still(g.x.Files) // a file can have changed while the tests ran
		}
		if err != nil {
			return Outcome{}, err
		}
		for _, p := range group { // a -run pattern of several packages can match a test that nobody asked for
			for _, t := range g.tests[p.ip] {
				if report.result[t.key()] == "fail" && !slices.Contains(sel, t) {
					sel = append(sel, t)
					delete(out.Left, t.id())
				}
			}
		}
		report.explain(sel)
		out.Printed += report.printed.String()
		for ip, before := range inputs {
			if now, _, err := g.inputs(ip); !s.dry && (err != nil || now != before) {
				inputs[ip] = ""
			}
		}
		for _, ip := range slices.Sorted(maps.Keys(report.stopped)) {
			out.OverTime = append(out.OverTime, report.overTime(ip, g.Dirs[ip], sel))
		}
		for _, t := range sel {
			res, text := report.of(t)
			switch {
			case !s.proves() && res == "skip" && report.result[t.key()] == "": // a flag left it out
				continue
			case res == "skip" && report.result[t.key()] == "":
				out.skipped[t.id()] = "go gave no result for it"
			case res == "pass" && inputs[t.pkg] == "":
				res, out.skipped[t.id()] = "skip", "a file it builds from or reads changed while it ran"
			}
			r := Result{ID: t.id(), Result: res, Inputs: inputs[t.pkg], Rest: rest[t.pkg], line: t.line, out: slashed(text), took: report.took[t.key()], over: strings.Join(report.over[t.key()], "; ")}
			if r.Inputs != "" { // else nobody knows which files a case read
				r.Cases = report.cases[t.key()]
			}
			for id, why := range report.skipped {
				if rest, ok := strings.CutPrefix(id, t.key()); ok && (rest == "" || rest[0] == '/') {
					out.skipped[t.id()+rest] = why
					r.Part = r.Part || rest != ""
					if strings.HasPrefix(why, notMeasured) {
						r.Rest = "" // the pass counts for a change, and never for a run of every test: a release measures
					}
				}
			}
			out.Tests = append(out.Tests, r)
		}
		for _, md := range g.modules {
			if slices.ContainsFunc(group, func(p goPkg) bool { return p.runs(md.Suite) }) {
				g.suiteOK[md.Name] = !slices.ContainsFunc(out.Tests, func(r Result) bool {
					return strings.HasPrefix(r.ID, md.Suite+"::") && r.Result != "pass"
				})
			}
		}
	}
	if !s.proves() {
		return out, nil
	}
	out.started = out.started || len(build) > 0
	return out, g.build(s, build, &out)
}

// build compiles the packages, which no test of this call compiles, and adds to out the folder of each one that
// builds, and a failed result "<file>::build" for each one that does not. It is sealed as the tests are, so that it
// shares their build cache.
func (g *goModule) build(s selection, pkgs []string, out *Outcome) error {
	if s.dry || s.update {
		return nil
	}
	for part := range slices.Chunk(pkgs, maxBuild) {
		r, err := g.x.Programs.Sealed("go", inModule(g.m, goBuildArgs(part)), "")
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
			text, dir := slashed(broken[ip]), g.Dirs[ip]
			switch {
			case text == "":
				out.built = append(out.built, dir)
				continue
			case strings.Contains(text, "build constraints exclude all Go files"): // it needs cgo, which is off here
				out.skipped[dir+"::build"] = firstLine(text)
				continue
			}
			file, line := path.Join(dir, append(g.Plain[ip].GoFiles, "go.mod")[0]), 1
			if at := buildPlace.FindStringSubmatch(text); at != nil {
				file = path.Join(g.m, at[1])
				line, _ = strconv.Atoi(at[2])
			}
			out.Total++
			out.Tests = append(out.Tests, Result{ID: file + "::" + buildName, Result: "fail", line: line, out: text})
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

// ready gives the packages of todo whose test binaries build from no package of another module whose suite is
// still to run: a user runs after the suites it builds from (F29). With none ready (a loop), all of todo.
func (g *goModule) ready(todo []goPkg) []goPkg {
	var out []goPkg
	for _, p := range todo {
		own, _ := checks.ModuleOf(g.modules, g.Dirs[p.ip]+"/")
		if !slices.ContainsFunc(g.deps[p.ip][1:], func(d string) bool {
			md, ok := checks.ModuleOf(g.modules, g.Dirs[d]+"/")
			return ok && md.Name != own.Name && slices.ContainsFunc(todo, func(p goPkg) bool { return p.runs(md.Suite) })
		}) {
			out = append(out, p)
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

// realLimit is the time limit of go for one package in such a run. These tests start git, the hub and a browser, so on a
// slow machine they need more than the 10 minutes of go. The job "real" of check.yml reads it here.
const realLimit = "30m"

// maxPattern is the length of the -run pattern after which the next package gets a `go test` of its own: Windows
// takes a command line of at most 32,767 characters.
const maxPattern = 8000

// run runs the tests with `go test -json` in the module folder m and gives its report. The suites of the I/O
// modules reach git and the network; every other test runs sealed (C9). Each test runs once: SE runs none
// again to find a flaky one: the kept results show it (markFlaky). In s.dry nothing runs: each test is "pending".
func (g *goModule) run(s selection, tests []goTest) (goReport, error) {
	x := g.x
	out := newGoReport()
	out.shows = s.shows()
	var reach, sealed []goTest
	for _, t := range tests {
		switch {
		case s.dry:
			out.result[t.key()] = "pending"
		case x.Env[RealVar] == "1" || slices.ContainsFunc(g.modules, func(md checks.Module) bool { return md.IO && md.Suite == t.file }):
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
				if s.ask.Cases[t.name] != "" && n > 0 { // the pattern of a case is one for the whole command
					break
				}
				if !slices.Contains(pkgs, t.pkg) {
					if (s.work || both) && size > maxPattern {
						break
					}
					pkgs = append(pkgs, t.pkg)
				}
				if !slices.Contains(names, t.name) {
					names, size = append(names, t.name), size+len(t.name)+1
				}
				if s.ask.Cases[t.name] != "" {
					n++
					break
				}
			}
			part = part[n:]
			args := []string{"test", "-json", "-count=1"}
			if x.Env[RealVar] == "1" && !strings.Contains(x.Env["GOFLAGS"]+strings.Join(s.flags, " "), "-timeout") {
				args = append(args, "-timeout="+realLimit)
			}
			if c := s.ask.Cases[names[0]]; c != "" {
				args = append(args, "-run", c)
			} else if s.work || both {
				args = append(args, "-run", "^("+strings.Join(names, "|")+")$")
			}
			args = slices.Concat(args, pkgs, s.flags) // behind the packages: go gives a flag that it does not know, and all after it, to the test
			if s.update {
				args = append(args, "-args", "-update")
			}
			r, err := runs[i]("go", inModule(g.m, args), "")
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
// `se: suite-only` holds suite-only tests (C6). kinds are more prefixes to take, such as Benchmark. leaves says whether a file reads outside the folder (leavesFolder).
func goTestNames(x sio.IO, pkg, dir string, files []string, kinds ...string) (out []goTest, leaves bool, err error) {
	fset := token.NewFileSet()
	for _, f := range files {
		p := path.Join(dir, f)
		b, err := x.Files.Read(p)
		if err != nil {
			return nil, false, err
		}
		file, err := parser.ParseFile(fset, p, b, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return nil, false, err
		}
		leaves = leaves || leavesFolder.Match(b)
		only := suiteOnly.Match(b)
		add := func(name string, at token.Pos) {
			out = append(out, goTest{pkg, name, p, fset.Position(at).Line, only})
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || len(fn.Type.Params.List) != 1 {
				continue
			}
			for _, k := range append([]string{"Test", "Fuzz"}, kinds...) {
				rest, is := strings.CutPrefix(fn.Name.Name, k)
				if r, _ := utf8.DecodeRuneInString(rest); is && (rest == "" || !unicode.IsLower(r)) && !(rest == "Main" && takesM(fn)) {
					add(fn.Name.Name, fn.Pos())
				}
			}
		}
		for _, e := range doc.Examples(file) {
			if e.Output != "" || e.EmptyOutput { // go only compiles the others
				add("Example"+e.Name, e.Code.Pos())
			}
		}
	}
	slices.SortFunc(out, func(a, b goTest) int { return strings.Compare(a.name, b.name) })
	return out, leaves, nil
}

// takesM says whether the function takes a *testing.M: the TestMain of its package, no test.
func takesM(fn *ast.FuncDecl) bool {
	p, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := p.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "M"
}

// suiteOnly is the line that marks a test file suite-only (C6).
var suiteOnly = regexp.MustCompile(`(?m)^\s*(//|#)\s*se: suite-only\s*$`)

// inputs is the hash of the files that the test binary of the package ip builds from: the
// Go files of the module's packages it builds from, the test files and testdata of the package under test, the
// files they embed, and the moduleFiles of the module. A package of another module of
// modules.yaml whose suite passed counts as that suite's file (F29, DEC-8g): contract says whether one did.
func (g *goModule) inputs(ip string) (sum string, contract bool, err error) {
	files, dir := moduleFiles(g.m), g.Dirs[ip]
	own, _ := checks.ModuleOf(g.modules, dir+"/")
	for _, f := range g.built[ip] {
		if md, ok := checks.ModuleOf(g.modules, f); ok && md.Name != own.Name && g.suiteOK[md.Name] && !strings.HasPrefix(f, dir+"/") {
			f, contract = md.Suite, true
		}
		files = append(files, f)
	}
	slices.Sort(files)
	sum, err = filesHash(g.x.Files, slices.Compact(files))
	if v := g.x.Env[RealVar]; v != "" { // a pass without the real modules is no pass with them
		sum = hash([]byte(sum + " " + RealVar + "=" + v))
	}
	return sum, contract, err
}

// buildFiles gives the files of the repository the test binary of deps[0] builds from or reads: the sources and
// embedded files of the packages deps, and the test files, test embeds and testdata files of the package under
// test (CK3.1 S3: a change among them touches its tests).
func buildFiles(l listing, deps, testdata []string) []string {
	var out []string
	for i, d := range deps {
		p := l.Plain[d]
		names := p.sources()
		if i == 0 {
			names = slices.Concat(names, p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles)
		}
		for _, n := range names {
			out = append(out, path.Join(l.Dirs[d], n))
		}
	}
	return append(out, testdata...)
}

// treeSum is two hashes of the files of the tree, committed at HEAD or changed: loose of those which are not
// Go's and which any test can read; and whole of all, for the tests that leave their folder (leavesFolder). Both hold the
// settings of go. tree are the paths in them, and differ those that differ from HEAD.
type treeSum struct {
	loose, whole string
	tree         map[string]bool
	differ       []string
}

// treeHashes gives the sum of the tree now. SE's own files in .se/ are not the project's. A file that cannot be read counts as its error.
func treeHashes(x sio.IO) (treeSum, error) {
	differ, err := x.VCS.Changed("HEAD")
	if err != nil {
		return treeSum{}, err
	}
	files, err := inTree(x, differ)
	if err != nil { // a hash of a part of the tree would let a pass hold for another tree
		return treeSum{}, err
	}
	var a, b strings.Builder
	for _, v := range goSettings(x) {
		a.WriteString(v + "\x00")
	}
	tree := map[string]bool{}
	for _, p := range slices.Compact(slices.Sorted(slices.Values(files))) {
		if strings.HasPrefix(p, ".se/") {
			continue
		}
		data, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue
		}
		tree[p] = true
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
	loose := hash([]byte(a.String()))
	return treeSum{loose, hash([]byte(loose + b.String())), tree, differ}, nil
}

// goSettings gives the settings of go in the environment, in order: "GOFLAGS=-mod=mod".
func goSettings(x sio.IO) (out []string) {
	for k, v := range x.Env {
		if strings.HasPrefix(k, "GO") || strings.HasPrefix(k, "CGO") {
			out = append(out, k+"="+v)
		}
	}
	slices.Sort(out)
	return out
}

// testdata gives per package the files of its testdata folder: committed at HEAD, changed, or in the folder though Git
// ignores them.
func testdata(x sio.IO, changed []string, dirs map[string]string) (map[string][]string, error) {
	files, err := inTree(x, changed)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, f := range files {
		for ip, dir := range dirs {
			if strings.HasPrefix(f, path.Join(dir, "testdata")+"/") && !slices.Contains(out[ip], f) {
				out[ip] = append(out[ip], f)
			}
		}
	}
	for ip, dir := range dirs {
		if in, err := x.Files.List(dir); err == nil && !slices.Contains(in, "testdata") {
			continue
		}
		names, err := below(x.Files, path.Join(dir, "testdata"), maxDepth)
		if err != nil {
			return nil, err
		}
		for _, f := range names {
			if slices.Contains(out[ip], f) {
				continue
			}
			if _, err := x.Files.Read(f); !errors.Is(err, sio.ErrNotFound) { // the hash of the inputs says why one does not read
				out[ip] = append(out[ip], f)
			}
		}
	}
	return out, nil
}

// maxDepth is the number of folders below each other that below reads: a link to its own parent has no end.
const maxDepth = 10

// below gives the paths of the files in the folder dir and in its folders, down to depth; none for no such folder.
func below(f sio.Files, dir string, depth int) ([]string, error) {
	names, err := f.List(dir)
	if errors.Is(err, sio.ErrNotFound) || depth == 0 {
		return nil, nil
	}
	var out []string
	for _, n := range names {
		p := path.Join(dir, n)
		if _, no := f.List(p); no != nil { // no folder
			out = append(out, p)
			continue
		}
		more, no := below(f, p, depth-1)
		out, err = append(out, more...), errors.Join(err, no)
	}
	return out, err
}

// goReport is what `go test -json` says. The keys are "<import path>.<Test>" and "<import path>": result holds pass,
// fail or skip, output what the test printed with its cases. skipped holds the reason of each skipped test and case.
type goReport struct {
	result, skipped map[string]string
	output          map[string][]string
	failed          map[string]bool // the packages with a failed test that the answer names (explain)
	stderr          string
	took            map[string]float64           // the seconds of each test
	stopped         map[string]string            // each package that go stopped at its time limit -> the limit
	running         map[string]string            // each test that ran then, by its key -> how long
	cases           map[string]map[string]string // the key of a test -> the name of each case of it that ended -> its result
	over            map[string][]string          // the budgets of cost that each test is over, by its key
	shows           bool                         // whether printed is wanted
	printed         *strings.Builder             // all that the tests printed, in its order
}

func newGoReport() goReport {
	return goReport{map[string]string{}, map[string]string{}, map[string][]string{}, map[string]bool{}, "", map[string]float64{},
		map[string]string{}, map[string]string{}, map[string]map[string]string{}, map[string][]string{}, false, &strings.Builder{}}
}

// read adds the answer r of one run, one event a line. A fail stays a fail. A line that is not an event is left out.
func (g *goReport) read(r sio.Result) {
	g.stderr += r.Stderr
	if g.shows {
		g.printed.WriteString(r.Stderr)
	}
	builds := map[string][]string{} // what the build of a package printed
	for _, l := range strings.Split(r.Stdout, "\n") {
		var e struct {
			Action, Package, Test, Output, ImportPath, FailedBuild string
			Elapsed                                                float64
		}
		if json.Unmarshal([]byte(l), &e) != nil {
			continue
		}
		if g.shows {
			g.printed.WriteString(e.Output)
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
			if _, said, ok := strings.Cut(e.Output, overBudget); ok {
				_, label, _ := strings.Cut(e.Test, "/")
				g.over[key] = append(g.over[key], strings.TrimPrefix(label+": ", ": ")+strings.TrimSpace(said))
			}
			if top != e.Test {
				g.output[id] = append(g.output[id], e.Output)
			}
		case "pass", "fail", "skip":
			if e.Action == "skip" && e.Test != "" {
				g.skipped[id] = skipReason(g.output[id])
			}
			if top != e.Test {
				if g.cases[key] == nil {
					g.cases[key] = map[string]string{}
				}
				name := e.Test[len(top)+1:]
				g.cases[key][name] = worse(g.cases[key][name], e.Action)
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

// overBudget begins the line of a test that ran over its budget of cost (cost.Over, which no program can import).
const overBudget = "cost: over budget: "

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

// The contract shortcut (F29, DEC-8g, CK3.1 S8, CK3.2): a user of a module of modules.yaml builds from the module's
// contract suite in place of its code while the suite holds. Then a change to the module that keeps the suite's
// result leaves its users closed.

// keptContracts sets suiteOK for each module whose suite does not run in this call (no package of todo holds it) and
// holds by its kept results (C2): each test of the suite has a kept pass for its inputs now (C5). A suite's inputs
// can go through the contract of another module, so the rule repeats until nothing changes. The suite is never
// added to the ask (C3).
func (g *goModule) keptContracts(todo []goPkg, kept func(ip string, t goTest, inputs string) bool) error {
	for changed := true; changed; {
		changed = false
		for _, md := range g.modules {
			if g.suiteOK[md.Name] || md.Suite == "" || slices.ContainsFunc(todo, func(p goPkg) bool { return p.runs(md.Suite) }) {
				continue
			}
			for ip, tests := range g.tests { // the package of the module's suite file
				if g.Dirs[ip] != path.Dir(md.Suite) || !(goPkg{tests: tests}).runs(md.Suite) {
					continue
				}
				sum, _, err := g.inputs(ip)
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(tests, func(t goTest) bool { return t.file == md.Suite && !kept(ip, t, sum) }) {
					g.suiteOK[md.Name], changed = true, true
				}
				break
			}
		}
	}
	return nil
}
