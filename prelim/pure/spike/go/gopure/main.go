// gopure marks each function of a Go module as pure, impure by itself (with the cause), impure only by what it calls, or
// undecided. It reads the SSA form, so a closure counts with the function that holds it, and a write to memory that the
// function made itself is no effect.
//
//	gopure -dir <module> [-under se/internal] [-list pure|own|calls|undecided] [-json] [-unknown] [patterns]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

type effect uint32

const (
	effIO     effect = 1 << iota // os, net, programs, or a door interface
	effTime                      // the clock
	effRandom                    // random
	effConc                      // goroutine, channel, lock, atomic, context
	effGlobal                    // a package variable that something writes
	effArg                       // writes to memory of an argument or the receiver
	undFunc                      // calls a function value it was given: as pure as that function
	undIface                     // calls an interface whose implementers are not all pure and not all impure
	undFS                        // reads an fs.FS it was given
	undExt                       // calls a function of another module that the table does not know
	undWrite                     // writes to memory whose owner the tool does not see
)

const (
	impure    = effIO | effTime | effRandom | effConc | effGlobal | effArg
	undecided = undFunc | undIface | undFS | undExt | undWrite
)

var names = map[effect]string{effIO: "io", effTime: "time", effRandom: "random", effConc: "concurrency", effGlobal: "package-variable", effArg: "writes-argument",
	undFunc: "function-value", undIface: "interface", undFS: "fs.FS", undExt: "other-module", undWrite: "unknown-memory"}

func (e effect) String() string {
	var l []string
	for _, b := range slices.Sorted(maps.Keys(names)) {
		if e&b != 0 {
			l = append(l, names[b])
		}
	}
	return strings.Join(l, "+")
}

// roots says to whom memory belongs: bit i for parameter i (the receiver is 0), and the special bits.
type roots uint64

const (
	rGlobal  roots = 1 << 62
	rUnknown roots = 1 << 61
	rParams  roots = 1<<61 - 1
)

type fn struct {
	f       *ssa.Function
	own     effect // by an instruction of its own, or a call that leaves the module
	calls   effect // by the functions of the module that it calls
	writes  roots  // the parameters whose memory it writes
	ownW    roots  // the same, by its own instructions
	returns roots  // the parameters whose memory its result may share
	lines   int
	instrs  int
	shared  bool // writes, or hands to a function that writes, memory behind a package variable or a kept answer
	mapIter bool // ranges over a map: the order may reach the result
}

func (g *fn) total() effect { return g.own | g.calls }

type tool struct {
	prog    *ssa.Program
	fns     map[*ssa.Function]*fn // outermost functions of the module
	mutable map[*ssa.Global]bool
	impls   map[*types.Func][]*ssa.Function
	named   []types.Type
	unknown map[string]int
	module  string
	doors   []string
	asked   []*ssa.Function
	dyn     map[string]int                // dynamic calls by kind
	kept    map[*ssa.Global]*ssa.Function // the variables made by pure.Keep, with the function each one keeps
	keyed   []*ssa.Function               // the functions whose argument, or whose key function's result, is the key of a Keep
	digests map[*ssa.Function]bool        // the key functions of a KeepBy
	grew    bool                          // mutable has a new variable: one more round
}

func outer(f *ssa.Function) *ssa.Function {
	for f.Parent() != nil {
		f = f.Parent()
	}
	if o := f.Origin(); o != nil {
		f = o
	}
	return f
}

func pointerish(t types.Type) bool { return holds(t, map[types.Type]bool{}) }

func holds(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if holds(u.Field(i).Type(), seen) {
				return true
			}
		}
		return false
	case *types.Array:
		return holds(u.Elem(), seen)
	case *types.Tuple:
		for i := 0; i < u.Len(); i++ {
			if holds(u.At(i).Type(), seen) {
				return true
			}
		}
		return false
	}
	return true
}

func isError(t types.Type) bool { return types.Identical(t, types.Universe.Lookup("error").Type()) }

// of gives the owners of the memory that v points to.
func (t *tool) of(v ssa.Value, seen map[ssa.Value]bool) roots {
	if v == nil || seen[v] || !pointerish(v.Type()) || isError(v.Type()) {
		return 0
	}
	seen[v] = true
	switch v := v.(type) {
	case *ssa.Parameter:
		for i, p := range v.Parent().Params {
			if p == v {
				if v.Parent().Parent() == nil {
					return 1 << min(i, 60)
				}
				return t.closureParam(v.Parent(), i, seen)
			}
		}
		return rUnknown
	case *ssa.FreeVar:
		f := v.Parent()
		var r roots
		for i, fv := range f.FreeVars {
			if fv == v {
				for _, mc := range closures(f) {
					r |= t.of(mc.Bindings[i], seen)
				}
			}
		}
		return r
	case *ssa.Global:
		return rGlobal
	case *ssa.Alloc, *ssa.MakeMap, *ssa.MakeSlice, *ssa.MakeChan, *ssa.Const, *ssa.Function, *ssa.Builtin, *ssa.MakeClosure, *ssa.BinOp, *ssa.Range:
		return 0
	case *ssa.UnOp:
		if v.Op != token.MUL {
			return t.of(v.X, seen)
		}
		base, path := baseOf(v.X)
		switch b := base.(type) {
		case *ssa.Alloc:
			return t.stored(b, path, seen)
		case *ssa.FreeVar: // a variable of the function around: what is stored in it
			var r roots
			for _, a := range t.binding(b) {
				if al, ok := a.(*ssa.Alloc); ok {
					r |= t.stored(al, path, seen)
				} else {
					r |= t.of(a, seen)
				}
			}
			return r
		case *ssa.Global:
			return rGlobal
		}
		return t.of(base, seen)
	case *ssa.Call:
		return t.result(v, seen)
	case *ssa.Phi:
		var r roots
		for _, e := range v.Edges {
			r |= t.of(e, seen)
		}
		return r
	case *ssa.FieldAddr:
		return t.of(v.X, seen)
	case *ssa.IndexAddr:
		return t.of(v.X, seen)
	case *ssa.Field:
		return t.of(v.X, seen)
	case *ssa.Index:
		return t.of(v.X, seen)
	case *ssa.Lookup:
		return t.of(v.X, seen)
	case *ssa.Slice:
		return t.of(v.X, seen)
	case *ssa.Convert:
		return t.of(v.X, seen)
	case *ssa.ChangeType:
		return t.of(v.X, seen)
	case *ssa.ChangeInterface:
		return t.of(v.X, seen)
	case *ssa.MakeInterface:
		return t.of(v.X, seen)
	case *ssa.MultiConvert:
		return t.of(v.X, seen)
	case *ssa.SliceToArrayPointer:
		return t.of(v.X, seen)
	case *ssa.TypeAssert:
		return t.of(v.X, seen)
	case *ssa.Extract:
		return t.of(v.Tuple, seen)
	case *ssa.Next:
		if r, ok := v.Iter.(*ssa.Range); ok {
			return t.of(r.X, seen)
		}
	}
	return rUnknown
}

func closures(f *ssa.Function) []*ssa.MakeClosure {
	var out []*ssa.MakeClosure
	if f.Parent() == nil {
		return nil
	}
	for _, b := range f.Parent().Blocks {
		for _, i := range b.Instrs {
			if m, ok := i.(*ssa.MakeClosure); ok && m.Fn == f {
				out = append(out, m)
			}
		}
	}
	return out
}

func (t *tool) binding(v *ssa.FreeVar) []ssa.Value {
	var out []ssa.Value
	f := v.Parent()
	for i, fv := range f.FreeVars {
		if fv != v {
			continue
		}
		for _, mc := range closures(f) {
			b, _ := baseOf(mc.Bindings[i])
			if up, ok := b.(*ssa.FreeVar); ok {
				out = append(out, t.binding(up)...)
			} else {
				out = append(out, b)
			}
		}
	}
	return out
}

// closureParam gives the owners of a parameter of a function literal: the other arguments of the calls that it goes into,
// or the arguments of the calls of it.
func (t *tool) closureParam(f *ssa.Function, i int, seen map[ssa.Value]bool) roots {
	var r roots
	found := false
	visit := func(v ssa.Value) {
		if v.Referrers() == nil {
			return
		}
		for _, ref := range *v.Referrers() {
			c, ok := ref.(ssa.CallInstruction)
			if !ok {
				continue
			}
			found = true
			com := c.Common()
			if com.Value == v && i < len(com.Args) {
				r |= t.of(com.Args[i], seen)
				continue
			}
			for _, a := range com.Args {
				if a != v {
					r |= t.of(a, seen)
				}
			}
			if com.IsInvoke() {
				r |= t.of(com.Value, seen)
			}
		}
	}
	for _, m := range closures(f) {
		visit(m)
	}
	for _, b := range f.Parent().Blocks { // a literal with no free variables is a plain operand
		for _, in := range b.Instrs {
			if c, ok := in.(ssa.CallInstruction); ok && slices.Contains(c.Common().Args, ssa.Value(f)) {
				found = true
				for _, a := range c.Common().Args {
					if a != ssa.Value(f) {
						r |= t.of(a, seen)
					}
				}
			}
		}
	}
	if !found { // kept in a variable or returned: its callers are not seen
		return rUnknown
	}
	return r
}

// baseOf follows the address v to the variable or pointer that it is a part of, with the first field on the way.
func baseOf(v ssa.Value) (ssa.Value, int) {
	path := -1
	for {
		switch a := v.(type) {
		case *ssa.FieldAddr:
			v, path = a.X, a.Field
			continue
		case *ssa.IndexAddr:
			if _, ok := a.X.Type().Underlying().(*types.Pointer); ok { // of an array
				v, path = a.X, -1
				continue
			}
			return a.X, -1
		}
		return v, path
	}
}

// stored gives the owners of what the function (and its literals) stores in the variable a, in its field path (-1: any).
func (t *tool) stored(a *ssa.Alloc, path int, seen map[ssa.Value]bool) roots {
	var r roots
	var walk func(f *ssa.Function)
	walk = func(f *ssa.Function) {
		for _, b := range f.Blocks {
			for _, i := range b.Instrs {
				s, ok := i.(*ssa.Store)
				if !ok || !pointerish(s.Val.Type()) {
					continue
				}
				base, p := baseOf(s.Addr)
				same := base == ssa.Value(a)
				if fv, ok := base.(*ssa.FreeVar); ok {
					same = slices.Contains(t.binding(fv), ssa.Value(a))
				}
				if same && (p == path || p < 0 || path < 0) {
					r |= t.of(s.Val, seen)
				}
			}
		}
		for _, n := range f.AnonFuncs {
			walk(n)
		}
	}
	walk(a.Parent())
	return r
}

func (t *tool) result(c *ssa.Call, seen map[ssa.Value]bool) roots {
	com := c.Common()
	args := func(which roots) roots {
		var r roots
		for i, a := range com.Args {
			if which&(1<<min(i, 60)) != 0 {
				r |= t.of(a, seen)
			}
		}
		return r | which&(rGlobal|rUnknown)
	}
	if b, ok := com.Value.(*ssa.Builtin); ok {
		if b.Name() == "append" {
			return args(1) // the elements of the others are copied; pointers in them are not followed
		}
		return 0
	}
	if t.keptBy(com.Value) != nil { // everybody has the same answer: a write to it is a write to a package variable
		return rGlobal
	}
	if f := com.StaticCallee(); f != nil {
		if g := t.fns[outer(f)]; g != nil {
			if f.Parent() != nil {
				return 0
			}
			return args(g.returns)
		}
		if o, ok := f.Object().(*types.Func); ok && external(o).aliases {
			return args(rParams)
		}
	}
	return 0
}

// write notes a write to the memory of v.
func (t *tool) write(g *fn, r roots, own bool) {
	if r&rGlobal != 0 {
		g.shared = true
		if own {
			g.own |= effGlobal
		} else {
			g.calls |= effGlobal
		}
	}
	if r&rUnknown != 0 {
		if own {
			g.own |= undWrite
		} else {
			g.calls |= undWrite
		}
	}
	if p := r & rParams; p != 0 {
		g.writes |= p
		if own {
			g.ownW |= p
			g.own |= effArg
		} else {
			g.calls |= effArg
		}
	}
}

func (t *tool) addrRoots(addr ssa.Value) roots {
	base, _ := baseOf(addr)
	switch b := base.(type) {
	case *ssa.Alloc:
		return 0
	case *ssa.FreeVar: // the address of a variable of the function around
		var r roots
		for _, a := range t.binding(b) {
			if _, ok := a.(*ssa.Alloc); !ok {
				r |= t.of(a, map[ssa.Value]bool{})
			}
		}
		return r
	}
	return t.of(base, map[ssa.Value]bool{})
}

// mark notes that the package variable that v is, or that v is read from, changes: a call writes into it.
func (t *tool) mark(v ssa.Value) {
	for {
		switch x := v.(type) {
		case *ssa.FieldAddr:
			v = x.X
		case *ssa.IndexAddr:
			v = x.X
		case *ssa.UnOp:
			v = x.X
		case *ssa.Slice:
			v = x.X
		case *ssa.ChangeType:
			v = x.X
		case *ssa.MakeInterface:
			v = x.X
		case *ssa.Global:
			if !t.mutable[x] {
				t.mutable[x], t.grew = true, true
			}
			return
		default:
			return
		}
	}
}

func (t *tool) inModule(f *ssa.Function) bool {
	f = outer(f)
	p := f.Package()
	return p != nil && (p.Pkg.Path() == t.module || strings.HasPrefix(p.Pkg.Path(), t.module+"/"))
}

// scan makes one pass over f and its literals.
func (t *tool) scan(g *fn, f *ssa.Function) {
	for _, b := range f.Blocks {
		for _, i := range b.Instrs {
			switch i := i.(type) {
			case *ssa.Go, *ssa.Send, *ssa.Select, *ssa.MakeChan:
				g.own |= effConc
			case *ssa.UnOp:
				if i.Op == token.ARROW {
					g.own |= effConc
				}
				if gl, ok := i.X.(*ssa.Global); ok && i.Op == token.MUL {
					t.global(g, gl)
				}
			case *ssa.Store:
				t.write(g, t.addrRoots(i.Addr), true)
			case *ssa.MapUpdate:
				t.write(g, t.of(i.Map, map[ssa.Value]bool{}), true)
			case *ssa.Range:
				if _, ok := i.X.Type().Underlying().(*types.Map); ok {
					g.mapIter = true
				}
			case *ssa.Return:
				if f.Parent() == nil {
					for _, r := range i.Results {
						g.returns |= t.of(r, map[ssa.Value]bool{})
					}
				}
			}
			if c, ok := i.(ssa.CallInstruction); ok {
				t.call(g, c)
			}
		}
	}
	for _, n := range f.AnonFuncs {
		t.scan(g, n)
	}
}

func (t *tool) global(g *fn, gl *ssa.Global) {
	if gl.Pkg == nil {
		return
	}
	p := gl.Pkg.Pkg.Path()
	if p == t.module || strings.HasPrefix(p, t.module+"/") {
		if t.mutable[gl] {
			g.own |= effGlobal
		}
		return
	}
	switch p + "." + gl.Name() {
	case "os.Args", "os.Stdin", "os.Stdout", "os.Stderr":
		g.own |= effIO
	case "time.Local": // the time zone of the machine
		g.own |= effIO
	case "crypto/rand.Reader":
		g.own |= effRandom
	}
}

// known gives the module function that a function value is; nil and true for a value whose effects are counted elsewhere.
func known(v ssa.Value) (*ssa.Function, bool) { return knownAt(v, 0) }

func knownAt(v ssa.Value, depth int) (*ssa.Function, bool) {
	if depth > 8 { // a variable that is set from itself
		return nil, false
	}
	switch v := v.(type) {
	case *ssa.Function:
		return v, true
	case *ssa.MakeClosure:
		return v.Fn.(*ssa.Function), true
	case *ssa.ChangeType:
		return knownAt(v.X, depth+1)
	case *ssa.Const: // nil
		return nil, true
	case *ssa.Call: // made by a function whose effects hold those of its literals, such as maps.Keys(m)
		return nil, v.Call.StaticCallee() != nil
	case *ssa.Extract:
		return knownAt(v.Tuple, depth+1)
	case *ssa.UnOp: // a variable of the function that is set once
		if v.Op != token.MUL {
			return nil, false
		}
		if a, ok := v.X.(*ssa.Alloc); ok {
			return setOnce(a, depth)
		}
		if fv, ok := v.X.(*ssa.FreeVar); ok {
			for _, b := range (&tool{}).binding(fv) {
				if a, ok := b.(*ssa.Alloc); ok {
					return setOnce(a, depth)
				}
			}
		}
	}
	return nil, false
}

// setOnce gives the function that the variable a holds, when the function around sets it once.
func setOnce(a *ssa.Alloc, depth int) (*ssa.Function, bool) {
	var one ssa.Value
	for _, r := range *a.Referrers() {
		if s, ok := r.(*ssa.Store); ok && s.Addr == a {
			if one != nil {
				return nil, false
			}
			one = s.Val
		}
	}
	if one == nil {
		return nil, false
	}
	return knownAt(one, depth+1)
}

// given joins the effects of the functions among args into g; und when one is not known.
func (t *tool) given(g *fn, args []ssa.Value) {
	for _, a := range args {
		if _, ok := a.Type().Underlying().(*types.Signature); !ok {
			continue
		}
		f, ok := known(a)
		if !ok {
			g.own |= undFunc
			continue
		}
		if f != nil && f.Parent() == nil {
			t.effects(g, f, nil)
		} // a literal counts with the function around it
	}
}

// effects joins the effects of a call of f with args into g. args nil: the arguments are not seen.
func (t *tool) effects(g *fn, f *ssa.Function, args []ssa.Value) {
	if f.Parent() != nil {
		return // counted with the function that holds it
	}
	if f.Synthetic != "" && t.fns[outer(f)] == nil { // a bound method, a thunk, a wrapper: the method itself
		if o, ok := f.Object().(*types.Func); ok {
			if m := t.prog.FuncValue(o.Origin()); m != nil && m != f {
				f = m
			}
		}
	}
	if h := t.fns[outer(f)]; h != nil {
		e := h.total()
		if e&undFS != 0 && args != nil && embedded(args) {
			e &^= undFS
		}
		if e&undFunc != 0 && args != nil && h.onlyPoly() {
			e &^= undFunc
			t.given(g, args)
		}
		g.calls |= e &^ (effArg)
		if h.writes != 0 && args != nil {
			var r roots
			for i, a := range args {
				if h.writes&(1<<min(i, 60)) != 0 {
					t.mark(a)
					r |= t.addrOrValue(a)
				}
			}
			t.write(g, r, false)
		}
		return
	}
	o, _ := f.Object().(*types.Func)
	t.ext(g, o, args)
}

// embedded says whether each file system among args is an embed.FS, which never changes.
func embedded(args []ssa.Value) bool {
	any := false
	for _, a := range args {
		if a.Type().String() != "io/fs.FS" {
			continue
		}
		m, ok := a.(*ssa.MakeInterface)
		if !ok || m.X.Type().String() != "embed.FS" {
			return false
		}
		any = true
	}
	return any
}

// onlyPoly says whether the function values that h calls are its parameters (not fields).
func (g *fn) onlyPoly() bool {
	for _, p := range g.f.Params {
		if _, ok := p.Type().Underlying().(*types.Signature); ok {
			return true
		}
	}
	return false
}

// addrOrValue gives the owners of the memory behind an argument: a pointer to a local variable is local.
func (t *tool) addrOrValue(a ssa.Value) roots {
	switch a.(type) {
	case *ssa.FieldAddr, *ssa.IndexAddr, *ssa.FreeVar:
		return t.addrRoots(a)
	}
	return t.of(a, map[ssa.Value]bool{})
}

func (t *tool) ext(g *fn, o *types.Func, args []ssa.Value) {
	e := external(o)
	if !e.known {
		g.own |= undExt
		if o != nil {
			t.unknown[o.FullName()]++
		} else {
			t.unknown["?"]++
		}
		return
	}
	if e.eff != undFS || !embedded(args) {
		g.own |= e.eff
	}
	if e.writes != nil {
		for i, a := range args {
			if e.writes(i) {
				t.mark(a)
				t.write(g, t.addrOrValue(a), true)
			}
		}
	}
	if e.poly {
		t.given(g, args)
	}
}

func (t *tool) call(g *fn, c ssa.CallInstruction) {
	com := c.Common()
	if b, ok := com.Value.(*ssa.Builtin); ok {
		switch b.Name() {
		case "delete", "clear", "copy":
			t.mark(com.Args[0])
			t.write(g, t.of(com.Args[0], map[ssa.Value]bool{}), true)
		case "close":
			g.own |= effConc
		case "print", "println":
			g.own |= effIO
		}
		return
	}
	if com.IsInvoke() {
		t.invoke(g, com)
		return
	}
	if f := com.StaticCallee(); f != nil {
		t.dyn["static"]++
		t.effects(g, f, com.Args)
		return
	}
	if f, ok := known(com.Value); ok {
		t.dyn["static"]++
		if f != nil {
			t.effects(g, f, com.Args)
		}
		t.given(g, com.Args)
		return
	}
	if f := t.keptBy(com.Value); f != nil { // as pure as the function whose answers it keeps
		t.dyn["kept"]++
		t.effects(g, f, nil)
		return
	}
	t.dyn["function value"]++
	g.own |= undFunc
}

// keptBy gives the function whose answers the variable that v is read from keeps.
func (t *tool) keptBy(v ssa.Value) *ssa.Function {
	if u, ok := v.(*ssa.UnOp); ok && u.Op == token.MUL {
		if gl, ok := u.X.(*ssa.Global); ok {
			return t.kept[gl]
		}
	}
	return nil
}

// keeps finds the package variables that Keep or KeepBy of the package pure makes.
func (t *tool) keeps(p *ssa.Package) {
	in := p.Func("init")
	if in == nil {
		return
	}
	for _, b := range in.Blocks {
		for _, i := range b.Instrs {
			s, ok := i.(*ssa.Store)
			if !ok {
				continue
			}
			gl, _ := s.Addr.(*ssa.Global)
			c, _ := s.Val.(*ssa.Call)
			if gl == nil || c == nil || c.Call.StaticCallee() == nil {
				continue
			}
			f := outer(c.Call.StaticCallee())
			if f.Pkg == nil || f.Pkg.Pkg.Name() != "pure" || !strings.HasPrefix(f.Name(), "Keep") {
				continue
			}
			if h, ok := known(c.Call.Args[0]); ok && h != nil {
				t.keyed = append(t.keyed, h)
				t.digests[h] = strings.HasPrefix(f.Name(), "KeepBy")
			}
			for _, a := range c.Call.Args {
				if h, ok := known(a); ok && h != nil {
					t.asked = append(t.asked, h)
					t.kept[gl] = h // the last one: KeepBy takes the key first
				}
			}
		}
	}
}

// refusals checks the functions declared with //se:pure and those that a Keep takes.
func (t *tool) refusals(fset *token.FileSet) int {
	bad, declared := 0, map[*ssa.Function]bool{}
	for f := range t.fns {
		if d, ok := f.Syntax().(*ast.FuncDecl); ok && d.Doc != nil {
			for _, l := range d.Doc.List {
				declared[f] = declared[f] || strings.HasPrefix(l.Text, "//se:pure")
			}
		}
	}
	say := func(f *ssa.Function, cause, expect, remedy string) {
		bad++
		fmt.Printf("%s: %s: %s; expected: %s; remedy: %s\n", fset.Position(f.Pos()), f.RelString(nil), cause, expect, remedy)
	}
	for _, f := range slices.SortedFunc(maps.Keys(declared), func(a, b *ssa.Function) int { return int(a.Pos()) - int(b.Pos()) }) {
		if e := t.fns[f].total(); declared[f] && e != 0 {
			say(f, "declared pure and is not: "+e.String()+t.through(f, e), "no door, clock, lock, or write to an argument, also in what it calls", "hand the value in as an argument, or remove //se:pure")
		}
	}
	for _, f := range t.asked {
		if !declared[outer(f)] {
			say(f, "its answers are kept and it is not declared pure", "//se:pure over each function that Keep takes", "declare it")
		}
	}
	for _, f := range t.keyed { // of Keep the function itself, whose argument is the key; of KeepBy the key function
		key := f.Signature.Params()
		if t.digests[f] {
			key = f.Signature.Results()
		}
		for i := range key.Len() {
			if !byValue(key.At(i).Type()) {
				say(f, "the key "+key.At(i).Type().String()+" holds a pointer, so a change behind it gives the old answer", "a key that == compares whole", "KeepBy, with a digest of all that it holds")
			}
		}
	}
	for _, f := range slices.SortedFunc(maps.Keys(declared), func(a, b *ssa.Function) int { return int(a.Pos()) - int(b.Pos()) }) {
		if declared[f] && t.fns[f].mapIter { // no refusal: most sort afterwards
			fmt.Printf("%s: look: %s ranges over a map; its order may reach the answer\n", fset.Position(f.Pos()), f.RelString(nil))
		}
	}
	for _, g := range slices.SortedFunc(maps.Values(t.fns), func(a, b *fn) int { return int(a.f.Pos()) - int(b.f.Pos()) }) {
		if g.shared { // no refusal: most of them are no fault, and the test-time look of the package pure decides
			fmt.Printf("%s: look: %s may write into a kept answer or a package variable\n", fset.Position(g.f.Pos()), g.f.RelString(nil))
		}
	}
	n := 0
	for _, d := range declared {
		if d {
			n++
		}
	}
	fmt.Printf("%d functions declared pure, %d kept, %d refused\n", n, len(t.kept), bad)
	return bad
}

// through names the chain of calls that leads to an effect of f.
func (t *tool) through(f *ssa.Function, e effect) string {
	out, seen := "", map[*ssa.Function]bool{}
	for t.fns[f].own&e == 0 && !seen[f] {
		seen[f] = true
		var next *ssa.Function
		for _, b := range f.Blocks {
			for _, i := range b.Instrs {
				if c, ok := i.(ssa.CallInstruction); ok && next == nil {
					if h := c.Common().StaticCallee(); h != nil && t.fns[outer(h)] != nil && t.fns[outer(h)].total()&e != 0 {
						next = outer(h)
					}
				}
			}
		}
		if next == nil {
			break
		}
		f, out = next, out+", through "+next.RelString(nil)
	}
	return out
}

func (t *tool) invoke(g *fn, com *ssa.CallCommon) {
	m := com.Method
	pkg := ""
	if m.Pkg() != nil {
		pkg = m.Pkg().Path()
	}
	if slices.Contains(t.doors, pkg) {
		t.dyn["door interface"]++
		g.own |= effIO
		return
	}
	if pkg == t.module || strings.HasPrefix(pkg, t.module+"/") {
		fs := t.implementers(com.Value.Type(), m)
		if len(fs) == 0 {
			t.dyn["module interface, no implementer"]++
			g.own |= undIface
			return
		}
		all, some, wr := effect(1<<31-1), effect(0), roots(0)
		for _, f := range fs {
			h := t.fns[outer(f)]
			if h == nil {
				g.own |= undIface
				return
			}
			e := h.total() &^ effArg
			all &= e
			some |= e
			wr |= h.writes
		}
		if wr != 0 {
			var r roots
			for i, a := range append([]ssa.Value{com.Value}, com.Args...) {
				if wr&(1<<min(i, 60)) != 0 {
					r |= t.of(a, map[ssa.Value]bool{})
				}
			}
			t.write(g, r, false)
		}
		if some == 0 || all&impure != 0 {
			t.dyn["module interface, all alike"]++
			g.calls |= all
			return
		}
		t.dyn["module interface, mixed"]++
		g.own |= undIface
		return
	}
	switch { // an interface of the standard library or another module
	case m.Name() == "Error" || m.Name() == "String" || m.Name() == "Unwrap" || m.Name() == "Is" || strings.HasPrefix(pkg, "go/") || pkg == "reflect" || pkg == "encoding" || strings.HasPrefix(pkg, "cuelang.org/"):
		t.dyn["outside interface, pure by custom"]++
	case pkg == "io/fs" || pkg == "io" && m.Name() == "Close":
		t.dyn["outside interface, fs"]++
		g.own |= undFS
	case pkg == "io" || pkg == "hash" || pkg == "bufio" || pkg == "net/http" && m.Name() == "Header": // it writes into the writer it was given
		t.dyn["outside interface, writer or reader"]++
		t.write(g, t.of(com.Value, map[ssa.Value]bool{}), true)
	case pkg == "context":
		t.dyn["outside interface, context"]++
		g.own |= effConc
	case pkg == "net" || pkg == "net/http" || pkg == "os":
		t.dyn["outside interface, net"]++
		g.own |= effIO
	default:
		t.dyn["outside interface, unknown"]++
		t.unknown["interface "+m.FullName()]++
		g.own |= undIface
	}
}

func (t *tool) implementers(iface types.Type, m *types.Func) []*ssa.Function {
	if fs, ok := t.impls[m]; ok {
		return fs
	}
	i, ok := iface.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	var out []*ssa.Function
	for _, n := range t.named {
		for _, ty := range []types.Type{n, types.NewPointer(n)} {
			if !types.Implements(ty, i) {
				continue
			}
			sel := t.prog.MethodSets.MethodSet(ty).Lookup(m.Pkg(), m.Name())
			if sel == nil {
				continue
			}
			if f := t.prog.FuncValue(sel.Obj().(*types.Func).Origin()); f != nil && !slices.Contains(out, f) {
				out = append(out, f)
			}
			break
		}
	}
	t.impls[m] = out
	return out
}

// byValue says whether a value of the type can be the key of a cache as it is: == compares all of it, and nobody can change it later.
func byValue(ty types.Type) bool {
	switch u := ty.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if !byValue(u.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return byValue(u.Elem())
	}
	return false
}

type row struct {
	Name, Package, Place, Class, Own, Calls string
	Lines, Instrs                           int
	KeyByValue, ResultByValue, MapOrder     bool
}

func main() {
	dir := flag.String("dir", ".", "the folder of the module")
	under := flag.String("under", "", "count only packages under this path")
	list := flag.String("list", "", "list the functions of a class: pure, own, calls, undecided")
	js := flag.Bool("json", false, "give every function as JSON")
	unknown := flag.Bool("unknown", false, "list the functions of other modules that the table does not know")
	declared := flag.Bool("declared", false, "check the functions declared with //se:pure, and those whose answers are kept")
	doors := flag.String("doors", "se/internal/io", "packages whose interfaces are doors to the outside world")
	flag.Parse()
	pats := flag.Args()
	if len(pats) == 0 {
		pats = []string{"./..."}
	}
	fset := token.NewFileSet()
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadSyntax | packages.NeedModule, Dir: *dir, Fset: fset, Env: os.Environ()}, pats...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if packages.PrintErrors(pkgs) > 0 {
		os.Exit(1)
	}
	prog, sp := ssautil.Packages(pkgs, 0)
	prog.Build()
	t := &tool{prog: prog, fns: map[*ssa.Function]*fn{}, mutable: map[*ssa.Global]bool{}, impls: map[*types.Func][]*ssa.Function{}, unknown: map[string]int{},
		module: pkgs[0].Module.Path, doors: strings.Split(*doors, ","), dyn: map[string]int{}, kept: map[*ssa.Global]*ssa.Function{}, digests: map[*ssa.Function]bool{}}
	for i, p := range sp {
		if p == nil {
			continue
		}
		t.keeps(p)
		sc := p.Pkg.Scope()
		for _, n := range sc.Names() {
			if tn, ok := sc.Lookup(n).(*types.TypeName); ok && !tn.IsAlias() {
				if nt, ok := tn.Type().(*types.Named); ok && nt.TypeParams().Len() == 0 {
					if _, isI := nt.Underlying().(*types.Interface); !isI {
						t.named = append(t.named, nt)
					}
				}
			}
		}
		for _, o := range pkgs[i].TypesInfo.Defs {
			if tf, ok := o.(*types.Func); ok {
				if f := prog.FuncValue(tf); f != nil && f.Blocks != nil && f.Syntax() != nil {
					a, b := fset.Position(f.Syntax().Pos()), fset.Position(f.Syntax().End())
					t.fns[f] = &fn{f: f, lines: b.Line - a.Line + 1, instrs: count(f)}
				}
			}
		}
	}
	// a package variable is mutable when a function other than its package's init stores into it or takes its address to write
	for _, g := range t.fns {
		t.globals(g.f)
	}
	order := slices.SortedFunc(maps.Values(t.fns), func(a, b *fn) int { return int(a.f.Pos()) - int(b.f.Pos()) })
	for round := 0; ; round++ {
		changed := false
		t.grew = false
		clear(t.unknown)
		clear(t.dyn)
		for _, g := range order {
			was := *g
			t.scan(g, g.f)
			if t.grew || was.own != g.own || was.calls != g.calls || was.writes != g.writes || was.returns != g.returns {
				changed = true
			}
		}
		if !changed {
			fmt.Fprintf(os.Stderr, "%d functions, %d rounds\n", len(order), round+1)
			break
		}
	}
	if *declared {
		os.Exit(min(1, t.refusals(fset)))
	}
	var rows []row
	for _, g := range order {
		pos := fset.Position(g.f.Pos())
		p := g.f.Package().Pkg.Path()
		if *under != "" && p != *under && !strings.HasPrefix(p, *under+"/") {
			continue
		}
		r := row{Name: g.f.RelString(g.f.Package().Pkg), Package: p, Place: fmt.Sprintf("%s:%d", strings.TrimPrefix(pos.Filename, *dir+"/"), pos.Line), Lines: g.lines, Instrs: g.instrs,
			Own: g.own.String(), Calls: g.calls.String(), KeyByValue: true, ResultByValue: true, MapOrder: g.mapIter}
		for _, q := range g.f.Params {
			r.KeyByValue = r.KeyByValue && byValue(q.Type())
		}
		res := g.f.Signature.Results()
		for i := 0; i < res.Len(); i++ {
			r.ResultByValue = r.ResultByValue && (byValue(res.At(i).Type()) || isError(res.At(i).Type()))
		}
		switch {
		case g.own&impure != 0:
			r.Class = "own"
		case g.calls&impure != 0:
			r.Class = "calls"
		case g.total()&undecided != 0:
			r.Class = "undecided"
		default:
			r.Class = "pure"
		}
		rows = append(rows, r)
	}
	switch {
	case *js:
		_ = json.NewEncoder(os.Stdout).Encode(rows)
	case *list != "":
		for _, r := range rows {
			if r.Class == *list {
				fmt.Printf("%s\t%s\t%d\t%s\t%s\n", r.Place, r.Name, r.Lines, r.Own, r.Calls)
			}
		}
	case *unknown:
		for _, k := range slices.SortedFunc(maps.Keys(t.unknown), func(a, b string) int { return t.unknown[b] - t.unknown[a] }) {
			fmt.Println(t.unknown[k], k)
		}
	default:
		report(rows, t.dyn)
	}
}

func count(f *ssa.Function) int {
	n := 0
	for _, b := range f.Blocks {
		n += len(b.Instrs)
	}
	for _, a := range f.AnonFuncs {
		n += count(a)
	}
	return n
}

func (t *tool) globals(f *ssa.Function) {
	for _, b := range f.Blocks {
		for _, i := range b.Instrs {
			var at ssa.Value
			switch i := i.(type) {
			case *ssa.Store:
				at = i.Addr
			case *ssa.MapUpdate:
				if u, ok := i.Map.(*ssa.UnOp); ok {
					at = u.X
				}
			}
			if at == nil {
				continue
			}
			base, _ := baseOf(at)
			if u, ok := base.(*ssa.UnOp); ok {
				base = u.X
			}
			if g, ok := base.(*ssa.Global); ok {
				t.mutable[g] = true
			}
		}
	}
	for _, a := range f.AnonFuncs {
		t.globals(a)
	}
}

func report(rows []row, dyn map[string]int) {
	type sum struct{ n, lines, instrs map[string]int }
	by := map[string]*sum{}
	causes := map[string]int{}
	add := func(k string, r row) {
		s := by[k]
		if s == nil {
			s = &sum{map[string]int{}, map[string]int{}, map[string]int{}}
			by[k] = s
		}
		for _, c := range []string{r.Class, "all"} {
			s.n[c]++
			s.lines[c] += r.Lines
			s.instrs[c] += r.Instrs
		}
	}
	key, kv, order, und, small := 0, 0, 0, map[string]int{}, 0
	for _, r := range rows {
		add(r.Package, r)
		add("TOTAL", r)
		switch r.Class {
		case "own":
			for _, c := range strings.Split(r.Own, "+") {
				causes[c]++
			}
		case "undecided":
			for _, c := range strings.Split(r.Own+"+"+r.Calls, "+") {
				if c != "" {
					und[c]++
				}
			}
		case "pure":
			if r.KeyByValue {
				key++
				if r.ResultByValue {
					kv++
				}
			}
			if r.MapOrder {
				order++
			}
			if r.Lines <= 5 {
				small++
			}
		}
	}
	fmt.Printf("%-42s %5s %6s %6s %6s %6s | lines %% pure own calls undecided\n", "package", "all", "pure", "own", "calls", "undec")
	for _, k := range slices.SortedFunc(maps.Keys(by), func(a, b string) int {
		if a == "TOTAL" || b == "TOTAL" {
			return map[bool]int{true: 1, false: -1}[a == "TOTAL"]
		}
		return strings.Compare(a, b)
	}) {
		s := by[k]
		p := func(m map[string]int, c string) int { return (100*m[c] + m["all"]/2) / max(1, m["all"]) }
		fmt.Printf("%-42s %5d %5d%% %5d%% %5d%% %5d%% | %6d %3d%% %3d%% %3d%% %3d%%\n", k, s.n["all"], p(s.n, "pure"), p(s.n, "own"), p(s.n, "calls"), p(s.n, "undecided"),
			s.lines["all"], p(s.lines, "pure"), p(s.lines, "own"), p(s.lines, "calls"), p(s.lines, "undecided"))
	}
	fmt.Println("causes of impure by itself (a function can have several):", causes)
	fmt.Println("causes of undecided:", und)
	fmt.Printf("pure: %d with a key by value (all parameters compare with == and cannot change); of these %d with a result by value; %d range over a map; %d have at most 5 lines\n", key, kv, order, small)
	fmt.Println("calls:", dyn)
}
