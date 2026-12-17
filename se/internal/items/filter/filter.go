// Package filter reads SE's one filter language into a tree, and prints the tree back (IT3.1).
//
// The language is the Obsidian Bases filter (spike ch5/i2/spikes/filter-bases). Three forms read into the same
// tree: a Bases statement (Parse), a Bases `filters` YAML value (ParseYAML, FromYAML), and DEC-U5's short form of
// the search box (Shorthand). Box chooses between the statement and the short form. String prints any tree as a
// Bases statement, which is the stored form. Running a tree over the items is IT3.2's work.
package filter

import (
	"fmt"
	"strings"
)

// Pos is the place of a node or an error: the line (0 for a one-line text) and the column, in characters from 1.
type Pos struct{ Line, Column int }

// Node is one node of a Bases expression tree.
type Node interface{ Pos() Pos }

// Lit is a string, number or bool value. Value holds the string unquoted, the number as written, or true/false.
type Lit struct {
	At    Pos
	Kind  string // "string", "number" or "bool"
	Value string
}

// Regexp is a regular expression literal /Pattern/Flags.
type Regexp struct {
	At             Pos
	Pattern, Flags string
}

// Ident is a bare name: a front matter property, file, note, formula, this, se, or a variable such as value.
type Ident struct {
	At   Pos
	Name string
}

// Member is X.Name.
type Member struct {
	At   Pos // the place of Name
	X    Node
	Name string
}

// Index is X[Key].
type Index struct {
	At     Pos // the place of [
	X, Key Node
}

// Call is Fun(Args...). Fun is an *Ident (a global function) or a *Member (a method).
type Call struct {
	At   Pos // the place of the function's name
	Fun  Node
	Args []Node
}

// List is [Elems...].
type List struct {
	At    Pos
	Elems []Node
}

// Unary is Op X, with Op "!" or "-".
type Unary struct {
	At Pos
	Op string
	X  Node
}

// Binary is L Op R.
type Binary struct {
	At   Pos // the place of Op
	Op   string
	L, R Node
}

func (n *Lit) Pos() Pos    { return n.At }
func (n *Regexp) Pos() Pos { return n.At }
func (n *Ident) Pos() Pos  { return n.At }
func (n *Member) Pos() Pos { return n.At }
func (n *Index) Pos() Pos  { return n.At }
func (n *Call) Pos() Pos   { return n.At }
func (n *List) Pos() Pos   { return n.At }
func (n *Unary) Pos() Pos  { return n.At }
func (n *Binary) Pos() Pos { return n.At }

// Error is a filter that cannot be read: its place, and cause, expectation and remedy (Q5).
type Error struct {
	Line, Column int // Line 0 is a one-line text
	Cause        string
	Expectation  string
	Remedy       string
}

func (e *Error) Error() string {
	place := fmt.Sprintf("column %d", e.Column)
	if e.Line > 0 {
		place = fmt.Sprintf("line %d, column %d", e.Line, e.Column)
	}
	return fmt.Sprintf("%s: %s; expected %s; %s", place, e.Cause, e.Expectation, e.Remedy)
}

func fail(at Pos, cause, expectation, remedy string) *Error {
	return &Error{Line: at.Line, Column: at.Column, Cause: cause, Expectation: expectation, Remedy: remedy}
}

// binding gives the binding strength of a binary operator, as in JavaScript, and false for no binary operator.
func binding(op string) (int, bool) {
	switch op {
	case "||":
		return 1, true
	case "&&":
		return 2, true
	case "==", "!=":
		return 3, true
	case "<", ">", "<=", ">=":
		return 4, true
	case "+", "-":
		return 5, true
	case "*", "/", "%":
		return 6, true
	}
	return 0, false
}

const (
	unaryStrength   = 7
	postfixStrength = 8
)

func strengthOf(n Node) int {
	switch n := n.(type) {
	case *Binary:
		s, _ := binding(n.Op)
		return s
	case *Unary:
		return unaryStrength
	}
	return postfixStrength
}

// String prints the tree as one Bases statement. A nil tree is true: it keeps every item.
func String(n Node) string {
	var b strings.Builder
	write(&b, n)
	return b.String()
}

func write(b *strings.Builder, n Node) {
	switch n := n.(type) {
	case nil:
		b.WriteString("true")
	case *Lit:
		if n.Kind == "string" {
			b.WriteString(quote(n.Value))
		} else {
			b.WriteString(n.Value)
		}
	case *Regexp:
		b.WriteString("/" + slashed(n.Pattern) + "/" + n.Flags)
	case *Ident:
		b.WriteString(n.Name)
	case *Member:
		inner(b, n.X, postfixStrength)
		b.WriteString("." + n.Name)
	case *Index:
		inner(b, n.X, postfixStrength)
		b.WriteString("[")
		write(b, n.Key)
		b.WriteString("]")
	case *Call:
		inner(b, n.Fun, postfixStrength)
		b.WriteString("(")
		for i, a := range n.Args {
			if i > 0 {
				b.WriteString(", ")
			}
			write(b, a)
		}
		b.WriteString(")")
	case *List:
		b.WriteString("[")
		for i, e := range n.Elems {
			if i > 0 {
				b.WriteString(", ")
			}
			write(b, e)
		}
		b.WriteString("]")
	case *Unary:
		b.WriteString(n.Op)
		inner(b, n.X, unaryStrength)
	case *Binary:
		s, _ := binding(n.Op)
		inner(b, n.L, s)
		b.WriteString(" " + n.Op + " ")
		inner(b, n.R, s+1) // left to right: a right operand of the same strength needs brackets
	}
}

// inner writes n, in brackets when it binds weaker than min.
func inner(b *strings.Builder, n Node, min int) {
	if strengthOf(n) < min {
		b.WriteString("(")
		write(b, n)
		b.WriteString(")")
		return
	}
	write(b, n)
}

// quote prints s as a double-quoted Bases string.
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

// slashed escapes each / of a pattern that is not escaped yet, so that the pattern prints between slashes.
func slashed(p string) string {
	var b strings.Builder
	rs := []rune(p)
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case '\\':
			b.WriteRune(rs[i])
			if i+1 < len(rs) {
				i++
				b.WriteRune(rs[i])
			}
		case '/':
			b.WriteString(`\/`)
		default:
			b.WriteRune(rs[i])
		}
	}
	return b.String()
}
