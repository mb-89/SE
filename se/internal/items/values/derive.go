package values

// This file is the derivations of IT2.3 (C11.b, C11.c, C11.d). A named value may be written as a calculation over
// other named values: {derive: "[[#max-load]] * [[#safety-factor]]"}. CUE computes it, in exact decimals. SE
// allows only calculation, checks the units, and keeps a computed result only with the inputs it came from.

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// Derived is the kind of a value written as a derivation.
const Derived = "derived"

// prefix starts the CUE name SE gives to each input link. A calculation that holds it as written is refused, so
// a name the person writes never reaches an input.
const prefix = "x__"

// call and constant tell the calls a calculation may make and the constants it may name (D3).
func call(n string) bool     { return n == "math.Sqrt" || n == "math.Pow" || n == "math.Abs" }
func constant(n string) bool { return n == "math.Pi" }

// FlowError refuses a derivation that does more than calculate (C11.c): it names the construct.
type FlowError struct{ Construct string }

func (e *FlowError) Error() string {
	return "the calculation has " + e.Construct + "; a derivation only calculates with numbers, value links, " +
		"+ - * /, brackets, math.Sqrt, math.Pow, math.Abs and math.Pi"
}

// Derivation is a compiled calculation: its input links and the CUE expression over their names.
type Derivation struct {
	c      *Checker
	text   string
	inputs []string          // the input links as written (trimmed), each once, in order
	names  map[string]string // CUE name to input link
	expr   ast.Expr
}

// Compile reads a calculation. It replaces each value link with a CUE name, lets CUE's parser read the result, and
// allows only calculation (D3). A construct beyond calculation gives a *FlowError; a calculation that does not
// parse gives a plain error.
func (c *Checker) Compile(calc string) (*Derivation, error) {
	d := &Derivation{c: c, text: calc, names: map[string]string{}}
	if err := refuseOwn(calc); err != nil {
		return nil, err
	}
	byLink := map[string]string{}
	var b strings.Builder
	rest := calc
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			break
		}
		shut := strings.Index(rest[open+2:], "]]")
		if shut < 0 {
			break
		}
		b.WriteString(rest[:open])
		link := strings.TrimSpace(rest[open+2 : open+2+shut])
		name, ok := byLink[link]
		if !ok {
			name = prefix + strconv.Itoa(len(d.inputs))
			byLink[link] = name
			d.names[name] = link
			d.inputs = append(d.inputs, link)
		}
		b.WriteString(" " + name + " ")
		rest = rest[open+2+shut+2:]
	}
	b.WriteString(rest)
	expr, err := parser.ParseExpr("calculation", b.String())
	if err != nil {
		return nil, fmt.Errorf("the calculation does not parse: %v", err)
	}
	if err := d.allow(expr); err != nil {
		return nil, err
	}
	d.expr = expr
	return d, nil
}

// refuseOwn refuses a name with SE's prefix that the person wrote outside a link.
func refuseOwn(calc string) error {
	outside := calc
	for {
		open := strings.Index(outside, "[[")
		shut := strings.Index(outside, "]]")
		if open < 0 || shut < open {
			break
		}
		outside = outside[:open] + " " + outside[shut+2:]
	}
	if i := strings.Index(outside, prefix); i >= 0 {
		end := i
		for end < len(outside) && (outside[end] == '_' || unicode.IsLetter(rune(outside[end])) ||
			unicode.IsDigit(rune(outside[end]))) {
			end++
		}
		return &FlowError{Construct: "a reference to " + outside[i:end]}
	}
	return nil
}

// Inputs gives the input links as written, each once, in order.
func (d *Derivation) Inputs() []string { return slices.Clone(d.inputs) }

// allow walks the syntax tree and refuses every construct beyond calculation (C11.c).
func (d *Derivation) allow(e ast.Expr) error {
	refuse := func(what string) error { return &FlowError{Construct: what} }
	switch x := e.(type) {
	case *ast.BasicLit:
		switch x.Kind {
		case token.INT, token.FLOAT:
			return nil
		case token.STRING:
			return refuse("a text")
		}
		return refuse("the literal " + x.Value)
	case *ast.Ident:
		if _, ok := d.names[x.Name]; ok {
			return nil
		}
		return refuse("a reference to " + x.Name)
	case *ast.ParenExpr:
		return d.allow(x.X)
	case *ast.UnaryExpr:
		switch x.Op {
		case token.SUB, token.ADD:
			return d.allow(x.X)
		case token.NOT:
			return refuse("a negation (!)")
		}
		return refuse("a comparison (" + x.Op.String() + ")")
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			if err := d.allow(x.X); err != nil {
				return err
			}
			return d.allow(x.Y)
		case token.LAND, token.LOR:
			return refuse("a condition (" + x.Op.String() + ")")
		case token.OR:
			return refuse("a choice (|)")
		case token.AND:
			return refuse("a unification (&)")
		}
		return refuse("a comparison (" + x.Op.String() + ")")
	case *ast.SelectorExpr:
		if n := selector(x); constant(n) {
			return nil
		}
		if err := d.allow(x.X); err != nil {
			if _, isIdent := x.X.(*ast.Ident); !isIdent {
				return err
			}
		}
		return refuse("a reference to " + selector(x))
	case *ast.CallExpr:
		n := ""
		switch f := x.Fun.(type) {
		case *ast.Ident:
			n = f.Name
		case *ast.SelectorExpr:
			n = selector(f)
		}
		if !call(n) {
			if n == "" {
				return refuse("a call")
			}
			return refuse("the function " + n)
		}
		for _, a := range x.Args {
			if err := d.allow(a); err != nil {
				return err
			}
		}
		return nil
	case *ast.StructLit:
		return clauses(x.Elts, "a struct")
	case *ast.ListLit:
		decls := make([]ast.Decl, 0, len(x.Elts))
		for _, el := range x.Elts {
			decls = append(decls, el)
		}
		return clauses(decls, "a list")
	case *ast.IndexExpr:
		if err := d.allow(x.X); err != nil {
			return err
		}
		return refuse("an index")
	case *ast.Interpolation:
		return refuse("a text")
	case *ast.BottomLit:
		return refuse("an error (_|_)")
	}
	return refuse(fmt.Sprintf("the construct %T", e))
}

// clauses refuses a struct or a list, and names a condition or a loop in it first.
func clauses(elts []ast.Decl, what string) error {
	for _, el := range elts {
		var cs []ast.Clause
		if c, ok := el.(*ast.Comprehension); ok {
			cs = c.Clauses
		}
		for _, c := range cs {
			switch c.(type) {
			case *ast.IfClause:
				return &FlowError{Construct: "a condition (if)"}
			case *ast.ForClause:
				return &FlowError{Construct: "a loop (for)"}
			}
		}
	}
	return &FlowError{Construct: what}
}

// selector gives a.b for a selector on a name, "" otherwise.
func selector(x *ast.SelectorExpr) string {
	id, ok := x.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name + "." + labelName(x.Sel)
}

func labelName(l ast.Label) string {
	if id, ok := l.(*ast.Ident); ok {
		return id.Name
	}
	n, _, _ := ast.LabelName(l)
	return n
}

// Eval computes the derivation over the value of each input link. The units must fit (D4); a declared unit
// must equal the computed one. The result is a guess when an input is a guess (D7). CUE computes the number.
func (d *Derivation) Eval(in map[string]Value, unit string) (Value, error) {
	units := map[string]Unit{}
	guess := false
	var src strings.Builder
	for _, name := range slices.Sorted(maps.Keys(d.names)) {
		link := d.names[name]
		v, ok := in[link]
		if !ok {
			return Value{}, fmt.Errorf("the input [[%s]] has no value", link)
		}
		f, ok := v.Value.(float64)
		if v.Kind != Number || !ok {
			return Value{}, fmt.Errorf("the input [[%s]] is a %s, not a number", link, v.Kind)
		}
		u, err := ParseUnit(v.Unit)
		if err != nil {
			return Value{}, fmt.Errorf("the input [[%s]]: %v", link, err)
		}
		units[name] = u
		guess = guess || v.Guess
		fmt.Fprintf(&src, "%s: %s\n", name, strconv.FormatFloat(f, 'g', -1, 64))
	}
	got, err := d.unitOf(d.expr, units)
	if err != nil {
		return Value{}, err
	}
	shown := got.String()
	if strings.TrimSpace(unit) != "" {
		want, err := ParseUnit(unit)
		if err != nil {
			return Value{}, fmt.Errorf("the declared unit: %v", err)
		}
		if !want.Equal(got) {
			return Value{}, fmt.Errorf("the calculation gives %s, not the declared unit %s", unitText(got),
				strings.TrimSpace(unit))
		}
		shown = strings.TrimSpace(unit)
	}
	b, err := format.Node(d.expr)
	if err != nil {
		return Value{}, fmt.Errorf("the calculation cannot be written as CUE: %v", err)
	}
	head := ""
	if strings.Contains(string(b), "math.") {
		head = "import \"math\"\n"
	}
	fmt.Fprintf(&src, "out: %s\n", b)
	r, err := d.c.compute(head + src.String())
	if err != nil {
		return Value{}, err
	}
	return Value{Kind: Number, Value: r, Unit: shown, Guess: guess, Derive: d.text}, nil
}

// compute lets CUE evaluate the field out of src and gives it as a float64.
func (c *Checker) compute(src string) (float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	root := c.ctx.CompileString(src, cue.Filename("derivation.cue"))
	if err := root.Err(); err != nil {
		return 0, errors.New("CUE cannot read it: " + err.Error())
	}
	v := root.LookupPath(cue.ParsePath("out"))
	if err := v.Err(); err != nil {
		msg := err.Error()
		if _, rest, ok := strings.Cut(msg, "out: "); ok {
			msg = rest
		}
		return 0, errors.New("CUE cannot compute it: " + msg)
	}
	f, err := v.Float64()
	if err != nil {
		return 0, errors.New("the calculation gives no number: " + err.Error())
	}
	return f, nil
}

func unitText(u Unit) string {
	if s := u.String(); s != "" {
		return s
	}
	return "a plain number"
}

// unitOf gives the unit of e (D4).
func (d *Derivation) unitOf(e ast.Expr, units map[string]Unit) (Unit, error) {
	switch x := e.(type) {
	case *ast.BasicLit:
		return Unit{}, nil
	case *ast.Ident:
		return units[x.Name], nil
	case *ast.ParenExpr:
		return d.unitOf(x.X, units)
	case *ast.UnaryExpr:
		return d.unitOf(x.X, units)
	case *ast.SelectorExpr:
		return Unit{}, nil // math.Pi
	case *ast.BinaryExpr:
		a, err := d.unitOf(x.X, units)
		if err != nil {
			return nil, err
		}
		b, err := d.unitOf(x.Y, units)
		if err != nil {
			return nil, err
		}
		switch x.Op {
		case token.ADD, token.SUB:
			if !a.Equal(b) {
				return nil, fmt.Errorf("%s %s %s: the units %s and %s differ", d.part(x.X), x.Op, d.part(x.Y),
					unitText(a), unitText(b))
			}
			return a, nil
		case token.MUL:
			return a.times(b, 1), nil
		default:
			return a.times(b, -1), nil
		}
	case *ast.CallExpr:
		n := selector(x.Fun.(*ast.SelectorExpr))
		a, err := d.unitOf(x.Args[0], units)
		if err != nil {
			return nil, err
		}
		switch n {
		case "math.Abs":
			return a, nil
		case "math.Sqrt":
			out := Unit{}
			for s, p := range a {
				if p%2 != 0 {
					return nil, fmt.Errorf("math.Sqrt(%s): the unit %s has an odd power", d.part(x.Args[0]),
						unitText(a))
				}
				out[s] = p / 2
			}
			return out, nil
		case "math.Pow":
			if len(x.Args) != 2 {
				return nil, errors.New("math.Pow takes two numbers")
			}
			pu, err := d.unitOf(x.Args[1], units)
			if err != nil {
				return nil, err
			}
			if len(pu) != 0 {
				return nil, fmt.Errorf("math.Pow: the power %s has the unit %s", d.part(x.Args[1]), unitText(pu))
			}
			if len(a) == 0 {
				return a, nil
			}
			k, ok := wholeNumber(x.Args[1])
			if !ok {
				return nil, fmt.Errorf("math.Pow: the power of %s, which has the unit %s, is no whole number "+
					"written in the calculation", d.part(x.Args[0]), unitText(a))
			}
			out := Unit{}
			for s, p := range a {
				out[s] = p * k
			}
			return out, nil
		}
	}
	return Unit{}, nil
}

// wholeNumber gives the whole number that e writes, such as 2 or -3.
func wholeNumber(e ast.Expr) (int, bool) {
	sign := 1
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
			continue
		case *ast.UnaryExpr:
			if x.Op == token.SUB {
				sign = -sign
			}
			e = x.X
			continue
		case *ast.BasicLit:
			if x.Kind != token.INT {
				return 0, false
			}
			n, err := strconv.Atoi(x.Value)
			return sign * n, err == nil
		}
		return 0, false
	}
}

// part gives e as the person wrote it: each input name back as its link.
func (d *Derivation) part(e ast.Expr) string {
	b, err := format.Node(e)
	if err != nil {
		return "?"
	}
	s := string(b)
	for name, link := range d.names {
		s = strings.ReplaceAll(s, name, "[["+link+"]]")
	}
	return s
}

// Unit is a unit as a product of symbols with whole-number powers: N/m^2 is {N: 1, m: -2}. There is no table and
// no conversion (D4).
type Unit map[string]int

// ParseUnit reads a unit text: symbols with powers (^n, ² or ³), apart by spaces, * or ·; each symbol after a /
// is below the line. "1" is no symbol.
func ParseUnit(s string) (Unit, error) {
	u := Unit{}
	s = strings.NewReplacer("*", " ", "·", " ", "²", "^2", "³", "^3").Replace(s)
	for i, part := range strings.Split(s, "/") {
		sign := 1
		if i > 0 {
			sign = -1
		}
		for _, tok := range strings.Fields(part) {
			sym, pow, has := strings.Cut(tok, "^")
			p := 1
			if has {
				n, err := strconv.Atoi(pow)
				if err != nil {
					return nil, fmt.Errorf("the unit %q has the power %q, which is no whole number", s, pow)
				}
				p = n
			}
			if sym == "1" {
				continue
			}
			if sym == "" {
				return nil, fmt.Errorf("the unit %q has a power without a symbol", s)
			}
			u[sym] += sign * p
			if u[sym] == 0 {
				delete(u, sym)
			}
		}
	}
	return u, nil
}

// Equal tells whether two units are the same product.
func (u Unit) Equal(o Unit) bool { return maps.Equal(u.clean(), o.clean()) }

func (u Unit) clean() Unit {
	out := Unit{}
	for s, p := range u {
		if p != 0 {
			out[s] = p
		}
	}
	return out
}

// times gives u multiplied by o (k = 1) or divided by it (k = -1).
func (u Unit) times(o Unit, k int) Unit {
	out := u.clean()
	for s, p := range o {
		out[s] += k * p
		if out[s] == 0 {
			delete(out, s)
		}
	}
	return out
}

// String gives the unit in one form: the symbols above the line, then / and the ones below, each in sorted order.
// A plain number gives "".
func (u Unit) String() string {
	var up, down []string
	for _, s := range slices.Sorted(maps.Keys(u)) {
		p := u[s]
		switch {
		case p == 1:
			up = append(up, s)
		case p > 1:
			up = append(up, s+"^"+strconv.Itoa(p))
		case p == -1:
			down = append(down, s)
		case p < -1:
			down = append(down, s+"^"+strconv.Itoa(-p))
		}
	}
	out := strings.Join(up, " ")
	if len(down) > 0 {
		if out == "" {
			out = "1"
		}
		out += "/" + strings.Join(down, " ")
	}
	return out
}

// Cached is a computed result kept with what it came from (C11.d): its derivation and the value of each input.
type Cached struct {
	Derive string
	Inputs map[string]Value // input link to its value when the result was computed
	Result Value
}

// Stale names each input whose value differs now (number, unit or guess mark), or that is gone, in sorted order.
// An empty answer means the kept result is up to date.
func (c Cached) Stale(now map[string]Value) []string {
	var out []string
	for _, l := range slices.Sorted(maps.Keys(c.Inputs)) {
		was := c.Inputs[l]
		v, ok := now[l]
		if !ok || v.Shown() != was.Shown() || v.Guess != was.Guess {
			out = append(out, l)
		}
	}
	return out
}
