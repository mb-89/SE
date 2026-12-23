package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/resolve"
	"se/internal/testkit/golden"
)

// unreached is testdata/unreached.yaml: what no program reaches today, each with the card that will connect it.
type unreached struct {
	TestTools []string `yaml:"test-tools"` // folders of code that only tests use
	workflow  []string // the main functions of the programs that only a workflow runs
	Waiting   []struct {
		Card  string
		Parts []string // a package (internal/items) or a function (internal/vc.Commit)
	}
	Names []struct {
		Card  string
		Names []string // a standard name that a manifest asks for and nothing gives
	}
}

// decl is one declaration of the package level, or a method.
type decl struct {
	pkg, name string // internal/vc, Commit or Report.Short
	file      string
	marker    bool // a function with no statement, such as the mark of a closed interface
	uses      []types.Object
	texts     []string // the constant texts in it
	asks      []ask
}

// ask is a call in a declaration with the values of its first text: a standard name, for a hub port.
type ask struct {
	to    *types.Func
	texts []string // the constant, or those of the list that a loop goes over; none: a parameter
}

// code is the module's code with its types, without its tests.
type code struct {
	decls   map[types.Object]*decl
	pkgs    map[string]*types.Package // by folder: internal/vc
	imports map[string][]string
	mains   []string                      // the packages of the programs
	other   map[string][]*types.Signature // the interface methods of the packages of others
	alien   map[string]bool               // what the files of other systems name: "<folder> <name>", a method as ".<name>"
}

// Import gives the module's own packages as they were read here, and each other package from the compiler's cache.
type importers struct {
	module string
	own    map[string]*types.Package
	others types.Importer
}

func (i importers) Import(p string) (*types.Package, error) {
	if f, ok := strings.CutPrefix(p, i.module+"/"); ok {
		return i.own[f], nil
	}
	return i.others.Import(p)
}

// readCode reads the module in dir. It types only the module's own packages, so it takes about two seconds.
func readCode(t *testing.T, dir, module string) *code {
	t.Helper()
	cmd := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Dir,Name,Export,GoFiles,IgnoredGoFiles,Imports", "./...")
	cmd.Dir, cmd.Stderr = dir, os.Stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	c := &code{decls: map[types.Object]*decl{}, pkgs: map[string]*types.Package{}, imports: map[string][]string{},
		other: map[string][]*types.Signature{}, alien: map[string]bool{}}
	fset, export := token.NewFileSet(), map[string]string{}
	imp := importers{module: module, own: c.pkgs, others: importer.ForCompiler(fset, "gc", func(p string) (io.ReadCloser, error) {
		return os.Open(export[p])
	})}
	own := func(p string) string { f, _ := strings.CutPrefix(p, module+"/"); return f }
	for d := json.NewDecoder(strings.NewReader(string(b))); d.More(); { // each package comes after those that it imports
		var p struct {
			ImportPath, Dir, Name, Export    string
			GoFiles, IgnoredGoFiles, Imports []string
		}
		if err := d.Decode(&p); err != nil {
			t.Fatal(err)
		}
		export[p.ImportPath] = p.Export
		folder, ok := strings.CutPrefix(p.ImportPath, module+"/")
		if !ok {
			continue
		}
		for _, i := range p.Imports {
			c.imports[folder] = append(c.imports[folder], own(i))
		}
		if len(p.GoFiles) == 0 {
			continue // a folder of tests
		}
		if p.Name == "main" {
			c.mains = append(c.mains, folder)
		}
		parse := func(names []string) (fs []*ast.File) {
			for _, n := range names {
				if strings.HasSuffix(n, "_test.go") {
					continue
				}
				f, err := parser.ParseFile(fset, filepath.Join(p.Dir, n), nil, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				fs = append(fs, f)
			}
			return fs
		}
		for _, f := range parse(p.IgnoredGoFiles) {
			c.readAlien(f, folder, own)
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
		files := parse(p.GoFiles)
		if c.pkgs[folder], err = (&types.Config{Importer: imp}).Check(p.ImportPath, fset, files, info); err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			c.readFile(f, folder, filepath.Base(fset.Position(f.Pos()).Filename), info)
		}
	}
	seen := map[*types.Package]bool{}
	for _, p := range c.pkgs {
		c.readOthers(p, seen)
	}
	return c
}

// readAlien keeps the names that a file of another system uses: this system cannot type the file.
func (c *code) readAlien(f *ast.File, folder string, own func(string) string) {
	from := map[string]string{}
	for _, i := range f.Imports {
		p, _ := strconv.Unquote(i.Path.Value)
		name := p[strings.LastIndex(p, "/")+1:]
		if i.Name != nil {
			name = i.Name.Name
		}
		from[name] = own(p)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok && from[x.Name] != "" {
				c.alien[from[x.Name]+" "+n.Sel.Name] = true
				return false
			}
			for _, p := range append(slices.Collect(maps.Values(from)), folder) {
				c.alien[p+" ."+n.Sel.Name] = true
			}
		case *ast.Ident:
			c.alien[folder+" "+n.Name] = true
		}
		return true
	})
}

// readFile keeps the declarations of a file with what each uses.
func (c *code) readFile(f *ast.File, folder, file string, info *types.Info) {
	add := func(id *ast.Ident, n ast.Node) *decl {
		d := &decl{pkg: folder, name: id.Name, file: file}
		c.decls[info.Defs[id]] = d
		over := map[types.Object][]string{} // the variable of a loop: the constant texts of what it goes over
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.RangeStmt:
				ast.Inspect(n.X, func(x ast.Node) bool {
					if e, ok := x.(ast.Expr); ok {
						for _, v := range []ast.Expr{n.Key, n.Value} {
							if id, isID := v.(*ast.Ident); isID {
								over[info.Defs[id]] = append(over[info.Defs[id]], text(e, info)...)
							}
						}
					}
					return true
				})
			case *ast.Ident:
				if o := info.Uses[n]; o != nil {
					d.uses = append(d.uses, origin(o))
				}
			case *ast.CallExpr:
				if a, ok := asked(n, info, over); ok {
					d.asks = append(d.asks, a)
				}
			}
			if e, ok := n.(ast.Expr); ok {
				d.texts = append(d.texts, text(e, info)...)
			}
			return true
		})
		return d
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			n := add(d.Name, d)
			n.marker = d.Body != nil && len(d.Body.List) == 0
			if r := info.Defs[d.Name].(*types.Func).Signature().Recv(); r != nil {
				t := r.Type()
				if p, ok := t.(*types.Pointer); ok {
					t = p.Elem()
				}
				n.name = t.(*types.Named).Obj().Name() + "." + n.name
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					add(s.Name, s)
				case *ast.ValueSpec:
					for _, id := range s.Names {
						add(id, s)
					}
				}
			}
		}
	}
}

// readOthers keeps the interface methods of the packages of others: they may call a method that nothing here calls.
func (c *code) readOthers(p *types.Package, seen map[*types.Package]bool) {
	if seen[p] {
		return
	}
	seen[p] = true
	for _, q := range p.Imports() {
		c.readOthers(q, seen)
	}
	if slices.Contains(slices.Collect(maps.Values(c.pkgs)), p) {
		return
	}
	for _, n := range p.Scope().Names() {
		if i, ok := p.Scope().Lookup(n).Type().Underlying().(*types.Interface); ok {
			for m := range i.Methods() {
				c.other[m.Name()] = append(c.other[m.Name()], m.Signature())
			}
		}
	}
}

// asked gives the function that a call names and the values of the first text among its arguments.
func asked(n *ast.CallExpr, info *types.Info, over map[types.Object][]string) (ask, bool) {
	var id *ast.Ident
	switch f := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return ask{}, false
	}
	f, ok := info.Uses[id].(*types.Func)
	if !ok {
		return ask{}, false
	}
	for _, e := range n.Args {
		if b, ok := info.TypeOf(e).Underlying().(*types.Basic); ok && b.Info()&types.IsString != 0 {
			a := ask{to: f.Origin(), texts: text(e, info)}
			if v, ok := e.(*ast.Ident); ok && a.texts == nil {
				a.texts = over[info.Uses[v]]
			}
			return a, true
		}
	}
	return ask{}, false
}

// text gives the value of an expression that is a constant text, or none.
func text(e ast.Expr, info *types.Info) []string {
	if v := info.Types[e].Value; v != nil && v.Kind() == constant.String {
		return []string{constant.StringVal(v)}
	}
	return nil
}

// origin gives the declared object of a use: a use of a generic one has an object of its own.
func origin(o types.Object) types.Object {
	switch o := o.(type) {
	case *types.Func:
		return o.Origin()
	case *types.Var:
		return o.Origin()
	}
	return o
}

// under says whether the package folder is one of the folders, or is below one.
func under(folder string, folders []string) bool {
	return slices.ContainsFunc(folders, func(f string) bool { return folder == f || strings.HasPrefix(folder, f+"/") })
}

// reach gives the packages and the declarations that the parts reach. A part is a package, with all that it declares,
// or a function. A program is its main function. A method is reached when its type is, and a reached call through an
// interface, or an interface of others, has its name and its signature.
func (c *code) reach(parts map[string]bool) (map[string]bool, map[types.Object]bool) {
	pkgs, seen := map[string]bool{}, map[types.Object]bool{}
	called := maps.Clone(c.other)
	var todo []types.Object
	add := func(o types.Object) {
		if c.decls[o] != nil && !seen[o] {
			seen[o] = true
			todo = append(todo, o)
		}
	}
	var link func(p string)
	link = func(p string) {
		if c.pkgs[p] == nil || pkgs[p] {
			return
		}
		pkgs[p] = true
		for _, i := range c.imports[p] {
			link(i)
		}
	}
	for o, d := range c.decls {
		if parts[d.pkg] || parts[d.pkg+"."+d.name] {
			link(d.pkg)
			add(o)
		}
	}
	for o, d := range c.decls {
		_, method, ok := strings.Cut(d.name, ".")
		if ok {
			method = "." + method
		} else {
			method = d.name
		}
		if pkgs[d.pkg] && (d.name == "init" || c.alien[d.pkg+" "+method]) {
			add(o)
		}
	}
	for len(todo) > 0 {
		for len(todo) > 0 {
			o := todo[0]
			todo = todo[1:]
			for _, u := range c.decls[o].uses {
				add(u)
				if f, ok := u.(*types.Func); ok && f.Signature().Recv() != nil && types.IsInterface(f.Signature().Recv().Type()) {
					called[f.Name()] = append(called[f.Name()], f.Signature())
				}
			}
		}
		for o := range seen {
			if _, ok := o.(*types.TypeName); !ok || types.IsInterface(o.Type()) {
				continue
			}
			for m := range types.NewMethodSet(types.NewPointer(o.Type())).Methods() {
				f := origin(m.Obj()).(*types.Func)
				if slices.ContainsFunc(called[f.Name()], func(s *types.Signature) bool { return types.Identical(s, f.Signature()) }) ||
					slices.Contains([]string{"Unwrap", "Is", "As", "IsZero"}, f.Name()) { // errors and encoding ask for these by hand
					add(f)
				}
			}
		}
	}
	return pkgs, seen
}

// inWorkflows gives the folders of the module that the workflows of this repository build: a program there has no release.
func inWorkflows(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("../../../.github/workflows/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflow file: %v", err)
	}
	out := map[string]bool{}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if _, args, ok := strings.Cut(l, "go build "); ok {
				for _, w := range strings.Fields(args) {
					if f, ok := strings.CutPrefix(w, "./"); ok {
						out[strings.TrimRight(f, "/)")] = true // a subshell ends with )
					}
				}
			}
		}
	}
	return out
}

// programs gives the main function of each program in cmd/.
func (c *code) programs() map[string]bool {
	out := map[string]bool{}
	for _, m := range c.mains {
		if strings.HasPrefix(m, "cmd/") {
			out[m+".main"] = true
		}
	}
	return out
}

// fake says whether a function is a test's stand-in for an outside thing: it stays beside the door that it copies.
func (d *decl) fake() bool { return strings.Contains(strings.ToLower(d.name+" "+d.file), "fake") }

// judge gives the faults of the code against the list, and the number of functions that wait.
func (c *code) judge(l unreached) (faults []string, waiting map[string]int) {
	waiting = map[string]int{}
	parts := c.programs()
	for _, m := range l.workflow {
		parts[m] = true
	}
	livePkgs, live := c.reach(parts)
	for p := range c.pkgs {
		if under(p, l.TestTools) {
			parts[p] = true
		}
	}
	byName := map[string]types.Object{}
	for o, d := range c.decls {
		if _, ok := o.(*types.Func); ok {
			byName[d.pkg+"."+d.name] = o
			if d.fake() {
				parts[d.pkg+"."+d.name] = true
			}
		}
	}
	_, tools := c.reach(parts)
	for _, w := range l.Waiting {
		if w.Card == "" {
			faults = append(faults, "an entry names no card: "+strings.Join(w.Parts, ", "))
		}
		for _, p := range w.Parts {
			switch {
			case parts[p]:
				faults = append(faults, p+" is on the list twice, or is a test tool; take it off")
			case c.pkgs[p] == nil && byName[p] == nil:
				faults = append(faults, p+" is on the list and is no package and no function; take it off")
			case livePkgs[p] || live[byName[p]]:
				faults = append(faults, p+" is reached now; take it off the list")
			}
			parts[p] = true
		}
	}
	pkgs, all := c.reach(parts)
	for p := range c.pkgs {
		if !pkgs[p] {
			faults = append(faults, p+" is in no program; call it from one or delete it")
		}
	}
	for o, d := range c.decls {
		if _, ok := o.(*types.Func); !ok || d.marker {
			continue
		}
		if !tools[o] {
			waiting[d.pkg]++
		}
		if !all[o] && pkgs[d.pkg] {
			faults = append(faults, d.pkg+"."+d.name+" ("+d.file+") is reached by no program; call it from one or delete it")
		}
	}
	slices.Sort(faults)
	return faults, waiting
}

func readList(t *testing.T) unreached {
	t.Helper()
	b, err := os.ReadFile("testdata/unreached.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var l unreached
	if err := yaml.Unmarshal(b, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

// Every part is reached: a program in se/cmd reaches each package and each function, or the list names it with the
// card that will connect it. The list only gets shorter.
//
// Every name is given: each request that a manifest declares has a part of a program that answers it, and each value that
// a manifest reads has one that writes it. No program asks GitHub. TestOffersAnswer asks the requests of the commands for real.
func TestEveryPartIsReached(t *testing.T) {
	c, l := readCode(t, "../..", "se"), readList(t)
	for f := range inWorkflows(t) { // such as the cleanup of the branches
		if slices.Contains(c.mains, f) {
			l.workflow = append(l.workflow, f+".main")
		}
	}
	faults, waiting := c.judge(l)
	for _, f := range faults {
		t.Error(f)
	}
	checkCounts(t, waiting)
	for _, f := range c.asksGitHub() {
		t.Error(f)
	}
	reg, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range c.unnamed(reg, l) {
		t.Error(f)
	}
}

// counts is the file with the number of functions that no program and no test tool reaches, per package: one line each, so that
// two branches that change two packages both keep their line (.gitattributes joins the file by lines).
const counts = "testdata/unreached.counts"

// checkCounts compares the functions with no caller in each package with the numbers in the file counts.
func checkCounts(t *testing.T, waiting map[string]int) {
	t.Helper()
	var got []string
	for _, p := range slices.Sorted(maps.Keys(waiting)) {
		got = append(got, fmt.Sprintf("%s %d", p, waiting[p]))
	}
	if golden.Renew() {
		if err := os.WriteFile(counts, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(counts)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSpace(string(b)), "\n")
	for _, l := range got {
		if !slices.Contains(want, l) {
			t.Errorf("%s: functions with no caller, and %s has another number; call a new one from a program or delete it, and once the number "+
				"is lower, or after a join of two branches, run %s", l, counts, golden.Remedy(t))
		}
	}
	for _, l := range want {
		if !slices.Contains(got, l) {
			t.Errorf("%s: the line of %s is not what the code gives; remedy: %s", l, counts, golden.Remedy(t))
		}
	}
}

// asksGitHub gives the functions of the forge door that a program in cmd/ reaches. GitHub counts the calls of one account
// together, so a call that SE makes by itself can stop the tools of the person: se-flow alone asks GitHub. One reader is free: Ask
// (Open, Issue), for the yes of the person to a release. It sends no sign-in, so it takes nothing from the account.
func (c *code) asksGitHub() (faults []string) {
	_, live := c.reach(c.programs())
	for o := range live {
		if f, ok := o.(*types.Func); ok && c.decls[o] != nil && c.decls[o].pkg == "internal/io/forge" && f.Exported() && !slices.Contains([]string{"Error", "Ask", "Open", "Issue"}, f.Name()) {
			faults = append(faults, "internal/io/forge."+c.decls[o].name+" is reached by a program: SE asks GitHub nothing")
		}
	}
	slices.Sort(faults)
	return faults
}

// given gives the names that the reached code answers or writes: those that it gives to a call of the hub port, or to a
// function that does so, and the requests that se answers itself (cli.Here).
func (c *code) given() map[string]bool {
	_, seen := c.reach(c.programs())
	givers, names := map[*types.Func]bool{}, map[string]bool{}
	gives := func(f *types.Func) bool {
		n := f.FullName()
		return givers[f] || n == "(se/internal/io.HubPort).Answer" || n == "(se/internal/io.HubPort).Write"
	}
	for n := -1; n != len(givers); { // a giver of a giver is one too
		n = len(givers)
		for o := range seen {
			f, ok := o.(*types.Func)
			if !ok {
				continue
			}
			d := c.decls[o]
			asks := d.asks
			if strings.HasSuffix(f.Signature().Results().String(), "map[string]se/internal/cli.Here)") {
				asks, givers[f] = []ask{{to: f, texts: d.texts}}, true
			}
			for _, a := range asks {
				if !gives(a.to) {
					continue
				}
				for _, s := range a.texts {
					names[s] = true
				}
				givers[f] = givers[f] || a.texts == nil
			}
		}
	}
	return names
}

// unnamed gives a fault for each name that a manifest declares and nothing gives.
func (c *code) unnamed(ms []*resolve.Manifest, l unreached) (faults []string) {
	given, want := c.given(), map[string]string{}
	for _, m := range ms {
		for _, p := range m.Ports {
			if kind, _, _ := strings.Cut(p.Port, " "); kind != "out" {
				for _, n := range p.Name {
					want[n] = m.Element
				}
			}
		}
	}
	has := func(n string) bool {
		family, ok := strings.CutSuffix(n, "*")
		return given[n] || ok && slices.ContainsFunc(slices.Collect(maps.Keys(given)), func(g string) bool { return strings.HasPrefix(g, family) })
	}
	waits := map[string]bool{}
	for _, w := range l.Names {
		for _, n := range w.Names {
			waits[n] = true
			if want[n] == "" || has(n) || w.Card == "" {
				faults = append(faults, n+" is given now, or nothing asks for it, or its entry has no card; take it off the list")
			}
		}
	}
	for n, by := range want {
		if !has(n) && !waits[n] {
			faults = append(faults, n+" is declared by "+by+" and no part of a program gives it; start one that does, or take the port away")
		}
	}
	slices.Sort(faults)
	return faults
}

// The check finds a function, a package and an entry of the list that should not be there. It keeps what a program
// reaches through a call, an interface of its own or of others, a table, an init, or a file of another system.
func TestUnreachedPartIsFound(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":        "module plant\n\ngo 1.24\n",
		"cmd/p/main.go": "package main\n\nimport (\n\t\"fmt\"\n\n\t\"plant/a\"\n)\n\nfunc main() { fmt.Println(a.Table[0](), a.T{}); a.Ask(a.T{}) }\n",
		"a/a.go": `package a

type Asker interface{ Asked() }

type T struct{}

func (T) Asked()         {}
func (T) String() string { return called() }
func (T) Alone() string  { return "" }

var Table = []func() string{inTable}

func Ask(a Asker)     { a.Asked() }
func called() string  { return "" }
func inTable() string { return "" }
func init()           { fromInit() }
func fromInit() int   { return 1 }
func onOther() int    { return 1 }
func Orphan() int     { return below() }
func below() int      { return 1 }
func Listed() int     { return belowListed() }
func belowListed() int { return 1 }

type FakeDoor struct{}

func (FakeDoor) Open() int { return 1 }
`,
		"a/a_plan9.go": "package a\n\nfunc other() int { return onOther() }\n",
		"b/b.go":       "package b\n\nfunc B() int { return 1 }\n",
		"c/c.go":       "package c\n\nfunc C() int { return 1 }\n",
		"tool/t/t.go":  "package t\n\nfunc T() int { return 1 }\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var l unreached
	if err := yaml.Unmarshal([]byte("test-tools: [tool]\nwaiting:\n  - {card: X, parts: [a.Listed, a.called, a.Gone, c]}\n"), &l); err != nil {
		t.Fatal(err)
	}
	got, waiting := readCode(t, dir, "plant").judge(l)
	want := []string{
		"a.Gone is on the list and is no package and no function; take it off",
		"a.Orphan (a.go) is reached by no program; call it from one or delete it",
		"a.T.Alone (a.go) is reached by no program; call it from one or delete it",
		"a.below (a.go) is reached by no program; call it from one or delete it",
		"a.called is reached now; take it off the list",
		"b is in no program; call it from one or delete it",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !maps.Equal(waiting, map[string]int{"a": 5, "b": 1, "c": 1}) { // Alone, Orphan, below, Listed, belowListed; B; C
		t.Errorf("%v functions wait", waiting)
	}
}
