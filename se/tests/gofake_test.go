package tests

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io/port"
)

// goSpec is the setup step {"go": {...}}: the programs fake answers `go list` and `go test -json` from the Go files
// of the fake tree (CR-13 #836). Each test passes, but those in fail; a test in needs passes only while that file
// of the repository exists; a test in reach_git fails when it runs sealed (C9); seconds is the time a test takes on
// the fake clock. That the real go answers in this form is the programs I/O suite's part (TestRealGoJSON).
type goSpec struct {
	Fail     []string          `json:"fail"`
	Needs    map[string]string `json:"needs"`
	ReachGit []string          `json:"reach_git"`
	Seconds  map[string]int    `json:"seconds"`
}

// goPkg is one package of the fake tree: its folder in the repository and its files.
type fakeGoPkg struct {
	ip, dir, name          string
	goFiles, tests, xtests []string
	imports                []string // in-module imports of all its files
	testFuncs              []string
}

// teachGo teaches the programs fake the go command of the spec.
func (m *memory) teachGo(spec goSpec) {
	m.progs.TeachProgram("go", func(args []string, _ string) sio.Result {
		mod := "."
		if len(args) > 1 && args[0] == "-C" {
			mod, args = args[1], args[2:]
		}
		pkgs, module, err := m.goPackages(mod)
		if err != nil {
			return sio.Result{Exit: 1, Stderr: err.Error()}
		}
		switch {
		case len(args) > 0 && args[0] == "list":
			return sio.Result{Stdout: goListJSON(pkgs, module)}
		case len(args) > 0 && args[0] == "test":
			return m.goTest(spec, pkgs, args[1:])
		}
		return sio.Result{Exit: 2, Stderr: "fake go: unknown command " + strings.Join(args, " ")}
	})
}

// goPackages reads the module in the folder mod: its path from go.mod and each package with Go files.
func (m *memory) goPackages(mod string) (map[string]*fakeGoPkg, string, error) {
	b, err := m.files.Read(path.Join(mod, "go.mod"))
	if err != nil {
		return nil, "", fmt.Errorf("go: cannot find main module")
	}
	module := ""
	for _, l := range strings.Split(string(b), "\n") {
		if r, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			module = strings.TrimSpace(r)
		}
	}
	pkgs := map[string]*fakeGoPkg{}
	fset := token.NewFileSet()
	for p, src := range m.files.Snapshot() {
		rel, ok := strings.CutPrefix(p, strings.TrimPrefix(mod+"/", "./"))
		if mod == "." {
			rel, ok = p, true
		}
		if !ok || path.Ext(p) != ".go" || strings.HasPrefix(p, "/") ||
			slices.ContainsFunc(strings.Split(rel, "/"), func(e string) bool { return e == "vendor" || e == "testdata" }) {
			continue
		}
		f, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %v", p, err)
		}
		dir := path.Dir(rel)
		ip := module
		if dir != "." {
			ip += "/" + dir
		}
		g := pkgs[ip]
		if g == nil {
			g = &fakeGoPkg{ip: ip, dir: path.Join(mod, dir)}
			pkgs[ip] = g
		}
		base := path.Base(p)
		switch {
		case !strings.HasSuffix(base, "_test.go"):
			g.goFiles, g.name = append(g.goFiles, base), f.Name.Name
		case strings.HasSuffix(f.Name.Name, "_test"):
			g.xtests = append(g.xtests, base)
		default:
			g.tests = append(g.tests, base)
		}
		for _, im := range f.Imports {
			if v, _ := strconv.Unquote(im.Path.Value); v == module || strings.HasPrefix(v, module+"/") {
				g.imports = append(g.imports, v)
			}
		}
		if strings.HasSuffix(base, "_test.go") {
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
					g.testFuncs = append(g.testFuncs, fn.Name.Name)
				}
			}
		}
	}
	for _, g := range pkgs {
		sort.Strings(g.goFiles)
		sort.Strings(g.tests)
		sort.Strings(g.xtests)
		sort.Strings(g.testFuncs)
	}
	return pkgs, module, nil
}

// deps gives the in-module packages a package builds from, itself first.
func goDeps(pkgs map[string]*fakeGoPkg, ip string) []string {
	out := []string{ip}
	for i := 0; i < len(out); i++ {
		if g := pkgs[out[i]]; g != nil {
			for _, im := range g.imports {
				if !slices.Contains(out, im) {
					out = append(out, im)
				}
			}
		}
	}
	return out
}

// goListJSON is the answer of `go list -deps -test -json=...`: each package, and the test binary of each package
// with tests ("<path>.test") with what it builds from.
func goListJSON(pkgs map[string]*fakeGoPkg, module string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	for _, ip := range slices.Sorted(func(yield func(string) bool) {
		for k := range pkgs {
			if !yield(k) {
				return
			}
		}
	}) {
		g := pkgs[ip]
		_ = enc.Encode(map[string]any{"ImportPath": ip, "Dir": path.Join(memRoot, g.dir), "Deps": goDeps(pkgs, ip)[1:],
			"GoFiles": g.goFiles, "TestGoFiles": g.tests, "XTestGoFiles": g.xtests})
		if len(g.tests)+len(g.xtests) > 0 {
			_ = enc.Encode(map[string]any{"ImportPath": ip + ".test", "Dir": "/fake/tmp/go-build",
				"Deps": append(goDeps(pkgs, ip), "testing")})
		}
	}
	return b.String()
}

// goTest is the answer of `go test -json [-count=N] [-run pattern] packages`.
func (m *memory) goTest(spec goSpec, pkgs map[string]*fakeGoPkg, args []string) sio.Result {
	var run *regexp.Regexp
	var targets []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-run" && i+1 < len(args):
			run, i = regexp.MustCompile(args[i+1]), i+1
		case strings.HasPrefix(a, "-"):
		default:
			targets = append(targets, a)
		}
	}
	var b strings.Builder
	exit := 0
	event := func(action, pkg, test string, secs float64) {
		e := map[string]any{"Action": action, "Package": pkg}
		if test != "" {
			e["Test"] = test
		}
		if action != "run" {
			e["Elapsed"] = secs
		}
		j, _ := json.Marshal(e)
		b.Write(append(j, '\n'))
	}
	for _, ip := range targets {
		g := pkgs[ip]
		if g == nil {
			event("fail", ip, "", 0)
			exit = 1
			continue
		}
		failed := false
		for _, name := range g.testFuncs {
			if run != nil && !run.MatchString(name) {
				continue
			}
			event("run", ip, name, 0)
			ok := !slices.Contains(spec.Fail, name)
			if p, need := spec.Needs[name]; need {
				if _, err := m.files.Read(p); err != nil {
					ok = false
				}
			}
			if slices.Contains(spec.ReachGit, name) && m.progs.InSealed() {
				ok = false
			}
			secs := spec.Seconds[name]
			m.clock.Advance(time.Duration(secs) * time.Second)
			if ok {
				event("pass", ip, name, float64(secs))
			} else {
				event("fail", ip, name, float64(secs))
				failed, exit = true, 1
			}
		}
		event(map[bool]string{true: "fail", false: "pass"}[failed], ip, "", 0)
	}
	return sio.Result{Exit: exit, Stdout: b.String()}
}
