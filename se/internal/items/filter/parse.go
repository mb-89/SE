package filter

// This file reads a Bases statement (help.obsidian.md/bases/syntax) and the short form of the search box with one
// lexer and one Pratt parser. The two forms differ in their tokens, in their operands, and in the words of their
// errors.

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The tokens of each form, as one regular expression with a group per kind. A text that matches no group is an
// error, named by its first character.
const (
	basesTokens = `(?s)^(?:(?P<space>[\s\v\x{85}\pZ]+)|(?P<string>"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*')|` +
		`(?P<regexp>/(?:[^/\\\[]|\\.|\[(?:[^\]\\]|\\.)*\])*/[\p{L}\p{Nd}_$]*)|(?P<number>\p{Nd}(?:\p{Nd}|\.\p{Nd})*)|` +
		`(?P<name>[\p{L}_$][\p{L}\p{Nd}_$]*)|(?P<op>[=!<>]=|&&|\|\||[<>+\-*/%!])|(?P<punct>[()\[\],.]))`
	shortTokens = `(?s)^(?:(?P<space>[ \t]+)|(?P<punct>[():])|(?P<string>"(?:[^"\\]|\\.)*")|` +
		`(?P<regexp>/(?:[^/\\]|\\.)*/)|(?P<name>[^ \t():"/][^ \t():"]*))`
)

type token struct {
	kind  string // end, space, string, regexp, number, name, op, punct
	text  string // as written; the unquoted string; the pattern of a regular expression
	op    string // the Bases operator of an op: and, or, not of the short form are &&, ||, !
	flags string // of a regular expression
	at    Pos
}

// The flags of a JavaScript regular expression. Go applies i, m and s; g, u, d and y change no match.
const jsFlags = "dgimsuy"

// lex cuts a text into tokens, each at its place in a text whose first character stands at base. In a Bases
// statement a / starts a regular expression only where an operand is expected.
func lex(src string, short bool, base Pos) ([]token, error) {
	rules := regexp.MustCompile(map[bool]string{false: basesTokens, true: shortTokens}[short])
	var out []token
	for i, col := 0, 1; i < len(src); {
		at := place(Pos{Column: col}, base)
		m, kind := rules.FindStringSubmatchIndex(src[i:]), ""
		for g, name := range rules.SubexpNames() {
			if kind == "" && name != "" && m != nil && m[2*g] >= 0 {
				kind = name
			}
		}
		if kind == "" {
			return nil, lexFail(src[i:], at)
		}
		t, n := token{kind: kind, text: src[i : i+m[1]], at: at}, m[1]
		switch {
		case kind == "regexp" && !short && operand(out):
			t, n = token{kind: "op", text: "/", op: "/", at: at}, 1
		case kind == "regexp":
			end := strings.LastIndex(t.text, "/")
			t.text, t.flags = t.text[1:end], t.text[end+1:]
			if err := checkFlags(t, short); err != nil {
				return nil, err
			}
		case kind == "string":
			t.text = unquote(t.text)
		case kind == "op" && t.text == "/" && !short && !operand(out):
			return nil, lexFail(src[i:], at) // a regular expression that does not close
		case kind == "op":
			t.op = t.text
		case kind == "name" && short && listed("and or not", strings.ToLower(t.text)):
			t.kind, t.op = "op", map[string]string{"and": "&&", "or": "||", "not": "!"}[strings.ToLower(t.text)]
		}
		col += utf8.RuneCountInString(src[i : i+n])
		i += n
		if kind != "space" {
			out = append(out, t)
		}
	}
	return append(out, token{kind: "end", at: place(Pos{Column: utf8.RuneCountInString(src) + 1}, base)}), nil
}

// operand tells whether the last token ends an operand.
func operand(toks []token) bool {
	if len(toks) == 0 {
		return false
	}
	t := toks[len(toks)-1]
	return listed("string regexp number name", t.kind) || t.kind == "punct" && (t.text == ")" || t.text == "]")
}

// lexFail names the text that no token matches, by its first character.
func lexFail(rest string, at Pos) error {
	c, _ := utf8.DecodeRuneInString(rest)
	switch c {
	case '"', '\'':
		return fail(at, "this quote is not closed", "a closing "+string(c), "close the text with "+string(c))
	case '/':
		return fail(at, "this regular expression is not closed", "a closing /",
			"close the pattern with /, or write \\/ for a slash in it")
	case '=':
		return fail(at, "a single = is not a Bases operator; == compares", "== or !=", "write == or !=")
	case '&', '|':
		return fail(at, "a single "+string(c)+" is not a Bases operator", "&& or ||", "write "+string(c)+string(c))
	}
	return fail(at, "the character "+quote(string(c))+" has no meaning in a Bases statement",
		"a name, a value or an operator", "remove it, or put the text in quotes")
}

// checkFlags checks the flags of a regular expression, and that Go's RE2 reads its pattern (spike L4). The short
// form ignores case.
func checkFlags(t token, short bool) error {
	for _, f := range t.flags {
		if !strings.ContainsRune(jsFlags, f) || strings.Count(t.flags, string(f)) > 1 {
			return fail(t.at, "the regular expression flag "+quote(string(f))+" is not known or repeats",
				"the flags d, g, i, m, s, u or y, each once", "remove the flag")
		}
	}
	flags := t.flags
	if short {
		flags = "i"
	}
	if _, err := Compile(t.text, flags); err != nil {
		return fail(t.at, "the regular expression does not compile: "+err.Error(),
			"a pattern in RE2 syntax", "SE runs patterns with Go's RE2: no look-around and no back-reference")
	}
	return nil
}

// unquote gives the value of a quoted text: \n and \t are a new line and a tab, \ before any other character is
// that character.
func unquote(s string) string {
	return regexp.MustCompile(`(?s)\\(.)`).ReplaceAllStringFunc(s[1:len(s)-1], func(m string) string {
		switch m[1:] {
		case "n":
			return "\n"
		case "t":
			return "\t"
		}
		return m[1:]
	})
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

// place moves a place of a one-line text to its place in a larger text that starts at base.
func place(at, base Pos) Pos {
	if base == (Pos{}) {
		return at
	}
	return Pos{Line: base.Line, Column: base.Column + at.Column - 1}
}

// Parse reads one Bases statement. The empty statement is true.
func Parse(expr string) (*Node, error) { return parseAt(expr, Pos{}) }

// Shorthand reads the short form. The empty text is true.
func Shorthand(text string) (*Node, error) { return read(text, Pos{}, true, nil) }

// Box reads the text of a search box: a Bases statement when the text has a Bases operator or call, else the short
// form (design input B4).
func Box(text string) (*Node, error) { return BoxWith(text, nil) }

// BoxWith reads a box text as Box does. In the short form, short may turn one bare word into name: value.
func BoxWith(text string, short func(word string) (field, value string, ok bool)) (*Node, error) {
	return read(text, Pos{}, !looksBases(text), short)
}

// looksBases tells whether the text has ==, !=, <, >, &&, ||, a leading !, or a name directly before (. Quoted
// texts and /patterns/ at the start of a word are skipped.
func looksBases(text string) bool {
	skip := regexp.MustCompile(`(?s)"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|(^|[\s\v\x{85}\pZ(])/(?:[^/\\]|\\.)*/`)
	rest := skip.ReplaceAllString(text, `$1"`)
	return regexp.MustCompile(`[<>]|==|!=|&&|\|\||(^|[\s\v\x{85}\pZ(])!|[\p{L}\p{Nd}_$]\(`).MatchString(rest)
}

// parseAt reads a statement whose first character stands at base (line, column). A zero base is a one-line text.
func parseAt(expr string, base Pos) (*Node, error) { return read(expr, base, false, nil) }

func read(text string, base Pos, short bool, words func(string) (string, string, bool)) (*Node, error) {
	toks, err := lex(text, short, base)
	if err != nil {
		return nil, err
	}
	if len(toks) == 1 { // only the end
		return node("bool", place(Pos{Column: 1}, base), "true"), nil
	}
	p := &parser{toks: toks, short: short, words: words, binds: bindings()}
	n, err := p.expr(1)
	if t := p.peek(); err == nil && t.kind != "end" {
		switch {
		case p.is(")") || p.is("]"):
			err = fail(t.at, "this bracket closes nothing", "a bracket opened before it",
				"remove it, or open a bracket before it")
		case short:
			err = fail(t.at, quote(t.text)+" cannot stand here", "a word, a name: value, or a bracket",
				"remove it, or put it in quotes")
		default:
			err = fail(t.at, "the statement should end here, but goes on with "+quote(t.text),
				"the end, or an operator such as && or ||", "join the two parts with && or ||")
		}
	}
	if err == nil && !short {
		err = known(n)
	}
	if err != nil {
		return nil, err
	}
	return n, nil
}

type parser struct {
	toks  []token
	i     int
	short bool
	words func(word string) (field, value string, ok bool)
	binds map[string]int
}

// peek gives the next token; past the end, the end.
func (p *parser) peek() token { return p.toks[min(p.i, len(p.toks)-1)] }
func (p *parser) next() token { t := p.peek(); p.i++; return t }

// is tells whether the next token is the bracket or punctuation text.
func (p *parser) is(text string) bool { return p.peek().kind == "punct" && p.peek().text == text }

// noun is what an operand is in the errors of the form.
func (p *parser) noun() string {
	if p.short {
		return "a word"
	}
	return "a value"
}

// expr reads a binary expression whose operators bind at least min. In the short form, an operand right after
// another is joined with and.
func (p *parser) expr(min int) (*Node, error) {
	left, err := p.unary()
	for err == nil {
		t := p.peek()
		strength, ok := p.binds[t.op]
		implicit := t.kind != "op" || t.op == "!"
		if implicit {
			ok = p.short && (listed("name string regexp", t.kind) || p.is("(") || t.op == "!")
			strength = p.binds["&&"]
		}
		if !ok || strength < min {
			return left, nil
		}
		op := "&&"
		if !implicit {
			op = t.op
			p.i++
			err = p.after(t)
		}
		var right *Node
		if err == nil {
			right, err = p.expr(strength + 1)
		}
		left = node("binary", t.at, op, left, right)
	}
	return nil, err
}

// after refuses an operator with nothing after it.
func (p *parser) after(op token) error {
	if t := p.peek(); t.kind == "end" || p.short && t.text == ")" {
		return fail(op.at, "the operator "+quote(op.text)+" has nothing after it", p.noun()+" after it",
			"add "+p.noun()+" after it, or remove it")
	}
	return nil
}

func (p *parser) unary() (*Node, error) {
	t := p.peek()
	if t.kind != "op" || t.op != "!" && (p.short || t.op != "-") {
		return p.postfix()
	}
	p.i++
	if err := p.after(t); err != nil {
		return nil, err
	}
	x, err := p.unary()
	if err != nil {
		return nil, err
	}
	return node("unary", t.at, t.op, x), nil
}

func (p *parser) postfix() (*Node, error) {
	n, err := p.primary()
	for err == nil && !p.short {
		t := p.peek()
		if t.kind != "punct" {
			return n, nil
		}
		switch t.text {
		case ".":
			p.i++
			name := p.next()
			if name.kind != "name" {
				return nil, fail(name.at, "a name should follow the dot", "a property or function name",
					"write a name after the dot")
			}
			n = node("member", name.at, name.text, n)
		case "[":
			p.i++
			key, err := p.expr(1)
			if err == nil {
				err = p.closing(t, "]")
			}
			if err != nil {
				return nil, err
			}
			n = node("index", t.at, "", n, key)
		case "(":
			p.i++
			args, err := p.items(t, ")")
			if err != nil {
				return nil, err
			}
			at := t.at
			if n.Kind == "ident" || n.Kind == "member" {
				at = n.At // the place of the function's name
			}
			n = node("call", at, "", append([]*Node{n}, args...)...)
		default:
			return n, nil
		}
	}
	return n, err
}

// items reads expressions separated by commas up to close; open is the opening bracket.
func (p *parser) items(open token, close string) ([]*Node, error) {
	var out []*Node
	if p.is(close) {
		p.i++
		return out, nil
	}
	for {
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
		if !p.is(",") {
			return out, p.closing(open, close)
		}
		p.i++
	}
}

func (p *parser) closing(open token, close string) error {
	if p.is(close) {
		p.i++
		return nil
	}
	return fail(open.at, "this bracket is not closed", "a closing "+close, "close it with "+close)
}

func (p *parser) primary() (*Node, error) {
	t := p.next()
	switch {
	case t.kind == "punct" && t.text == "(":
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		return n, p.closing(t, ")")
	case t.kind == "punct" && (t.text == ")" || t.text == "]"):
		return nil, fail(t.at, "this bracket closes nothing", p.noun(), "remove it, or open a bracket before it")
	case t.kind == "end" && p.short:
		last := p.toks[p.i-2]
		return nil, fail(last.at, quote(last.text)+" has nothing after it", "a word after it",
			"add a word after it, or remove it")
	case t.kind == "end":
		return nil, fail(t.at, "the statement ends too early", "a value", "complete the statement")
	case p.short && (t.kind == "name" || t.kind == "string" || t.kind == "regexp"):
		return p.clause(t)
	case p.short:
		return nil, fail(t.at, quote(t.text)+" cannot stand here", "a word, a name: value, or a bracket",
			"remove it, or put it in quotes")
	case t.kind == "name" && (t.text == "true" || t.text == "false"):
		return node("bool", t.at, t.text), nil
	case t.kind == "name":
		return node("ident", t.at, t.text), nil
	case t.kind == "number" || t.kind == "string":
		return node(t.kind, t.at, t.text), nil
	case t.kind == "regexp":
		return &Node{At: t.at, Kind: "regexp", Text: t.text, Flags: t.flags}, nil
	case t.kind == "punct" && t.text == "[":
		elems, err := p.items(t, "]")
		if err != nil {
			return nil, err
		}
		return node("list", t.at, "", elems...), nil
	}
	return nil, fail(t.at, quote(t.text)+" cannot stand here", "a value: a name, a text, a number or a bracket",
		"put a value here")
}
