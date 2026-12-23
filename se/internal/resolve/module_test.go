package resolve_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/resolve"
)

// schemaCase is one bad manifest: what it adds to or changes in the minimal one, the field the cause names, a part
// of the cause, and the remedy of the rule as the hand-written checks gave it.
type schemaCase struct {
	name, old, new, field, cause, remedy string
}

// The bad manifests of today's tests (M3, Y1 of RG1.6) and the rules no test had (ports, needs-agent, a session
// command without request).
var schemaCases = []schemaCase{
	{"template", "manifest/1", "component/1", "template", `"component/1"`, "write template: manifest/1"},
	{"no element", "element: sample\n", "", "element", "required", "write element as a module's name"},
	{"element with a space", "element: sample", "element: Sample Thing", "element", `"Sample Thing"`, "write element as a module's name"},
	{"no purpose", "    purpose: run the sample\n", "", "commands[0].purpose", "required", "give purpose a text"},
	{"no places", "    places:\n      shell: runs it\n", "", "commands[0].places", "required", "give at least one place"},
	{"unknown place", "      shell: runs it", "      browser: runs it", "commands[0].places.browser", "not allowed", "the places shell, session and tool"},
	{"empty place", "      shell: runs it", "      shell: \"\"", "commands[0].places.shell", `""`, "say what the command does in the shell"},
	{"command twice", "", "  - name: sample run\n    purpose: again\n    places:\n      shell: runs it\n", "command names", `"sample run"`, "declare each command once"},
	{"bad command name", "name: sample run", "name: Sample", "commands[0].name", `"Sample"`, "the words after se, in lower case"},
	{"bad request", "", "    request: Sample\n", "commands[0].request", `"Sample"`, "a standard name of contracts.cue"},
	{"bad input type", "", "    inputs:\n      - {name: n, type: step-id, help: h}\n", "commands[0].inputs[0].type", `"step-id" is not one of`, "give one of text, bool, int, number, list, any"},
	{"words with inputs", "", "    words: <file>\n    inputs:\n      - {name: n, type: text, help: h}\n", "commands[0].words alone", "0", "the place shell only, no inputs and no request"},
	{"words with a request", "", "    words: <file>\n    request: sample/run\n", "commands[0].words alone", "0", "the place shell only"},
	{"words in the agent's tool", "      shell: runs it", "      shell: runs it\n      tool: runs it\n    words: <file>", "commands[0].words alone", "0", "the place shell only"},
	{"input without help", "", "    inputs:\n      - {name: n, type: text}\n", "commands[0].inputs[0].help", "required", "give help a text"},
	{"input twice", "", "    inputs:\n      - {name: n, type: text, help: h}\n      - {name: n, type: int, help: h}\n", "commands[0].input names", `"n"`, "declare each input once"},
	{"default not a value", "", "    inputs:\n      - {name: n, type: text, help: h, values: [a, b], default: c}\n", "commands[0].inputs[0].default", `"c" is not one of "a", "b"`, "one of values"},
	{"default of another type", "", "    inputs:\n      - {name: n, type: int, help: h, default: x}\n", "commands[0].inputs[0].default", "int", "of the declared type"},
	{"default not a value of an int", "", "    inputs:\n      - {name: n, type: int, help: h, values: ['1', '2'], default: 3}\n", "commands[0].inputs[0].default in values", `"3" is not one of "1", "2"`, "one of values"},
	{"default of an int with a point", "", "    inputs:\n      - {name: n, type: int, help: h, default: 1.0}\n", "commands[0].inputs[0].default", "1.0", "of the declared type"},
	{"purpose a no-break space", "purpose: run the sample", "purpose: \"\\u00a0\"", "commands[0].purpose", "out of bound", "give purpose a text"},
	{"parameter without schema", "", "parameters:\n  - {key: sample.cap, help: h}\n", "parameters[0].schema", "required", "one CUE expression with a * default"},
	{"parameter key a guard", "", "parameters:\n  - {key: guard.x, schema: 'int | *1', help: h}\n", "parameters[0].key", `"guard.x"`, "a guard goes under sentinel"},
	{"parameter twice", "", "parameters:\n  - {key: a.b, schema: int | *1, help: h}\n  - {key: a.b, schema: int | *2, help: h}\n", "setting keys", `"a.b"`, "declare each parameter key and sentinel rule once"},
	{"parameter and rule clash", "", "parameters:\n  - {key: sample.g, schema: int | *1, help: h}\nsentinel:\n  - {name: g, help: h, expectation: e, remedy: r}\n  - {name: g, help: h, expectation: e, remedy: r}\n", "setting keys", `"guard.g"`, "declare each parameter key and sentinel rule once"},
	{"rule without remedy", "", "sentinel:\n  - {name: g, help: h, expectation: e}\n", "sentinel[0].remedy", "required", "give remedy a text"},
	{"rule with prefix", "", "sentinel:\n  - {name: guard.g, help: h, expectation: e, remedy: r}\n", "sentinel[0].name", `"guard.g"`, "leave out guard."},
	{"rule pattern without cause", "", "sentinel:\n  - {name: g, help: h, match: [{pattern: rm}], expectation: e, remedy: r}\n", "sentinel[0].match[0].cause", "required", "give cause a text"},
	{"rule level", "", "sentinel:\n  - {name: g, help: h, level: on, expectation: e, remedy: r}\n", "sentinel[0].level", `"on" is not one of "block", "off", "warn"`, "give level off, warn or block"},
	{"path pattern without cause", "", "sentinel:\n  - {name: g, help: h, writes: [{pattern: a/}], expectation: e, remedy: r}\n", "sentinel[0].writes[0].cause", "required", "give cause a text"},
	{"flow without remedy", "", "sentinel:\n  - {name: g, help: h, expectation: e, remedy: r, flow: {expectation: e}}\n", "sentinel[0].flow.remedy", "required", "give remedy a text"},
	{"flow level", "", "sentinel:\n  - {name: g, help: h, expectation: e, remedy: r, flow: {level: on, expectation: e, remedy: r}}\n", "sentinel[0].flow.level", `"on" is not one of`, "give level off, warn or block"},
	{"port without a value", "", "ports:\n  p:\n", "ports.p.name", "", "standard name of the catalog"},
	{"help kind", "", "help:\n  - {topic: t, kind: command, text: x}\n", "help[0].kind", `"command" is not one of`, "give kind term, topic or rule"},
	{"help without text", "", "help:\n  - {topic: t, kind: term}\n", "help[0].text", "required", "give text a text"},
	{"reserved: no such input", "", "    reserved:\n      - nothing: x\n", "commands[0].reserved[0].nothing", "not allowed", "name the inputs the command declares"},
	{"reserved: empty", "", "    reserved:\n      - {}\n", "commands[0].reserved[0]", "{}", "name the inputs the command declares"},
	{"needs-agent without session", "", "    needs-agent: true\n", "commands[0].needs-agent", "false and true", "remove needs-agent, or declare the place session"},
	{"session without request", "      shell: runs it", "      session: runs it", "commands[0].request", "required", "or sets needs-agent: true"},
	{"port spec", "", "ports:\n  p: {port: sideways item, name: a/b}\n", "ports.p.port", `"sideways item"`, `write "out <type>"`},
	{"port type", "", "ports:\n  p: {port: out nosuch, name: a/b}\n", "ports.p.message types[0]", `"nosuch" is not one of`, "name a message type of contracts.cue"},
	{"port relies on a writer", "", "ports:\n  p: {port: out item, name: a/b, relies: [x]}\n", "ports.p.relies", "list lengths", "only a reader port names the fields it relies on"},
	{"port without name", "", "ports:\n  p: {port: in item}\n", "ports.p.name", "required", "standard name of the catalog"},
	{"port local name", "", "ports:\n  P: {port: in item, name: a/b}\n", "ports.P", "not allowed", "port's local name"},
}

// data gives the minimal manifest with the case's change: old replaced by new, or new added at the end.
func (c schemaCase) data(t *testing.T) []byte {
	t.Helper()
	if c.old == "" {
		return []byte(minimal + c.new)
	}
	if !strings.Contains(minimal, c.old) {
		t.Fatalf("%s: the minimal manifest has no %q", c.name, c.old)
	}
	return []byte(strings.Replace(minimal, c.old, c.new, 1))
}

// T1 of MSG1.5, the card's test: each bad manifest is refused by #Module with the cause at its field, and with the
// remedy of its rule from the field's @remedy.
func TestSameRefusalsAsToday(t *testing.T) {
	for _, c := range schemaCases {
		_, err := resolve.Parse("x.yaml", c.data(t))
		var r *msg.Refusal
		if !errors.As(err, &r) {
			t.Errorf("%s: got %v, want a refusal", c.name, err)
			continue
		}
		if r.ID != errid.ResolveManifest {
			t.Errorf("%s: the refusal's ID is %q, want %q", c.name, r.ID, errid.ResolveManifest)
		}
		at := "x.yaml: " + c.field + ": "
		if !strings.HasPrefix(r.Cause, at) || !strings.Contains(r.Cause, c.cause) {
			t.Errorf("%s: cause %q, want it to start with %q and name %q", c.name, r.Cause, at, c.cause)
		}
		if !strings.Contains(r.Remedy, c.remedy) || !strings.Contains(r.Remedy, "testdata/example.yaml") {
			t.Errorf("%s: remedy %q, want %q and the example", c.name, r.Remedy, c.remedy)
		}
		if strings.Contains(r.Remedy, "as #Module defines it") {
			t.Errorf("%s: the rule has no @remedy of its own: %q", c.name, r.Remedy)
		}
	}
}

// T2 of MSG1.5: the package has no hand-written check of a manifest: no method check and no type problems.
func TestNoHandChecks(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Name.Name == "check" && d.Recv != nil {
					t.Errorf("%s: the method check is back; the rules belong in manifest.cue", f)
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if ts, ok := s.(*ast.TypeSpec); ok && ts.Name.Name == "problems" {
						t.Errorf("%s: the type problems is back; the rules belong in manifest.cue", f)
					}
				}
			}
		}
	}
}

// T3 of MSG1.5: the cross-field rules are CUE rules. A reserved act names only inputs the command declares; a
// session command without the agent sends a request; with the agent or with a request it loads.
func TestCrossFieldRules(t *testing.T) {
	refused := []struct{ name, data, want string }{
		{"reserved names an undeclared input", minimal + "    inputs:\n      - {name: scope, type: text, help: h}\n    reserved:\n      - {key: x}\n", "commands[0].reserved[0].key"},
		{"session command with no request and no agent", strings.Replace(minimal, "      shell: runs it", "      session: runs it", 1), "commands[0].request"},
	}
	for _, c := range refused {
		_, err := resolve.Parse("x.yaml", []byte(c.data))
		refusal(t, c.name, err, c.want)
	}
	loads := []struct{ name, data string }{
		{"reserved names a declared input", minimal + "    inputs:\n      - {name: scope, type: text, help: h}\n    reserved:\n      - {scope: project}\n"},
		{"session command with the agent", strings.Replace(minimal, "      shell: runs it", "      session: runs it", 1) + "    needs-agent: true\n"},
		{"session command with a request", strings.Replace(minimal, "      shell: runs it", "      session: runs it", 1) + "    request: sample/run\n"},
	}
	for _, c := range loads {
		if _, err := resolve.Parse("x.yaml", []byte(c.data)); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

// T4 of MSG1.5: a start of SE does not check the manifests built into it (Load), so this test does. Each of them and the
// example meet #Module, the checker gives the manifest that Load gives, and a fault planted in any of them is refused.
func TestBuiltinManifestsMeetTheRules(t *testing.T) {
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	c := resolve.NewChecker()
	for i, n := range resolve.Files(fsys) {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			t.Fatal(err)
		}
		m, err := c.Parse(root+"/"+n, data)
		if err != nil {
			t.Error(err)
		} else if !reflect.DeepEqual(m, ms[i]) {
			t.Errorf("%s: Load and the checker give two manifests", n)
		}
		bad := strings.Replace(string(data), "\nelement: ", "\nelement: Not-", 1)
		if bad == string(data) {
			t.Errorf("%s has no line element:", n)
		}
		_, err = c.Parse(n, []byte(bad))
		refusal(t, n, err, n, "element")
	}
}
