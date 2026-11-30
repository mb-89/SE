// se:template se/go-package 1.0.0

package overhaul

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// A definition is a function, a class or type, or a method of a script or of Go code, with the
// names its code refers to: what the reach of the facts and the code check follows by name.
type definition struct {
	path, name string
	// scope is where a method's owner is found: a Python file, or a Go package's folder.
	scope     string
	kind      string // function, class, type or method
	owner     string // the class or type of a method, "" otherwise
	line, end int
	refs      map[string]bool
	// externalBase: a class with a base outside the standard ones, or any Go type, reaches every
	// method, as something outside the code may call them by name.
	externalBase bool
	decorated    bool
	// shadowed: a later undecorated definition of its name in its scope replaces it at import.
	shadowed bool
	// registers: a registry, not a caller, reaches it by name (registers).
	registers bool
}

func (d *definition) what() string {
	owner := ""
	if d.owner != "" {
		owner = d.owner + "."
	}
	return d.kind + " " + owner + d.name
}

// hookPrefix is the prefix of the hooks pytest's plugin manager calls by name on a plugin.
const hookPrefix = "pytest_"

// knownBases are the bases a class may have and still keep its methods to those called by name.
var knownBases = map[string]bool{"object": true, "Exception": true, "ValueError": true, "RuntimeError": true}

// registersPy says whether a registry reaches a Python definition by name: a decorator that
// registers it, `@command("sync", ...)`, or pytest's plugin manager, which calls every
// `pytest_<hook>` of a plugin it is handed.
func registersPy(name string, decorators []pyNode) bool {
	if strings.HasPrefix(name, hookPrefix) {
		return true
	}
	for _, decorator := range decorators {
		for _, call := range decorator.named() {
			if call.kind() == "call" {
				if _, ok := call.firstString(); ok {
					return true
				}
			}
		}
	}
	return false
}

// pythonDefinitions are a module's functions, classes and methods with the names each refers to,
// and the names its import-time code refers to.
func pythonDefinitions(file string, tree pyTree) ([]*definition, map[string]bool) {
	var found []*definition
	roots := map[string]bool{}
	for _, statement := range tree.statements() {
		node, decorators := statement.definition()
		switch {
		case node.isFunction():
			name := node.field("name").text()
			d := &definition{path: file, scope: file, name: name, kind: "function", line: node.line(), end: node.end(),
				refs: namesOf(append(decorators, node)...), decorated: len(decorators) > 0,
				registers: registersPy(name, decorators)}
			found = append(found, d)
		case node.isClass():
			name := node.field("name").text()
			var bases []pyNode
			known := true
			if list := node.field("superclasses"); list.ok() {
				for _, base := range list.named() {
					if base.kind() == "keyword_argument" {
						continue
					}
					bases = append(bases, base)
					if base.kind() != "identifier" || !knownBases[base.text()] {
						known = false
					}
				}
			}
			var body []pyNode
			for _, child := range node.body() {
				if inner, _ := child.definition(); !inner.isFunction() {
					body = append(body, child)
				}
			}
			class := &definition{path: file, scope: file, name: name, kind: "class", line: node.line(), end: node.end(),
				refs: namesOf(append(append(bases, decorators...), body...)...), externalBase: !known,
				decorated: len(decorators) > 0, registers: registersPy(name, decorators)}
			found = append(found, class)
			for _, child := range node.body() {
				method, methodDecorators := child.definition()
				if !method.isFunction() {
					continue
				}
				methodName := method.field("name").text()
				found = append(found, &definition{path: file, scope: file, name: methodName, kind: "method", owner: name,
					line: method.line(), end: method.end(), refs: namesOf(append(methodDecorators, method)...),
					decorated: len(methodDecorators) > 0, registers: registersPy(methodName, methodDecorators)})
			}
		default:
			for name := range namesOf(statement) {
				roots[name] = true
			}
			continue
		}
	}
	for _, d := range found {
		if d.registers {
			roots[d.name] = true
		}
	}
	shadow(found)
	return found, roots
}

// shadow marks each definition a later undecorated one of the same name and scope replaces:
// nothing can reach it, whoever calls the name. A decorated one (`@x.setter`, `@overload`) keeps
// the earlier one alive, so it shadows nothing.
func shadow(found []*definition) {
	latest := map[[2]string]*definition{}
	for _, d := range found {
		key := [2]string{d.path + "\x00" + d.owner, d.name}
		if earlier, ok := latest[key]; ok && !d.decorated {
			earlier.shadowed = true
		}
		latest[key] = d
	}
}

// reachedFrom are the definitions the names in roots reach, by name, through what each reached
// one refers to; a reached class or type reaches its dunder methods, or every method where it
// has an external base.
func reachedFrom(every []*definition, roots map[string]bool) map[*definition]bool {
	byName := map[string][]*definition{}
	methods := map[[2]string][]*definition{}
	for _, d := range every {
		byName[d.name] = append(byName[d.name], d)
		if d.kind == "method" {
			key := [2]string{d.scope, d.owner}
			methods[key] = append(methods[key], d)
		}
	}
	reached := map[*definition]bool{}
	var pending []string
	for name := range roots {
		pending = append(pending, name)
	}
	seen := map[string]bool{}
	var reach func(d *definition)
	reach = func(d *definition) {
		if reached[d] {
			return
		}
		reached[d] = true
		for name := range d.refs {
			pending = append(pending, name)
		}
		if d.kind == "class" || d.kind == "type" {
			for _, method := range methods[[2]string{d.scope, d.name}] {
				if strings.HasPrefix(method.name, "__") || d.externalBase {
					reach(method)
				}
			}
		}
	}
	for len(pending) > 0 {
		name := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[name] {
			continue
		}
		seen[name] = true
		for _, d := range byName[name] {
			reach(d)
		}
	}
	return reached
}

var (
	identifierPattern = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	// codeSpan is a documented interface in authored text: `name` or `name()`.
	codeSpan = regexp.MustCompile("`([A-Za-z_][A-Za-z0-9_]*)(?:\\(\\))?`")
	// scriptReference is a definition a template names for a script beside it to resolve,
	// `<script>:<name>` (such as `when: retro:is_object`).
	scriptReference = regexp.MustCompile(`\b([a-z_][a-z0-9_]*):([A-Za-z_][A-Za-z0-9_]*)\b`)
)

func identifiers(text string) map[string]bool {
	found := map[string]bool{}
	for _, word := range identifierPattern.FindAllString(text, -1) {
		found[word] = true
	}
	return found
}

// Unreached is one definition nothing but tests reaches: where it is, what it is, and whether the
// tests reach it.
type Unreached struct {
	At    string `json:"at"`
	What  string `json:"what"`
	Tests bool   `json:"tests"`
}

// unreached are the definitions of the code that no import-time code, command, registry, reached
// definition, authored code span (`name`, a documented interface) or template's `<script>:<name>`
// refers to by name: what nothing but tests reaches, each marked with whether the tests reach it.
// Names are matched across the code, so a name another file uses reaches every definition of it;
// the list errs towards missing dead code, never towards naming live code.
func unreached(code *codeModel, tests map[string]string, authored, templates map[string]string) []Unreached {
	roots := map[string]bool{}
	for name := range code.roots {
		roots[name] = true
	}
	for _, text := range authored {
		for _, match := range codeSpan.FindAllStringSubmatch(text, -1) {
			roots[match[1]] = true
		}
	}
	stems := map[string]bool{}
	for file := range code.python {
		stems[strings.TrimSuffix(path.Base(file), ".py")] = true
	}
	for _, text := range templates {
		for _, match := range scriptReference.FindAllStringSubmatch(text, -1) {
			if stems[match[1]] {
				roots[match[2]] = true
			}
		}
	}
	reached := reachedFrom(code.definitions, roots)
	withTests := map[string]bool{}
	for name := range roots {
		withTests[name] = true
	}
	for _, text := range tests {
		for name := range identifiers(text) {
			withTests[name] = true
		}
	}
	for name := range code.testRefs {
		withTests[name] = true
	}
	tested := reachedFrom(code.definitions, withTests)
	var found []Unreached
	for _, d := range code.definitions {
		if !reached[d] || d.shadowed {
			found = append(found, Unreached{At: fmt.Sprintf("%s:%d", d.path, d.line), What: d.what(),
				Tests: tested[d] && !d.shadowed})
		}
	}
	return found
}
