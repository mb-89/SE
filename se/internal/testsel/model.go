package testsel

import (
	"errors"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
)

// This file keeps the source of a module, as it was read with its types, for the edits that come after. An edit inside a function needs one
// package read again and not all of them.

// share is what one package and its tests say for the graph. Its numbers are those of the table of its model.
type share struct {
	uses   map[int32][]int32
	lists  map[string][]lister
	consts map[string]map[string]bool
	gives  map[int32]bool
	alls   map[int32]int32
	makes  map[int32][]int32
	alone  map[int32]bool
	asks   map[int32]bool
	in     map[int32]string
	binds  map[int32][]string
	reads  map[int32][]string
	named  []*types.Named                // each type with a name, in each reading of the package
	faces  map[string][]*types.Interface // the interfaces that it calls a method of, by the key of that method
	files  map[string]source             // its Go files: only the hash of each
	shape  map[string]string             // what the other packages know of it (shapeOf); nil: not asked yet
	apart  bool                          // it shows something that they do not know, or something that they know is gone
	faults int                           // the number of errors in its code and its tests
}

// newPart gives the part of the package p in the folder dir, with no declaration yet.
func (t *table) newPart(files map[string]source, dir string, p goPackage) *share {
	out := &share{uses: map[int32][]int32{}, lists: map[string][]lister{}, consts: map[string]map[string]bool{}, gives: map[int32]bool{}, alls: map[int32]int32{},
		makes: map[int32][]int32{}, alone: map[int32]bool{}, asks: map[int32]bool{}, in: map[int32]string{}, binds: map[int32][]string{}, reads: map[int32][]string{},
		faces: map[string][]*types.Interface{}, files: map[string]source{}}
	for _, n := range p.read() {
		f, ok := files[path.Join(dir, n)]
		if out.files[path.Join(dir, n)] = (source{sum: f.sum}); !ok || f.bad {
			out.faults++
		}
	}
	return out
}

// fault counts an error in the code: one that says that a name is not used leaves no hole.
func (rd *share) fault(err error) {
	if e := (types.Error{}); !errors.As(err, &e) || !e.Soft {
		rd.faults++
	}
}

// tests adds the test files of the package p, the package ip.
func (rd *share) tests(c *checker, ids *table, files map[string]source, ip, dir string, p goPackage) {
	defer func() { c.own = nil }()
	if len(p.TestGoFiles) > 0 {
		c.own = rd.read(c, ids, ip, dir, at(files, dir, p.GoFiles, p.CgoFiles, p.TestGoFiles), true)
	}
	if len(p.XTestGoFiles) > 0 {
		rd.read(c, ids, ip+"_test", dir, at(files, dir, p.XTestGoFiles), true)
	}
}

// shapeOf gives what another package can see of the package p, by name: the type of each thing that it exports, and each of its types with
// its methods, for an exported type can hold one that is not. While that stays, no other package has to be read again.
func shapeOf(p *types.Package) map[string]string {
	out := map[string]string{}
	text := func(t types.Type) string {
		var b strings.Builder
		if !typeText(&b, t) {
			return t.String()
		}
		return b.String()
	}
	for _, n := range p.Scope().Names() {
		switch o := p.Scope().Lookup(n).(type) {
		case *types.TypeName:
			t, ok := types.Unalias(o.Type()).(*types.Named)
			if o.IsAlias() || !ok {
				out[n] = "alias " + text(o.Type())
				continue
			}
			lines := []string{"type " + text(t.Underlying())}
			for i := range t.TypeParams().Len() {
				lines[0] += " " + t.TypeParams().At(i).Constraint().String()
			}
			for m := range t.Methods() {
				_, ptr := m.Signature().Recv().Type().(*types.Pointer)
				line := m.Name() + " " + text(m.Signature())
				if ptr {
					line = "*" + line
				}
				lines = append(lines, line)
			}
			slices.Sort(lines[1:])
			out[n] = strings.Join(lines, "\n")
		case *types.Const:
			if o.Exported() { // the value can be the length of an array, which is a part of a type
				out[n] = "const " + text(o.Type()) + " " + o.Val().ExactString()
			}
		default:
			if o.Exported() {
				out[n] = strings.Fields(o.String())[0] + " " + text(o.Type())
			}
		}
	}
	return out
}

// model is the source of a module with its types, as of its last reading.
type model struct {
	mu    sync.Mutex
	c     *checker
	table table
	parts map[string]*share // by package
	g     *graph
}

// joined makes the graph out of the parts. The graph changes no more: an edit makes another one.
func (r *model) joined() *graph {
	g := &graph{table: r.table, uses: make([][]int32, len(r.table.keys)), calls: map[int32][]pair{}, kinds: map[int32][]pair{}, lists: map[string][]lister{}, consts: map[string]map[string]bool{},
		binds: map[int32][]string{}, in: map[int32]string{}, reads: map[int32][]string{}, gives: map[int32]bool{}, alls: map[int32]int32{}, makes: map[int32][]int32{}, alone: map[int32]bool{}, asks: map[int32]bool{}}
	var named []*types.Named
	faces := map[string][]*types.Interface{}
	for _, ip := range slices.Sorted(maps.Keys(r.parts)) {
		p := r.parts[ip]
		for i, us := range p.uses {
			g.uses[i] = append(g.uses[i], us...)
		}
		for t, ls := range p.lists {
			g.lists[t] = append(g.lists[t], ls...)
		}
		for t, all := range p.consts {
			for key := range all {
				constant(g.consts, t, key)
			}
		}
		maps.Copy(g.gives, p.gives)
		maps.Copy(g.alls, p.alls)
		maps.Copy(g.makes, p.makes)
		maps.Copy(g.alone, p.alone)
		maps.Copy(g.asks, p.asks)
		maps.Copy(g.in, p.in)
		maps.Copy(g.binds, p.binds)
		maps.Copy(g.reads, p.reads)
		named = append(named, p.named...)
		for key, is := range p.faces {
			faces[key] = append(faces[key], is...)
		}
	}
	g.pairs(r.c, named, faces)
	r.table = g.table
	return g
}

// used says whether a package uses something of another one that is gone, or a method of it. gone holds the keys.
func (r *model) used(gone []string) bool {
	if len(gone) == 0 {
		return false
	}
	of := map[int32]string{} // the package of each key that is gone
	for i, key := range r.table.keys {
		for _, g := range gone {
			if rest, ok := strings.CutPrefix(key, g); ok && (rest == "" || rest[0] == '.') {
				of[int32(i)] = g[:strings.LastIndex(g, ".")]
			}
		}
	}
	for ip, p := range r.parts {
		for _, us := range p.uses {
			if slices.ContainsFunc(us, func(u int32) bool { by, ok := of[u]; return ok && by != ip }) {
				return true
			}
		}
	}
	return false
}

// errAgain is the error of a source of which more than the edited packages has to be read again.
var errAgain = errors.New("the whole module has to be read again")

// now gives the graph of the source as it is after an edit of the files edited. It reads only their packages again. That is the same as a
// reading of all as long as no other package can see a difference: each thing that the others know stays as it is (shapeOf), or is gone and
// none of them uses it; and what is new no code without an error uses. For anything else: errAgain.
func (r *model) now(x sio.IO, edited []string, plain map[string]goPackage, dirs map[string]string) (*graph, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var ips []string
	for ip, p := range r.parts {
		if slices.ContainsFunc(edited, func(f string) bool { _, ok := p.files[f]; return ok }) {
			ips = append(ips, ip)
		}
	}
	slices.Sort(ips)
	fset := token.NewFileSet()
	files, err := parseAll(x, fset, plain, dirs, ips)
	if err != nil {
		return nil, err
	}
	ips = slices.DeleteFunc(ips, func(ip string) bool {
		for f, was := range r.parts[ip].files {
			if files[f].sum != was.sum {
				return false
			}
		}
		return true
	})
	if len(ips) == 0 {
		return r.g, nil
	}
	next := &model{c: &checker{fset: fset, done: r.c.done, other: r.c.other}, table: table{maps.Clone(r.table.ids), slices.Clone(r.table.keys)}, parts: maps.Clone(r.parts)}
	var gone []string // what the others know and is not there
	for _, ip := range ips {
		p := next.table.newPart(files, dirs[ip], plain[ip])
		shape := shapeOf(p.read(next.c, &next.table, ip, dirs[ip], at(files, dirs[ip], plain[ip].GoFiles, plain[ip].CgoFiles), len(plain[ip].TestGoFiles) == 0))
		p.tests(next.c, &next.table, files, ip, dirs[ip], plain[ip])
		if p.shape = r.parts[ip].shape; p.shape == nil {
			p.shape = shapeOf(r.c.done[ip])
		}
		for n, text := range p.shape {
			switch now, ok := shape[n]; {
			case !ok:
				p.apart, gone = true, append(gone, ip+"."+n)
			case now != text:
				return nil, errAgain
			}
		}
		for n := range shape {
			if _, ok := p.shape[n]; !ok {
				p.apart = true
			}
		}
		next.parts[ip] = p
	}
	all := slices.Collect(maps.Values(next.parts))
	hole := slices.ContainsFunc(all, func(p *share) bool { return p.faults > 0 }) // it can be the use of what is new, or of what is gone
	if next.c.lost != nil || hole && slices.ContainsFunc(all, func(p *share) bool { return p.apart }) || next.used(gone) {
		return nil, errAgain
	}
	g := next.joined()
	r.table, r.parts, r.g = next.table, next.parts, g
	return r.g, nil
}
