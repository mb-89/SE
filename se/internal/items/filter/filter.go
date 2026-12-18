// Package filter reads SE's one filter language into a tree, prints the tree back, and runs it (IT3.1, IT3.2).
//
// The language is the Obsidian Bases filter (spike ch5/i2/spikes/filter-bases). Three forms read into the same
// tree: a Bases statement (Parse), a Bases `filters` YAML value (ParseYAML), and DEC-U5's short form of the search
// box (Shorthand). Box chooses between the statement and the short form. String prints any tree as a Bases
// statement, which is the stored form. Run runs a tree over one record.
package filter

import (
	"fmt"
	"regexp"
	"strings"
)

// Pos is the place of a node or an error: the line (0 for a one-line text) and the column, in characters from 1.
type Pos struct{ Line, Column int }

// Node is one node of a Bases expression tree. Kind tells what it is, and what Text and Kids hold:
//
//	string, number, bool  a value: Text is the string unquoted, the number as written, or true/false
//	regexp                /Text/Flags
//	ident                 a bare name: a property, file, note, se, or a variable such as value
//	member                Kids[0].Text; At is the place of the name
//	index                 Kids[0][Kids[1]]; At is the place of [
//	call                  Kids[0](Kids[1:]...): Kids[0] is an ident (a global function) or a member (a method)
//	list                  [Kids...]
//	unary                 Text Kids[0], with Text "!" or "-"
//	binary                Kids[0] Text Kids[1]; At is the place of the operator
type Node struct {
	At    Pos
	Kind  string
	Text  string
	Flags string
	Kids  []*Node
}

func node(kind string, at Pos, text string, kids ...*Node) *Node {
	return &Node{At: at, Kind: kind, Text: text, Kids: kids}
}

// call is the method call x.method(args...), all at one place.
func call(at Pos, x *Node, method string, args ...*Node) *Node {
	return node("call", at, "", append([]*Node{node("member", at, method, x)}, args...)...)
}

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

// bindings gives the binding strength of each binary operator, as in JavaScript.
func bindings() map[string]int {
	return map[string]int{"||": 1, "&&": 2, "==": 3, "!=": 3, "<": 4, ">": 4, "<=": 4, ">=": 4, "+": 5, "-": 5,
		"*": 6, "/": 6, "%": 6}
}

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

// quote prints s as a double-quoted Bases string.
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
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

// walk visits n and each node under it, parents first.
func walk(n *Node, visit func(*Node)) {
	if n == nil {
		return
	}
	visit(n)
	for _, k := range n.Kids {
		walk(k, visit)
	}
}

// The functions of the official Bases pages (help.obsidian.md/bases/functions) that SE does not run (IT3.2 Q4):
// the index holds no file times, and the display functions give nothing a filter can test. The file fields that
// the index does not hold.
const (
	unrunGlobals = "date duration now today html image icon escapeHTML random"
	unrunMethods = "date format relative time"
	unrunFields  = "mtime ctime size embeds"
)

func listed(words, w string) bool {
	for _, x := range strings.Fields(words) {
		if x == w {
			return true
		}
	}
	return false
}

// known refuses a call of a function that the Bases pages do not list: what SE runs, and what it does not run.
func known(n *Node) error {
	var err error
	walk(n, func(n *Node) {
		if n.Kind != "call" || err != nil {
			return
		}
		f := n.Kids[0]
		switch {
		case f.Kind == "ident" && !listed(unrunGlobals, f.Text) && !runs("", f.Text):
			err = fail(f.At, "Bases has no function "+quote(f.Text), "a global function of Bases, such as "+
				"list(), date() or now()", "use a Bases function; SE runs no plugin functions")
		case f.Kind == "member" && !listed(unrunMethods, f.Text) && !runs("any", f.Text):
			err = fail(f.At, "Bases has no method "+quote(f.Text), "a method of Bases, such as contains(), "+
				"lower() or hasTag()", "use a Bases method; SE runs no plugin functions")
		case f.Kind != "ident" && f.Kind != "member":
			err = fail(n.At, "only a function name can be called", "a name before the bracket",
				"write a function name before the bracket")
		}
	})
	return err
}

// Check refuses a tree that calls a function or reads a field that SE does not run, with its place.
func Check(n *Node) error {
	var err error
	walk(n, func(n *Node) {
		var head *Node
		if len(n.Kids) > 0 {
			head = n.Kids[0]
		}
		switch {
		case err != nil:
		case n.Kind == "call" && head.Kind == "ident" && listed(unrunGlobals, head.Text):
			err = fail(head.At, "SE does not run the function "+quote(head.Text+"()"),
				"a filter over what the index holds: properties, file names, folders, tags and links",
				"leave "+head.Text+"() out; SE's index holds no file times")
		case n.Kind == "call" && head.Kind == "member" && listed(unrunMethods, head.Text):
			err = fail(head.At, "SE does not run the method "+quote(head.Text+"()"),
				"a filter over what the index holds: texts, numbers, lists and links",
				"leave "+head.Text+"() out, or compare the date as a text")
		case n.Kind == "member" && isIdent(head, "file") && listed(unrunFields, n.Text):
			err = fail(n.At, "SE's index holds no file."+n.Text, "a file field that SE gives: name, "+
				"basename, path, folder, ext, tags, links, backlinks, properties", "leave file."+n.Text+" out")
		case n.Kind == "ident" && (n.Text == "this" || n.Text == "formula"):
			err = fail(n.At, "SE has no "+quote(n.Text)+" in a filter", "a property, file, note or se",
				"leave "+n.Text+" out; SE runs filters without a view")
		}
	})
	return err
}

func isIdent(n *Node, name string) bool { return n.Kind == "ident" && n.Text == name }

// Names tells whether the tree reads the field se.<name>.
func Names(n *Node, name string) bool {
	found := false
	walk(n, func(n *Node) {
		if (n.Kind == "member" || n.Kind == "index") && isIdent(n.Kids[0], "se") {
			switch {
			case n.Kind == "member":
				found = found || n.Text == name
			case n.Kids[1].Kind != "string" && n.Kids[1].Kind != "number" && n.Kids[1].Kind != "bool":
				found = true // a computed key may name it
			default:
				found = found || n.Kids[1].Text == name
			}
		}
	})
	return found
}
