package filter

import (
	"regexp"
	"strings"
)

// What the tests of the language need and no program does: each form by its name, and a tree as text.

// Parse reads one Bases statement. The empty statement is true.
func Parse(expr string) (*Node, error) { return read(expr, false, nil) }

// Shorthand reads the short form. The empty text is true.
func Shorthand(text string) (*Node, error) { return read(text, true, nil) }

// Run matches one record.
func Run(n *Node, r Record) (bool, error) { return NewRunner(n).Match(r) }

const (
	unaryStrength   = 7
	postfixStrength = 8
)

// String prints the tree as one Bases statement. A nil tree is true: it keeps every item.
func String(n *Node) string {
	var b strings.Builder
	write(&b, n, bindings())
	return b.String()
}

func write(b *strings.Builder, n *Node, binds map[string]int) {
	// inner writes a kid, in brackets when it binds weaker than min.
	inner := func(k *Node, min int) {
		strength := postfixStrength
		switch k.Kind {
		case "binary":
			strength = binds[k.Text]
		case "unary":
			strength = unaryStrength
		}
		if strength < min {
			b.WriteString("(")
			defer b.WriteString(")")
		}
		write(b, k, binds)
	}
	list := func(open string, kids []*Node, close string) {
		b.WriteString(open)
		for i, k := range kids {
			if i > 0 {
				b.WriteString(", ")
			}
			write(b, k, binds)
		}
		b.WriteString(close)
	}
	if n == nil {
		b.WriteString("true")
		return
	}
	switch n.Kind {
	case "string":
		b.WriteString(quote(n.Text))
	case "regexp":
		b.WriteString("/" + slashed(n.Text) + "/" + n.Flags)
	case "member":
		inner(n.Kids[0], postfixStrength)
		b.WriteString("." + n.Text)
	case "index":
		inner(n.Kids[0], postfixStrength)
		list("[", n.Kids[1:], "]")
	case "call":
		inner(n.Kids[0], postfixStrength)
		list("(", n.Kids[1:], ")")
	case "list":
		list("[", n.Kids, "]")
	case "unary":
		b.WriteString(n.Text)
		inner(n.Kids[0], unaryStrength)
	case "binary":
		inner(n.Kids[0], binds[n.Text])
		b.WriteString(" " + n.Text + " ")
		inner(n.Kids[1], binds[n.Text]+1) // left to right: a right operand of the same strength needs brackets
	default:
		b.WriteString(n.Text)
	}
}

// slashed escapes each / of a pattern that is not escaped yet, so that the pattern prints between slashes.
func slashed(p string) string {
	return regexp.MustCompile(`(?s)\\.|/`).ReplaceAllStringFunc(p, func(m string) string {
		if m == "/" {
			return `\/`
		}
		return m
	})
}
