package filter

// This file reads a Bases statement (help.obsidian.md/bases/syntax): the expression of a filter or formula.

import (
	"regexp"
	"strings"
	"unicode"
)

// Parse reads one Bases statement. The empty statement is true.
func Parse(expr string) (Node, error) {
	return parseAt(expr, Pos{})
}

// parseAt reads a statement whose first character stands at base (line, column). A zero base is a one-line text.
func parseAt(expr string, base Pos) (Node, error) {
	toks, err := lexBases([]rune(expr))
	if err != nil {
		return nil, shift(err, base)
	}
	if len(toks) == 1 { // only the end
		return &Lit{At: place(Pos{Column: 1}, base), Kind: "bool", Value: "true"}, nil
	}
	p := &bparser{toks: toks, base: base}
	n, err := p.expr(1)
	if err == nil && p.peek().kind != tEnd {
		t := p.peek()
		if t.kind == tPunct && (t.text == ")" || t.text == "]") {
			err = fail(t.at, "this bracket closes nothing", "a bracket opened before it",
				"remove it, or open a bracket before it")
		} else {
			err = fail(t.at, "the statement should end here, but goes on with "+quote(t.text),
				"the end, or an operator such as && or ||", "join the two parts with && or ||")
		}
	}
	if err == nil {
		err = check(n)
	}
	if err != nil {
		return nil, shift(err, base)
	}
	return reposition(n, base), nil
}

const (
	tEnd = iota
	tIdent
	tNumber
	tString
	tRegexp
	tPunct
	tOp
)

type btoken struct {
	kind  int
	text  string // the operator or punctuation, the name, the number, the unquoted string, the pattern
	flags string // of a regular expression
	at    Pos
}

// lexBases cuts a statement into tokens. A / starts a regular expression where an operand is expected.
func lexBases(rs []rune) ([]btoken, error) {
	var out []btoken
	operand := func() bool {
		if len(out) == 0 {
			return false
		}
		t := out[len(out)-1]
		switch t.kind {
		case tIdent, tNumber, tString, tRegexp:
			return true
		case tPunct:
			return t.text == ")" || t.text == "]"
		}
		return false
	}
	for i := 0; i < len(rs); {
		c := rs[i]
		at := Pos{Column: i + 1}
		two := ""
		if i+1 < len(rs) {
			two = string(rs[i : i+2])
		}
		switch {
		case unicode.IsSpace(c):
			i++
		case c == '"' || c == '\'':
			s, n, ok := unquote(rs[i:], c)
			if !ok {
				return nil, fail(at, "this quote is not closed", "a closing "+string(c),
					"close the text with "+string(c))
			}
			out = append(out, btoken{kind: tString, text: s, at: at})
			i += n
		case c == '/' && !operand():
			pat, flags, n, err := lexRegexp(rs[i:], at)
			if err != nil {
				return nil, err
			}
			out = append(out, btoken{kind: tRegexp, text: pat, flags: flags, at: at})
			i += n
		case unicode.IsDigit(c):
			j := i
			for j < len(rs) && (unicode.IsDigit(rs[j]) || rs[j] == '.' && j+1 < len(rs) && unicode.IsDigit(rs[j+1])) {
				j++
			}
			out = append(out, btoken{kind: tNumber, text: string(rs[i:j]), at: at})
			i = j
		case nameStart(c):
			j := i
			for j < len(rs) && namePart(rs[j]) {
				j++
			}
			out = append(out, btoken{kind: tIdent, text: string(rs[i:j]), at: at})
			i = j
		case two == "==" || two == "!=" || two == "<=" || two == ">=" || two == "&&" || two == "||":
			out = append(out, btoken{kind: tOp, text: two, at: at})
			i += 2
		case strings.ContainsRune("<>+-*/%!", c):
			out = append(out, btoken{kind: tOp, text: string(c), at: at})
			i++
		case strings.ContainsRune("()[],.", c):
			out = append(out, btoken{kind: tPunct, text: string(c), at: at})
			i++
		case c == '=':
			return nil, fail(at, "a single = is not a Bases operator; == compares", "== or !=", "write == or !=")
		case c == '&' || c == '|':
			return nil, fail(at, "a single "+string(c)+" is not a Bases operator", "&& or ||",
				"write "+string(c)+string(c))
		default:
			return nil, fail(at, "the character "+quote(string(c))+" has no meaning in a Bases statement",
				"a name, a value or an operator", "remove it, or put the text in quotes")
		}
	}
	return append(out, btoken{kind: tEnd, at: Pos{Column: len(rs) + 1}}), nil
}

func nameStart(c rune) bool { return c == '_' || c == '$' || unicode.IsLetter(c) }
func namePart(c rune) bool  { return nameStart(c) || unicode.IsDigit(c) }

// unquote reads a quoted text that starts at rs[0]: its value, its length in characters, and whether it closes.
func unquote(rs []rune, q rune) (string, int, bool) {
	var b strings.Builder
	for j := 1; j < len(rs); j++ {
		switch rs[j] {
		case q:
			return b.String(), j + 1, true
		case '\\':
			if j+1 >= len(rs) {
				return "", 0, false
			}
			j++
			switch rs[j] {
			case 'n':
				b.WriteRune('\n')
			case 't':
				b.WriteRune('\t')
			default:
				b.WriteRune(rs[j])
			}
		default:
			b.WriteRune(rs[j])
		}
	}
	return "", 0, false
}

// The flags of a JavaScript regular expression. Go applies i, m and s; g, u, d and y change no match.
const jsFlags = "dgimsuy"

// lexRegexp reads /pattern/flags at rs[0]: the pattern, the flags and the length. The pattern must compile.
func lexRegexp(rs []rune, at Pos) (pattern, flags string, n int, err error) {
	j, class := 1, false
	for ; j < len(rs); j++ {
		c := rs[j]
		if c == '\\' {
			j++
			continue
		}
		if c == '[' {
			class = true
		} else if c == ']' {
			class = false
		} else if c == '/' && !class {
			break
		}
	}
	if j >= len(rs) {
		return "", "", 0, fail(at, "this regular expression is not closed", "a closing /",
			"close the pattern with /, or write \\/ for a slash in it")
	}
	pattern = string(rs[1:j])
	k := j + 1
	for k < len(rs) && namePart(rs[k]) {
		k++
	}
	flags = string(rs[j+1 : k])
	for _, f := range flags {
		if !strings.ContainsRune(jsFlags, f) || strings.Count(flags, string(f)) > 1 {
			return "", "", 0, fail(at, "the regular expression flag "+quote(string(f))+" is not known or repeats",
				"the flags d, g, i, m, s, u or y, each once", "remove the flag")
		}
	}
	if err := compiles(pattern, flags, at); err != nil {
		return "", "", 0, err
	}
	return pattern, flags, k, nil
}

// compiles checks that Go's RE2 reads the pattern (spike L4).
func compiles(pattern, flags string, at Pos) error {
	if _, err := Compile(pattern, flags); err != nil {
		return fail(at, "the regular expression does not compile: "+err.Error(),
			"a pattern in RE2 syntax", "SE runs patterns with Go's RE2: no look-around and no back-reference")
	}
	return nil
}

// Compile gives the Go form of a Bases regular expression: its i, m and s flags become Go flags.
func Compile(pattern, flags string) (*regexp.Regexp, error) {
	goFlags := ""
	for _, f := range "ims" {
		if strings.ContainsRune(flags, f) {
			goFlags += string(f)
		}
	}
	if goFlags != "" {
		pattern = "(?" + goFlags + ")" + pattern
	}
	return regexp.Compile(pattern)
}

type bparser struct {
	toks []btoken
	i    int
	base Pos
}

func (p *bparser) peek() btoken { return p.toks[p.i] }
func (p *bparser) next() btoken { t := p.toks[p.i]; p.i++; return t }

// expr reads a binary expression whose operators bind at least min.
func (p *bparser) expr(min int) (Node, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		s, ok := binding(t.text)
		if t.kind != tOp || !ok || s < min {
			return left, nil
		}
		p.i++
		if p.peek().kind == tEnd {
			return nil, nothingAfter(t)
		}
		right, err := p.expr(s + 1)
		if err != nil {
			return nil, err
		}
		left = &Binary{At: t.at, Op: t.text, L: left, R: right}
	}
}

func nothingAfter(t btoken) error {
	return fail(t.at, "the operator "+quote(t.text)+" has nothing after it", "a value after it",
		"add a value after it, or remove it")
}

func (p *bparser) unary() (Node, error) {
	t := p.peek()
	if t.kind == tOp && (t.text == "!" || t.text == "-") {
		p.i++
		if p.peek().kind == tEnd {
			return nil, nothingAfter(t)
		}
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &Unary{At: t.at, Op: t.text, X: x}, nil
	}
	return p.postfix()
}

func (p *bparser) postfix() (Node, error) {
	n, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind != tPunct {
			return n, nil
		}
		switch t.text {
		case ".":
			p.i++
			name := p.next()
			if name.kind != tIdent {
				return nil, fail(name.at, "a name should follow the dot", "a property or function name",
					"write a name after the dot")
			}
			n = &Member{At: name.at, X: n, Name: name.text}
		case "[":
			p.i++
			key, err := p.expr(1)
			if err != nil {
				return nil, err
			}
			if err := p.closing(t, "]"); err != nil {
				return nil, err
			}
			n = &Index{At: t.at, X: n, Key: key}
		case "(":
			p.i++
			args, err := p.items(t, ")")
			if err != nil {
				return nil, err
			}
			n = &Call{At: callPlace(n, t.at), Fun: n, Args: args}
		default:
			return n, nil
		}
	}
}

// callPlace is the place of the function's name, or of the bracket.
func callPlace(fun Node, bracket Pos) Pos {
	switch f := fun.(type) {
	case *Ident:
		return f.At
	case *Member:
		return f.At
	}
	return bracket
}

// items reads expressions separated by commas up to close; open is the opening bracket.
func (p *bparser) items(open btoken, close string) ([]Node, error) {
	var out []Node
	if t := p.peek(); t.kind == tPunct && t.text == close {
		p.i++
		return out, nil
	}
	for {
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
		if t := p.peek(); t.kind == tPunct && t.text == "," {
			p.i++
			continue
		}
		return out, p.closing(open, close)
	}
}

func (p *bparser) closing(open btoken, close string) error {
	if t := p.peek(); t.kind == tPunct && t.text == close {
		p.i++
		return nil
	}
	return fail(open.at, "this bracket is not closed", "a closing "+close, "close it with "+close)
}

func (p *bparser) primary() (Node, error) {
	t := p.next()
	switch t.kind {
	case tIdent:
		if t.text == "true" || t.text == "false" {
			return &Lit{At: t.at, Kind: "bool", Value: t.text}, nil
		}
		return &Ident{At: t.at, Name: t.text}, nil
	case tNumber:
		return &Lit{At: t.at, Kind: "number", Value: t.text}, nil
	case tString:
		return &Lit{At: t.at, Kind: "string", Value: t.text}, nil
	case tRegexp:
		return &Regexp{At: t.at, Pattern: t.text, Flags: t.flags}, nil
	case tPunct:
		switch t.text {
		case "(":
			n, err := p.expr(1)
			if err != nil {
				return nil, err
			}
			return n, p.closing(t, ")")
		case "[":
			elems, err := p.items(t, "]")
			if err != nil {
				return nil, err
			}
			return &List{At: t.at, Elems: elems}, nil
		case ")", "]":
			return nil, fail(t.at, "this bracket closes nothing", "a value", "remove it, or open a bracket before it")
		}
	case tEnd:
		return nil, fail(t.at, "the statement ends too early", "a value", "complete the statement")
	}
	return nil, fail(t.at, quote(t.text)+" cannot stand here", "a value: a name, a text, a number or a bracket",
		"put a value here")
}

// The functions of the official Bases pages (help.obsidian.md/bases/functions).
const (
	globals = "date duration escapeHTML file html icon if image link list max min now number random today"
	methods = "matches date format isEmpty relative time isTruthy isType toString abs ceil floor round " +
		"toFixed asLink hasLink hasProperty hasTag inFolder contains containsAll containsAny filter flat join map " +
		"reduce reverse slice sort unique asFile linksTo keys values endsWith lower repeat replace split " +
		"startsWith title trim"
)

// listed tells whether w is one of the words.
func listed(words, w string) bool {
	for _, x := range strings.Fields(words) {
		if x == w {
			return true
		}
	}
	return false
}

// check refuses a call of a function that the Bases pages do not list.
func check(n Node) error {
	var err error
	walk(n, func(n Node) {
		c, ok := n.(*Call)
		if !ok || err != nil {
			return
		}
		switch f := c.Fun.(type) {
		case *Ident:
			if !listed(globals, f.Name) {
				err = fail(f.At, "Bases has no function "+quote(f.Name), "a global function of Bases, such as "+
					"list(), date() or now()", "use a Bases function; SE runs no plugin functions")
			}
		case *Member:
			if !listed(methods, f.Name) {
				err = fail(f.At, "Bases has no method "+quote(f.Name), "a method of Bases, such as contains(), "+
					"lower() or hasTag()", "use a Bases method; SE runs no plugin functions")
			}
		default:
			err = fail(c.At, "only a function name can be called", "a name before the bracket",
				"write a function name before the bracket")
		}
	})
	return err
}

// walk visits n and each node under it, parents first.
func walk(n Node, visit func(Node)) {
	if n == nil {
		return
	}
	visit(n)
	switch n := n.(type) {
	case *Member:
		walk(n.X, visit)
	case *Index:
		walk(n.X, visit)
		walk(n.Key, visit)
	case *Call:
		walk(n.Fun, visit)
		for _, a := range n.Args {
			walk(a, visit)
		}
	case *List:
		for _, e := range n.Elems {
			walk(e, visit)
		}
	case *Unary:
		walk(n.X, visit)
	case *Binary:
		walk(n.L, visit)
		walk(n.R, visit)
	}
}

// place moves a place of a one-line text to its place in a larger text that starts at base.
func place(at, base Pos) Pos {
	if base == (Pos{}) {
		return at
	}
	return Pos{Line: base.Line, Column: base.Column + at.Column - 1}
}

func shift(err error, base Pos) error {
	if e, ok := err.(*Error); ok {
		at := place(Pos{Line: e.Line, Column: e.Column}, base)
		e.Line, e.Column = at.Line, at.Column
	}
	return err
}

// reposition moves each place of the tree to its place in a larger text.
func reposition(n Node, base Pos) Node {
	if base == (Pos{}) {
		return n
	}
	walk(n, func(n Node) {
		switch n := n.(type) {
		case *Lit:
			n.At = place(n.At, base)
		case *Regexp:
			n.At = place(n.At, base)
		case *Ident:
			n.At = place(n.At, base)
		case *Member:
			n.At = place(n.At, base)
		case *Index:
			n.At = place(n.At, base)
		case *Call:
			n.At = place(n.At, base)
		case *List:
			n.At = place(n.At, base)
		case *Unary:
			n.At = place(n.At, base)
		case *Binary:
			n.At = place(n.At, base)
		}
	})
	return n
}
