package filter

// This file reads the short form of the search box: DEC-U5's filter, ported from quackitect's
// src/tui/draw/filter.go (KQL with Lucene's /pattern/). It gives a Bases tree with quackitect's meaning: a value is
// found inside the text, case ignored (design input B3).

import (
	"regexp"
	"strings"
)

type stoken struct {
	kind string // "(", ")", "colon", "quoted", "regex", "word", "and", "or", "not"
	text string
	at   Pos
}

// Shorthand reads the short form. The empty text is true.
func Shorthand(text string) (Node, error) { return shorthand(text, nil) }

// shorthand reads the short form; short, when not nil, may turn one bare word into name: value (BoxWith).
func shorthand(text string, short func(word string) (field, value string, ok bool)) (Node, error) {
	toks, err := lexShort([]rune(text))
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return &Lit{At: Pos{Column: 1}, Kind: "bool", Value: "true"}, nil
	}
	p := &sparser{t: toks, short: short}
	n, err := p.or()
	if err != nil {
		return nil, err
	}
	if p.i != len(p.t) {
		t := p.t[p.i]
		if t.kind == ")" {
			return nil, fail(t.at, "this bracket closes nothing", "a bracket opened before it",
				"remove it, or open a bracket before it")
		}
		return nil, fail(t.at, quote(t.text)+" cannot stand here", "a word, a name: value, or a bracket",
			"remove it, or put it in quotes")
	}
	return n, nil
}

func lexShort(rs []rune) ([]stoken, error) {
	var out []stoken
	for i := 0; i < len(rs); {
		c := rs[i]
		at := Pos{Column: i + 1}
		switch {
		case c == ' ' || c == '\t':
			i++
		case c == '(' || c == ')':
			out = append(out, stoken{string(c), string(c), at})
			i++
		case c == ':':
			out = append(out, stoken{"colon", ":", at})
			i++
		case c == '"':
			s, n, ok := unquote(rs[i:], '"')
			if !ok {
				return nil, fail(at, "this quote is not closed", `a closing "`, `close the text with "`)
			}
			out = append(out, stoken{"quoted", s, at})
			i += n
		case c == '/':
			j := i + 1
			for j < len(rs) && rs[j] != '/' {
				if rs[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(rs) {
				return nil, fail(at, "this regular expression is not closed", "a closing /",
					"close the pattern with /, or write \\/ for a slash in it")
			}
			pat := string(rs[i+1 : j])
			if err := compiles(pat, "i", at); err != nil {
				return nil, err
			}
			out = append(out, stoken{"regex", pat, at})
			i = j + 1
		default:
			j := i
			for j < len(rs) && !strings.ContainsRune(" \t():\"", rs[j]) {
				j++
			}
			word := string(rs[i:j])
			switch strings.ToLower(word) {
			case "and", "or", "not":
				out = append(out, stoken{strings.ToLower(word), word, at})
			default:
				out = append(out, stoken{"word", word, at})
			}
			i = j
		}
	}
	return out, nil
}

type sparser struct {
	t     []stoken
	i     int
	short func(word string) (field, value string, ok bool)
}

func (p *sparser) peek() string {
	if p.i < len(p.t) {
		return p.t[p.i].kind
	}
	return ""
}

// operand reads what follows the operator op; nothing after it is an error at op.
func (p *sparser) operand(op stoken, read func() (Node, error)) (Node, error) {
	if p.peek() == "" || p.peek() == ")" {
		return nil, fail(op.at, "the operator "+quote(op.text)+" has nothing after it", "a word after it",
			"add a word after it, or remove it")
	}
	return read()
}

func (p *sparser) or() (Node, error) {
	left, err := p.and()
	if err != nil {
		return nil, err
	}
	for p.peek() == "or" {
		op := p.t[p.i]
		p.i++
		right, err := p.operand(op, p.and)
		if err != nil {
			return nil, err
		}
		left = &Binary{At: op.at, Op: "||", L: left, R: right}
	}
	return left, nil
}

func (p *sparser) and() (Node, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		at := Pos{}
		if p.peek() == "and" {
			op := p.t[p.i]
			p.i++
			right, err := p.operand(op, p.unary)
			if err != nil {
				return nil, err
			}
			left = &Binary{At: op.at, Op: "&&", L: left, R: right}
			continue
		}
		switch p.peek() {
		case "word", "quoted", "regex", "(", "not":
			at = p.t[p.i].at
		default:
			return left, nil
		}
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		left = &Binary{At: at, Op: "&&", L: left, R: right}
	}
}

func (p *sparser) unary() (Node, error) {
	if p.peek() == "not" {
		op := p.t[p.i]
		p.i++
		n, err := p.operand(op, p.unary)
		if err != nil {
			return nil, err
		}
		return &Unary{At: op.at, Op: "!", X: n}, nil
	}
	return p.primary()
}

func (p *sparser) primary() (Node, error) {
	switch p.peek() {
	case "(":
		open := p.t[p.i]
		p.i++
		n, err := p.or()
		if err != nil {
			return nil, err
		}
		if p.peek() != ")" {
			return nil, fail(open.at, "this bracket is not closed", "a closing )", "close it with )")
		}
		p.i++
		return n, nil
	case "word", "quoted", "regex":
		return p.clause()
	case ")":
		t := p.t[p.i]
		return nil, fail(t.at, "this bracket closes nothing", "a word", "remove it, or open a bracket before it")
	case "":
		t := p.t[len(p.t)-1]
		return nil, fail(t.at, quote(t.text)+" has nothing after it", "a word after it",
			"add a word after it, or remove it")
	}
	t := p.t[p.i]
	return nil, fail(t.at, quote(t.text)+" cannot stand here", "a word, a name: value, or a bracket",
		"remove it, or put it in quotes")
}

func (p *sparser) clause() (Node, error) {
	first := p.t[p.i]
	p.i++
	if first.kind == "word" && p.peek() == "colon" {
		p.i++
		field, negated := first.text, false
		if strings.HasPrefix(field, "-") && len(field) > 1 {
			field, negated = field[1:], true
		}
		switch p.peek() {
		case "word", "quoted", "regex":
		default:
			return nil, fail(first.at, quote(field+":")+" has no value", "a value after the colon",
				"write a value after the colon, or remove the name")
		}
		value := p.t[p.i]
		p.i++
		n := fieldTest(field, value, first.at)
		if negated {
			return &Unary{At: first.at, Op: "!", X: n}, nil
		}
		return n, nil
	}
	if first.kind == "word" && p.short != nil {
		if field, value, ok := p.short(first.text); ok {
			return fieldTest(field, stoken{"word", value, first.at}, first.at), nil
		}
	}
	if first.kind == "word" && strings.HasPrefix(first.text, "-") && len(first.text) > 1 {
		value := stoken{"word", first.text[1:], first.at}
		return &Unary{At: first.at, Op: "!", X: wordTest(value)}, nil
	}
	return wordTest(first), nil
}

// seText is se.text: the id, the fields and the body of an item, in lower case (spike L5; IT3.2 gives it).
func seText(at Pos) Node {
	return &Member{At: at, X: &Ident{At: at, Name: "se"}, Name: "text"}
}

// pattern gives the regular expression of a value with a wildcard or a pattern, or nil for a plain value.
func pattern(v stoken) *Regexp {
	switch {
	case v.kind == "regex":
		return &Regexp{At: v.at, Pattern: v.text, Flags: "i"}
	case strings.Contains(v.text, "*"):
		parts := strings.Split(v.text, "*")
		for i, part := range parts {
			parts[i] = regexp.QuoteMeta(part)
		}
		return &Regexp{At: v.at, Pattern: strings.Join(parts, ".*"), Flags: "i"}
	}
	return nil
}

// test gives the test of one value against the text x: a match of its pattern, or a case-free contains.
func test(x Node, v stoken) Node {
	if re := pattern(v); re != nil {
		return &Call{At: v.at, Fun: &Member{At: v.at, X: re, Name: "matches"}, Args: []Node{x}}
	}
	return &Call{At: v.at, Fun: &Member{At: v.at, X: x, Name: "contains"},
		Args: []Node{&Lit{At: v.at, Kind: "string", Value: strings.ToLower(v.text)}}}
}

// wordTest is a bare word: it is found in se.text, which is in lower case already.
func wordTest(v stoken) Node { return test(seText(v.at), v) }

// The names that Bases gives a meaning of its own; a property of that name is note["name"].
const roots = "file note formula this se true false value index acc"

var ident = regexp.MustCompile(`^[\p{L}_$][\p{L}\p{N}_$]*$`)

// fieldTest is name: value. A plain name is a front matter property and must be there. A dotted name (file.folder,
// se.downstream, note.x) is a path, and is not guarded (design input B3).
func fieldTest(field string, v stoken, at Pos) Node {
	var target Node
	dotted := strings.Contains(field, ".")
	if dotted {
		parts := strings.Split(field, ".")
		target = name(parts[0], at)
		for _, part := range parts[1:] {
			if ident.MatchString(part) {
				target = &Member{At: at, X: target, Name: part}
			} else {
				target = &Index{At: at, X: target, Key: &Lit{At: at, Kind: "string", Value: part}}
			}
		}
	} else if ident.MatchString(field) && !listed(roots, field) {
		target = &Ident{At: at, Name: field}
	} else {
		target = &Index{At: at, X: &Ident{At: at, Name: "note"}, Key: &Lit{At: at, Kind: "string", Value: field}}
	}
	text := &Call{At: at, Fun: &Member{At: at, X: target, Name: "toString"}}
	var x Node = text
	if pattern(v) == nil {
		x = &Call{At: at, Fun: &Member{At: at, X: text, Name: "lower"}}
	}
	t := test(x, v)
	if dotted {
		return t
	}
	has := &Call{At: at, Fun: &Member{At: at, X: &Ident{At: at, Name: "file"}, Name: "hasProperty"},
		Args: []Node{&Lit{At: at, Kind: "string", Value: field}}}
	return &Binary{At: at, Op: "&&", L: has, R: t}
}

// name is the first part of a dotted name.
func name(s string, at Pos) Node {
	if ident.MatchString(s) {
		return &Ident{At: at, Name: s}
	}
	return &Index{At: at, X: &Ident{At: at, Name: "note"}, Key: &Lit{At: at, Kind: "string", Value: s}}
}
