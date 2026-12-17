package filter

// This file runs a tree over one record (IT3.2). The values are the Bases types: null (nil), boolean, number
// (float64), text, list ([]any), object (map[string]any), link (Link), file, and regular expression. Operators and
// methods follow JavaScript, as Bases does, with two rules of SE (IT3.2 Q2, Q3): == never changes a type, and an
// operation on the wrong type is a run error, so the record does not match.

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Record is one row that a tree runs over: an item of the index, or any other row of a list (IT3.2).
type Record interface {
	Property(name string) (any, bool) // a front matter property; false when the row has none
	File(name string) (any, bool)     // a file field: path, tags, links, backlinks, properties; the rest derive from path
	SE(name string) (any, bool)       // one of SE's own fields under se.
	Resolve(target string) string     // the path a link target reaches; "" for none
	LinksOf(path string) []string     // the paths that the item at path links to
}

// Link is a link value: the path it reaches (or the target as written, for no item) and the text it shows.
type Link struct{ Path, Display string }

// fileOf is the file of the record a tree runs over; fileAt is another file, known by its path only.
type (
	fileOf struct{}
	fileAt struct{ path string }
	noteOf struct{}
	seOf   struct{}
)

// The functions, methods and file fields that SE does not run (IT3.2 Q4): the index holds no file times, and the
// display functions give nothing a filter can test.
const (
	unrunGlobals = "date duration now today html image icon escapeHTML random"
	unrunMethods = "date format relative time"
	unrunFields  = "mtime ctime size embeds"
)

// Check refuses a tree that calls a function or reads a field that SE does not run, with its place.
func Check(n Node) error {
	var err error
	walk(n, func(n Node) {
		if err != nil {
			return
		}
		switch n := n.(type) {
		case *Call:
			switch f := n.Fun.(type) {
			case *Ident:
				if listed(unrunGlobals, f.Name) {
					err = fail(f.At, "SE does not run the function "+quote(f.Name+"()"),
						"a filter over what the index holds: properties, file names, folders, tags and links",
						"leave "+f.Name+"() out; SE's index holds no file times")
				}
			case *Member:
				if listed(unrunMethods, f.Name) {
					err = fail(f.At, "SE does not run the method "+quote(f.Name+"()"),
						"a filter over what the index holds: texts, numbers, lists and links",
						"leave "+f.Name+"() out, or compare the date as a text")
				}
			}
		case *Member:
			if x, ok := n.X.(*Ident); ok && x.Name == "file" && listed(unrunFields, n.Name) {
				err = fail(n.At, "SE's index holds no file."+n.Name, "a file field that SE gives: name, "+
					"basename, path, folder, ext, tags, links, backlinks, properties", "leave file."+n.Name+" out")
			}
		case *Ident:
			if n.Name == "this" || n.Name == "formula" {
				err = fail(n.At, "SE has no "+quote(n.Name)+" in a filter", "a property, file, note or se",
					"leave "+n.Name+" out; SE runs filters without a view")
			}
		}
	})
	return err
}

// Names tells whether the tree reads the field se.<name>.
func Names(n Node, name string) bool {
	found := false
	walk(n, func(n Node) {
		switch n := n.(type) {
		case *Member:
			if x, ok := n.X.(*Ident); ok && x.Name == "se" && n.Name == name {
				found = true
			}
		case *Index:
			if x, ok := n.X.(*Ident); ok && x.Name == "se" {
				if k, ok := n.Key.(*Lit); !ok || k.Value == name {
					found = true // a computed key may name it
				}
			}
		}
	})
	return found
}

// BoxWith reads a box text as Box does. In the short form, short may turn one bare word into name: value.
func BoxWith(text string, short func(word string) (field, value string, ok bool)) (Node, error) {
	if looksBases([]rune(text)) {
		return Parse(text)
	}
	return shorthand(text, short)
}

// Run runs a checked tree over one record. An error is a run error: the record does not match.
func Run(n Node, r Record) (bool, error) { return NewRunner(n).Match(r) }

// Runner runs one checked tree over many records, one at a time. It reuses its memory between records.
type Runner struct {
	n Node
	e env
}

// NewRunner gives the runner of a checked tree.
func NewRunner(n Node) *Runner { return &Runner{n: n} }

// Match runs the tree over one record. An error is a run error: the record does not match.
func (u *Runner) Match(r Record) (ok bool, err error) {
	defer func() {
		if p := recover(); p != nil {
			ok, err = false, fmt.Errorf("the filter cannot run on this item: %v", p)
		}
	}()
	u.e.r, u.e.vars, u.e.stack = r, nil, u.e.stack[:0]
	if u.e.consts == nil {
		u.e.consts, u.e.reached = map[Node]any{}, map[string]string{}
	}
	v, err := u.e.eval(u.n)
	if err != nil {
		return false, err
	}
	return truthy(v), nil
}

// LinkHolder is a record that tells at no cost whether it links to a path; file.hasLink uses it when it can.
type LinkHolder interface {
	HasLink(path string) bool
}

// env is one run: the record, the variables value, index and acc of filter, map and reduce, and the stack of the
// args of the calls in progress.
type env struct {
	r     Record
	vars  map[string]any
	stack []any

	// Kept for the records of one runner: the value of each literal, and the path each link text reaches (the
	// records of one runner share one index).
	consts  map[Node]any
	reached map[string]string
}

func (e *env) with(vars map[string]any) *env {
	m := map[string]any{}
	for k, v := range e.vars {
		m[k] = v
	}
	for k, v := range vars {
		m[k] = v
	}
	return &env{r: e.r, vars: m, consts: e.consts, reached: e.reached}
}

func runErr(at Pos, format string, a ...any) error {
	return fmt.Errorf("column %d: "+format, append([]any{at.Column}, a...)...)
}

func (e *env) eval(n Node) (any, error) {
	switch n := n.(type) {
	case *Lit:
		if v, ok := e.consts[n]; ok {
			return v, nil
		}
		v, err := lit(n)
		if err == nil && e.consts != nil {
			e.consts[n] = v
		}
		return v, err
	case *Regexp:
		if v, ok := e.consts[n]; ok {
			return v, nil
		}
		re, err := Compile(n.Pattern, n.Flags)
		if err != nil {
			return nil, runErr(n.At, "%v", err)
		}
		if e.consts != nil {
			e.consts[n] = re
		}
		return re, nil
	case *Ident:
		if v, ok := e.vars[n.Name]; ok {
			return v, nil
		}
		switch n.Name {
		case "null":
			return nil, nil
		case "file":
			return fileOf{}, nil
		case "note":
			return noteOf{}, nil
		case "se":
			return seOf{}, nil
		}
		v, _ := e.r.Property(n.Name)
		return normal(v), nil
	case *Member:
		x, err := e.eval(n.X)
		if err != nil {
			return nil, err
		}
		return e.member(x, n.Name, n.At)
	case *Index:
		x, err := e.eval(n.X)
		if err != nil {
			return nil, err
		}
		k, err := e.eval(n.Key)
		if err != nil {
			return nil, err
		}
		if i, ok := k.(float64); ok {
			switch x := x.(type) {
			case []any:
				if i >= 0 && int(i) < len(x) && i == math.Trunc(i) {
					return x[int(i)], nil
				}
				return nil, nil
			case string:
				rs := []rune(x)
				if i >= 0 && int(i) < len(rs) && i == math.Trunc(i) {
					return string(rs[int(i)]), nil
				}
				return nil, nil
			}
		}
		if s, ok := k.(string); ok {
			return e.member(x, s, n.At)
		}
		return nil, runErr(n.At, "%s cannot be read with the key %s", typeOf(x), toString(k))
	case *List:
		out := make([]any, 0, len(n.Elems))
		for _, el := range n.Elems {
			v, err := e.eval(el)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case *Unary:
		x, err := e.eval(n.X)
		if err != nil {
			return nil, err
		}
		if n.Op == "!" {
			return !truthy(x), nil
		}
		if f, ok := x.(float64); ok {
			return -f, nil
		}
		return nil, runErr(n.At, "- needs a number, not %s", typeOf(x))
	case *Binary:
		return e.binary(n)
	case *Call:
		return e.call(n)
	}
	return nil, fmt.Errorf("a node of type %T", n)
}

// lit gives the value of a literal.
func lit(n *Lit) (any, error) {
	switch n.Kind {
	case "number":
		f, err := strconv.ParseFloat(n.Value, 64)
		if err != nil {
			return nil, runErr(n.At, "%s is no number", n.Value)
		}
		return f, nil
	case "bool":
		return n.Value == "true", nil
	}
	return n.Value, nil
}

func (e *env) binary(n *Binary) (any, error) {
	l, err := e.eval(n.L)
	if err != nil {
		return nil, err
	}
	switch n.Op {
	case "&&":
		if !truthy(l) {
			return l, nil
		}
		return e.eval(n.R)
	case "||":
		if truthy(l) {
			return l, nil
		}
		return e.eval(n.R)
	}
	r, err := e.eval(n.R)
	if err != nil {
		return nil, err
	}
	switch n.Op {
	case "==":
		return e.equal(l, r), nil
	case "!=":
		return !e.equal(l, r), nil
	case "<", ">", "<=", ">=":
		c, err := compare(l, r)
		if err != nil {
			return nil, runErr(n.At, "%s", err)
		}
		switch n.Op {
		case "<":
			return c < 0, nil
		case ">":
			return c > 0, nil
		case "<=":
			return c <= 0, nil
		}
		return c >= 0, nil
	case "+":
		a, aok := l.(float64)
		b, bok := r.(float64)
		if aok && bok {
			return a + b, nil
		}
		_, ls := l.(string)
		_, rs := r.(string)
		if ls || rs {
			return toString(l) + toString(r), nil
		}
		return nil, runErr(n.At, "+ needs numbers or a text, not %s and %s", typeOf(l), typeOf(r))
	}
	a, aok := l.(float64)
	b, bok := r.(float64)
	if !aok || !bok {
		return nil, runErr(n.At, "%s needs numbers, not %s and %s", n.Op, typeOf(l), typeOf(r))
	}
	switch n.Op {
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		return a / b, nil
	case "%":
		return math.Mod(a, b), nil
	}
	return nil, runErr(n.At, "no operator %s", n.Op)
}

// member reads the field name of x.
func (e *env) member(x any, name string, at Pos) (any, error) {
	switch x := x.(type) {
	case nil:
		return nil, runErr(at, "%s of a value that is not there", name)
	case noteOf:
		v, _ := e.r.Property(name)
		return normal(v), nil
	case seOf:
		v, _ := e.r.SE(name)
		return normal(v), nil
	case fileOf:
		return e.fileField(name), nil
	case fileAt:
		return pathField(x.path, name), nil
	case map[string]any:
		return x[name], nil
	case string:
		if name == "length" {
			return float64(utf8.RuneCountInString(x)), nil
		}
	case []any:
		if name == "length" {
			return float64(len(x)), nil
		}
	}
	return nil, nil
}

// fileField is a field of the record's file.
func (e *env) fileField(name string) any {
	if v, ok := e.r.File(name); ok {
		return normal(v)
	}
	p, _ := e.r.File("path")
	s, _ := p.(string)
	return pathField(s, name)
}

// pathField gives the fields that a path holds: name, basename, path, folder, ext.
func pathField(p, name string) any {
	switch name {
	case "path":
		return p
	case "name":
		return path.Base(p)
	case "basename":
		return strings.TrimSuffix(path.Base(p), path.Ext(p))
	case "folder":
		if d := path.Dir(p); d != "." {
			return d
		}
		return ""
	case "ext":
		return strings.TrimPrefix(path.Ext(p), ".")
	}
	return nil
}

func (e *env) call(n *Call) (any, error) {
	switch f := n.Fun.(type) {
	case *Ident:
		return e.global(f.Name, n.Args, f.At)
	case *Member:
		x, err := e.eval(f.X)
		if err != nil {
			return nil, err
		}
		return e.method(x, f.Name, n.Args, f.At)
	}
	return nil, runErr(n.At, "only a function name can be called")
}

// args runs the args of a call and gives them on the stack. The caller pops them with e.stack = e.stack[:start]
// when the call is done, and keeps no reference to the slice.
func (e *env) args(ns []Node) (a []any, start int, err error) {
	start = len(e.stack)
	for _, n := range ns {
		v, err := e.eval(n)
		if err != nil {
			e.stack = e.stack[:start]
			return nil, start, err
		}
		e.stack = append(e.stack, v)
	}
	return e.stack[start:len(e.stack):len(e.stack)], start, nil
}

func (e *env) global(name string, ns []Node, at Pos) (any, error) {
	if name == "if" {
		if len(ns) < 2 {
			return nil, runErr(at, "if() needs a condition and a value")
		}
		c, err := e.eval(ns[0])
		if err != nil {
			return nil, err
		}
		if truthy(c) {
			return e.eval(ns[1])
		}
		if len(ns) > 2 {
			return e.eval(ns[2])
		}
		return nil, nil
	}
	a, start, err := e.args(ns)
	if err != nil {
		return nil, err
	}
	defer func() { e.stack = e.stack[:start] }()
	switch name {
	case "list":
		if len(a) == 0 {
			return []any{}, nil
		}
		if l, ok := a[0].([]any); ok {
			return l, nil
		}
		return []any{a[0]}, nil
	case "number":
		if len(a) == 1 {
			switch v := a[0].(type) {
			case float64:
				return v, nil
			case bool:
				if v {
					return 1.0, nil
				}
				return 0.0, nil
			case string:
				if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
					return f, nil
				}
			}
		}
		return nil, runErr(at, "number() cannot read %s", describe(a))
	case "link":
		if len(a) == 0 {
			return nil, runErr(at, "link() needs a path")
		}
		l := Link{Path: e.pathOf(a[0])}
		if len(a) > 1 {
			l.Display = toString(a[1])
		}
		return l, nil
	case "file":
		if len(a) == 0 {
			return nil, runErr(at, "file() needs a path")
		}
		return fileAt{e.pathOf(a[0])}, nil
	case "max", "min":
		if len(a) == 0 {
			return nil, runErr(at, "%s() needs a number", name)
		}
		best := math.NaN()
		for i, v := range a {
			f, ok := v.(float64)
			if !ok {
				return nil, runErr(at, "%s() needs numbers, not %s", name, typeOf(v))
			}
			if i == 0 || (name == "max" && f > best) || (name == "min" && f < best) {
				best = f
			}
		}
		return best, nil
	}
	return nil, runErr(at, "SE does not run %s()", name)
}

// pathOf gives the path of a link, a file or a text.
func (e *env) pathOf(v any) string {
	switch v := v.(type) {
	case Link:
		return v.Path
	case fileAt:
		return v.path
	case fileOf:
		p, _ := e.r.File("path")
		s, _ := p.(string)
		return s
	}
	return toString(v)
}

// reach gives the path a link, a file or a text reaches: the resolved path, else the text as written.
func (e *env) reach(v any) string {
	p := e.pathOf(v)
	if r, ok := e.reached[p]; ok {
		return r
	}
	r := e.r.Resolve(p)
	if r == "" {
		r = p
	}
	if e.reached != nil {
		e.reached[p] = r
	}
	return r
}

func (e *env) method(x any, name string, ns []Node, at Pos) (any, error) {
	// The methods of a list that run an expression per element take their args unrun.
	if l, ok := x.([]any); ok && (name == "filter" || name == "map" || name == "reduce") {
		return e.perElement(l, name, ns, at)
	}
	a, start, err := e.args(ns)
	if err != nil {
		return nil, err
	}
	defer func() { e.stack = e.stack[:start] }()
	switch name {
	case "isEmpty":
		switch x := x.(type) {
		case nil:
			return true, nil
		case string:
			return x == "", nil
		case []any:
			return len(x) == 0, nil
		case map[string]any:
			return len(x) == 0, nil
		}
		return false, nil
	case "isTruthy":
		return truthy(x), nil
	case "isType":
		return len(a) == 1 && toString(a[0]) == typeOf(x), nil
	case "toString":
		if _, ok := x.(string); ok {
			return x, nil // no new copy of the text
		}
		return toString(x), nil
	}
	switch x := x.(type) {
	case nil:
		return nil, runErr(at, "%s() of a value that is not there", name)
	case string:
		if name == "lower" {
			if l := strings.ToLower(x); l != x {
				return l, nil
			}
			return x, nil // already lower: no new copy
		}
		return stringMethod(x, name, a, at)
	case float64:
		return numberMethod(x, name, a, at)
	case []any:
		return e.listMethod(x, name, a, at)
	case map[string]any:
		switch name {
		case "keys", "values":
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			out := make([]any, 0, len(keys))
			for _, k := range keys {
				if name == "keys" {
					out = append(out, k)
				} else {
					out = append(out, x[k])
				}
			}
			return out, nil
		}
	case *regexp.Regexp:
		if name == "matches" && len(a) == 1 {
			return x.MatchString(toString(a[0])), nil
		}
	case Link:
		switch name {
		case "linksTo":
			if len(a) == 1 {
				return slices.Contains(e.r.LinksOf(e.reach(x)), e.reach(a[0])), nil
			}
		case "asFile":
			return fileAt{e.reach(x)}, nil
		}
	case fileOf:
		return e.fileMethod(name, a, at)
	case fileAt:
		if name == "asLink" {
			return asLink(x.path, a), nil
		}
	}
	return nil, runErr(at, "%s has no method %s()", typeOf(x), name)
}

func asLink(p string, a []any) Link {
	l := Link{Path: p}
	if len(a) > 0 {
		l.Display = toString(a[0])
	}
	return l
}

func (e *env) fileMethod(name string, a []any, at Pos) (any, error) {
	own := e.pathOf(fileOf{})
	switch name {
	case "hasTag":
		tags, _ := e.fileField("tags").([]any)
		for _, want := range a {
			w := strings.ToLower(strings.TrimPrefix(toString(want), "#"))
			for _, t := range tags {
				s := strings.ToLower(strings.TrimPrefix(toString(t), "#"))
				if s == w || strings.HasPrefix(s, w+"/") {
					return true, nil
				}
			}
		}
		return false, nil
	case "hasLink":
		if len(a) != 1 {
			return nil, runErr(at, "hasLink() needs one link")
		}
		want := e.reach(a[0])
		if h, ok := e.r.(LinkHolder); ok {
			return h.HasLink(want), nil
		}
		links, _ := e.fileField("links").([]any)
		for _, l := range links {
			if e.reach(l) == want {
				return true, nil
			}
		}
		return false, nil
	case "hasProperty":
		if len(a) != 1 {
			return nil, runErr(at, "hasProperty() needs one name")
		}
		_, ok := e.r.Property(toString(a[0]))
		return ok, nil
	case "inFolder":
		if len(a) != 1 {
			return nil, runErr(at, "inFolder() needs one folder")
		}
		f := strings.Trim(toString(a[0]), "/")
		dir, _ := pathField(own, "folder").(string)
		return f == "" || dir == f || strings.HasPrefix(dir, f+"/"), nil
	case "asLink":
		return asLink(own, a), nil
	case "linksTo":
		if len(a) == 1 {
			return slices.Contains(e.r.LinksOf(own), e.reach(a[0])), nil
		}
	}
	return nil, runErr(at, "file has no method %s()", name)
}

func (e *env) perElement(l []any, name string, ns []Node, at Pos) (any, error) {
	if len(ns) == 0 {
		return nil, runErr(at, "%s() needs an expression", name)
	}
	var acc any
	if name == "reduce" {
		if len(ns) < 2 {
			return nil, runErr(at, "reduce() needs an expression and a start value")
		}
		v, err := e.eval(ns[1])
		if err != nil {
			return nil, err
		}
		acc = v
	}
	out := []any{}
	for i, el := range l {
		v, err := e.with(map[string]any{"value": el, "index": float64(i), "acc": acc}).eval(ns[0])
		if err != nil {
			return nil, err
		}
		switch name {
		case "filter":
			if truthy(v) {
				out = append(out, el)
			}
		case "map":
			out = append(out, v)
		case "reduce":
			acc = v
		}
	}
	if name == "reduce" {
		return acc, nil
	}
	return out, nil
}

func texts(a []any) []string {
	out := make([]string, 0, len(a))
	for _, v := range a {
		out = append(out, toString(v))
	}
	return out
}

func intArg(a []any, i int, def int) int {
	if i < len(a) {
		if f, ok := a[i].(float64); ok {
			return int(f)
		}
	}
	return def
}

// slice gives the part [start, end) of a length n, with negative places from the end, as JavaScript does.
func slice(n int, a []any) (int, int) {
	at := func(i int) int {
		if i < 0 {
			i += n
		}
		return max(0, min(i, n))
	}
	return at(intArg(a, 0, 0)), at(intArg(a, 1, n))
}

func stringMethod(s, name string, a []any, at Pos) (any, error) {
	switch name {
	case "contains", "startsWith", "endsWith":
		if len(a) != 1 {
			return nil, runErr(at, "%s() needs one text", name)
		}
		w := toString(a[0])
		switch name {
		case "contains":
			return strings.Contains(s, w), nil
		case "startsWith":
			return strings.HasPrefix(s, w), nil
		}
		return strings.HasSuffix(s, w), nil
	case "containsAll":
		for _, w := range texts(a) {
			if !strings.Contains(s, w) {
				return false, nil
			}
		}
		return true, nil
	case "containsAny":
		for _, w := range texts(a) {
			if strings.Contains(s, w) {
				return true, nil
			}
		}
		return false, nil
	case "lower":
		return strings.ToLower(s), nil
	case "title":
		words := strings.Fields(s)
		for i, w := range words {
			r, n := utf8.DecodeRuneInString(w)
			words[i] = strings.ToUpper(string(r)) + w[n:]
		}
		return strings.Join(words, " "), nil
	case "trim":
		return strings.TrimSpace(s), nil
	case "reverse":
		rs := []rune(s)
		slices.Reverse(rs)
		return string(rs), nil
	case "repeat":
		return strings.Repeat(s, max(0, intArg(a, 0, 0))), nil
	case "slice":
		rs := []rune(s)
		i, j := slice(len(rs), a)
		if j < i {
			return "", nil
		}
		return string(rs[i:j]), nil
	case "replace":
		if len(a) != 2 {
			return nil, runErr(at, "replace() needs a pattern and a replacement")
		}
		if re, ok := a[0].(*regexp.Regexp); ok {
			return re.ReplaceAllString(s, toString(a[1])), nil
		}
		return strings.ReplaceAll(s, toString(a[0]), toString(a[1])), nil
	case "split":
		if len(a) < 1 {
			return nil, runErr(at, "split() needs a separator")
		}
		var parts []string
		if re, ok := a[0].(*regexp.Regexp); ok {
			parts = re.Split(s, -1)
		} else {
			parts = strings.Split(s, toString(a[0]))
		}
		if n := intArg(a, 1, -1); n >= 0 && n < len(parts) {
			parts = parts[:n]
		}
		out := make([]any, 0, len(parts))
		for _, p := range parts {
			out = append(out, p)
		}
		return out, nil
	case "matches":
		if len(a) == 1 {
			if re, ok := a[0].(*regexp.Regexp); ok {
				return re.MatchString(s), nil
			}
		}
		return nil, runErr(at, "matches() needs a regular expression")
	}
	return nil, runErr(at, "a text has no method %s()", name)
}

func numberMethod(f float64, name string, a []any, at Pos) (any, error) {
	switch name {
	case "abs":
		return math.Abs(f), nil
	case "ceil":
		return math.Ceil(f), nil
	case "floor":
		return math.Floor(f), nil
	case "round":
		p := math.Pow(10, float64(intArg(a, 0, 0)))
		return math.Round(f*p) / p, nil
	case "toFixed":
		return strconv.FormatFloat(f, 'f', max(0, intArg(a, 0, 0)), 64), nil
	}
	return nil, runErr(at, "a number has no method %s()", name)
}

func (e *env) listMethod(l []any, name string, a []any, at Pos) (any, error) {
	has := func(w any) bool {
		return slices.ContainsFunc(l, func(v any) bool { return e.equal(v, w) })
	}
	switch name {
	case "contains":
		if len(a) != 1 {
			return nil, runErr(at, "contains() needs one value")
		}
		return has(a[0]), nil
	case "containsAll":
		for _, w := range a {
			if !has(w) {
				return false, nil
			}
		}
		return true, nil
	case "containsAny":
		return slices.ContainsFunc(a, has), nil
	case "flat":
		out := []any{}
		for _, v := range l {
			if inner, ok := v.([]any); ok {
				out = append(out, inner...)
			} else {
				out = append(out, v)
			}
		}
		return out, nil
	case "join":
		sep := ","
		if len(a) > 0 {
			sep = toString(a[0])
		}
		return strings.Join(texts(l), sep), nil
	case "reverse":
		out := slices.Clone(l)
		slices.Reverse(out)
		return out, nil
	case "slice":
		i, j := slice(len(l), a)
		if j < i {
			return []any{}, nil
		}
		return slices.Clone(l[i:j]), nil
	case "sort":
		out := slices.Clone(l)
		var bad error
		sort.SliceStable(out, func(i, j int) bool {
			c, err := compare(out[i], out[j])
			if err != nil && bad == nil {
				bad = err
			}
			return c < 0
		})
		if bad != nil {
			return nil, runErr(at, "%s", bad)
		}
		return out, nil
	case "unique":
		out := []any{}
		for _, v := range l {
			if !slices.ContainsFunc(out, func(w any) bool { return e.equal(v, w) }) {
				out = append(out, v)
			}
		}
		return out, nil
	}
	return nil, runErr(at, "a list has no method %s()", name)
}

// equal is == with no change of type. Links and files are equal when they reach the same path.
func (e *env) equal(a, b any) bool {
	switch a := a.(type) {
	case Link, fileAt, fileOf:
		switch b.(type) {
		case Link, fileAt, fileOf:
			return e.reach(a) == e.reach(b)
		}
		return false
	case []any:
		bl, ok := b.([]any)
		if !ok || len(a) != len(bl) {
			return false
		}
		for i := range a {
			if !e.equal(a[i], bl[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		bm, ok := b.(map[string]any)
		if !ok || len(a) != len(bm) {
			return false
		}
		for k, v := range a {
			if w, ok := bm[k]; !ok || !e.equal(v, w) {
				return false
			}
		}
		return true
	case *regexp.Regexp:
		br, ok := b.(*regexp.Regexp)
		return ok && a.String() == br.String()
	case nil, bool, float64, string:
		return a == b
	}
	return false
}

// compare orders two numbers or two texts.
func compare(a, b any) (int, error) {
	switch a := a.(type) {
	case float64:
		if b, ok := b.(float64); ok {
			switch {
			case a < b:
				return -1, nil
			case a > b:
				return 1, nil
			}
			return 0, nil
		}
	case string:
		if b, ok := b.(string); ok {
			return strings.Compare(a, b), nil
		}
	}
	return 0, errors.New("only two numbers or two texts compare, not " + typeOf(a) + " and " + typeOf(b))
}

// truthy is JavaScript's truth: null, false, 0, NaN and the empty text are false.
func truthy(v any) bool {
	switch v := v.(type) {
	case nil:
		return false
	case bool:
		return v
	case float64:
		return v != 0 && !math.IsNaN(v)
	case string:
		return v != ""
	}
	return true
}

// typeOf names the Bases type of a value, as isType() takes it.
func typeOf(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "list"
	case map[string]any:
		return "object"
	case Link:
		return "link"
	case fileOf, fileAt:
		return "file"
	case *regexp.Regexp:
		return "regexp"
	}
	return "object"
}

func describe(a []any) string {
	if len(a) == 0 {
		return "nothing"
	}
	return typeOf(a[0]) + " " + toString(a[0])
}

// toString is a value as a text. A list joins its elements with ", "; null is the empty text.
func toString(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		return v
	case []any:
		return strings.Join(texts(v), ", ")
	case Link:
		if v.Display != "" {
			return v.Display
		}
		return v.Path
	case fileAt:
		return v.path
	case *regexp.Regexp:
		return "/" + v.String() + "/"
	case map[string]any:
		b, _ := json.Marshal(v)
		return string(b)
	}
	return fmt.Sprint(v)
}

// changes tells whether normal changes a value.
func changes(v any) bool {
	switch v := v.(type) {
	case nil, bool, float64, string, Link, fileAt, *regexp.Regexp:
		return false
	case []any:
		return slices.ContainsFunc(v, changes)
	case map[string]any:
		for _, x := range v {
			if changes(x) {
				return true
			}
		}
		return false
	}
	return true
}

// normal gives a value of a record as a Bases value: every number a float64, a time a text, a list []any.
func normal(v any) any {
	switch v := v.(type) {
	case nil, bool, float64, string, Link, fileAt, *regexp.Regexp:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case json.Number:
		f, _ := v.Float64()
		return f
	case time.Time:
		return v.Format(time.RFC3339)
	case []string:
		out := make([]any, 0, len(v))
		for _, s := range v {
			out = append(out, s)
		}
		return out
	case []any:
		if !slices.ContainsFunc(v, changes) {
			return v
		}
		out := make([]any, 0, len(v))
		for _, x := range v {
			out = append(out, normal(x))
		}
		return out
	case map[string]any:
		if !slices.ContainsFunc(slices.Collect(maps.Values(v)), changes) {
			return v
		}
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = normal(x)
		}
		return out
	}
	return fmt.Sprint(v)
}
