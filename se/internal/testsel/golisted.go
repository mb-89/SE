package testsel

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/module"
)

// This file keeps the last answer of go list for the hook after an edit. An edit inside a function changes nothing that
// go list says, and a start of go is slow on some machines. The index says which files changed since the answer; an
// answer holds as long as none of them has another package, import, build line or embedded file. A run of the tests asks
// go each time.

// Kept keeps the listing of each module of one project between two edits.
type Kept struct {
	turn  module.Turn         // go starts for one edit at a time
	mu    sync.Mutex          // held for a moment only
	by    map[string]listing  // by the folder of the module
	now   map[string]*reading // by the folder of the module: the reading of its source that goes on or was the last
	last  string              // the commit whose texts was holds
	outs  map[string]compiled // by the folder of the module: the packages outside it
	turns int                 // the number of the last listing or reading: it never starts again, so an old one is none of a new listing
	was   map[string][]byte   // by file: its text at the commit last; nil: it had none
}

// old gives the text of the file f at base, nil when there is none. For the last commit k keeps it until the next one: the hook asks
// after each edit, and the process of git that answers has mostly ended by then. A nil k asks each time. An error: git did not answer, so
// nobody knows what changed in f.
func (k *Kept) old(x sio.IO, base, f string) ([]byte, error) {
	show := func(at string) ([]byte, error) {
		b, err := x.VCS.Show(at, f)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, nil
		}
		return b, err
	}
	id, err := "", error(nil)
	if k != nil && base == "HEAD" {
		id, err = x.VCS.Tip(base)
	}
	if id == "" || err != nil {
		return show(base)
	}
	k.mu.Lock()
	if k.last != id {
		k.last, k.was = id, map[string][]byte{}
	}
	b, ok := k.was[f]
	k.mu.Unlock()
	if ok {
		return b, nil
	}
	if files, no := x.VCS.Files(base); no != nil || slices.Contains(files, f) { // the list of the last commit is kept: a new file is not in it
		if b, err = show(id); err != nil {
			return nil, err // the next edit asks again
		}
	}
	if now, no := x.VCS.Tip(base); no != nil || now != id { // the list of files can be of the commit that came meanwhile
		return b, nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.last == id {
		k.was[f] = b
	}
	return b, nil
}

// next gives the number of a new listing or reading. The caller holds k.mu.
func (k *Kept) next() int { k.turns++; return k.turns }

// ListTurn is how long an edit waits for the go list of the one before: as long as the hook of that one does. A start of
// go that never ends then costs one hook.
const ListTurn = 12 * time.Second

// listing is an answer of go list, and the mark of the index before it.
type listing struct {
	mark         string
	untyped      error    // why the graph cannot be read for this listing
	uses         *graph   // what uses what, as of the listing; nil: not read yet
	edits        []string // the files that changed since the listing
	turn         int      // the number of the listing: a graph belongs to one
	plain, mains map[string]goPackage
	dirs         map[string]string
}

// packages is goPackages for the hook after the edit of the files edited: it starts go only when the listing that k
// keeps does not hold.
func (k *Kept) packages(x sio.IO, m string, edited []string) (plain, mains map[string]goPackage, dirs map[string]string, err error) {
	defer k.turn.Take(x.Clock, ListTurn)()
	k.mu.Lock()
	l, ok := k.by[m]
	k.mu.Unlock()
	c, err := since(x, l.mark)
	if err != nil { // no index tells what changed
		k.mu.Lock()
		delete(k.by, m) // nor what the listing and its graph miss
		k.mu.Unlock()
		return goPackages(x, m)
	}
	if !ok || c.New || c.All || !l.holds(x, slices.Concat(c.Paths, edited)) {
		if l.plain, l.mains, l.dirs, err = goPackages(x, m); err != nil {
			k.mu.Lock()
			delete(k.by, m)
			k.mu.Unlock()
			return nil, nil, nil, err
		}
		l.uses, l.untyped, l.edits, l.turn = nil, nil, nil, 0
	}
	l.edits = slices.Compact(slices.Sorted(slices.Values(slices.Concat(l.edits, c.Paths, edited))))
	l.mark = c.Mark
	k.mu.Lock()
	defer k.mu.Unlock()
	if l.turn == 0 {
		l.turn = k.next()
	} else if now := k.by[m]; now.turn == l.turn { // a reading can have ended since this edit looked
		l.uses, l.untyped = now.uses, now.untyped
	}
	if k.by == nil {
		k.by = map[string]listing{}
	}
	k.by[m] = l
	return l.plain, l.mains, l.dirs, nil
}

// since asks the index of the workspace what changed after mark.
func since(x sio.IO, mark string) (items.Changes, error) {
	if x.Hub == nil {
		return items.Changes{}, sio.ErrNotFound
	}
	return items.AskRecord[items.Changes](x.Hub, checks.ModuleName, "", items.SinceName, map[string]any{items.FieldMark: mark})
}

// holds says whether go list would say the same now, after a change of the files changed. When it is not sure, it says no.
func (l listing) holds(x sio.IO, changed []string) bool {
	of := map[string]string{} // by file: its package
	for ip, p := range l.plain {
		for _, f := range slices.Concat(p.sources(), p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles) {
			of[path.Join(l.dirs[ip], f)] = ip
		}
	}
	slices.Sort(changed)
	for _, c := range slices.Compact(changed) {
		if slices.Contains([]string{"go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt"}, path.Base(c)) {
			return false
		}
		_, err := x.Files.Read(c)
		ip, known := of[c]
		switch {
		case (err == nil) != known:
			if l.near(c, of) {
				return false
			}
		case known && path.Ext(c) == ".go" && !l.plain[ip].same(x, l.dirs[ip], c):
			return false
		}
	}
	return true
}

// near says whether go list can take the file c, which came, or went: a Go file, a file in the folder of a package or
// below one that embeds files, or a folder with such files.
func (l listing) near(c string, of map[string]string) bool {
	if slices.Contains(strings.Split(c, "/"), "testdata") {
		return false
	}
	if _, known := of[c]; known || path.Ext(c) == ".go" {
		return true
	}
	for f := range of {
		if strings.HasPrefix(f, c+"/") {
			return true
		}
	}
	for ip, dir := range l.dirs {
		if p := l.plain[ip]; path.Dir(c) == dir || (dir == "." || strings.HasPrefix(c, dir+"/")) && p.embeds() {
			return true
		}
	}
	return false
}

// embeds says whether the package or its tests embed files.
func (p goPackage) embeds() bool {
	return len(p.EmbedFiles)+len(p.TestEmbedFiles)+len(p.XTestEmbedFiles) > 0
}

// same says whether the Go file c of the package in the folder dir gives go list what it gave before: the package's name,
// no build line, and with the files beside it the same imports and the same lines of embedded files.
func (p goPackage) same(x sio.IO, dir, c string) bool {
	name, files, imports, patterns := p.Name, p.GoFiles, p.Imports, p.EmbedPatterns
	switch f := path.Base(c); {
	case slices.Contains(p.TestGoFiles, f):
		files, imports, patterns = p.TestGoFiles, p.TestImports, p.TestEmbedPatterns
	case slices.Contains(p.XTestGoFiles, f):
		name, files, imports, patterns = p.Name+"_test", p.XTestGoFiles, p.XTestImports, p.XTestEmbedPatterns
	case !slices.Contains(files, f):
		return false // cgo's, or left out by a build line
	}
	var now, embeds []string
	for _, f := range files {
		b, err := x.Files.Read(path.Join(dir, f))
		if err != nil {
			return false
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, b, parser.ImportsOnly)
		if err != nil || file.Name.Name != name {
			return false
		}
		if head := b[:file.Name.Pos()-1]; f == path.Base(c) && (bytes.Contains(head, []byte("//go:build")) ||
			bytes.Contains(head, []byte("+build"))) {
			return false
		}
		for l := range strings.Lines(string(b)) {
			if names, ok := strings.CutPrefix(l, "//go:embed"); ok { // a quoted name is another one here: then go is asked
				embeds = append(embeds, strings.Fields(names)...)
			}
		}
		for _, i := range file.Imports {
			ip, _ := strconv.Unquote(i.Path.Value)
			now = append(now, ip)
		}
	}
	slices.Sort(now)
	slices.Sort(embeds)
	return slices.Equal(slices.Compact(now), imports) && slices.Equal(slices.Compact(embeds), patterns)
}

// graph is readGraph for the hook: it reads the source with its types once for each listing. What the files changed since
// then use now is added by their names alone (withNames). It waits for a reading until the time until at most (readWait).
func (k *Kept) graph(x sio.IO, m string, plain map[string]goPackage, dirs map[string]string, until time.Time) (*graph, error) {
	k.mu.Lock()
	l, held := k.by[m]
	if l.uses != nil {
		k.mu.Unlock()
		return l.uses.withNames(x, l.edits, dirs), nil
	}
	if l.untyped != nil {
		k.mu.Unlock()
		return nil, l.untyped
	}
	if !held { // no index says what changes from now on, so the next edit reads it anew
		l = listing{turn: k.next(), plain: plain, dirs: dirs}
	}
	r := k.now[m]
	own := r == nil
	if own { // one at a time for a module: a go that hangs costs one, however many edits come
		r = &reading{turn: l.turn, done: make(chan struct{})}
		if k.now == nil {
			k.now = map[string]*reading{}
		}
		k.now[m] = r
		go k.reads(x, m, l, k.outs[m], r)
	}
	k.mu.Unlock()
	if r.turn != l.turn { // it reads for an older listing: an edit after its end starts the next one
		return nil, errReads
	}
	select {
	case <-r.done:
	default:
		select {
		case <-r.done:
		case <-x.Clock.After(max(until.Sub(x.Clock.Now()), 0)):
			return nil, errReads
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	if own { // it read this edit
		return r.g, nil
	}
	return r.g.withNames(x, l.edits, dirs), nil
}

// reading is a reading of the source of a module that goes on, for the listing with the number turn.
type reading struct {
	turn int
	done chan struct{} // closed when g and err are there
	g    *graph
	err  error
}

// readWait is how long an edit waits for the source with its types, of all modules together. The reading takes two seconds for SE itself,
// and much longer when go has to compile the packages outside the module first. Then this edit goes by the files, which has its place in
// the time of the hook too.
const readWait = 3 * time.Second

// errReads is the error of a source that is still read.
var errReads = errors.New("the source is still read")

// reads is readGraph for the listing l. It keeps the graph with the listing while that one stands. An error is kept only when the same
// listing gives it again, as types that cannot be read (errTypes): any other can be gone with the next edit.
func (k *Kept) reads(x sio.IO, m string, l listing, known compiled, r *reading) {
	defer close(r.done)
	outs := known
	r.err = unbroken(func() (err error) {
		r.g, outs, err = readGraph(x, m, l.plain, l.dirs, known)
		return err
	})
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.now, m)
	if k.outs == nil {
		k.outs = map[string]compiled{}
	}
	k.outs[m] = outs
	if now, ok := k.by[m]; ok && now.turn == l.turn { // else another hook made a new listing meanwhile
		if now.uses = r.g; errors.Is(r.err, errTypes) {
			now.untyped = r.err
		}
		k.by[m] = now
	}
}

// withNames gives g with what the Go files changed use now. Without their types a method counts by its name, and a constant
// has the type that its line names; the switches and lists are those of the listing. So the hook may name a test too many,
// or miss one that a new constant touches, or a method whose signature changed. se test reads the types.
func (g *graph) withNames(x sio.IO, changed []string, dirs map[string]string) *graph {
	out := *g
	out.ids, out.keys, out.uses, out.in = maps.Clone(g.ids), slices.Clone(g.keys), slices.Clone(g.uses), maps.Clone(g.in)
	out.reads, out.consts = maps.Clone(g.reads), map[string]map[string]bool{}
	of := map[string]string{} // by the key of a constant, or of a type with constants: the type
	for t, all := range g.consts {
		out.consts[t], of[t] = maps.Clone(all), t
		for c := range all {
			of[c] = t
		}
	}
	methods, folder := map[string][]int32{}, map[string]string{}
	for i, k := range g.keys {
		if n := methodIn(k); n != "" {
			methods[n] = append(methods[n], int32(i))
		}
	}
	for ip, d := range dirs {
		folder[d] = ip
	}
	type edit struct {
		ip string
		parsed
	}
	var es []edit
	for _, f := range changed {
		ip := folder[path.Dir(f)]
		if path.Ext(f) != ".go" || ip == "" {
			continue
		}
		b, err := x.Files.Read(f)
		if err != nil {
			continue
		}
		p, err := parseDecls(token.NewFileSet(), f, b)
		if err != nil {
			continue
		}
		if strings.HasSuffix(p.file.Name.Name, "_test") {
			ip += "_test"
		}
		es = append(es, edit{ip, p})
		for _, d := range p.decls { // first each new declaration, for another file can use it
			_, was := out.ids[ip+"."+d.name]
			i := out.id(ip + "." + d.name)
			out.in[i] = strings.TrimSuffix(ip, "_test")
			if strings.HasSuffix(f, "_test.go") {
				out.reads[i] = opened(path.Dir(f), d.node)
			}
			if n := strings.LastIndex(d.name, "."); d.kind == "method" && !was && n > 0 { // it can make its type fit an interface
				t := out.id(ip + "." + d.name[:n])
				out.uses[t] = append(slices.Clone(out.uses[t]), i)
			}
			if d.kind == "init" {
				s := out.id(starts(ip))
				out.uses[s] = append(slices.Clone(out.uses[s]), i)
			}
			if n := strings.LastIndex(d.name, "."); d.kind == "method" && !slices.Contains(methods[d.name[n+1:]], i) {
				methods[d.name[n+1:]] = append(methods[d.name[n+1:]], i)
			}
		}
	}
	for _, e := range es {
		from := importsOf(e.file)
		for _, d := range e.decls {
			i := out.ids[e.ip+"."+d.name]
			if key := e.ip + "." + d.name; d.kind == "const" && !strings.HasPrefix(d.name, "_ ") && of[key] == "" {
				if of[key] = typeOf(d, e.ip, from, of); of[key] != "" {
					out.constant(of[key], key)
				}
			}
			us := slices.Clone(out.uses[i])
			use := func(key string) {
				if u, ok := out.ids[key]; ok {
					us = append(us, u)
				}
			}
			ast.Inspect(d.node, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					if q, ok := n.X.(*ast.Ident); ok && from[q.Name] != "" {
						use(from[q.Name] + "." + n.Sel.Name)
					} else {
						us = append(us, methods[n.Sel.Name]...)
					}
				case *ast.Ident:
					use(e.ip + "." + n.Name)
				}
				return true
			})
			out.uses[i] = us
		}
	}
	return &out
}

// methodIn gives the name of the method that the key of a node is of, "" for any other node: pkg.T.M, or the method of an interface
// with no name (keyOf). Another key with a space is of an init or of a declaration with no name, and can hold any text, such as the
// path of an import.
func methodIn(key string) string {
	if first, _, space := strings.Cut(key, " "); space {
		name, _ := strings.CutPrefix(first, "interface.")
		if name == first {
			return ""
		}
		return name
	}
	_, name, _ := strings.Cut(key[strings.LastIndex(key, "/")+1:], ".")
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return ""
}

// typeOf gives the type of the constant d of the package ip by its words: the one that its line names, or that of a
// constant in its value; "" when it names none that has constants.
func typeOf(d decl, ip string, from map[string]string, of map[string]string) string {
	s, ok := d.node.(*ast.ValueSpec)
	if l, repeats := d.like.(*ast.ValueSpec); repeats {
		s = l
	}
	if !ok {
		return ""
	}
	var at ast.Node = s.Type
	if s.Type == nil {
		i := slices.IndexFunc(d.node.(*ast.ValueSpec).Names, func(n *ast.Ident) bool { return n.Name == d.name })
		if i >= len(s.Values) {
			return ""
		}
		at = s.Values[i]
	}
	t := ""
	ast.Inspect(at, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if q, ok := n.X.(*ast.Ident); ok && t == "" {
				t = of[from[q.Name]+"."+n.Sel.Name]
			}
			return false
		case *ast.Ident:
			if t == "" {
				t = of[ip+"."+n.Name]
			}
		}
		return t == ""
	})
	return t
}
