package testsel

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	sio "se/internal/io"
)

// graph says which declaration of a Go module uses which, read from the source with its types. A node is a declaration,
// known by its key: the package, and the name (F, T, T.M).
//
// A call through an interface leads to the method of a type only when both can be seen in the source: the test reaches
// the type, and a call of that method through an interface that the type satisfies. Go's own packages are not read, so a
// type counts there for each interface of theirs that it satisfies (error, fmt.Stringer, json.Marshaler), and an error for
// its Unwrap, Is and As. What reflection, a program that a test starts, or a file that it opens hides is not seen.
type graph struct {
	table
	uses   [][]int32
	calls  map[int32][]pair           // by the method of an interface: the types that satisfy it
	kinds  map[int32][]pair           // the same by the type
	lists  map[string][]lister        // by the key of a type: the declarations with a switch or a list over its constants
	consts map[string]map[string]bool // by the key of a type: the keys of its constants in the module
	gives  map[int32]bool             // the functions that only return something: they hand on what a variable binds
	alls   map[int32]int32            // the functions that take nothing and give a list or a map, with the type that they are a method of (-1: none)
	makes  map[int32][]int32          // the functions that take nothing and give an object, with its type
	alone  map[int32]bool             // the functions to which nobody tells an entry, and the variables of the test files
	asks   map[int32]bool             // the declarations of the test files
	in     map[int32]string           // the package that holds the declaration
	binds  map[int32][]string         // the files that a variable binds, as patterns of the repository
	reads  map[int32][]string         // what a declaration of a test file names in other folders (opened), as names takes it
}

// pair is a type that satisfies an interface: the method m of the interface leads to the declaration to.
type pair struct{ typ, m, to int32 }

// table gives each key its number.
type table struct {
	ids  map[string]int32
	keys []string
}

func (t *table) id(key string) int32 {
	if i, ok := t.ids[key]; ok {
		return i
	}
	i := int32(len(t.keys))
	t.ids[key], t.keys = i, append(t.keys, key)
	return i
}

// constant notes the constant key of the type t in consts.
func constant(consts map[string]map[string]bool, t, key string) {
	if consts[t] == nil {
		consts[t] = map[string]bool{}
	}
	consts[t][key] = true
}

// lister is a declaration with one switch or one list that names some constants of a type, each by its key.
type lister struct {
	decl  int32
	names map[string]bool
}

// starts is the node of a package that uses each init of it: every test whose program holds the package runs them.
func starts(pkg string) string { return pkg + ".(init)" }

// exportArgs give the compiled form of the packages of other modules and of Go, for their types.
func exportArgs(pkgs []string) []string {
	return append([]string{"list", "-buildvcs=false", "-e", "-export", "-json=ImportPath,Export"}, pkgs...)
}

// checker reads the types of the packages of a module. A package of the module is read from its source, so that no
// changed package has to be compiled first; any other from its compiled form.
type checker struct {
	fset  *token.FileSet
	done  map[string]*types.Package
	other types.Importer
	lost  error          // of a package that go compiled and whose types cannot be read, or whose file could not be read now (errUnread)
	own   *types.Package // the package with its own test files, for its tests of the package x_test
}

func (c *checker) Import(p string) (*types.Package, error) {
	if c.own != nil && c.own.Path() == p {
		return c.own, nil
	}
	if q := c.done[p]; q != nil {
		return q, nil
	}
	if p == "unsafe" {
		return types.Unsafe, nil
	}
	q, err := c.other.Import(p)
	if err != nil && !errors.Is(err, errNoForm) && c.lost == nil {
		c.lost = fmt.Errorf("the types of %s: %w", p, err)
	}
	if err != nil { // go compiled it not, as an import that is not there yet: the rest of the code still says enough
		q = types.NewPackage(p, path.Base(p))
		q.MarkComplete()
	}
	c.done[p] = q
	return q, nil
}

// compiled says where the compiled form of each package outside a module stands. It holds for one state of the module file.
type compiled struct {
	module string // the hash of the files that rule the build (moduleFiles)
	at     map[string]string
}

// errTypes is the error of a source whose compiled packages are there, and their types cannot be read.
var errTypes = errors.New("the types of the packages outside the module cannot be read")

// errUnread is the error of a compiled package whose file could not be read now: the next reading can have it.
var errUnread = errors.New("the compiled package could not be read")

// errNoForm is the error of a package that go did not compile.
var errNoForm = errors.New("no compiled form")

// ask asks go for the packages and keeps what it says.
func (c *compiled) ask(x sio.IO, m string, pkgs []string) error {
	r, err := x.Programs.Run("go", inModule(m, exportArgs(pkgs)), "")
	if err != nil {
		return err
	}
	if r.Exit != 0 {
		return fmt.Errorf("go list -export: %s", strings.TrimSpace(r.Stderr))
	}
	listed, err := decodeAll[struct{ ImportPath, Export string }](r.Stdout)
	if err != nil {
		return fmt.Errorf("go list -export: %w", err)
	}
	for _, p := range listed {
		c.at[p.ImportPath] = p.Export
	}
	return nil
}

// besideTheModule says whether the files that rule the build bring in a folder by its path (replace, use): its source can change with no
// change of these files.
func besideTheModule(x sio.IO, m string) bool {
	return slices.ContainsFunc(moduleFiles(m), func(f string) bool {
		b, err := x.Files.Read(f)
		return err == nil && folderOf.Match(b)
	})
}

// folderOf is a path of a folder in a go.mod or a go.work.
var folderOf = regexp.MustCompile(`(?m)(=>|^\s*use\b|^)\s*"?(\.\.?/|/|[A-Za-z]:[/\\])`)

// readModel reads the module in the folder m. known is what an earlier reading learned of the packages outside it, and comes back with
// what this one learned; an empty one knows nothing. An error: go does not say where the compiled packages are.
func readModel(x sio.IO, m string, plain map[string]goPackage, dirs map[string]string, known compiled) (*model, compiled, error) {
	outside := map[string]bool{}
	for _, p := range plain {
		for _, i := range slices.Concat(p.Imports, p.TestImports, p.XTestImports) {
			if _, own := plain[i]; !own && i != "unsafe" && i != "C" {
				outside[i] = true
			}
		}
	}
	module, err := filesHash(x.Files, moduleFiles(m))
	if err != nil {
		return nil, known, err
	}
	for _, v := range []string{"GOFLAGS", "GOOS", "GOARCH", "GOROOT", "GOTOOLCHAIN", "GOEXPERIMENT", "CGO_ENABLED"} {
		module += " " + x.Env[v]
	}
	export := compiled{module: module, at: map[string]string{}}
	if known.module == module && !besideTheModule(x, m) {
		maps.Copy(export.at, known.at)
	}
	old := maps.Clone(export.at)
	maps.DeleteFunc(outside, func(p string, _ bool) bool { return export.at[p] != "" })
	if len(outside) > 0 {
		if err := export.ask(x, m, slices.Sorted(maps.Keys(outside))); err != nil {
			return nil, known, err
		}
	}
	c := &checker{fset: token.NewFileSet(), done: map[string]*types.Package{}}
	unread := func(err error) (io.ReadCloser, error) { return nil, fmt.Errorf("%w: %w", errUnread, err) }
	c.other = importer.ForCompiler(c.fset, "gc", func(p string) (io.ReadCloser, error) {
		if export.at[p] == "" {
			return nil, fmt.Errorf("%s: %w", p, errNoForm)
		}
		b, err := x.Files.Read(export.at[p])
		if errors.Is(err, sio.ErrNotFound) && export.at[p] == old[p] { // go takes old files out of its cache: one ask for all of them
			pkgs := slices.Sorted(maps.Keys(old))
			old = nil
			if err := export.ask(x, m, pkgs); err != nil {
				return unread(err)
			}
			b, err = x.Files.Read(export.at[p])
		}
		if err != nil {
			return unread(err)
		}
		return io.NopCloser(bytes.NewReader(b)), nil
	})
	out := &model{c: c, table: table{ids: map[string]int32{}}, parts: map[string]*share{}}
	order := inOrder(plain)
	files, err := parseAll(x, c.fset, plain, dirs, order)
	if err != nil {
		return nil, known, err
	}
	for _, ip := range order {
		out.parts[ip] = out.table.newPart(files, dirs[ip], plain[ip])
		c.done[ip] = out.parts[ip].read(c, &out.table, ip, dirs[ip], at(files, dirs[ip], plain[ip].GoFiles, plain[ip].CgoFiles), len(plain[ip].TestGoFiles) == 0)
	}
	for _, ip := range order { // a test can import a package that imports the one under test
		out.parts[ip].tests(c, &out.table, files, ip, dirs[ip], plain[ip])
	}
	if errors.Is(c.lost, errUnread) {
		return nil, export, c.lost
	}
	if c.lost != nil { // without the interfaces of a package a method that it calls would look unused
		return nil, export, fmt.Errorf("%w (%w)", errTypes, c.lost)
	}
	out.g = out.joined()
	return out, export, nil
}

// source is a Go file as it was read: the hash of its text, and what it declares; bad: it does not parse.
type source struct {
	parsed
	sum [sha256.Size]byte
	bad bool
}

// parseAll reads the Go files of the packages ips, some at a time.
func parseAll(x sio.IO, fset *token.FileSet, plain map[string]goPackage, dirs map[string]string, ips []string) (map[string]source, error) {
	var ps []string
	var unread error
	for _, ip := range ips {
		for _, n := range plain[ip].read() {
			ps = append(ps, path.Join(dirs[ip], n))
		}
	}
	out, mu := map[string]source{}, sync.Mutex{}
	err := atOnce(ps, func() func(string) {
		return func(p string) {
			b, err := x.Files.Read(p)
			if err != nil {
				if !errors.Is(err, sio.ErrNotFound) { // one that went since the listing is no hole
					mu.Lock()
					unread = fmt.Errorf("%s: %w", p, err)
					mu.Unlock()
				}
				return
			}
			f, err := parseDecls(fset, p, b)
			mu.Lock()
			out[p] = source{f, sha256.Sum256(b), err != nil}
			mu.Unlock()
		}
	})
	return out, cmp.Or(err, unread)
}

// read gives the names of the Go files that the graph is read from.
func (p goPackage) read() []string {
	return slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles)
}

// at gives those of the files with the names in the folder dir that parse.
func at(files map[string]source, dir string, names ...[]string) (out []parsed) {
	for _, n := range slices.Concat(names...) {
		if f, ok := files[path.Join(dir, n)]; ok && !f.bad {
			out = append(out, f.parsed)
		}
	}
	return out
}

// inOrder gives the packages, each after those that it imports.
func inOrder(plain map[string]goPackage) []string {
	var out []string
	met := map[string]bool{}
	var add func(ip string)
	add = func(ip string) {
		if p, ok := plain[ip]; ok && !met[ip] {
			met[ip] = true
			for _, i := range p.Imports {
				add(i)
			}
			out = append(out, ip)
		}
	}
	for _, ip := range slices.Sorted(maps.Keys(plain)) {
		add(ip)
	}
	return out
}

// keyOf gives the key of the package-level declaration o of the module, "" for any other object.
func keyOf(o types.Object) string {
	if o == nil || o.Pkg() == nil {
		return ""
	}
	p := o.Pkg().Path()
	if f, ok := o.(*types.Func); ok {
		f = f.Origin()
		r := f.Signature().Recv()
		if r == nil {
			return p + "." + f.Name()
		}
		if n := namedOf(r.Type()); n != nil && n.Obj().Pkg() != nil {
			return n.Obj().Pkg().Path() + "." + n.Obj().Name() + "." + f.Name()
		}
		return ""
	}
	if o.Parent() == o.Pkg().Scope() {
		return p + "." + o.Name()
	}
	return ""
}

// keyOf is the key of o, and for the method of an interface it keeps the interface: the module calls it.
func (rd *share) keyOf(o types.Object) string {
	f, ok := o.(*types.Func)
	if !ok || f.Signature().Recv() == nil {
		return keyOf(o)
	}
	i, ok := f.Signature().Recv().Type().Underlying().(*types.Interface)
	if !ok {
		return keyOf(o)
	}
	key := keyOf(o)
	if key == "" || namedOf(f.Signature().Recv().Type()) == nil { // an interface with no name
		key = "interface." + f.Name() + " " + f.Signature().String()
	}
	if !slices.Contains(rd.faces[key], i) {
		rd.faces[key] = append(rd.faces[key], i)
	}
	return key
}

// namedOf gives the type with a name behind t or a pointer to it; nil for none.
func namedOf(t types.Type) *types.Named {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	n, _ := t.(*types.Named)
	if n != nil {
		n = n.Origin()
	}
	return n
}

// read checks the package ip with its files and adds their declarations to the share; add false: only its types are
// needed, for the package comes again with its test files.
func (rd *share) read(c *checker, ids *table, ip, dir string, files []parsed, add bool) *types.Package {
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: c, Error: rd.fault, IgnoreFuncBodies: !add, DisableUnusedImportCheck: true, FakeImportC: true}
	var fs []*ast.File
	for _, f := range files {
		fs = append(fs, f.file)
	}
	pkg, _ := conf.Check(ip, c.fset, fs, info) // an error stands in the build of the package; what is read still counts
	if pkg == nil {
		return types.NewPackage(ip, path.Base(ip))
	}
	for _, n := range pkg.Scope().Names() { // both readings count: other packages see the one without the tests
		if t, ok := pkg.Scope().Lookup(n).(*types.TypeName); ok && !t.IsAlias() {
			if nt, ok := t.Type().(*types.Named); ok && !types.IsInterface(nt) {
				rd.named = append(rd.named, nt)
			}
		}
	}
	if !add {
		return pkg
	}
	for _, f := range files {
		start := ids.id(starts(ip))
		if strings.HasSuffix(f.path, "_test.go") && !strings.HasSuffix(ip, "_test") {
			start = ids.id(starts(ip + "_test")) // only the tests of the package hold this file
		}
		for _, d := range f.decls {
			from := ids.id(ip + "." + d.name)
			rd.in[from] = strings.TrimSuffix(ip, "_test")
			if d.kind == "const" {
				if o := pkg.Scope().Lookup(d.name); o != nil {
					if t := namedOf(o.Type()); t != nil {
						constant(rd.consts, keyOf(t.Obj()), ip+"."+d.name)
					}
				}
			}
			if d.kind == "init" {
				rd.uses[start] = append(rd.uses[start], from)
			}
			for _, b := range d.binds {
				rd.binds[from] = append(rd.binds[from], path.Join(dir, strings.TrimPrefix(b, "all:")))
			}
			if handsOn(d.node) {
				rd.gives[from] = true
			}
			if n, ok := d.node.(*ast.FuncDecl); ok {
				if f, ok := info.Defs[n.Name].(*types.Func); ok {
					rd.whole(ids, from, f)
				}
			}
			if strings.HasSuffix(f.path, "_test.go") {
				rd.asks[from] = true
				if d.kind == "var" || strings.HasPrefix(d.name, "Test") {
					rd.alone[from] = true
				}
				rd.reads[from] = append(rd.reads[from], opened(dir, d.node, f.reads)...)
			}
			rd.decl(ids, ip, from, d, info)
		}
	}
	return pkg
}

// handsOn says whether the function n only returns names, texts and calls with no argument: it hands on what it has.
func handsOn(n ast.Node) bool {
	fn, ok := n.(*ast.FuncDecl)
	if !ok || fn.Recv != nil || fn.Body == nil || len(fn.Body.List) != 1 {
		return false
	}
	r, ok := fn.Body.List[0].(*ast.ReturnStmt)
	return ok && !slices.ContainsFunc(r.Results, func(e ast.Expr) bool {
		if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 0 {
			e = c.Fun
		}
		switch e.(type) {
		case *ast.Ident, *ast.SelectorExpr, *ast.BasicLit:
			return false
		}
		return true
	})
}

// whole notes the function f, the node n, when nobody tells it an entry: it takes no argument, but for the test's own t.
// Then the list, the map or the bytes that it gives are the whole of what it reads, and so are those that a method gives of
// the object that it makes.
func (rd *share) whole(ids *table, n int32, f *types.Func) {
	s := f.Signature()
	for i := range s.Params().Len() {
		if t := s.Params().At(i).Type().String(); !strings.HasPrefix(t, "*testing.") && t != "testing.TB" {
			return
		}
	}
	rd.alone[n] = true
	for i := range s.Results().Len() {
		t := s.Results().At(i).Type()
		switch t.Underlying().(type) {
		case *types.Slice, *types.Map:
			rd.alls[n] = -1
			if r := s.Recv(); r != nil {
				if t := namedOf(r.Type()); t != nil {
					rd.alls[n] = ids.id(keyOf(t.Obj()))
				}
			}
		default:
			if t := namedOf(t); t != nil && t.Obj().Pkg() != nil {
				rd.makes[n] = append(rd.makes[n], ids.id(keyOf(t.Obj())))
			}
		}
	}
}

// opened gives what the declaration n of a test in the folder dir names with a path from its own folder: a file, as "../agents/se.md",
// "fix/a.json" or filepath.Join("..", "testdata", "a.json"), and a folder above or beside its own, as "../..", "../cases/" + name or
// filepath.Join("..", name). Nobody knows what the test reads in a folder, so each file below it counts, and it ends with a slash here. Where
// the file of the declaration states what it reads ("se: reads"), stated stands in place of its folders.
func opened(dir string, n ast.Node, stated []string) []string {
	var out []string
	folders := false
	add := func(p string) {
		if len(p) < 200 && strings.ContainsAny(p, "./") && !strings.ContainsAny(p, " \n:") && !path.IsAbs(p) {
			if p = path.Join(dir, p); !strings.HasPrefix(p, "..") {
				out = append(out, p)
			}
		}
	}
	// below adds the path p as a folder, when it leads out of the folder of the test. A file with that path counts too.
	below := func(p string) {
		if p = path.Clean(p); (p == ".." || strings.HasPrefix(p, "../")) && len(p) < 200 && !strings.ContainsAny(p, " \n:") {
			if p = path.Join(dir, p); p != ".." && !strings.HasPrefix(p, "../") {
				folders = true
				if len(stated) == 0 {
					out = append(out, p+"/")
				}
			}
		}
	}
	text := func(e ast.Expr) (string, bool) {
		l, ok := e.(*ast.BasicLit)
		if !ok || l.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(l.Value)
		return s, err == nil
	}
	part := map[ast.Expr]bool{} // the texts that are only a part of a path
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BasicLit:
			if s, ok := text(n); ok {
				add(s)
				if !part[n] {
					below(s)
				}
			}
		case *ast.BinaryExpr: // "../cases/" + name: the folder of what follows
			s, ok := text(n.X)
			if ok && !part[n] {
				below(s[:strings.LastIndex(s, "/")+1])
			}
			part[n.X], part[n.Y] = ok || part[n], true
		case *ast.CallExpr:
			f, ok := n.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if of, ok := f.X.(*ast.Ident); ok && of.Name == "strings" { // it compares or cuts a text, and opens nothing
				for _, a := range n.Args {
					part[a] = true
				}
			}
			if f.Sel.Name == "Join" {
				var parts []string
				for i, a := range n.Args {
					s, ok := text(a)
					if ok && len(parts) == i {
						parts = append(parts, s)
					}
					part[a] = ok || i > 0
				}
				if below(path.Join(parts...)); len(parts) == len(n.Args) {
					add(path.Join(parts...))
				}
			}
		}
		return true
	})
	if folders {
		for _, p := range stated {
			out = append(out, p+"/")
		}
	}
	return out
}

// names says whether the path p that opened gives, as a path of the repository, names the file f or a folder that holds it.
func names(p, f string) bool {
	if below, ok := strings.CutSuffix(p, "/"); ok {
		return below == "." || covers(below, f)
	}
	ok, _ := path.Match(p, f)
	return ok
}

// decl adds what the declaration d uses.
func (rd *share) decl(ids *table, ip string, from int32, d decl, info *types.Info) {
	met := map[int32]bool{from: true}
	use := func(key string) {
		if key == "" {
			return
		}
		if to := ids.id(key); !met[to] {
			met[to] = true
			rd.uses[from] = append(rd.uses[from], to)
		}
	}
	if i := strings.LastIndex(d.name, "."); d.kind == "method" && i > 0 {
		use(ip + "." + d.name[:i]) // a method works on its type
	}
	fields := func(e ast.Expr) ([]ast.Expr, bool) { // the fields of a struct that is written out, or of a pointer to one
		if u, ok := e.(*ast.UnaryExpr); ok {
			e = u.X
		}
		c, ok := e.(*ast.CompositeLit)
		if !ok || info.Types[c].Type == nil {
			return nil, false
		}
		t := info.Types[c].Type.Underlying()
		if p, ok := t.(*types.Pointer); ok { // &T left out in a list of *T
			t = p.Elem().Underlying()
		}
		_, ok = t.(*types.Struct)
		return c.Elts, ok
	}
	var list func(listed map[string]map[string]bool, column string, es []ast.Expr)
	list = func(listed map[string]map[string]bool, column string, es []ast.Expr) {
		for _, e := range es {
			e = ast.Unparen(e)
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				list(listed, column, []ast.Expr{kv.Key, kv.Value})
				continue
			}
			if fs, ok := fields(e); ok && column == "" { // a row of a table: each field is a list of its own
				for i, f := range fs {
					name := fmt.Sprint(" ", i)
					if kv, ok := f.(*ast.KeyValueExpr); ok {
						name, f = " "+code(kv.Key), kv.Value
					}
					list(listed, name, []ast.Expr{f})
				}
				continue
			}
			id, _ := e.(*ast.Ident)
			if s, ok := e.(*ast.SelectorExpr); ok {
				id = s.Sel
			}
			if id == nil {
				continue
			}
			if k, ok := info.Uses[id].(*types.Const); ok && keyOf(k) != "" { // not one inside a function
				if n := namedOf(k.Type()); n != nil {
					t := keyOf(n.Obj()) + column
					if listed[t] == nil {
						listed[t] = map[string]bool{}
					}
					listed[t][keyOf(k)] = true
				}
			}
		}
	}
	keep := func(listed map[string]map[string]bool, least int) { // each switch and each list counts by itself
		for _, t := range slices.Sorted(maps.Keys(listed)) {
			if names := listed[t]; len(names) >= least {
				t, _, _ = strings.Cut(t, " ")
				rd.lists[t] = append(rd.lists[t], lister{from, names})
			}
		}
	}
	look := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SwitchStmt:
			cases := map[string]map[string]bool{}
			for _, c := range n.Body.List {
				list(cases, "", c.(*ast.CaseClause).List)
			}
			keep(cases, 1)
		case *ast.CompositeLit:
			if _, ok := fields(n); !ok { // the fields of a struct are no list
				listed := map[string]map[string]bool{}
				list(listed, "", n.Elts)
				keep(listed, 2)
			}
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok {
				if p, ok := info.Uses[x].(*types.PkgName); ok { // also a name that is gone
					use(p.Imported().Path() + "." + n.Sel.Name)
				}
			}
		case *ast.Ident:
			if o, ok := info.Uses[n]; ok {
				use(rd.keyOf(o))
			} else if _, ok := info.Defs[n]; !ok { // a name that the types do not know: a declaration of the package that is gone
				use(ip + "." + n.Name + "?")
			}
		}
		return true
	}
	ast.Inspect(d.node, look)
	if d.like != nil {
		ast.Inspect(d.like, look)
	}
}

// pairs finds the types, of named, that satisfy an interface, of called or of another module.
func (g *graph) pairs(c *checker, named []*types.Named, called map[string][]*types.Interface) {
	byMethod := map[string][]string{} // the keys of the called methods of interfaces, by the name of the method
	for key := range called {
		name := key[strings.LastIndex(key, ".")+1:]
		if rest, ok := strings.CutPrefix(key, "interface."); ok {
			name, _, _ = strings.Cut(rest, " ")
		}
		byMethod[name] = append(byMethod[name], key)
	}
	theirs := map[string][]*types.Interface{} // the interfaces of the other packages, by each method
	keep := func(o types.Object) {
		if _, ok := o.(*types.TypeName); !ok {
			return
		}
		if i, ok := o.Type().Underlying().(*types.Interface); ok && i.IsMethodSet() {
			for k := range i.NumMethods() {
				theirs[i.Method(k).Name()] = append(theirs[i.Method(k).Name()], i)
			}
		}
	}
	fault := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	keep(types.Universe.Lookup("error"))
	for p, pkg := range c.done {
		if _, own := g.ids[starts(p)]; !own {
			for _, n := range pkg.Scope().Names() {
				keep(pkg.Scope().Lookup(n))
			}
		}
	}
	faces := map[string][]face{}
	for key, is := range called {
		for _, i := range is {
			faces[key] = append(faces[key], faceOf(i))
		}
	}
	var more [][2]int32
	met, direct := map[pair]bool{}, map[[2]int32]bool{}
	for _, t := range named {
		ptr := types.NewPointer(t)
		ms := types.NewMethodSet(ptr)
		has := map[string]string{}
		for i := range ms.Len() {
			if f, ok := ms.At(i).Obj().(*types.Func); ok {
				has[methodName(f)] = signature(f)
			}
		}
		typ := g.id(keyOf(t.Obj()))
		for i := range ms.Len() {
			f, ok := ms.At(i).Obj().(*types.Func)
			if !ok {
				continue
			}
			target := keyOf(f)
			if target == "" {
				continue
			}
			to := g.id(target)
			for _, key := range byMethod[f.Name()] {
				p := pair{typ, g.id(key), to}
				if p.m != to && !met[p] && slices.ContainsFunc(faces[key], func(f face) bool { return f.satisfies(has) }) {
					met[p] = true
					g.calls[p.m], g.kinds[p.typ] = append(g.calls[p.m], p), append(g.kinds[p.typ], p)
				}
			}
			if !f.Exported() || direct[[2]int32{typ, to}] {
				continue
			}
			ofError := slices.Contains([]string{"Unwrap", "Is", "As"}, f.Name()) && types.Implements(ptr, fault)
			if ofError || slices.ContainsFunc(theirs[f.Name()], func(i *types.Interface) bool { return types.Implements(ptr, i) }) {
				direct[[2]int32{typ, to}] = true
				more = append(more, [2]int32{typ, to})
			}
		}
	}
	g.uses = append(g.uses, make([][]int32, len(g.keys)-len(g.uses))...)
	for _, u := range more {
		g.uses[u[0]] = append(g.uses[u[0]], u[1])
	}
}

// face is an interface by the names of its methods, each with its signature as text: a package is read twice when it has
// tests of its own, and the types of the two readings are the same in their text only. "" stands for a signature with a
// type parameter, which any other can meet.
type face map[string]string

func faceOf(i *types.Interface) face {
	out := face{}
	for k := range i.NumMethods() {
		m := i.Method(k)
		out[methodName(m)] = signature(m)
	}
	return out
}

// methodName is the name of the method, with its package when it is private to it.
func methodName(f *types.Func) string {
	if f.Exported() || f.Pkg() == nil {
		return f.Name()
	}
	return f.Pkg().Path() + "." + f.Name()
}

// signature is the text of the signature of f; "" with a type parameter.
func signature(f *types.Func) string {
	var b strings.Builder
	if !typeText(&b, f.Signature()) {
		return ""
	}
	return b.String()
}

// typeText writes the type t so that two types have the same text just when Go calls them identical: with the paths of the
// packages, and without the names of parameters, the names of aliases and the place of a method. false: it holds a type
// parameter.
func typeText(b *strings.Builder, t types.Type) bool {
	if b.Len() > 1<<16 { // a type that holds itself, which Go refuses
		return false
	}
	in := func(before string, t types.Type) bool { b.WriteString(before); return typeText(b, t) }
	tuple := func(t *types.Tuple) bool {
		b.WriteString("(")
		for k := range t.Len() {
			if !typeText(b, t.At(k).Type()) {
				return false
			}
			b.WriteString(",")
		}
		b.WriteString(")")
		return true
	}
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return false
	case *types.Basic: // byte is uint8, and rune int32
		b.WriteString(types.Typ[t.Kind()].Name())
	case *types.Pointer:
		return in("*", t.Elem())
	case *types.Slice:
		return in("[]", t.Elem())
	case *types.Array:
		return in(fmt.Sprintf("[%d]", t.Len()), t.Elem())
	case *types.Chan:
		return in(fmt.Sprintf("chan%d ", t.Dir()), t.Elem())
	case *types.Map:
		return in("map[", t.Key()) && in("]", t.Elem())
	case *types.Signature:
		b.WriteString("func")
		if t.Variadic() {
			b.WriteString("...")
		}
		return tuple(t.Params()) && tuple(t.Results())
	case *types.Struct:
		b.WriteString("struct{")
		for k := range t.NumFields() {
			f := t.Field(k)
			if !f.Exported() && f.Pkg() != nil {
				b.WriteString(f.Pkg().Path() + ".")
			}
			if !in(fmt.Sprintf("%s %t ", f.Name(), f.Embedded()), f.Type()) {
				return false
			}
			fmt.Fprintf(b, " %q;", t.Tag(k))
		}
		b.WriteString("}")
	case *types.Interface:
		b.WriteString("interface{")
		ms := map[string]*types.Func{}
		for k := range t.NumMethods() {
			ms[methodName(t.Method(k))] = t.Method(k)
		}
		for _, name := range slices.Sorted(maps.Keys(ms)) {
			if !in(name, ms[name].Signature()) {
				return false
			}
			b.WriteString(";")
		}
		if !t.IsMethodSet() { // a constraint: no value has it as its type
			b.WriteString(t.String())
		}
		b.WriteString("}")
	case *types.Named:
		if p := t.Obj().Pkg(); p != nil {
			b.WriteString(p.Path() + ".")
		}
		b.WriteString(t.Obj().Name())
		if p := t.Obj().Parent(); p != nil && t.Obj().Pkg() != nil && p != t.Obj().Pkg().Scope() {
			fmt.Fprintf(b, "@%d", t.Obj().Pos()) // a type inside a function
		}
		for k := range t.TypeArgs().Len() {
			if !in("[", t.TypeArgs().At(k)) {
				return false
			}
		}
	default:
		b.WriteString(t.String())
	}
	return true
}

// satisfies says whether a type with the methods has, by their names, satisfies the interface.
func (f face) satisfies(has map[string]string) bool {
	for name, s := range f {
		if h, ok := has[name]; !ok || s != h && s != "" && h != "" {
			return false
		}
	}
	return true
}

// walker follows the graph from a test.
type walker struct {
	g    *graph
	seen []int32 // the walk that met the node last
	turn int32
	next []int32
}

// from gives the nodes of want that the roots reach.
func (w *walker) from(roots []int32, want map[int32]bool) (out []int32) {
	if w.seen == nil {
		w.seen = make([]int32, len(w.g.keys))
	}
	w.turn++
	visit := func(n int32) {
		if w.seen[n] != w.turn {
			w.seen[n], w.next = w.turn, append(w.next, n)
			if want[n] {
				out = append(out, n)
			}
		}
	}
	for _, r := range roots {
		visit(r)
	}
	for len(w.next) > 0 {
		n := w.next[len(w.next)-1]
		w.next = w.next[:len(w.next)-1]
		for _, to := range w.g.uses[n] {
			visit(to)
		}
		for _, p := range w.g.calls[n] {
			if w.seen[p.typ] == w.turn {
				visit(p.to)
			}
		}
		for _, p := range w.g.kinds[n] {
			if w.seen[p.m] == w.turn {
				visit(p.to)
			}
		}
	}
	return out
}
