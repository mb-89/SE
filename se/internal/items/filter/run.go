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
	"reflect"
	"regexp"
	"slices"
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

// LinkHolder is a record that tells at no cost whether it links to a path; file.hasLink uses it when it can.
type LinkHolder interface {
	HasLink(path string) bool
}

// Link is a link value: the path it reaches (or the target as written, for no item) and the text it shows.
type Link struct{ Path, Display string }

// fileOf is the file of the record a tree runs over; fileAt is another file, known by its path only. noteOf and
// seOf are the roots note and se.
type (
	fileOf struct{}
	fileAt struct{ path string }
	noteOf struct{}
	seOf   struct{}
)

// Run runs a checked tree over one record. An error is a run error: the record does not match.
func Run(n *Node, r Record) (bool, error) { return NewRunner(n).Match(r) }

// Runner runs one checked tree over many records, one at a time. It reuses its memory between records.
type Runner struct {
	n *Node
	e env
}

// NewRunner gives the runner of a checked tree.
func NewRunner(n *Node) *Runner {
	return &Runner{n: n, e: env{funcs: functions(), consts: map[*Node]any{}, reached: map[string]string{}}}
}

// Match runs the tree over one record. An error is a run error: the record does not match.
func (u *Runner) Match(r Record) (ok bool, err error) {
	defer func() {
		if p := recover(); p != nil {
			ok, err = false, fmt.Errorf("the filter cannot run on this item: %v", p)
		}
	}()
	u.e.r, u.e.vars, u.e.stack = r, nil, u.e.stack[:0]
	v, err := u.e.eval(u.n)
	return err == nil && truthy(v), err
}

// env is one run: the record, the variables value, index and acc of filter, map and reduce, and the stack of the
// args of the calls in progress. Kept for the records of one runner: the functions, the value of each literal, and
// the path each link text reaches (the records of one runner share one index).
type env struct {
	r       Record
	vars    map[string]any
	stack   []any
	funcs   map[key]function
	consts  map[*Node]any
	reached map[string]string
}

func runErr(at Pos, format string, a ...any) error {
	return fmt.Errorf("column %d: "+format, append([]any{at.Column}, a...)...)
}

func (e *env) eval(n *Node) (any, error) {
	switch n.Kind {
	case "string", "number", "bool", "regexp":
		if v, ok := e.consts[n]; ok {
			return v, nil
		}
		v, err := constant(n)
		if err == nil {
			e.consts[n] = v
		}
		return v, err
	case "ident":
		if v, ok := e.vars[n.Text]; ok {
			return v, nil
		}
		switch n.Text {
		case "null":
			return nil, nil
		case "file":
			return fileOf{}, nil
		case "note":
			return noteOf{}, nil
		case "se":
			return seOf{}, nil
		}
		return e.member(noteOf{}, n.Text, n.At)
	case "binary":
		return e.binary(n)
	case "call":
		return e.call(n)
	}
	kids := make([]any, 0, len(n.Kids))
	for _, k := range n.Kids {
		v, err := e.eval(k)
		if err != nil {
			return nil, err
		}
		kids = append(kids, v)
	}
	switch n.Kind {
	case "member":
		return e.member(kids[0], n.Text, n.At)
	case "index":
		return e.index(kids[0], kids[1], n.At)
	case "unary":
		if n.Text == "!" {
			return !truthy(kids[0]), nil
		}
		if f, ok := kids[0].(float64); ok {
			return -f, nil
		}
		return nil, runErr(n.At, "- needs a number, not %s", typeOf(kids[0]))
	}
	return kids, nil // a list
}

// constant gives the value of a literal.
func constant(n *Node) (any, error) {
	switch n.Kind {
	case "number":
		f, err := strconv.ParseFloat(n.Text, 64)
		if err != nil {
			return nil, runErr(n.At, "%s is no number", n.Text)
		}
		return f, nil
	case "bool":
		return n.Text == "true", nil
	case "regexp":
		re, err := Compile(n.Text, n.Flags)
		if err != nil {
			return nil, runErr(n.At, "%v", err)
		}
		return re, nil
	}
	return n.Text, nil
}

func (e *env) binary(n *Node) (any, error) {
	l, err := e.eval(n.Kids[0])
	if err != nil || n.Text == "&&" && !truthy(l) || n.Text == "||" && truthy(l) {
		return l, err
	}
	r, err := e.eval(n.Kids[1])
	if err != nil || n.Text == "&&" || n.Text == "||" {
		return r, err
	}
	a, aok := l.(float64)
	b, bok := r.(float64)
	_, ls := l.(string)
	_, rs := r.(string)
	switch n.Text {
	case "==":
		return e.equal(l, r), nil
	case "!=":
		return !e.equal(l, r), nil
	case "<", ">", "<=", ">=":
		c, err := compare(l, r)
		if err != nil {
			return nil, runErr(n.At, "%s", err)
		}
		op := n.Text
		return op == "<" && c < 0 || op == ">" && c > 0 || op == "<=" && c <= 0 || op == ">=" && c >= 0, nil
	case "+":
		if !(aok && bok) && (ls || rs) {
			return toString(l) + toString(r), nil
		}
	}
	if !aok || !bok {
		return nil, runErr(n.At, "%s needs numbers, not %s and %s", n.Text, typeOf(l), typeOf(r))
	}
	switch n.Text {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		return a / b, nil
	}
	return math.Mod(a, b), nil
}

// member reads the field name of x.
func (e *env) member(x any, name string, at Pos) (any, error) {
	var v any
	switch x := x.(type) {
	case nil:
		return nil, runErr(at, "%s of a value that is not there", name)
	case noteOf:
		v, _ = e.r.Property(name)
	case seOf:
		v, _ = e.r.SE(name)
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
	return normal(v), nil
}

// index reads x[k]: an element of a list or a text, or a field.
func (e *env) index(x, k any, at Pos) (any, error) {
	i, number := k.(float64)
	whole := number && i >= 0 && i == math.Trunc(i)
	switch x := x.(type) {
	case []any:
		if whole && int(i) < len(x) {
			return x[int(i)], nil
		} else if number {
			return nil, nil
		}
	case string:
		if rs := []rune(x); whole && int(i) < len(rs) {
			return string(rs[int(i)]), nil
		} else if number {
			return nil, nil
		}
	}
	if s, ok := k.(string); ok {
		return e.member(x, s, at)
	}
	return nil, runErr(at, "%s cannot be read with the key %s", typeOf(x), toString(k))
}

// fileField is a field of the record's file.
func (e *env) fileField(name string) any {
	if v, ok := e.r.File(name); ok {
		return normal(v)
	}
	return pathField(e.pathOf(fileOf{}), name)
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
		return strings.TrimPrefix(path.Dir(p), ".")
	case "ext":
		return strings.TrimPrefix(path.Ext(p), ".")
	}
	return nil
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
	e.reached[p] = r
	return r
}

// call runs a global function or a method from the table of functions. if() and the methods of a list that run an
// expression per element take their args unrun. The other args are on the stack while the call runs.
func (e *env) call(n *Node) (any, error) {
	fun, ns := n.Kids[0], n.Kids[1:]
	var x any
	recv := ""
	if fun.Kind == "member" {
		v, err := e.eval(fun.Kids[0])
		if err != nil {
			return nil, err
		}
		x, recv = v, receiver(v)
	}
	switch {
	case recv == "" && fun.Text == "if":
		return e.ifCall(ns, fun.At)
	case recv == "list" && listed("filter map reduce", fun.Text):
		return e.perElement(x.([]any), fun.Text, ns, fun.At)
	}
	f, ok := e.funcs[key{recv, fun.Text}]
	if !ok && recv != "" {
		f, ok = e.funcs[key{"any", fun.Text}]
	}
	if !ok {
		return nil, runErr(fun.At, "SE runs no %s() of %s", fun.Text, typeOf(x))
	}
	start := len(e.stack)
	defer func() { e.stack = e.stack[:start] }()
	for _, arg := range ns {
		v, err := e.eval(arg)
		if err != nil {
			return nil, err
		}
		e.stack = append(e.stack, v)
	}
	a := e.stack[start:len(e.stack):len(e.stack)]
	if len(a) < f.least || f.most >= 0 && len(a) > f.most {
		return nil, runErr(fun.At, "%s() takes %d to %d args, not %d", fun.Text, f.least, f.most, len(a))
	}
	v, err := f.run(e, x, a)
	if err != nil {
		return nil, runErr(fun.At, "%s(): %v", fun.Text, err)
	}
	return v, nil
}

func (e *env) ifCall(ns []*Node, at Pos) (any, error) {
	if len(ns) < 2 {
		return nil, runErr(at, "if() needs a condition and a value")
	}
	c, err := e.eval(ns[0])
	switch {
	case err != nil:
		return nil, err
	case truthy(c):
		return e.eval(ns[1])
	case len(ns) > 2:
		return e.eval(ns[2])
	}
	return nil, nil
}

// perElement runs filter, map or reduce: the expression runs once per element, with value, index and acc.
func (e *env) perElement(l []any, name string, ns []*Node, at Pos) (any, error) {
	if len(ns) == 0 || name == "reduce" && len(ns) < 2 {
		return nil, runErr(at, "%s() needs an expression, and reduce() a start value", name)
	}
	var acc any
	if name == "reduce" {
		v, err := e.eval(ns[1])
		if err != nil {
			return nil, err
		}
		acc = v
	}
	out := []any{}
	for i, el := range l {
		inner := *e
		inner.vars = maps.Clone(e.vars)
		if inner.vars == nil {
			inner.vars = map[string]any{}
		}
		inner.vars["value"], inner.vars["index"], inner.vars["acc"] = el, float64(i), acc
		v, err := inner.eval(ns[0])
		e.stack = inner.stack[:len(e.stack)] // the same stack, which may have grown
		switch {
		case err != nil:
			return nil, err
		case name == "filter" && truthy(v):
			out = append(out, el)
		case name == "map":
			out = append(out, v)
		case name == "reduce":
			acc = v
		}
	}
	if name == "reduce" {
		return acc, nil
	}
	return out, nil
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
		return ok && slices.EqualFunc(a, bl, e.equal)
	case map[string]any:
		bm, ok := b.(map[string]any)
		return ok && maps.EqualFunc(a, bm, e.equal)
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
	x, xok := a.(float64)
	y, yok := b.(float64)
	s, sok := a.(string)
	t, tok := b.(string)
	switch {
	case sok && tok:
		return strings.Compare(s, t), nil
	case !xok || !yok:
		return 0, errors.New("only two numbers or two texts compare, not " + typeOf(a) + " and " + typeOf(b))
	case x < y:
		return -1, nil
	case x > y:
		return 1, nil
	}
	return 0, nil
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
	case Link:
		return "link"
	case fileOf, fileAt:
		return "file"
	case *regexp.Regexp:
		return "regexp"
	}
	return "object"
}

// receiver names the type whose methods a value has: its Bases type, but another file than the record's has
// fewer methods.
func receiver(v any) string {
	if _, ok := v.(fileAt); ok {
		return "another file"
	}
	return typeOf(v)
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

func texts(a []any) []string {
	out := make([]string, 0, len(a))
	for _, v := range a {
		out = append(out, toString(v))
	}
	return out
}

// normal gives a value of a record as a Bases value: every number a float64, a time a text, a list []any. A value
// that is a Bases value already, the common case, is not copied.
func normal(v any) any {
	switch v := v.(type) {
	case nil, bool, float64, string, Link, fileAt, *regexp.Regexp:
		return v
	case int, int64, uint64, float32:
		return reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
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
		if !changes(v) {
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
