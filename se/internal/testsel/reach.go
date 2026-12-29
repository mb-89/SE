package testsel

import (
	"bytes"
	"errors"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
)

// reason is why a change touches a test: the changed file, and the declaration in it that the test uses, -1 for the
// whole file (testdata, or a file that the test states with "se: reads").
type reason struct {
	file string
	decl int32
}

// reach is what the changes of a module touch (F29.b): by the id of a test its reasons. of gives the packages that hold
// a declaration which uses a changed one, directly or through others: they are compiled, though no test of them runs.
type reach struct {
	tests map[string][]reason
	of    map[string]bool
}

// change is what changed in a Go file of the package pkg.
type change struct {
	file, pkg string
	fileDiff
}

// moved takes a declaration that only stands in another file of its package now out of the changes, and counts one that
// changed on the way as changed.
func moved(cs []change) {
	for i := range cs {
		cs[i].gone = slices.DeleteFunc(cs[i].gone, func(d decl) bool {
			for k := range cs {
				if cs[k].pkg != cs[i].pkg {
					continue
				}
				if n := slices.IndexFunc(cs[k].fresh, func(f decl) bool { return f.name == d.name }); n >= 0 {
					if f := cs[k].fresh[n]; f.text != d.text || !slices.Equal(f.binds, d.binds) {
						cs[k].changed = append(cs[k].changed, f)
					}
					cs[k].fresh = slices.Delete(cs[k].fresh, n, n+1)
					return true
				}
			}
			return false
		})
	}
}

// candidate is a package with tests, as reached asks for it. files are the changed files that it is built from.
type candidate struct {
	ip, dir string
	deps    []string
	tests   []goTest
	files   []string
	reads   map[string][]string // by test file: what it states with "se: reads"
}

// reasonsOf gives what touches each test of the packages cs, and uses, which says whether a package has to be compiled for
// the change, given the changed files that it is built from. Where the source cannot be read with its types, the files
// decide: a test is then touched by each changed file that its package is built from.
func reasonsOf(x sio.IO, s selection, m string, every bool, plain map[string]goPackage, dirs map[string]string, cs []candidate) (
	touches map[string][]reason, uses func(ip string, files []string) bool, err error) {
	byFile := func(_ string, files []string) bool { return len(files) > 0 }
	if every || len(s.changed) == 0 {
		return nil, byFile, nil
	}
	read := func() (*graph, error) {
		if s.kept != nil {
			return s.kept.graph(x, m, s.changed, plain, dirs, s.until)
		}
		r, _, err := readModel(x, m, plain, dirs, compiled{})
		if err != nil {
			return nil, err
		}
		return r.g, nil
	}
	var r reach
	no := unbroken(func() error {
		g, err := read()
		if err == nil {
			r, err = reached(x, s, g, plain, dirs, cs)
		}
		return err
	})
	switch {
	case no == nil:
		return r.tests, func(ip string, files []string) bool {
			return r.of[ip] || slices.ContainsFunc(files, func(f string) bool { return path.Dir(f) == dirs[ip] && path.Ext(f) == ".go" })
		}, nil
	case errors.As(no, new(Broke)):
		return nil, func(string, []string) bool { return false }, no
	}
	var mu sync.Mutex
	touches = map[string][]reason{}
	err = atOnce(cs, func() func(candidate) {
		return func(c candidate) {
			got := c.byFiles(x, plain[c.ip], s.changed)
			mu.Lock()
			maps.Copy(touches, got)
			mu.Unlock()
		}
	})
	return touches, byFile, err
}

// byFiles gives the reasons of each test of the package p by files alone: those that it is built from, those that a test file states with
// "se: reads", and those whose path, or a folder above them, stands in the code of its test files, which then count for each test of the
// package.
func (c candidate) byFiles(x sio.IO, p goPackage, changed []string) map[string][]reason {
	var each []reason
	for _, f := range c.files {
		each = append(each, reason{f, -1})
	}
	for _, n := range slices.Concat(p.TestGoFiles, p.XTestGoFiles) {
		b, err := x.Files.Read(path.Join(c.dir, n))
		if err != nil {
			continue // it went, so it is a changed file of the package
		}
		f, err := parser.ParseFile(token.NewFileSet(), n, b, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		named := opened(c.dir, f, c.reads[path.Join(c.dir, n)])
		for _, ch := range changed {
			if slices.ContainsFunc(named, func(p string) bool { return names(p, ch) }) {
				each = append(each, reason{ch, -1})
			}
		}
	}
	out := map[string][]reason{}
	for _, t := range c.tests {
		rs := slices.Clone(each)
		for _, ch := range changed {
			if slices.ContainsFunc(c.reads[t.file], func(p string) bool { return covers(p, ch) }) {
				rs = append(rs, reason{ch, -1})
			}
		}
		if len(rs) > 0 {
			out[t.id()] = rs
		}
	}
	return out
}

// ofGo says whether the type with the key t is one of Go's own library, such as time.Duration: its constants are no set
// that a switch or a list has to name.
func ofGo(t string, plain map[string]goPackage) bool {
	ip := strings.TrimSuffix(t[:strings.LastIndex(t, ".")], "_test")
	host, _, _ := strings.Cut(ip, "/")
	_, ours := plain[ip]
	return !ours && !strings.Contains(host, ".")
}

// reached says which tests of the packages the changed files touch.
//
//   - A changed declaration touches each test that uses it, directly or through others, and so does one that is gone.
//   - A new declaration touches nothing old: nobody uses it. A new method that satisfies an interface is met where a
//     test reaches the type and a call through that interface. A new init runs in each program that holds the package.
//   - A new constant touches each switch and each list that names at least half of the old constants of its type.
//   - A comment and the form of the code touch nothing. A directive such as //go:build counts for its whole file.
//   - A file of another folder touches the tests whose code names its path, or with ".." a folder above it, and those that
//     state it with "se: reads". In a file with such a line, the line stands in place of the folders.
//   - A bound file touches the tests that reach the variable that binds it. An entry that was only added to a file of data,
//     or to a generated table, touches the tests whose own code asks for the whole of it (wholes), or that state it.
//
// What it can miss: what only reflection, another program or another process reaches; a file that a test opens and does
// not state, by a path that code outside the tests makes, or one from the place where the program runs (os.Getwd,
// runtime.Caller); an old test that would find fault with a new entry; and a panic in the first value of a package variable
// that the test does not use. The release suite runs every test.
func reached(x sio.IO, s selection, g *graph, plain map[string]goPackage, dirs map[string]string, cs []candidate) (reach, error) {
	base := s.base
	if base == "" {
		base = "HEAD"
	}
	folder := map[string]string{} // the package of a folder
	for ip, d := range dirs {
		folder[d] = ip
	}
	want := map[int32]bool{}
	from := map[int32][]string{} // the changed file of each wanted declaration
	mark := func(file, key string) {
		if i, ok := g.ids[key]; ok {
			want[i] = true
			if !slices.Contains(from[i], file) {
				from[i] = append(from[i], file)
			}
		}
	}
	values := map[string]map[string]string{} // by the key of a type: its new constants, each with its file
	var diffs []change
	mains := map[string]string{} // by package: the file that held its TestMain, which is gone
	whole := map[string]bool{}   // the changed files that count for each test of a package built from them
	for _, f := range s.changed {
		old, silent := s.kept.old(x, base, f)
		now, gone := x.Files.Read(f)
		if silent != nil || slices.Contains(strings.Split(f, "/"), "testdata") {
			whole[f] = true
		}
		for i, ps := range g.reads {
			if slices.ContainsFunc(ps, func(p string) bool { return names(p, f) }) {
				mark(f, g.keys[i])
			}
		}
		if path.Ext(f) != ".go" {
			bound := false
			for i, ps := range g.binds {
				if slices.ContainsFunc(ps, func(p string) bool { return covers(p, f) }) {
					bound = true
					if !dataFile(f) || gone != nil || !entriesOnly(f, old, now) {
						mark(f, g.keys[i])
					} else {
						for _, t := range g.wholes(i) {
							mark(f, g.keys[t])
						}
					}
				}
			}
			whole[f] = whole[f] || !bound
			continue
		}
		if whole[f] {
			continue
		}
		ip, ok := folder[path.Dir(f)]
		if p := plain[ip]; ok && gone == nil && !slices.Contains(slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles), path.Base(f)) {
			whole[f] = builtHere(f, now) // a file for a build without cgo is not read; one of another system is not built
			continue
		}
		if !ok { // the package is gone, or go does not build it here
			ip = goneFrom(plain, dirs, path.Dir(f))
		}
		fset := token.NewFileSet()
		was, no := parseDecls(fset, f, old)
		is, bad := parseDecls(fset, f, now)
		if len(old) == 0 {
			was, no = parsed{}, nil
		}
		if gone != nil {
			is, bad = parsed{}, nil
		}
		if no != nil || bad != nil { // a file that does not parse, now or before: nobody knows what it changes
			whole[f] = true
			continue
		}
		pkg := ip
		if name := cmpName(is, was); strings.HasSuffix(name, "_test") && strings.HasSuffix(f, "_test.go") {
			pkg += "_test"
		}
		diffs = append(diffs, change{f, pkg, diffDecls(was, is)})
	}
	moved(diffs)
	for _, c := range diffs {
		f, pkg, d := c.file, c.pkg, c.fileDiff
		for _, c := range slices.Concat(d.changed, d.fresh, d.gone) {
			if c.kind == "const" && slices.ContainsFunc(d.fresh, func(n decl) bool { return n.name == c.name }) {
				continue // only new code uses it, and a generated table that grew
			}
			mark(f, pkg+"."+c.name)
			if c.kind == "init" {
				at := pkg
				if strings.HasSuffix(f, "_test.go") {
					at = strings.TrimSuffix(pkg, "_test") + "_test"
				}
				mark(f, starts(at))
			}
		}
		for _, c := range d.grown {
			if i, ok := g.ids[pkg+"."+c.name]; ok {
				for _, t := range g.wholes(i) {
					mark(f, g.keys[t])
				}
			}
		}
		for _, c := range d.gone {
			mark(f, pkg+"."+c.name+"?")
			if i := strings.LastIndex(c.name, "."); i > 0 { // the type can satisfy an interface no more, or by another method
				mark(f, pkg+"."+c.name[:i])
			}
			if c.name == "TestMain" {
				mains[strings.TrimSuffix(pkg, "_test")] = f
			}
		}
		for _, c := range d.fresh {
			if c.kind != "const" {
				continue
			}
			for t, all := range g.consts {
				if key := pkg + "." + c.name; all[key] && !ofGo(t, plain) {
					if values[t] == nil {
						values[t] = map[string]string{}
					}
					values[t][key] = f
				}
			}
		}
	}
	for t, fresh := range values {
		for _, l := range g.lists[t] {
			named := 0 // of the constants that were there before
			for key := range l.names {
				if fresh[key] == "" {
					named++
				}
			}
			if 2*named < len(g.consts[t])-len(fresh) {
				continue // one that names a few, as two errors out of all, has to know no new one
			}
			for key, f := range fresh { // each file counts: a contract can stop the change of one and not that of another
				if !l.names[key] {
					mark(f, g.keys[l.decl])
				}
			}
		}
	}
	out := reach{tests: map[string][]reason{}, of: g.above(want)}
	var mu sync.Mutex
	err := atOnce(cs, func() func(candidate) {
		w := walker{g: g}
		return func(c candidate) {
			got := c.reached(x, s.changed, g, &w, want, from, whole)
			if f := mains[c.ip]; f != "" {
				for _, t := range c.tests {
					got[t.id()] = append(got[t.id()], reason{f, -1})
				}
			}
			mu.Lock()
			maps.Copy(out.tests, got)
			mu.Unlock()
		}
	})
	return out, err
}

// reached gives the reasons of each test of the package that the change touches.
func (c candidate) reached(x sio.IO, changed []string, g *graph, w *walker, want map[int32]bool, from map[int32][]string, whole map[string]bool) map[string][]reason {
	out := map[string][]reason{}
	var inits []int32
	for _, ip := range slices.Concat(c.deps, []string{c.ip + "_test"}) {
		if i, ok := g.ids[starts(ip)]; ok {
			inits = append(inits, i)
		}
	}
	for _, t := range c.tests {
		var rs []reason
		for f, ps := range c.reads {
			if f != t.file {
				continue
			}
			for _, ch := range changed {
				if slices.ContainsFunc(ps, func(p string) bool { return covers(p, ch) }) {
					rs = append(rs, reason{ch, -1})
				}
			}
		}
		for _, f := range c.files {
			if whole[f] {
				rs = append(rs, reason{f, -1})
			}
		}
		if len(want) > 0 {
			roots := slices.Clone(inits)
			known := false
			for _, ip := range []string{c.ip, c.ip + "_test"} {
				for _, n := range []string{t.name, "TestMain"} {
					if i, ok := g.ids[ip+"."+n]; ok {
						roots, known = append(roots, i), known || n == t.name
					}
				}
			}
			if !known && slices.Contains(c.files, t.file) { // newer than the graph
				rs = append(rs, reason{t.file, -1})
			}
			for _, i := range w.from(roots, want) {
				for _, f := range from[i] {
					rs = append(rs, reason{f, i})
				}
			}
		}
		if len(rs) > 0 {
			out[t.id()] = rs
		}
	}
	return out
}

// covers says whether the pattern of a //go:embed or of a "se: reads" line, as a path of the repository, names the file f
// or a folder that holds it.
func covers(pattern, f string) bool {
	n := strings.Count(path.Clean(pattern), "/") + 1
	parts := strings.Split(f, "/")
	if len(parts) < n {
		return false
	}
	ok, _ := path.Match(path.Clean(pattern), strings.Join(parts[:n], "/"))
	return ok
}

// builtHere says whether go builds the file f with the text b on this system, with cgo or without.
func builtHere(f string, b []byte) bool {
	for _, cgo := range []bool{true, false} {
		c := build.Default
		c.CgoEnabled = cgo
		c.OpenFile = func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b)), nil }
		if ok, err := c.MatchFile(path.Dir(f), path.Base(f)); ok || err != nil {
			return true
		}
	}
	return false
}

// cmpName gives the package name of the file as it is, else as it was.
func cmpName(is, was parsed) string {
	for _, p := range []parsed{is, was} {
		if p.file != nil {
			return p.file.Name.Name
		}
	}
	return ""
}

// goneFrom gives the import path that the folder dir had: that of a folder above it, and the rest.
func goneFrom(plain map[string]goPackage, dirs map[string]string, dir string) string {
	for ip := range plain {
		if rest, ok := strings.CutPrefix(dir, dirs[ip]+"/"); ok {
			return ip + "/" + rest
		}
		if top, ok := strings.CutSuffix(dirs[ip], strings.TrimPrefix(ip, strings.SplitN(ip, "/", 2)[0])); ok && strings.HasPrefix(dir, top+"/") {
			return strings.SplitN(ip, "/", 2)[0] + strings.TrimPrefix(dir, top)
		}
	}
	return ""
}

// wholes gives the declarations of the test files whose code asks for the whole of n, a variable or a table:
//   - by its name, or through functions that only hand it on, as resolve.Builtin() does;
//   - a test that calls a function to which nobody tells an entry, and which gives a list, a map or bytes made from it
//     (userReader.whole), itself or in a variable or such a function of a test file.
//
// A test of a function that works with the data asks for no whole.
func (g *graph) wholes(n int32) []int32 {
	hand := map[int32]bool{n: true}
	for more := true; more; {
		more = false
		for i := range g.gives {
			if !hand[i] && slices.ContainsFunc(g.uses[i], func(u int32) bool { return hand[u] }) {
				hand[i], more = true, true
			}
		}
	}
	reach, by := map[int32]bool{n: true}, g.users()
	for next := []int32{n}; len(next) > 0; {
		i := next[len(next)-1]
		next = next[:len(next)-1]
		for _, b := range by[i] {
			if !reach[b] {
				reach[b], next = true, append(next, b)
			}
		}
	}
	made, all := map[int32]bool{}, map[int32]bool{} // the types of the objects that are made from it
	for i, ts := range g.makes {
		for _, t := range ts {
			made[t] = made[t] || reach[i]
		}
	}
	for i, t := range g.alls {
		all[i] = t < 0 && reach[i] || t >= 0 && made[t]
	}
	var out []int32
	for i := range g.asks {
		if slices.ContainsFunc(g.uses[i], func(u int32) bool { return hand[u] || g.alone[i] && all[u] }) {
			out = append(out, i)
		}
	}
	return out
}

// users gives the declarations that use each one.
func (g *graph) users() [][]int32 {
	by := make([][]int32, len(g.keys))
	for i, us := range g.uses {
		for _, u := range us {
			by[u] = append(by[u], int32(i))
		}
	}
	return by
}

// above gives the packages with a declaration that uses one of want, directly or through others.
func (g *graph) above(want map[int32]bool) map[string]bool {
	out := map[string]bool{}
	if len(want) == 0 {
		return out
	}
	by := g.users()
	met, next := make([]bool, len(g.keys)), []int32{}
	for i := range want {
		met[i], next = true, append(next, i)
	}
	for len(next) > 0 {
		n := next[len(next)-1]
		next = next[:len(next)-1]
		out[g.in[n]] = true
		for _, b := range by[n] {
			if !met[b] {
				met[b], next = true, append(next, b)
			}
		}
	}
	delete(out, "")
	return out
}
