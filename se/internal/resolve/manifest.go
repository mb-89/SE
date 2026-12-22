// Package resolve reads the element manifests (DEC-U21) and publishes them as the value registry/manifests.
//
// Each element declares one manifest, a YAML file with template manifest/1 (MF1.1). It holds the element's commands
// with their places, its parameters, its sentinel rules and its help entries. A manifest is read strictly: an unknown field,
// a duplicate key, a second document or a broken rule is refused with cause, expectation and remedy (Q5).
//
// Each element's manifest built into SE is <element folder>/module.yaml (MOD1.3). testdata/example.yaml shows every field.
package resolve

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se"
	"se/internal/api"
	"se/internal/msg"
)

// Template is the template of a manifest.
const Template = "manifest/1"

// The places of a command (the stories' rule on places): the shell (se <name>), a session (/se:<name>) and the
// agent's tool.
const (
	PlaceShell   = "shell"
	PlaceSession = "session"
	PlaceTool    = "tool"
)

// Manifest is the manifest of one element.
type Manifest struct {
	Template   string      `yaml:"template" json:"-"`
	Element    string      `yaml:"element" json:"element"`
	Commands   []Command   `yaml:"commands" json:"commands"`
	Parameters []Parameter `yaml:"parameters" json:"parameters"`
	Sentinel   []Rule      `yaml:"sentinel" json:"sentinel"`
	Help       []Entry     `yaml:"help" json:"help"`
	// Errors are the errors that the module gives a person or an agent (ER1.0). Each has its help entry.
	Errors []Error `yaml:"errors,omitempty" json:"errors,omitempty"`
	// The module's place in the wiring (MOD1.2): its title, its outside things and proofs, and its ports.
	Title   string             `yaml:"title,omitempty" json:"title,omitempty"`
	Note    string             `yaml:"note,omitempty" json:"note,omitempty"`
	IO      []string           `yaml:"io,omitempty" json:"io,omitempty"`
	Proof   []string           `yaml:"proof,omitempty" json:"proof,omitempty"`
	Outside map[string]Outside `yaml:"outside,omitempty" json:"outside,omitempty"`
	Ports   map[string]Port    `yaml:"ports,omitempty" json:"ports,omitempty"`
	// What the module stores and where it leads (MOD1.5): its owned paths, and for a door its outside things.
	Owns []Own `yaml:"owns,omitempty" json:"owns,omitempty"`
	// Code are the package folders of the module, from se/ (MOD1.8): the scan checks that they open only its port.
	Code []string `yaml:"code,omitempty" json:"code,omitempty"`
	Door *Door    `yaml:"door,omitempty" json:"door,omitempty"`
	// Hooks are the module's hook duties (MOD1.7): rows of the hook table H; Agents its agent files, from its folder.
	Hooks  []Hook   `yaml:"hooks,omitempty" json:"hooks,omitempty"`
	Agents []string `yaml:"agents,omitempty" json:"agents,omitempty"`
	// Part says that the module has a part, Run(h module.Host), which the module host runs (MOD1.9.2).
	Part bool `yaml:"part,omitempty" json:"part,omitempty"`

	path string // the file's path in the repository
	hash string // the first 12 hex digits of the SHA-256 of the file
}

// Outside is an outside thing the module touches (AT1.5): what it is, the other modules that only read it, and the
// reason it has no door, where it has none (B5).
type Outside struct {
	What    string   `yaml:"what" json:"what"`
	Readers []string `yaml:"readers,omitempty" json:"readers,omitempty"`
	NoDoor  string   `yaml:"nodoor,omitempty" json:"nodoor,omitempty"`
}

// Own is a path the module owns (MOD1.5): a folder ends in /. Format is the format its files name (C41); Local
// keeps it out of Git; Items lets items/put write it for the module.
type Own struct {
	Path   string `yaml:"path" json:"path"`
	Format string `yaml:"format,omitempty" json:"format,omitempty"`
	Local  bool   `yaml:"local,omitempty" json:"local,omitempty"`
	Items  bool   `yaml:"items,omitempty" json:"items,omitempty"`
	// Remedy is the remedy of a refused items/put of the module outside its items paths (one per module).
	Remedy string `yaml:"remedy,omitempty" json:"remedy,omitempty"`
}

// Hook is one row of the hook table H (AB1.1, AB1.5, MOD1.7): on Event, for the tools that Matcher names ("" for
// all), Claude Code runs Command ({install} is the installation folder), or with Door posts the event to the local
// door.
type Hook struct {
	Event   string `yaml:"event" json:"event"`
	Matcher string `yaml:"matcher,omitempty" json:"matcher,omitempty"`
	Command string `yaml:"command,omitempty" json:"command,omitempty"`
	Door    bool   `yaml:"door,omitempty" json:"door,omitempty"`
}

// Door is what a door folder of se/internal/io/ declares (MOD1.5): the outside things it leads to, and its files
// that may run git, each with its reason (VC1.3 G3).
type Door struct {
	Leads []string          `yaml:"leads" json:"leads"`
	Git   map[string]string `yaml:"git,omitempty" json:"git,omitempty"`
}

// Port is one port of the module: its spec, its standard names (a reader may read more than one), the fields a
// reader relies on, and whether it may have no writer or responder (MOD1 D5).
type Port struct {
	Port     string   `yaml:"port" json:"port"`
	Name     Names    `yaml:"name" json:"name"`
	Relies   []string `yaml:"relies,omitempty" json:"relies,omitempty"`
	Optional bool     `yaml:"optional,omitempty" json:"optional,omitempty"`
}

// Names are a port's standard names: one name, or a list of them.
type Names []string

// UnmarshalYAML reads one name or a list.
func (n *Names) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind == yaml.SequenceNode {
		var l []string
		err := v.Decode(&l)
		*n = l
		return err
	}
	var one string
	if err := v.Decode(&one); err != nil {
		return err
	}
	*n = Names{one}
	return nil
}

// Command is one command: the words after `se`, its purpose (C5) and what it does in each place it declares.
type Command struct {
	Name     string            `yaml:"name" json:"name"`
	Purpose  string            `yaml:"purpose" json:"purpose"`
	Help     string            `yaml:"help,omitempty" json:"help,omitempty"`
	Places   map[string]string `yaml:"places" json:"places"`
	Request  string            `yaml:"request,omitempty" json:"request,omitempty"`
	Inputs   []Input           `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	Replaces []string          `yaml:"replaces,omitempty" json:"replaces,omitempty"`
	Needs    []string          `yaml:"needs,omitempty" json:"needs,omitempty"`
	// Reserved holds the conditions under which the command is a reserved act (F64, RG1.6): each maps an input to a
	// value, or to a prefix that ends in *. One condition met is enough.
	Reserved []map[string]string `yaml:"reserved,omitempty" json:"reserved,omitempty"`
	// NeedsAgent says that the typed /se:<name> needs the agent, its judgement or its context (AB6 T1). Commands
	// that need the agent go through the agent; others don't: they run before and without a model turn.
	NeedsAgent bool `yaml:"needs-agent,omitempty" json:"needs_agent,omitempty"`
}

// Input is one input of a command: a flag, or a positional argument.
type Input struct {
	Name       string   `yaml:"name" json:"name"`
	Type       string   `yaml:"type" json:"type"`
	Help       string   `yaml:"help" json:"help"`
	Required   bool     `yaml:"required,omitempty" json:"required,omitempty"`
	Positional bool     `yaml:"positional,omitempty" json:"positional,omitempty"`
	Values     []string `yaml:"values,omitempty" json:"values,omitempty"`
	Default    any      `yaml:"default,omitempty" json:"default,omitempty"`
}

// Parameter is one setting the element reads. Its schema is one CUE expression (ST1.8): the type, the allowed
// values, the range and, with the * mark, the default, such as `int & >=1 & <=120 | *5`.
type Parameter struct {
	Key    string `yaml:"key" json:"key"`
	Schema string `yaml:"schema" json:"schema"`
	Help   string `yaml:"help" json:"help"`
	// Core marks a setting of the core: it stays at the top of se.yaml. Every other setting sits under its module,
	// components.se.config.<module> (MOD1.13).
	Core bool `yaml:"core,omitempty" json:"core,omitempty"`
}

// The levels of a sentinel rule (PS3.1). off lets the action through, warn lets it through and tells the agent why,
// block refuses it.
const (
	LevelOff   = "off"
	LevelWarn  = "warn"
	LevelBlock = "block"
)

// Default gives the value SE uses when nobody sets the parameter: the * value of its schema. A schema that does not
// compile has none (nil); Load refuses it.
func (p Parameter) Default() any {
	sc, err := NewCompiler().Compile(p.Schema)
	if err != nil {
		return nil
	}
	return sc.Default()
}

// Levels gives the levels of a sentinel rule, weakest first.
func Levels() []string { return []string{LevelOff, LevelWarn, LevelBlock} }

// Rule is one sentinel rule a module brings: the actions it matches, the level it has when nobody sets
// guard.<name>, and the texts of its verdict. A rule without match is checked by the code of its module (the shell
// rules of SH1.1) or by a check before a push (a finding).
type Rule struct {
	Name  string    `yaml:"name" json:"name"`
	Help  string    `yaml:"help" json:"help"`
	Level string    `yaml:"level,omitempty" json:"level"`
	Match []Pattern `yaml:"match,omitempty" json:"match"`
	// Writes are the paths of the repository the rule guards against a write: a file, or a folder that ends in /.
	Writes      []Pattern `yaml:"writes,omitempty" json:"writes,omitempty"`
	Expectation string    `yaml:"expectation" json:"expectation"`
	Remedy      string    `yaml:"remedy" json:"remedy"`
	// Flow is what the rule has instead in a project that se-flow manages (state.Flow).
	Flow *InFlow `yaml:"flow,omitempty" json:"flow,omitempty"`
}

// InFlow is the level (none: the rule's own) and the texts of a sentinel rule in a project that se-flow manages.
type InFlow struct {
	Level       string `yaml:"level,omitempty" json:"level,omitempty"`
	Expectation string `yaml:"expectation" json:"expectation"`
	Remedy      string `yaml:"remedy" json:"remedy"`
}

// Pattern is one match pattern of a sentinel rule and the cause the verdict gives when it matches. The syntax is
// that of se/internal/process/guards/line (Match): the program, then its words. The first word is the subcommand (after
// git's own options); each later word comes in that order anywhere after it, case aside. `*` is any word that is no
// option, `+*` one that starts with +, `*/<word>` one that ends in it. A long option also matches a start of it longer than half of it. `-c <key>`
// before the subcommand is a setting of git's (-c, --config-env, the GIT_CONFIG_* variables). {dev} is the default
// branch and {release} the release branch: the pattern matches when the command writes that branch. In a cause or a
// remedy, {args} stands for the words of the command after those of the match. Remedy is the pattern's own remedy,
// where the rule's does not fit.
type Pattern struct {
	Pattern string `yaml:"pattern" json:"pattern"`
	Cause   string `yaml:"cause" json:"cause"`
	Remedy  string `yaml:"remedy,omitempty" json:"remedy,omitempty"`
}

// Error is one error of a module: its ID <module>.<what>, what is wrong, and what helps.
type Error struct {
	ID          string `yaml:"id" json:"id"`
	Description string `yaml:"description" json:"description"`
	Remedy      string `yaml:"remedy" json:"remedy"`
}

// Entry is one help entry: a glossary term, a guidance topic or the help of a finding's rule (topic: the rule id,
// EX1.1 H7), or (in the published value) a command, a parameter, a guard or an error.
type Entry struct {
	Topic string   `yaml:"topic" json:"topic"`
	Kind  string   `yaml:"kind" json:"kind"`
	Text  string   `yaml:"text" json:"text"`
	See   []string `yaml:"see,omitempty" json:"see,omitempty"`
}

// Path gives the manifest's path in the repository.
func (m *Manifest) Path() string { return m.path }

// Hash gives the first 12 hex digits of the SHA-256 of the manifest's file.
func (m *Manifest) Hash() string { return m.hash }

// Builtin gives the manifests built into SE and the module root they are below (MOD1.3).
func Builtin() (fs.FS, string) { return se.Modules(), "se" }

// Files gives the manifest files in fsys, sorted: each *.yaml at the top and each module.yaml of an element folder.
func Files(fsys fs.FS) []string {
	var names []string
	for _, p := range []string{"*.yaml", "*/*/module.yaml", "*/*/*/module.yaml"} {
		m, _ := fs.Glob(fsys, p) // the patterns are valid, so Glob cannot fail
		names = append(names, m...)
	}
	slices.Sort(names)
	return names
}

const (
	expectation = "a manifest of template " + Template + " as se/internal/resolve/manifest.go describes it"
	example     = "se/internal/resolve/testdata/example.yaml"
)

var (
	idPattern      = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	commandPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*( [a-z][a-z0-9-]*)*$`)
	keyPattern     = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z0-9][a-z0-9-]*)*$`)
	errorPattern   = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)
	requestPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*/[a-z][a-z0-9-]*$`)
)

// problems collects the broken rules of one file and gives them as one refusal.
type problems struct {
	path  string
	id    string // the ID of the first problem that has one
	list  []string
	fixes []string
}

// addID adds a problem that has the ID of a refusal (the IDs of a parameter schema).
func (p *problems) addID(id, field, cause, remedy string) {
	if p.id == "" {
		p.id = id
	}
	p.add(field, cause, remedy)
}

func (p *problems) add(field, cause, remedy string) {
	p.list = append(p.list, field+": "+cause)
	if !slices.Contains(p.fixes, remedy) {
		p.fixes = append(p.fixes, remedy)
	}
}

func (p *problems) err() error {
	if len(p.list) == 0 {
		return nil
	}
	return &msg.Refusal{
		ID:          p.id,
		Cause:       p.path + ": " + strings.Join(p.list, "; "),
		Expectation: expectation,
		Remedy:      strings.Join(p.fixes, "; ") + " (see " + example + ")",
	}
}

func (p *problems) text(field, v string) {
	if strings.TrimSpace(v) == "" {
		p.add(field, "is missing or empty", "give "+field+" a text")
	}
}

// level checks the level v of the sentinel rule at field.
func (p *problems) level(field, v string) {
	if !slices.Contains(Levels(), v) {
		p.add(field+".level", fmt.Sprintf("%q is not off, warn or block", v),
			"give level off, warn or block, or leave it out for block")
	}
}

func (p *problems) pattern(field, v string, re *regexp.Regexp, form string) {
	if !re.MatchString(v) {
		p.add(field, fmt.Sprintf("%q is not %s", v, form), "write "+field+" as "+form)
	}
}

func (p *problems) once(field, v string, seen map[string]bool) {
	if seen[v] {
		p.add(field, fmt.Sprintf("%q is declared twice", v), "declare "+v+" once")
	}
	seen[v] = true
}

// types are the types of an input and a parameter.
func types() []string { return []string{"text", "bool", "int", "number", "list", "any"} }

// value checks the type of a declared type, and that a default fits it and its values.
func (p *problems) value(field, typ string, def any, values []string) {
	if !slices.Contains(types(), typ) {
		p.add(field+".type", fmt.Sprintf("%q is no type", typ), "give one of "+strings.Join(types(), ", "))
		return
	}
	if def == nil {
		return
	}
	fits := true
	switch typ {
	case "text":
		_, fits = def.(string)
	case "bool":
		_, fits = def.(bool)
	case "int":
		_, fits = def.(int)
	case "number":
		_, isInt := def.(int)
		_, isFloat := def.(float64)
		fits = isInt || isFloat
	case "list":
		_, fits = def.([]any)
	}
	if !fits {
		p.add(field+".default", fmt.Sprintf("%v is no %s", def, typ), "give a default of type "+typ)
	}
	if len(values) > 0 && !slices.Contains(values, fmt.Sprint(def)) {
		p.add(field+".default", fmt.Sprintf("%v is not one of the values %v", def, values), "give a default from values")
	}
}

// Parse reads one manifest. path is the file's path in the repository; it names the file in a refusal.
func Parse(path string, data []byte) (*Manifest, error) {
	p := &problems{path: path}
	dec := yaml.NewDecoder(bytes.NewReader(bytes.ReplaceAll(data, []byte("{cockpit}"), []byte(api.Cockpit))))
	dec.KnownFields(true)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		cause := api.YAMLCause(err)
		if errors.Is(err, io.EOF) {
			cause = "the file is empty"
		}
		p.add("the file", cause, "remove or correct the field the line names")
		return nil, p.err()
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		p.add("the file", "holds a second document", "keep one document in the file; remove the line ---")
		return nil, p.err()
	}
	sum := sha256.Sum256(data)
	m.path, m.hash = path, hex.EncodeToString(sum[:])[:12]
	m.check(p)
	if err := p.err(); err != nil {
		return nil, err
	}
	return &m, nil
}

// check checks the rules of the format inside one manifest. A sentinel rule without level gets block.
func (m *Manifest) check(p *problems) {
	if m.Template != Template {
		p.add("template", fmt.Sprintf("%q is not %s", m.Template, Template), "write template: "+Template)
	}
	p.pattern("element", m.Element, idPattern, "a module's name (a-z, 0-9, -)")
	for _, name := range slices.Sorted(maps.Keys(m.Ports)) {
		pt := m.Ports[name]
		f := "ports." + name
		p.pattern(f, name, idPattern, "a port's local name (a-z, 0-9, -)")
		if _, cause := msg.ParsePort(pt.Port, pt.Relies); cause != "" {
			p.add(f+".port", cause, `write "out <type>", "in <type>", "answer <asks> <answers>" or "call <asks> <answers>"`)
		}
		if len(pt.Name) == 0 {
			p.add(f+".name", "is missing", "give the port its standard name of the catalog")
		}
	}
	seen := map[string]bool{}
	for i, c := range m.Commands {
		f := fmt.Sprintf("commands[%d]", i)
		p.pattern(f+".name", c.Name, commandPattern, "the words after se, in lower case")
		p.once(f+".name", c.Name, seen)
		p.text(f+".purpose", c.Purpose)
		if len(c.Places) == 0 {
			p.add(f+".places", "is missing", "give at least one place: shell, session or tool")
		}
		for place, does := range c.Places {
			if !slices.Contains([]string{PlaceShell, PlaceSession, PlaceTool}, place) {
				p.add(f+".places", fmt.Sprintf("%q is no place", place), "use the places shell, session and tool")
			}
			p.text(f+".places."+place, does)
		}
		if c.Request != "" {
			p.pattern(f+".request", c.Request, requestPattern, "a standard name of contracts.cue, like cfg/set")
		}
		_, inSession := c.Places[PlaceSession]
		switch { // AB6 T1: commands that need the agent go through the agent; others don't
		case c.NeedsAgent && !inSession:
			p.add(f+".needs-agent", "is set on a command with no session place",
				"remove needs-agent, or declare the place session; only a typed /se: command goes through the agent")
		case inSession && !c.NeedsAgent && c.Request == "":
			p.add(f+".request", "is missing on a session command that runs without the agent",
				"give the request it sends, or set needs-agent: true when the command needs the agent")
		}
		inputs := map[string]bool{}
		for j, in := range c.Inputs {
			g := fmt.Sprintf("%s.inputs[%d]", f, j)
			p.pattern(g+".name", in.Name, idPattern, "a flag name (a-z, 0-9, -)")
			p.once(g+".name", in.Name, inputs)
			p.text(g+".help", in.Help)
			p.value(g, in.Type, in.Default, in.Values)
		}
		for j, cond := range c.Reserved {
			g := fmt.Sprintf("%s.reserved[%d]", f, j)
			if len(cond) == 0 {
				p.add(g, "is empty", "name the inputs and the values that make the command a reserved act")
			}
			for _, in := range slices.Sorted(maps.Keys(cond)) {
				if !inputs[in] {
					p.add(g, fmt.Sprintf("%q is no input of the command", in), "name an input the command declares")
				}
			}
		}
	}
	keys := map[string]bool{}
	schemas := NewCompiler()
	for i, prm := range m.Parameters {
		f := fmt.Sprintf("parameters[%d]", i)
		p.pattern(f+".key", prm.Key, keyPattern, "words joined by dots, like workers.cap")
		if strings.HasPrefix(prm.Key, "guard.") {
			p.add(f+".key", prm.Key+" starts with guard.", "declare it under sentinel, without guard.")
		}
		p.once(f+".key", prm.Key, keys)
		p.text(f+".help", prm.Help)
		if _, err := schemas.Compile(prm.Schema); err != nil {
			var se *SchemaError
			id := IDParamSchema
			if errors.As(err, &se) {
				id = se.ID
			}
			p.addID(id, f+".schema", err.Error(), "give the schema as one CUE expression with a * default, like int & >=1 & <=120 | *5")
		}
	}
	for i := range m.Sentinel {
		r := &m.Sentinel[i]
		f := fmt.Sprintf("sentinel[%d]", i)
		if strings.HasPrefix(r.Name, "guard.") {
			p.add(f+".name", r.Name+" starts with guard.", "leave out guard.; the setting key adds it")
		} else {
			p.pattern(f+".name", r.Name, keyPattern, "words joined by dots, like git.force-push")
		}
		p.once(f+".name", "guard."+r.Name, keys)
		p.text(f+".help", r.Help)
		if r.Level == "" {
			r.Level = LevelBlock
		}
		p.level(f, r.Level)
		if r.Flow != nil {
			p.level(f+".flow", cmp.Or(r.Flow.Level, r.Level))
			p.text(f+".flow.expectation", r.Flow.Expectation)
			p.text(f+".flow.remedy", r.Flow.Remedy)
		}
		for j, pt := range slices.Concat(r.Match, r.Writes) {
			g := fmt.Sprintf("%s.match[%d]", f, j)
			p.text(g+".pattern", pt.Pattern)
			p.text(g+".cause", pt.Cause)
		}
		p.text(f+".expectation", r.Expectation)
		p.text(f+".remedy", r.Remedy)
	}
	ids := map[string]bool{}
	for i, e := range m.Errors {
		f := fmt.Sprintf("errors[%d]", i)
		p.pattern(f+".id", e.ID, errorPattern, "<module>.<what> (a-z, 0-9, -)")
		p.once(f+".id", e.ID, ids)
		if word, _, _ := strings.Cut(e.ID, "."); !slices.Contains(m.words(), word) {
			p.add(f+".id", fmt.Sprintf("%q starts with no word of the module", e.ID), "start it with one of "+strings.Join(m.words(), ", "))
		}
		p.text(f+".description", e.Description)
		p.text(f+".remedy", e.Remedy)
	}
	for i, e := range m.Help {
		f := fmt.Sprintf("help[%d]", i)
		p.text(f+".topic", e.Topic)
		if e.Kind != "term" && e.Kind != "topic" && e.Kind != "rule" {
			p.add(f+".kind", fmt.Sprintf("%q is not term, topic or rule", e.Kind),
				"give kind term, topic or rule; a command, a parameter and a sentinel rule have their entry already")
		}
		p.text(f+".text", e.Text)
	}
}

// words gives the words that start the IDs of the module's errors: its element name, and the last folder of each path of
// its code. So se is the word of the shell alone, whose code is cmd/se.
func (m *Manifest) words() []string {
	out := []string{m.Element}
	for _, c := range m.Code {
		out = append(out, path.Base(c))
	}
	return out
}

// Load reads every manifest *.yaml at the top of fsys and checks them together: an element, a command, a
// parameter key, a sentinel rule or an error is declared once over all manifests, and each `see` names a command. root is the folder
// of fsys in the repository; it starts the path of each manifest.
func Load(fsys fs.FS, root string) ([]*Manifest, error) {
	names := Files(fsys)
	var ms []*Manifest
	var errs []error
	for _, n := range names { // Files gives them sorted
		p := path.Join(root, n)
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			errs = append(errs, &msg.Refusal{Cause: p + ": " + err.Error(), Expectation: "a readable file",
				Remedy: "check the file's permissions"})
			continue
		}
		m, err := Parse(p, data)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ms = append(ms, m)
	}
	owner := map[string]string{} // what is declared -> the path of the manifest that declares it
	clash := func(m *Manifest, what, name string) {
		key := what + " " + name
		if first, ok := owner[key]; ok {
			errs = append(errs, &msg.Refusal{
				Cause:       fmt.Sprintf("%s: the %s %q is declared in %s too", m.path, what, name, first),
				Expectation: "each element, command, parameter, sentinel rule and error is declared in one manifest",
				Remedy:      fmt.Sprintf("keep the %s %q in one of the two manifests", what, name),
			})
			return
		}
		owner[key] = m.path
	}
	for _, m := range ms {
		clash(m, "element", m.Element)
		for _, c := range m.Commands {
			clash(m, "command", c.Name)
		}
		for _, prm := range m.Parameters {
			clash(m, "key", prm.Key)
		}
		for _, r := range m.Sentinel {
			clash(m, "key", "guard."+r.Name)
		}
		for _, e := range m.Errors {
			clash(m, "error", e.ID)
		}
	}
	for _, m := range ms {
		for _, e := range m.Help {
			for _, s := range e.See {
				if _, ok := owner["command "+s]; !ok {
					errs = append(errs, &msg.Refusal{
						Cause:       fmt.Sprintf("%s: the help entry %q sees %q, and no manifest declares that command", m.path, e.Topic, s),
						Expectation: "each command a help entry sees is declared in a manifest",
						Remedy:      "correct the command's name, or declare the command",
					})
				}
			}
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return ms, nil
}

// Items gives the item of each manifest: the value registry/manifests. The fields hold element, commands,
// parameters, sentinel and help. help holds one entry per command, parameter, sentinel rule and error, then the manifest's
// own entries. No list is null.
func Items(ms []*Manifest) []*msg.Item {
	var out []*msg.Item
	for _, m := range ms {
		c := *m
		c.Commands = orEmpty(c.Commands)
		c.Parameters = orEmpty(c.Parameters)
		c.Sentinel = orEmpty(c.Sentinel)
		for i := range c.Sentinel {
			c.Sentinel[i].Match = orEmpty(c.Sentinel[i].Match)
		}
		c.Help = []Entry{}
		for _, cmd := range m.Commands {
			text := cmd.Help
			if text == "" {
				text = cmd.Purpose
			}
			c.Help = append(c.Help, Entry{Topic: cmd.Name, Kind: "command", Text: text})
		}
		for _, prm := range m.Parameters {
			c.Help = append(c.Help, Entry{Topic: prm.Key, Kind: "parameter", Text: prm.Help})
		}
		for _, r := range m.Sentinel {
			c.Help = append(c.Help, Entry{Topic: "guard." + r.Name, Kind: "guard", Text: r.Help})
		}
		for _, e := range m.Errors {
			c.Help = append(c.Help, Entry{Topic: e.ID, Kind: "error", Text: e.Description + " Remedy: " + e.Remedy + "."})
		}
		c.Help = append(c.Help, m.Help...)
		b, _ := json.Marshal(c) // plain data; it cannot fail
		var fields map[string]any
		_ = json.Unmarshal(b, &fields)
		out = append(out, &msg.Item{
			Type: "item", V: msg.Version("item"),
			Path:     m.path,
			Template: Template,
			Hash:     m.hash,
			Fields:   fields,
		})
	}
	return out
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// Value reads the manifests of fsys and gives the value registry/manifests.
func Value(fsys fs.FS, root string) ([]*msg.Item, error) {
	ms, err := Load(fsys, root)
	if err != nil {
		return nil, err
	}
	return Items(ms), nil
}
