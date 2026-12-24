package resolve_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"se/internal/errid"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/resolve"
)

// minimal is the smallest manifest that loads. The tests change it to break one rule at a time.
const minimal = `template: manifest/1
element: sample
short: smp
commands:
  - name: sample run
    purpose: run the sample
    places:
      shell: runs it
`

func example(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// refusal checks that err is a refusal with cause, expectation and remedy, and that its text holds each want.
func refusal(t *testing.T, name string, err error, want ...string) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Errorf("%s: got %v, want a refusal", name, err)
		return
	}
	if r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Errorf("%s: the refusal lacks cause, expectation or remedy: %+v", name, r)
	}
	for _, w := range want {
		if !strings.Contains(r.Error(), w) {
			t.Errorf("%s: the refusal does not name %q: %v", name, w, r)
		}
	}
}

// M1, the card's test: every element's manifest loads.
func TestEveryManifestLoads(t *testing.T) {
	fsys, root := resolve.Builtin()
	if fsys == nil {
		t.Fatal("Builtin gives no manifests")
	}
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatalf("the built-in manifests do not load: %v", err)
	}
	if len(ms) == 0 {
		t.Fatal("no built-in manifest")
	}
	names := resolve.Files(fsys)
	if len(ms) != len(names) {
		t.Errorf("%d manifests loaded from %d files", len(ms), len(names))
	}
	for _, m := range ms {
		if !strings.HasPrefix(m.Path(), root+"/") || m.Template != resolve.Template {
			t.Errorf("%s: path or template wrong: %q", m.Path(), m.Template)
		}
	}
	m, err := resolve.Parse("testdata/example.yaml", example(t))
	if err != nil {
		t.Fatalf("the example does not load: %v", err)
	}
	if len(m.Commands) != 2 || len(m.Parameters) != 2 || len(m.Rules) != 3 || len(m.Help) != 2 {
		t.Errorf("the example lost entries: %+v", m)
	}
	if m.Rules[2].Level != "block" || len(m.Rules[2].Match) != 1 {
		t.Errorf("the sentinel rule of the example: %+v, want level block and one pattern", m.Rules[2])
	}
}

// M2, the card's test: an unknown field is refused, at every level of the manifest.
func TestUnknownFieldIsRefused(t *testing.T) {
	base := string(example(t))
	cases := map[string][2]string{
		"top":       {"element: sample\n", "element: sample\nowner: Settings\n"},
		"command":   {"    purpose: list the samples\n", "    purpose: list the samples\n    kind: tool\n"},
		"place":     {"      shell: prints the list\n", "      shell: prints the list\n      web: shows it\n"},
		"input":     {"        help: show the changes and write nothing\n", "        help: show the changes and write nothing\n        short: d\n"},
		"parameter": {"    help: the most samples that run at once\n", "    help: the most samples that run at once\n    scope: project\n"},
		"rule":      {"    remedy: run se sample run without --delete\n", "    remedy: run se sample run without --delete\n    refuses: x\n"},
		"help":      {"    kind: topic\n", "    kind: topic\n    link: book/3.md\n"},
	}
	for name, c := range cases {
		if !strings.Contains(base, c[0]) {
			t.Fatalf("%s: the example has no %q", name, c[0])
		}
		data := strings.Replace(base, c[0], c[1], 1)
		field := strings.Fields(strings.TrimPrefix(c[1], c[0]))[0]
		field = strings.TrimSuffix(field, ":")
		_, err := resolve.Parse("x.yaml", []byte(data))
		refusal(t, name, err, "x.yaml", field)
	}
}

// M3: a manifest that breaks a rule of the format is refused and the refusal names the rule's field.
func TestBrokenRuleIsRefused(t *testing.T) {
	cases := []struct{ name, old, new, want string }{
		{"template", "manifest/1", "component/1", "template"},
		{"no element", "element: sample\n", "", "element"},
		{"element with a space", "element: sample", "element: Sample Thing", "element"},
		{"no purpose", "    purpose: run the sample\n", "", "purpose"},
		{"no places", "    places:\n      shell: runs it\n", "", "places"},
		{"unknown place", "      shell: runs it", "      browser: runs it", "browser"},
		{"empty place", "      shell: runs it", "      shell: \"\"", "shell"},
		{"command twice", "", "  - name: sample run\n    purpose: again\n    places:\n      shell: runs it\n", "sample run"},
		{"bad input type", "", "    inputs:\n      - {name: n, type: step-id, help: h}\n", "step-id"},
		{"input without help", "", "    inputs:\n      - {name: n, type: text}\n", "help"},
		{"default not a value", "", "    inputs:\n      - {name: n, type: text, help: h, values: [a, b], default: c}\n", "values"},
		{"parameter without schema", "", "parameters:\n  - {key: sample.cap, help: h}\n", "schema"},
		{"parameter schema without default", "", "parameters:\n  - {key: sample.cap, schema: int & >=1, help: h}\n", "default"},
		{"parameter schema that does not compile", "", "parameters:\n  - {key: sample.cap, schema: 'int & >= | *1', help: h}\n", "compile"},
		{"parameter with the old type", "", "parameters:\n  - {key: sample.cap, type: int, schema: int | *1, help: h}\n", "type"},
		{"parameter twice", "", "parameters:\n  - {key: a.b, schema: int | *1, help: h}\n  - {key: a.b, schema: int | *2, help: h}\n", "a.b"},
		{"rule without remedy", "", "rules:\n  - {id: smp-009, name: sample.g, doors: [command], level: block, description: d, expects: e}\n", "remedy"},
		{"rule pattern without cause", "", "rules:\n  - {id: smp-009, name: sample.g, doors: [command], level: block, description: d, match: [{pattern: rm}], expects: e, remedy: r}\n", "cause"},
		{"rule level", "", "rules:\n  - {id: smp-009, name: sample.g, doors: [command], description: d, level: on, expects: e, remedy: r}\n", "level"},
		{"rule refuses", "", "rules:\n  - {id: smp-009, name: sample.g, doors: [command], level: block, description: d, refuses: [rm], expects: e, remedy: r}\n", "refuses"},
		{"help kind", "", "help:\n  - {topic: t, kind: command, text: x}\n", "kind"},
		{"help without text", "", "help:\n  - {topic: t, kind: term}\n", "text"},
		{"two documents", "", "---\ntemplate: manifest/1\n", "document"},
		{"duplicate key", "", "element: other\n", "element"},
		{"not YAML", "template: manifest/1", "template: [manifest/1", "x.yaml"},
	}
	for _, c := range cases {
		data := minimal + c.new
		if c.old != "" {
			if !strings.Contains(minimal, c.old) {
				t.Fatalf("%s: the minimal manifest has no %q", c.name, c.old)
			}
			data = strings.Replace(minimal, c.old, c.new, 1)
		}
		_, err := resolve.Parse("x.yaml", []byte(data))
		refusal(t, c.name, err, c.want)
	}
	if _, err := resolve.Parse("x.yaml", []byte(minimal)); err != nil {
		t.Errorf("the minimal manifest does not load: %v", err)
	}
}

// M4: the manifests are checked together. A command, a key or an element in two manifests is refused, and so is a
// help entry that sees a command no manifest has.
func TestClashIsRefused(t *testing.T) {
	other := func(element, extra string) string {
		return "template: manifest/1\nelement: " + element + "\n" + extra
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"command", map[string]string{"a.yaml": minimal, "b.yaml": other("other", "commands:\n  - {name: sample run, purpose: p, places: {tool: t}}\n")}, "sample run"},
		{"parameter", map[string]string{"a.yaml": minimal + "parameters:\n  - {key: k.x, schema: int | *1, help: h}\n", "b.yaml": other("other", "parameters:\n  - {key: k.x, schema: int | *1, help: h}\n")}, "k.x"},
		{"sentinel rule", map[string]string{"a.yaml": minimal + "rules:\n  - {id: smp-009, name: sample.g, doors: [command], level: block, description: d, expects: e, remedy: r}\n", "b.yaml": other("other", "rules:\n  - {id: smp-009, name: sample.g, doors: [command], level: block, description: d, expects: e, remedy: r}\n")}, "sample.g"},
		{"element", map[string]string{"a.yaml": minimal, "b.yaml": other("sample", "")}, "sample"},
		{"see", map[string]string{"a.yaml": minimal + "help:\n  - {topic: t, kind: term, text: x, see: [sample walk]}\n"}, "sample walk"},
		{"broken file", map[string]string{"a.yaml": minimal, "b.yaml": "template: manifest/1\nowner: x\n"}, "b.yaml"},
	}
	for _, c := range cases {
		fsys := fstest.MapFS{}
		for n, d := range c.files {
			fsys[n] = &fstest.MapFile{Data: []byte(d)}
		}
		_, err := resolve.Load(fsys, "root")
		refusal(t, c.name, err, c.want)
	}
	fsys := fstest.MapFS{
		"a.yaml":    {Data: []byte(minimal + "help:\n  - {topic: t, kind: term, text: x, see: [other go]}\n")},
		"b.yaml":    {Data: []byte(other("other", "commands:\n  - {name: other go, purpose: p, places: {tool: t}}\n"))},
		"README.md": {Data: []byte("not a manifest")},
	}
	ms, err := resolve.Load(fsys, "root")
	if err != nil || len(ms) != 2 {
		t.Errorf("a see across manifests: %d manifests, %v", len(ms), err)
	}
}

// ER1.7: an entry of the register has the short name of its module and a number, a name, both texts and a level. Load refuses an
// entry that two manifests declare, and a short name that two modules have; it names both.
func TestManifestErrors(t *testing.T) {
	const whole = "rules:\n  - {id: smp-001, name: sample.a, description: d, remedy: r, level: error, fixed: f}\n"
	if _, err := resolve.Parse("x.yaml", []byte(minimal+whole+"gone: [2]\n")); err != nil {
		t.Errorf("a whole entry: %v", err)
	}
	for name, c := range map[string]struct{ old, new, want string }{
		"the prefix of another module": {"smp-001", "vlv-001", "vlv-001"},
		"no number":                    {"smp-001", "smp.a", "rules[0].id"},
		"no name":                      {"name: sample.a, ", "", "rules[0].name"},
		"a capital":                    {"sample.a", "sample.Bad", "sample.Bad"},
		"no description":               {"description: d", `description: ""`, "rules[0].description"},
		"no remedy":                    {"remedy: r", `remedy: ""`, "rules[0].remedy"},
		"no level":                     {"level: error, ", "", "rules[0].level"},
		"another level":                {"level: error", "level: loud", "rules[0].level"},
		"an ID twice":                  {"fixed: f}\n", "fixed: f}\n  - {id: smp-001, name: sample.b, description: d, remedy: r, level: info}\n", "rule IDs"},
		"a name twice":                 {"fixed: f}\n", "fixed: f}\n  - {id: smp-002, name: sample.a, description: d, remedy: r, level: info}\n", "rule names"},
	} {
		_, err := resolve.Parse("x.yaml", []byte(minimal+strings.Replace(whole, c.old, c.new, 1)))
		refusal(t, name, err, c.want)
	}
	for name, short := range map[string]string{"no short name": "", "one letter": "short: s\n", "six letters": "short: sample\n", "a digit": "short: s1\n"} {
		_, err := resolve.Parse("x.yaml", []byte(strings.Replace(minimal, "short: smp\n", short, 1)))
		refusal(t, name, err, "short")
	}
	two := func(b string) error {
		_, err := resolve.Load(fstest.MapFS{"a.yaml": {Data: []byte(minimal + whole)}, "b.yaml": {Data: []byte("template: manifest/1\nelement: tank\n" + b)}}, "root")
		return err
	}
	refusal(t, "a short name twice", two("short: smp\n"), "smp", "root/a.yaml", "root/b.yaml")
	refusal(t, "an entry twice", two("short: tnk\n"+whole), "smp-001", "root/a.yaml")
}

// M5: the item of a manifest carries its path, template, hash and fields, and one help entry per command,
// parameter and guard before the extra entries.
func TestItemCarriesTheManifest(t *testing.T) {
	data := example(t)
	fsys := fstest.MapFS{"sample.yaml": {Data: data}}
	ms, err := resolve.Load(fsys, "se/internal/resolve/testdata")
	if err != nil {
		t.Fatal(err)
	}
	items := resolve.Items(ms)
	if len(items) != 1 {
		t.Fatalf("%d items, want 1", len(items))
	}
	it := items[0]
	if it.Path != "se/internal/resolve/testdata/sample.yaml" || it.Template != resolve.Template || len(it.Hash) != 12 {
		t.Errorf("path %q, template %q, hash %q", it.Path, it.Template, it.Hash)
	}
	if err := kit.Check(t, it); err != nil {
		t.Errorf("the item breaks a rule of its type: %v", err)
	}
	if it.Fields["element"] != "sample" {
		t.Errorf("element %v", it.Fields["element"])
	}
	cmds, _ := it.Fields["commands"].([]any)
	if len(cmds) != 2 {
		t.Fatalf("commands %v", it.Fields["commands"])
	}
	first, _ := cmds[0].(map[string]any)
	places, _ := first["places"].(map[string]any)
	if first["name"] != "sample run" || len(places) != 3 || first["request"] != "sample/run" {
		t.Errorf("first command %v", first)
	}
	rules, _ := it.Fields["rules"].([]any)
	if r, _ := rules[2].(map[string]any); len(rules) != 3 || r["level"] != "block" {
		t.Errorf("rules %v", rules)
	}
	help, _ := it.Fields["help"].([]any)
	var got []string
	for _, h := range help {
		e, _ := h.(map[string]any)
		got = append(got, e["kind"].(string)+" "+e["topic"].(string))
		if e["text"] == "" || e["text"] == nil {
			t.Errorf("help entry %v has no text", e)
		}
	}
	want := []string{"command sample run", "command sample list", "parameter sample.cap", "parameter sample.mode",
		"rule smp-001", "error smp-003", "rule smp-004", "term sample", "topic running samples"}
	if !slices.Equal(got, want) {
		t.Errorf("help entries %v, want %v", got, want)
	}
	b, _ := json.Marshal(it.Fields)
	if !strings.Contains(string(b), `"text":"Runs the sample over every item.`) {
		t.Errorf("a command's entry does not take its help text: %s", b)
	}
	edited := fstest.MapFS{"sample.yaml": {Data: append(data, '\n', '#')}}
	ms2, _ := resolve.Load(edited, "x")
	if resolve.Items(ms2)[0].Hash == it.Hash {
		t.Error("an edit keeps the hash")
	}
}

// M6: each manifest names a module of the wiring and only requests of contracts.cue that list the command.
func TestManifestsMatchContracts(t *testing.T) {
	instances := hubkit.Contracts(t).Wiring.Instances()
	cb, err := hubkit.ContractsJSON(t), error(nil)
	if err != nil {
		t.Fatal(err)
	}
	var contracts struct {
		Requests map[string]struct{ Commands []string } `json:"requests"`
	}
	if err := json.Unmarshal(cb, &contracts); err != nil {
		t.Fatal(err)
	}
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		if !slices.Contains(instances, m.Element) && m.Door == nil { // a door is no module of the wiring (MOD1.5)
			t.Errorf("%s: element %q is no module of the wiring", m.Path(), m.Element)
		}
		for _, c := range m.Commands {
			if c.Request == "" {
				continue
			}
			r, ok := contracts.Requests[c.Request]
			if !ok || !slices.Contains(r.Commands, c.Name) {
				t.Errorf("%s: command %q: request %q does not list it in contracts.cue", m.Path(), c.Name, c.Request)
			}
		}
	}
}

// Y1 of RG1.6: a reserved condition names inputs of its command and is not empty; the example carries one.
func TestReservedIsReadStrictly(t *testing.T) {
	for _, c := range []struct{ name, add, want string }{
		{"no such input", "    reserved:\n      - nothing: x\n", "nothing"},
		{"empty", "    reserved:\n      - {}\n", "reserved"},
	} {
		_, err := resolve.Parse("x.yaml", []byte(minimal+c.add))
		refusal(t, c.name, err, c.want)
	}
	m, err := resolve.Parse("testdata/example.yaml", example(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Commands[0].Reserved) == 0 {
		t.Error("testdata/example.yaml has no reserved condition")
	}
}

// ST1.8 T1 and T2: the refusal of a schema carries the ID of its rule.
func TestParameterSchemaRefusalIDs(t *testing.T) {
	for _, c := range []struct {
		schema string
		id     errid.ID
	}{
		{"int & >=1", errid.SettingsParamNoDefault},
		{"'int & >= | *1'", errid.SettingsParamSchema},
	} {
		_, err := resolve.Parse("x.yaml", []byte(minimal+"parameters:\n  - {key: sample.cap, schema: "+c.schema+", help: h}\n"))
		var r *msg.Refusal
		if !errors.As(err, &r) || r.ID != c.id {
			t.Errorf("%s: %v; want a refusal with the ID %s", c.schema, err, c.id)
		}
	}
}

// Q11: a process reads the built-in manifests once, and what a caller does with its answer reaches no other caller.
func TestTheBuiltinManifestsAreReadOnce(t *testing.T) {
	fsys, root := resolve.Builtin()
	first, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	was, _ := json.Marshal(first)
	resolve.Items(first)
	own := first[0]
	first[0] = nil
	again, err := resolve.Load(fsys, root)
	if err != nil || again[0] != own {
		t.Errorf("a second read, or the change of a caller: %v %v", again[0], err)
	}
	if now, _ := json.Marshal(again); !bytes.Equal(was, now) {
		t.Error("Items changed the manifests that it was given")
	}
	other := fstest.MapFS{"internal/a/module.yaml": {Data: []byte("template: manifest/1\nelement: a\n")}}
	if ms, err := resolve.Load(other, root); err != nil || len(ms) != 1 || ms[0].Element != "a" {
		t.Errorf("the files of another place: %v %v", ms, err)
	}
}
