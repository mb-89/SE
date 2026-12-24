package filter

// This file gives the clauses of the short form of the search box: DEC-U5's filter, ported from quackitect's
// src/tui/draw/filter.go (KQL with Lucene's /pattern/). It gives a Bases tree with quackitect's meaning: a value is
// found inside the text, case ignored (design input B3).

import (
	"regexp"
	"strings"
)

// clause reads a word, a quoted text, a /pattern/, or name: value; first is read already.
func (p *parser) clause(first token) (*Node, error) {
	at, isName := first.at, first.kind == "name"
	hasValue := isName && p.is(":")
	if isName && !hasValue && p.words != nil {
		if field, value, ok := p.words(first.text); ok {
			return fieldTest(field, token{kind: "name", text: value, at: at}, at), nil
		}
	}
	negated := isName && strings.HasPrefix(first.text, "-") && len(first.text) > 1
	if negated {
		first.text = first.text[1:]
	}
	var n *Node
	if hasValue {
		p.i++
		if !listed("name string regexp", p.peek().kind) {
			return nil, fail(at, quote(first.text+":")+" has no value", "a value after the colon",
				"write a value after the colon, or remove the name")
		}
		n = fieldTest(first.text, p.next(), at)
	} else {
		n = test(seText(at), first)
	}
	if negated {
		n = node("unary", at, "!", n)
	}
	return n, nil
}

// seText is se.text: the id, the fields and the body of an item, in lower case (spike L5). A bare word is found in
// it.
func seText(at Pos) *Node { return node("member", at, "text", node("ident", at, "se")) }

// pattern gives the regular expression of a value with a wildcard or a pattern, or nil for a plain value.
func pattern(v token) *Node {
	text := v.text
	if v.kind != "regexp" {
		if !strings.Contains(v.text, "*") {
			return nil
		}
		parts := strings.Split(v.text, "*")
		for i, part := range parts {
			parts[i] = regexp.QuoteMeta(part)
		}
		text = strings.Join(parts, ".*")
	}
	return &Node{At: v.at, Kind: "regexp", Text: text, Flags: "i"}
}

// test gives the test of one value against the text x: a match of its pattern, or a case-free contains.
func test(x *Node, v token) *Node {
	if re := pattern(v); re != nil {
		return call(v.at, re, "matches", x)
	}
	return call(v.at, x, "contains", node("string", v.at, strings.ToLower(v.text)))
}

// The names that Bases gives a meaning of its own; a property of that name is note["name"].
const roots = "file note formula this se true false value index acc"

// fieldTest is name: value. A plain name is a front matter property and must be there. A dotted name (file.folder,
// se.downstream, note.x) is a path, and is not guarded (design input B3).
func fieldTest(field string, v token, at Pos) *Node {
	ident := regexp.MustCompile(`^[\p{L}_$][\p{L}\p{N}_$]*$`)
	dotted := strings.Contains(field, ".")
	var target *Node
	for i, name := range strings.Split(field, ".") {
		plain := ident.MatchString(name) && (dotted || !listed(roots, name))
		switch {
		case i == 0 && plain:
			target = node("ident", at, name)
		case i == 0:
			target = node("index", at, "", node("ident", at, "note"), node("string", at, name))
		case plain:
			target = node("member", at, name, target)
		default:
			target = node("index", at, "", target, node("string", at, name))
		}
	}
	x := call(at, target, "toString")
	if pattern(v) == nil {
		x = call(at, x, "lower")
	}
	if dotted {
		return test(x, v)
	}
	has := call(at, node("ident", at, "file"), "hasProperty", node("string", at, field))
	return node("binary", at, "&&", has, test(x, v))
}
