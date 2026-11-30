// se:template se/go-package 1.0.0

package overhaul

import (
	"strconv"
	"strings"
	"sync"

	ts "github.com/odvcencio/gotreesitter"
	pygrammar "github.com/odvcencio/gotreesitter/grammars/python"
)

// Python's syntax, read with tree-sitter's Python grammar on gotreesitter, a tree-sitter runtime in
// pure Go, so the se binary still cross-compiles with no C toolchain. A pyNode answers what the
// overhaul asks of Python's own `ast` module: the definitions with the names each refers to, the
// lines they span, their decorators, the string constants of a call, and the names a statement
// holds, each as ast names them (an `ast.Name` or an `ast.Attribute`'s attribute; a definition's,
// a parameter's, a keyword argument's and an imported name are none).

var (
	languageOnce sync.Once
	language     *ts.Language
)

func pythonLanguage() *ts.Language {
	languageOnce.Do(func() { language = pygrammar.Language() })
	return language
}

// pyNode is one node of a parsed Python file with the file's source.
type pyNode struct {
	n   *ts.Node
	src []byte
}

func (p pyNode) ok() bool { return p.n != nil }

func (p pyNode) kind() string { return p.n.Type(pythonLanguage()) }

func (p pyNode) text() string { return p.n.Text(p.src) }

func (p pyNode) field(name string) pyNode {
	return pyNode{p.n.ChildByFieldName(name, pythonLanguage()), p.src}
}

// children are the node's children, each with the field it fills ("" for none).
func (p pyNode) children() ([]pyNode, []string) {
	count := p.n.ChildCount()
	nodes, fields := make([]pyNode, 0, count), make([]string, 0, count)
	for i := 0; i < count; i++ {
		nodes = append(nodes, pyNode{p.n.Child(i), p.src})
		fields = append(fields, p.n.FieldNameForChild(i, pythonLanguage()))
	}
	return nodes, fields
}

// named are the node's named children, comments left out.
func (p pyNode) named() []pyNode {
	var found []pyNode
	nodes, _ := p.children()
	for _, child := range nodes {
		if child.n.IsNamed() && child.kind() != "comment" {
			found = append(found, child)
		}
	}
	return found
}

// line is the node's first line, counted from 1 as ast's lineno.
func (p pyNode) line() int { return int(p.n.StartPoint().Row) + 1 }

// end is the node's last line as ast's end_lineno: that of its last token, a trailing comment
// tree-sitter keeps inside a block left out.
func (p pyNode) end() int {
	nodes, _ := p.children()
	for i := len(nodes) - 1; i >= 0; i-- {
		child := nodes[i]
		if child.kind() == "comment" || child.n.StartByte() == child.n.EndByte() {
			continue
		}
		return child.end()
	}
	point := p.n.EndPoint()
	if point.Column == 0 && point.Row > p.n.StartPoint().Row {
		return int(point.Row)
	}
	return int(point.Row) + 1
}

// definition is the function or class a statement defines, unwrapping its decorators, with them.
func (p pyNode) definition() (pyNode, []pyNode) {
	if p.kind() != "decorated_definition" {
		return p, nil
	}
	var decorators []pyNode
	for _, child := range p.named() {
		if child.kind() == "decorator" {
			decorators = append(decorators, child)
		}
	}
	return p.field("definition"), decorators
}

// isFunction and isClass name the definitions ast calls FunctionDef (or AsyncFunctionDef) and ClassDef.
func (p pyNode) isFunction() bool { return p.ok() && p.kind() == "function_definition" }
func (p pyNode) isClass() bool    { return p.ok() && p.kind() == "class_definition" }

// body is a definition's statements.
func (p pyNode) body() []pyNode {
	block := p.field("body")
	if !block.ok() {
		return nil
	}
	return block.named()
}

// skipped are the identifiers ast holds as plain strings, no Name: a definition's name, a
// parameter's, a keyword argument's, an imported name and its alias, a global's or nonlocal's,
// and the name an except clause binds.
func (p pyNode) skipped(child pyNode, field string) bool {
	switch p.kind() {
	case "function_definition", "class_definition":
		return field == "name"
	case "keyword_argument":
		return field == "name"
	case "parameters", "lambda_parameters":
		return child.kind() == "identifier"
	case "typed_parameter":
		return child.kind() == "identifier" && field != "type"
	case "list_splat_pattern", "dictionary_splat_pattern":
		parent := p.n.Parent()
		inParameters := parent != nil && strings.HasSuffix(pyNode{parent, p.src}.kind(), "parameters")
		return inParameters && child.kind() == "identifier"
	case "default_parameter", "typed_default_parameter":
		return field == "name"
	case "import_statement", "import_from_statement", "aliased_import", "dotted_name", "relative_import",
		"global_statement", "nonlocal_statement":
		return true
	case "as_pattern":
		return field == "alias" && p.n.Parent() != nil && pyNode{p.n.Parent(), p.src}.kind() == "except_clause"
	}
	return false
}

// names adds to found the names ast.walk meets in the node: each `ast.Name`'s id and each
// `ast.Attribute`'s attribute.
func (p pyNode) names(found map[string]bool) {
	if p.kind() == "identifier" {
		found[p.text()] = true
		return
	}
	if p.kind() == "string" || p.kind() == "comment" {
		p.interpolations(found)
		return
	}
	nodes, fields := p.children()
	for i, child := range nodes {
		if !child.n.IsNamed() || p.skipped(child, fields[i]) {
			continue
		}
		child.names(found)
	}
}

// interpolations adds the names of an f-string's expressions, which ast reads as code.
func (p pyNode) interpolations(found map[string]bool) {
	nodes, _ := p.children()
	for _, child := range nodes {
		if child.kind() == "interpolation" {
			if expression := child.field("expression"); expression.ok() {
				expression.names(found)
			}
		}
	}
}

// namesOf are the names ast.walk meets in each of the nodes.
func namesOf(nodes ...pyNode) map[string]bool {
	found := map[string]bool{}
	for _, node := range nodes {
		if node.ok() {
			node.names(found)
		}
	}
	return found
}

// str is the value of a str constant, as ast's Constant holds it: a string or an implicit
// concatenation of strings, none an f-string (ast's JoinedStr) or bytes.
func (p pyNode) str() (string, bool) {
	switch p.kind() {
	case "string":
		nodes, _ := p.children()
		if len(nodes) < 2 {
			return "", false
		}
		start := strings.ToLower(nodes[0].text())
		quote := strings.TrimLeft(start, "rubf")
		prefix := start[:len(start)-len(quote)]
		if strings.ContainsAny(prefix, "fb") {
			return "", false
		}
		body := p.text()[len(start) : len(p.text())-len(quote)]
		if strings.Contains(prefix, "r") {
			return body, true
		}
		return unescape(body), true
	case "concatenated_string":
		var whole strings.Builder
		for _, part := range p.named() {
			value, ok := part.str()
			if !ok {
				return "", false
			}
			whole.WriteString(value)
		}
		return whole.String(), true
	}
	return "", false
}

// unescape reads a Python string literal's escapes; one Go does not know stands as written.
func unescape(body string) string {
	if !strings.Contains(body, `\`) {
		return body
	}
	var out strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' || i+1 == len(body) {
			out.WriteByte(body[i])
			continue
		}
		if body[i+1] == '\n' {
			i++
			continue
		}
		value, _, tail, err := strconv.UnquoteChar(body[i:], '"')
		if err != nil {
			out.WriteByte(body[i])
			continue
		}
		out.WriteRune(value)
		i = len(body) - len(tail) - 1
	}
	return out.String()
}

// callee is a call's function as ast names it: a Name's id or an Attribute's attribute.
func (p pyNode) callee() string {
	function := p.field("function")
	switch {
	case !function.ok():
		return ""
	case function.kind() == "identifier":
		return function.text()
	case function.kind() == "attribute":
		return function.field("attribute").text()
	}
	return ""
}

// arguments are a call's positional arguments and its keyword arguments by name.
func (p pyNode) arguments() ([]pyNode, map[string]pyNode) {
	list := p.field("arguments")
	keywords := map[string]pyNode{}
	if !list.ok() || list.kind() != "argument_list" {
		return nil, keywords
	}
	var positional []pyNode
	for _, argument := range list.named() {
		if argument.kind() == "keyword_argument" {
			keywords[argument.field("name").text()] = argument.field("value")
		} else {
			positional = append(positional, argument)
		}
	}
	return positional, keywords
}

// firstString is a call's first positional argument where it is a str constant.
func (p pyNode) firstString() (string, bool) {
	positional, _ := p.arguments()
	if len(positional) == 0 {
		return "", false
	}
	return positional[0].str()
}

// walk visits the node and every node below it, depth first.
func (p pyNode) walk(visit func(pyNode)) {
	visit(p)
	nodes, _ := p.children()
	for _, child := range nodes {
		if child.n.IsNamed() {
			child.walk(visit)
		}
	}
}

// pyTree is one parsed Python file: its module node, or none where it does not parse.
type pyTree struct {
	root pyNode
	ok   bool
}

// parsePython parses source as Python; a file with a syntax error answers no module, as
// Python's ast refuses such a file, which the facts read as an empty module.
func parsePython(source string) pyTree {
	src := []byte(source)
	tree, err := ts.NewParser(pythonLanguage()).Parse(src)
	if err != nil || tree == nil {
		return pyTree{}
	}
	root := tree.RootNode()
	if root == nil || root.HasError() {
		return pyTree{}
	}
	return pyTree{root: pyNode{root, src}, ok: true}
}

// statements are the module's top-level statements.
func (t pyTree) statements() []pyNode {
	if !t.ok {
		return nil
	}
	return t.root.named()
}

// parseAll parses each source in parallel, one parser per source.
func parseAll(sources map[string]string) map[string]pyTree {
	trees := make(map[string]pyTree, len(sources))
	var mu sync.Mutex
	var wg sync.WaitGroup
	limit := make(chan struct{}, workers())
	for path, source := range sources {
		wg.Add(1)
		go func(path, source string) {
			defer wg.Done()
			limit <- struct{}{}
			tree := parsePython(source)
			<-limit
			mu.Lock()
			trees[path] = tree
			mu.Unlock()
		}(path, source)
	}
	wg.Wait()
	return trees
}
