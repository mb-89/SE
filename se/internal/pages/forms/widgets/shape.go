package widgets

// The shape of a document: which field it has at each place, with which kind and options. A value narrows its own field
// to itself, so the shape of a field is read from the template unified with the document without that field (W3).

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/errors"
	cuejson "cuelang.org/go/encoding/json"
)

// gone is the kind of a value at a place that the template does not have.
const gone Kind = "gone"

// node is a field with its value in the document.
type node struct {
	Field
	kind  Kind    // the kind it is drawn with: Kind, or gone
	value any     // what the document holds there
	has   bool    // whether it holds something there
	waits bool    // its place comes from an unfinished part of the document
	unfit bool    // the value is of another type than the widget: an object where a text belongs
	sub   []*node // of a group: its fields; of a list and of items: one node per entry
	shape []*node // the fields, as Field.Fields says: also those of an entry that is not there yet
	bare  bool    // of a list that the template requires: it may be empty
	one   string  // of items: what one item is called
	form  bool    // of a text: it has a form of its own, such as an ID
}

// reader reads the shape of one document.
type reader struct {
	schema cue.Value
	inst   map[string]any // the document
	clean  any            // the document without its wrong values
	whole  cue.Value      // the template unified with clean
	loose  []any          // documents that a shape was read from when clean did not give one
}

func (r *reader) unify(v any) cue.Value {
	b, _ := json.Marshal(v)          // it came from JSON
	x, err := cuejson.Extract("", b) // not CompileBytes: a context keeps every source compiled in it
	if err != nil {
		return r.schema.Context().CompileString("_|_")
	}
	return r.schema.Unify(r.schema.Context().BuildExpr(x))
}

// rounds bounds the search for wrong values: each round can show some that the last one hid.
const rounds = 8

// sound gives the document without the values at the problems and those that the template refuses: a wrong value takes
// away the fields that depend on it.
func (r *reader) sound(doc any, problems []Problem) any {
	for _, p := range problems {
		if at, ok := place(doc, p.Pointer); ok && len(at) > 0 {
			doc = without(doc, at)
		}
	}
	for range rounds {
		found := false
		for _, e := range errors.Errors(r.unify(doc).Validate(cue.All())) {
			if at := pathIn(doc, e.Path()); len(at) > 0 {
				if _, ok := get(doc, at); ok {
					doc, found = without(doc, at), true
				}
			}
		}
		if !found {
			break
		}
	}
	return doc
}

// root gives the nodes of the whole document.
func (r *reader) root() []*node {
	return r.fields(nil, r.schema, false)
}

// fields gives the nodes of the struct at the path p: first the fields of bare, the struct without its value, in the
// template's order, then those that its value brings, then the values at places that the template does not have. In a
// struct that was read loosely such a value may have its place again later: it is kept, with no Remove.
func (r *reader) fields(p []any, bare cue.Value, loosely bool) []*node {
	full := bare
	if !loosely {
		full = at(r.whole, p)
	}
	names := fieldNames(bare)
	declared := len(names)
	for _, n := range fieldNames(full) {
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	held, _ := get(r.inst, p)
	values, _ := held.(map[string]any)
	decl := fieldNames(at(r.schema, anyIndex(p)))
	var out []*node
	for i, name := range names {
		v, mark := lookup(at(r.without(append(slices.Clone(p), name)), p), name)
		if !v.Exists() && i < declared {
			v, mark = lookup(bare, name)
		}
		if !v.Exists() {
			continue // only the document has it: an open struct, or a place that is gone
		}
		n := r.node(append(slices.Clone(p), name), name, v)
		n.Required = mark == cue.RequiredConstraint || mark == 0 && v.Validate(cue.Concrete(true)) != nil
		if n.Required && (n.Kind == List || n.Kind == Items) {
			n.bare = v.Unify(v.Context().CompileString("[]")).Validate() == nil
		}
		if mark == 0 && n.Default == nil && len(n.Options) == 1 {
			n.Default = n.Options[0] // the template sets it
		}
		n.Label = label(name)
		if !slices.Contains(decl, name) && mentions(r.clean, name) {
			n.Label = name // a key that the document gives, not a name of the template
		}
		out = append(out, n)
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if slices.ContainsFunc(out, func(n *node) bool { return n.Name == name }) {
			continue
		}
		n := &node{Field: Field{Name: name, Pointer: pointer(append(slices.Clone(p), name)), Kind: Nothing, Label: name},
			kind: gone, value: values[name], has: true}
		if loosely || open(full) {
			n.kind, n.waits = Nothing, loosely
		}
		out = append(out, n)
	}
	return out
}

// node gives the node of the field at the path p, whose shape without its value is v.
func (r *reader) node(p []any, name string, v cue.Value) *node {
	n := &node{Field: Field{Name: name, Pointer: pointer(p), Help: help(v)}}
	n.value, n.has = get(r.inst, p)
	loosely := false
	if v.IncompleteKind() == cue.BottomKind {
		if l := r.loosely(p); l.Exists() && l.IncompleteKind() != cue.BottomKind {
			v, loosely = l, true
		}
	}
	n.Kind, n.Options = kindOf(v)
	n.kind = n.Kind
	n.Hint, n.form = hint(v, n.Kind)
	if d, ok := v.Default(); ok && n.Kind != Group && n.Kind != List && n.Kind != Items {
		if x, ok := plain(d); ok {
			n.Default = x
		}
	}
	switch n.Kind {
	case Group:
		_, isMap := n.value.(map[string]any)
		n.unfit = n.has && !isMap
		n.sub = r.fields(p, v, loosely)
		n.shape = n.sub
	case List:
		list, isList := n.value.([]any)
		n.unfit = n.has && !isList
		entry := func(i any) *node {
			e := r.node(append(slices.Clone(p), i), "", v.LookupPath(cue.MakePath(cue.AnyIndex)))
			if e.Help = ""; e.Kind == Nothing { // its options come from an empty part of the document
				e.Kind, e.kind = Choice, Choice
			}
			return e
		}
		for i := range list {
			n.sub = append(n.sub, entry(i))
		}
		n.shape = []*node{entry("-")}
	case Items:
		list, isList := n.value.([]any)
		n.unfit, n.one = n.has && !isList, singular(name)
		for i := range list {
			ip := append(slices.Clone(p), i)
			it := &node{Field: Field{Pointer: pointer(ip), Kind: Group}, kind: Group, value: list[i], has: true}
			if _, isMap := list[i].(map[string]any); !isMap {
				it.unfit = true
			} else {
				bare := at(r.without(ip), ip)
				it.sub = r.fields(ip, bare, false)
			}
			it.Label = itemLabel(it.sub, n.one, i)
			n.sub = append(n.sub, it)
		}
		n.shape = r.next(p, v)
	case Text, Whole, Number, YesNo, Choice:
		switch n.value.(type) {
		case map[string]any, []any, nil:
			n.unfit = n.has
		}
	}
	return n
}

// next gives the fields of the item that the list at the path p does not have yet, with the pointer index "-". The list
// gets one more, empty item, so that the item's fields can come from the rest of the document.
func (r *reader) next(p []any, list cue.Value) []*node {
	held, _ := get(r.clean, p)
	have, _ := held.([]any)
	saved := *r
	defer func() { *r = saved }()
	add := func(doc any) any { return with(doc, p, append(slices.Clone(have), map[string]any{})) }
	r.clean, r.inst = add(r.clean), map[string]any{}
	for i, l := range r.loose {
		r.loose = slices.Clone(r.loose)
		r.loose[i] = add(l)
	}
	r.whole = r.unify(r.clean)
	ip := append(slices.Clone(p), len(have))
	bare := at(r.whole, ip)
	if !bare.Exists() {
		bare = list.LookupPath(cue.MakePath(cue.AnyIndex))
	}
	ns := r.fields(ip, bare, false)
	from, to := pointer(ip), pointer(append(slices.Clone(p), "-"))
	var rename func(ns []*node)
	rename = func(ns []*node) {
		for _, n := range ns {
			n.Pointer = to + strings.TrimPrefix(n.Pointer, from)
			rename(n.sub)
			rename(n.shape)
		}
	}
	rename(ns)
	return ns
}

// without gives the template unified with the sound document without the value at the path p.
func (r *reader) without(p []any) cue.Value {
	if _, ok := get(r.clean, p); !ok {
		return r.whole
	}
	return r.unify(without(r.clean, p))
}

// loosely gives the shape at the path p from a document that lacks the unfinished items of other lists: one criterion
// without its key hides the marks of all. It gives no value when no such item is to blame.
func (r *reader) loosely(p []any) cue.Value {
	shape := func(doc any) cue.Value { return at(r.unify(without(doc, p)), p) }
	for _, l := range r.loose {
		if v := shape(l); v.IncompleteKind() != cue.BottomKind {
			return v
		}
	}
	lists, items := map[string][]any{}, map[string][]int{}
	var find func(v any, q []any)
	find = func(v any, q []any) {
		switch x := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				find(x[k], append(slices.Clone(q), k))
			}
		case []any:
			if under(p, q) {
				return
			}
			for i := range x {
				if at(r.whole, append(slices.Clone(q), i)).Validate(cue.Concrete(true)) != nil {
					lists[pointer(q)], items[pointer(q)] = q, append(items[pointer(q)], i)
				}
			}
		}
	}
	find(r.clean, nil)
	drop := func(but string, keep int) any {
		doc := r.clean
		for _, k := range slices.Sorted(maps.Keys(lists)) {
			held, _ := get(doc, lists[k])
			var rest []any
			for i, x := range held.([]any) {
				if !slices.Contains(items[k], i) || k == but && i == keep {
					rest = append(rest, x)
				}
			}
			if rest == nil {
				rest = []any{}
			}
			doc = with(doc, lists[k], rest)
		}
		return doc
	}
	if len(lists) == 0 || shape(drop("", -1)).IncompleteKind() == cue.BottomKind {
		return cue.Value{}
	}
	for _, k := range slices.Sorted(maps.Keys(lists)) { // an item that is not to blame comes back
		for _, i := range slices.Clone(items[k]) {
			if shape(drop(k, i)).IncompleteKind() != cue.BottomKind {
				items[k] = slices.DeleteFunc(items[k], func(j int) bool { return j == i })
			}
		}
	}
	doc := drop("", -1)
	r.loose = append(r.loose, doc)
	return shape(doc)
}

// mentions says whether the text s is a value in v.
func mentions(v any, s string) bool {
	has := func(e any) bool { return mentions(e, s) }
	switch x := v.(type) {
	case map[string]any:
		return slices.ContainsFunc(slices.Collect(maps.Values(x)), has)
	case []any:
		return slices.ContainsFunc(x, has)
	}
	return v == s
}

// under says whether the path p goes through q.
func under(p, q []any) bool { return len(p) >= len(q) && slices.Equal(p[:len(q)], q) }

// kindOf gives the widget of the shape v, and the options of a choice.
func kindOf(v cue.Value) (Kind, []any) {
	if v.IncompleteKind() == cue.BottomKind { // it comes from a part of the document that is empty
		switch f, _ := v.Source().(ast.Node); x := valueOf(f).(type) {
		case *ast.StructLit:
			return Group, nil
		case *ast.CallExpr:
			switch id, _ := x.Fun.(*ast.Ident); {
			case id == nil:
			case id.Name == "close":
				return Group, nil
			case id.Name == "or":
				return Choice, nil
			}
		}
		return Nothing, nil
	}
	if v.IncompleteKind() == cue.BoolKind {
		if x, ok := plain(v.Eval()); ok {
			return Choice, []any{x}
		}
		return YesNo, []any{true, false}
	}
	if o, ok := options(v.Eval()); ok {
		return Choice, o
	}
	switch v.IncompleteKind() {
	case cue.StringKind:
		return Text, nil
	case cue.IntKind:
		return Whole, nil
	case cue.NumberKind, cue.FloatKind:
		return Number, nil
	case cue.StructKind:
		if open(v) {
			return Nothing, nil
		}
		return Group, nil
	case cue.ListKind:
		e := v.LookupPath(cue.MakePath(cue.AnyIndex))
		switch k, _ := kindOf(e); k {
		case Group:
			return Items, nil
		case List, Items, Nothing:
			if f, _ := v.Source().(ast.Node); f != nil && picks(valueOf(f)) {
				return List, nil
			}
			return Nothing, nil
		}
		return List, nil
	}
	return Nothing, nil
}

// open says whether the struct v takes a field that its template does not name. Value.Allows says yes for a closed struct
// with a pattern beside it, such as the marks of the datum, so a field with a name that nobody writes is tried.
func open(v cue.Value) bool {
	const name = "\x00"
	odd := v.Context().CompileString("{\"\\u0000\": _}")
	return v.Unify(odd).Validate() == nil && v.Allows(cue.Str(name))
}

// picks says whether the list that n writes takes its entries from other fields: [...or(x)].
func picks(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.BinaryExpr:
		return picks(x.X) || picks(x.Y)
	case *ast.ListLit:
		return slices.ContainsFunc(x.Elts, func(e ast.Expr) bool {
			l, ok := e.(*ast.Ellipsis)
			if !ok {
				return false
			}
			c, ok := l.Type.(*ast.CallExpr)
			if !ok {
				return false
			}
			f, ok := c.Fun.(*ast.Ident)
			return ok && f.Name == "or"
		})
	}
	return false
}

// valueOf gives the expression of a field, or n itself.
func valueOf(n ast.Node) ast.Node {
	if f, ok := n.(*ast.Field); ok {
		return f.Value
	}
	return n
}

// options gives the values of a disjunction of plain values, or of one plain value.
func options(v cue.Value) ([]any, bool) {
	if op, args := v.Expr(); op == cue.OrOp {
		var out []any
		for _, a := range args {
			o, ok := options(a.Eval())
			if !ok {
				return nil, false
			}
			for _, x := range o {
				if !slices.Contains(out, x) {
					out = append(out, x)
				}
			}
		}
		return out, true
	}
	x, ok := plain(v)
	return []any{x}, ok
}

// plain gives the concrete text, number or bool of v as JSON holds it.
func plain(v cue.Value) (any, bool) {
	if v.Kind()&(cue.StringKind|cue.NumberKind|cue.BoolKind) == 0 {
		return nil, false
	}
	b, err := v.MarshalJSON()
	var x any
	return x, err == nil && json.Unmarshal(b, &x) == nil && x != nil
}

// refs finds a note to the makers of a template that stands in brackets: the numbers of decisions, requirements and
// chapters, such as (DEC-U50, F44.d). A person who fills a form has no use for it.
var refs = regexp.MustCompile(`\s*\((?:chapter )?` + ref + `(?:[,;] ` + ref + `)*\)`)

const ref = `(?:DEC-\w+|SE?#\d+|[A-Z]+\d+(?:\.\w+)?|\d+\.\d+)`

// Plain gives the text s of a template without its notes to the makers.
func Plain(s string) string { return refs.ReplaceAllString(s, "") }

// help gives the comment of the field v as one line: that of the template itself, before one of a template that it
// builds on.
func help(v cue.Value) string {
	for _, d := range v.Doc() {
		if s := Plain(strings.Join(strings.Fields(d.Text()), " ")); s != "" {
			return s
		}
	}
	return ""
}

// hint gives the bounds of a number in words; of a text with a pattern, the comment of the definition that it refers
// to (W11). form says that a text has such a pattern; a person never reads the pattern itself.
func hint(v cue.Value, k Kind) (words string, form bool) {
	switch k {
	case Text:
		conjuncts(v.Eval(), func(op cue.Op, x cue.Value) {
			s, err := x.String()
			form = form || err == nil && op == cue.RegexMatchOp && s != `\S` // any text but blanks
		})
		if !form {
			return "", false
		}
		_, parts := v.Expr()
		for _, x := range append([]cue.Value{v}, parts...) {
			if root, p := x.ReferencePath(); len(p.Selectors()) > 0 {
				if h := help(root.LookupPath(p)); h != "" {
					return h, true
				}
			}
		}
		return "", true
	case Whole, Number:
		return bounds(v, k), false
	}
	return "", false
}

// bounds gives the bounds of the number v in words: "a whole number from 1 to 5".
func bounds(v cue.Value, k Kind) string {
	what := "a number"
	if k == Whole {
		what = "a whole number"
	}
	var low, high string
	conjuncts(v.Eval(), func(op cue.Op, x cue.Value) {
		s := strings.TrimSpace(strings.Join(strings.Fields(textOf(x)), " "))
		if n, err := x.Int64(); err == nil && k == Whole { // more than 0 is at least 1
			switch op {
			case cue.GreaterThanOp:
				op, s = cue.GreaterThanEqualOp, strconv.FormatInt(n+1, 10)
			case cue.LessThanOp:
				op, s = cue.LessThanEqualOp, strconv.FormatInt(n-1, 10)
			}
		}
		switch op {
		case cue.GreaterThanEqualOp:
			low = "at least " + s
		case cue.GreaterThanOp:
			low = "more than " + s
		case cue.LessThanEqualOp:
			high = "at most " + s
		case cue.LessThanOp:
			high = "less than " + s
		}
	})
	a, from := strings.CutPrefix(low, "at least ")
	b, to := strings.CutPrefix(high, "at most ")
	switch {
	case from && to:
		return what + " from " + a + " to " + b
	case low != "" && high != "":
		return what + ", " + low + " and " + high
	case low+high != "":
		return what + ", " + low + high
	}
	return what
}

// textOf gives the plain value x as text.
func textOf(x cue.Value) string {
	p, _ := plain(x)
	return shown(p)
}

// conjuncts calls f with each operator of one argument that v is made of: a bound or a pattern.
func conjuncts(v cue.Value, f func(op cue.Op, x cue.Value)) {
	op, args := v.Expr()
	switch {
	case op == cue.AndOp:
		for _, a := range args {
			conjuncts(a, f)
		}
	case op != cue.NoOp && len(args) == 1:
		f(op, args[0])
	}
}

// lookup gives the field name of the struct v and its mark: 0, or that it is required or optional.
func lookup(v cue.Value, name string) (cue.Value, cue.SelectorType) {
	s := cue.Str(name)
	if f := v.LookupPath(cue.MakePath(s)); f.Exists() {
		return f, 0
	}
	if it, err := v.Fields(cue.Optional(true)); err == nil { // a path with a ! also finds a field with a ?
		for it.Next() {
			if it.Selector().LabelType() == cue.StringLabel && it.Selector().Unquoted() == name {
				return it.Value(), it.FieldType().ConstraintType()
			}
		}
	}
	return v.LookupPath(cue.MakePath(s)), 0
}

// at gives what v has or allows at the path p.
func at(v cue.Value, p []any) cue.Value {
	for _, s := range p {
		switch x := s.(type) {
		case string:
			v, _ = lookup(v, x)
		case int:
			if x < 0 {
				v = v.LookupPath(cue.MakePath(cue.AnyIndex))
			} else {
				v = v.LookupPath(cue.MakePath(cue.Index(x)))
			}
		}
	}
	return v
}

// anyIndex gives p with each list index as any index.
func anyIndex(p []any) []any {
	out := slices.Clone(p)
	for i, s := range out {
		if _, ok := s.(int); ok {
			out[i] = -1
		}
	}
	return out
}

// fieldNames gives the names of the fields that v has or allows.
func fieldNames(v cue.Value) []string {
	var out []string
	if it, err := v.Fields(cue.Optional(true)); v.Exists() && err == nil {
		for it.Next() {
			if it.Selector().LabelType() == cue.StringLabel {
				out = append(out, it.Selector().Unquoted())
			}
		}
	}
	return out
}
