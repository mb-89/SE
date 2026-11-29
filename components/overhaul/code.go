package overhaul

import (
	"path"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// The code the facts and the code check read, in both languages: SE's scripts (`scripts/*.py`)
// with Python's syntax, every tracked Go file with go/ast, the Go test files only for what they
// reach.

// function is a function or method with its qualified name, its lines and its parameters.
type function struct {
	name       string
	line, end  int
	parameters int
}

// codeModel is the parsed code.
type codeModel struct {
	python      map[string]pyTree
	golang      map[string]goFile
	sources     map[string]string // every file of the code by path, Python and Go
	definitions []*definition
	roots       map[string]bool
	testRefs    map[string]bool // the names the Go test files hold
	functions   map[string][]function
}

func workers() int { return max(runtime.GOMAXPROCS(0), 1) }

// isScript says whether a tracked path is one of the scripts: `scripts/<name>.py`.
func isScript(file string) bool {
	return strings.HasPrefix(file, "scripts/") && strings.Count(file, "/") == 1 && strings.HasSuffix(file, ".py")
}

// isGo says whether a tracked path is Go code the facts read: a `.go` file outside testdata.
func isGo(file string) bool {
	return strings.HasSuffix(file, ".go") && !strings.Contains("/"+file, "/testdata/") &&
		!strings.Contains("/"+file, "/vendor/")
}

// model parses the scripts and the Go files; a file that does not parse holds nothing.
func model(scripts, golang, goTests map[string]string) *codeModel {
	code := &codeModel{python: parseAll(scripts), golang: map[string]goFile{}, sources: map[string]string{},
		roots: map[string]bool{}, testRefs: map[string]bool{}, functions: map[string][]function{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for file, source := range golang {
		wg.Add(1)
		go func(file, source string) {
			defer wg.Done()
			parsed := parseGo(file, source)
			mu.Lock()
			code.golang[file] = parsed
			mu.Unlock()
		}(file, source)
	}
	wg.Wait()
	for file, source := range scripts {
		code.sources[file] = source
	}
	for file, source := range golang {
		code.sources[file] = source
	}
	for _, file := range sortedKeys(code.sources) {
		var found []*definition
		var roots map[string]bool
		if tree, ok := code.python[file]; ok {
			found, roots = pythonDefinitions(file, tree)
			code.functions[file] = pythonFunctions(tree)
		} else if parsed := code.golang[file]; parsed.ok {
			found, roots = goDefinitions(file, parsed)
			code.functions[file] = goFunctions(parsed)
		}
		code.definitions = append(code.definitions, found...)
		for name := range roots {
			code.roots[name] = true
		}
	}
	for _, source := range goTests {
		for name := range identifiers(source) {
			code.testRefs[name] = true
		}
	}
	return code
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// pythonFunctions are a module's top-level functions and methods with their qualified names.
func pythonFunctions(tree pyTree) []function {
	var found []function
	add := func(name string, node pyNode) {
		found = append(found, function{name: name, line: node.line(), end: node.end(), parameters: pyParameters(node)})
	}
	for _, statement := range tree.statements() {
		node, _ := statement.definition()
		switch {
		case node.isFunction():
			add(node.field("name").text(), node)
		case node.isClass():
			for _, child := range node.body() {
				if method, _ := child.definition(); method.isFunction() {
					add(node.field("name").text()+"."+method.field("name").text(), method)
				}
			}
		}
	}
	return found
}

// pyParameters counts a function's parameters: the named ones, `self` or `cls`
// first aside, plus `*args` and `**kwargs`.
func pyParameters(node pyNode) int {
	list := node.field("parameters")
	if !list.ok() {
		return 0
	}
	var named []string
	splats := 0
	for _, parameter := range list.named() {
		switch parameter.kind() {
		case "identifier":
			named = append(named, parameter.text())
		case "default_parameter", "typed_default_parameter":
			named = append(named, parameter.field("name").text())
		case "typed_parameter":
			inner := parameter.named()
			if len(inner) > 0 && strings.HasSuffix(inner[0].kind(), "splat_pattern") {
				splats++
			} else if len(inner) > 0 {
				named = append(named, inner[0].text())
			}
		case "list_splat_pattern", "dictionary_splat_pattern":
			splats++
		}
	}
	if len(named) > 0 && (named[0] == "self" || named[0] == "cls") {
		named = named[1:]
	}
	return len(named) + splats
}

// scriptCommands are the commands a script offers, each as its words after the script's name:
// argparse `add_parser("name")`, and the registry's `command("name", ..., parent=GROUP)` under
// `GROUP = command_group("name", ...)`.
func scriptCommands(tree pyTree) []string {
	if !tree.ok {
		return nil
	}
	groups := map[string]string{}
	tree.root.walk(func(node pyNode) {
		if node.kind() != "assignment" {
			return
		}
		value := node.field("right")
		if !value.ok() || value.kind() != "call" || value.field("function").kind() != "identifier" ||
			value.callee() != "command_group" {
			return
		}
		positional, _ := value.arguments()
		if len(positional) == 0 {
			return
		}
		word, ok := constant(positional[0])
		target := node.field("left")
		if ok && target.kind() == "identifier" {
			groups[target.text()] = word
		}
	})
	seen := map[string]bool{}
	tree.root.walk(func(node pyNode) {
		if node.kind() != "call" {
			return
		}
		callee := node.callee()
		if callee != "add_parser" && callee != "command" {
			return
		}
		word, ok := node.firstString()
		if !ok {
			return
		}
		words := []string{word}
		_, keywords := node.arguments()
		if parent, ok := keywords["parent"]; ok && parent.kind() == "identifier" {
			if group, ok := groups[parent.text()]; ok {
				words = append([]string{group}, words...)
			}
		}
		seen[strings.Join(words, " ")] = true
	})
	return sortedKeys(seen)
}

// constant is a literal's value as Python's str() of an ast Constant gives it, for a string or a
// number.
func constant(node pyNode) (string, bool) {
	if value, ok := node.str(); ok {
		return value, true
	}
	switch node.kind() {
	case "integer", "float", "true", "false", "none":
		return node.text(), true
	}
	return "", false
}

var scriptMention = regexp.MustCompile(`\b(\w+)\.py\b`)

// testedScript is the script a test file tests: the one it imports or runs; of several, the one
// its name starts like.
func testedScript(testPath string, tree pyTree, source string, stems map[string]bool) string {
	used := map[string]bool{}
	if tree.ok {
		tree.root.walk(func(node pyNode) {
			switch node.kind() {
			case "import_statement":
				for _, name := range node.named() {
					if name.kind() == "aliased_import" {
						name = name.field("name")
					}
					used[name.text()] = true
				}
			case "import_from_statement":
				if module := node.field("module_name"); module.ok() && module.kind() == "dotted_name" {
					used[module.text()] = true
				}
			}
		})
	}
	for _, match := range scriptMention.FindAllStringSubmatch(source, -1) {
		used[match[1]] = true
	}
	var candidates []string
	for name := range used {
		if stems[name] {
			candidates = append(candidates, name)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	sort.Strings(candidates)
	name := strings.TrimPrefix(strings.TrimSuffix(path.Base(testPath), ".py"), "test_")
	prefix := func(stem string) int {
		for i := 0; i < len(stem) && i < len(name); i++ {
			if stem[i] != name[i] {
				return i
			}
		}
		return min(len(stem), len(name))
	}
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if prefix(candidate) > prefix(best) {
			best = candidate
		}
	}
	return best
}

// markedDistinct are the test functions marked `@pytest.mark.distinct("<the answer it adds>")`,
// by node id; a mark that names no answer marks nothing.
func markedDistinct(trees map[string]pyTree) map[string]bool {
	marked := map[string]bool{}
	for file, tree := range trees {
		check := func(name string, decorators []pyNode) {
			for _, decorator := range decorators {
				for _, call := range decorator.named() {
					if call.kind() != "call" || call.field("function").kind() != "attribute" || call.callee() != "distinct" {
						continue
					}
					positional, _ := call.arguments()
					if len(positional) != 1 {
						continue
					}
					if value, ok := constant(positional[0]); ok && strings.TrimSpace(value) != "" {
						marked[file+"::"+name] = true
					}
				}
			}
		}
		for _, statement := range tree.statements() {
			node, decorators := statement.definition()
			switch {
			case node.isFunction():
				check(node.field("name").text(), decorators)
			case node.isClass():
				for _, child := range node.body() {
					if method, methodDecorators := child.definition(); method.isFunction() {
						check(node.field("name").text()+"::"+method.field("name").text(), methodDecorators)
					}
				}
			}
		}
	}
	return marked
}
