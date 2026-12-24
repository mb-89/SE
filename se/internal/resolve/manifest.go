// Package resolve reads the element manifests (DEC-U21) and publishes them as the value registry/manifests.
//
// Each element declares one manifest, a YAML file with template manifest/1 (MF1.1). It holds the element's commands
// with their places, its parameters, its sentinel rules and its help entries. A manifest is read strictly: an unknown field,
// a duplicate key, a second document or a broken rule is refused with cause, expectation and remedy (Q5). The rules are the
// CUE definition #Module (manifest.cue, module.go).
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
	"path"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"se"
	"se/internal/api"
	"se/internal/errid"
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
	// Short is the prefix of all that the module registers. No other module has it (ER1.7).
	Short string `yaml:"short" json:"short"`
	// Errors is the register of the module. Each entry has its help entry. Gone are the numbers that no entry has any more.
	Errors []Error `yaml:"errors,omitempty" json:"errors,omitempty"`
	Gone   []int   `yaml:"gone,omitempty" json:"gone,omitempty"`
	// From is the first number of the module; 0 is 1.
	From int `yaml:"from,omitempty" json:"from,omitempty"`
	// The module's place in the wiring (MOD1.2): its title, its outside things and proofs, and its ports.
	Title   string             `yaml:"title,omitempty" json:"title,omitempty"`
	Note    string             `yaml:"note,omitempty" json:"note,omitempty"`
	IO      Things             `yaml:"io,omitempty" json:"io,omitempty"` // each outside thing that it touches, and what for (gate)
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
	// Apart are the names of more parts of the module. Each runs in a program of its own, so no fault of another part holds it.
	Apart []string `yaml:"apart,omitempty" json:"apart,omitempty"`

	// Shows are the places whose commands the module offers to a person or an agent: it may ask the request of each command
	// that any module declares there (MOD1.15).
	Shows []string `yaml:"shows,omitempty" json:"shows,omitempty"`

	path string // the file's path in the repository
	hash string // the first 12 hex digits of the SHA-256 of the file
}

// Things are the outside things of a module, each with what it is for. A module of before gives a list, with no reason.
type Things map[string]string

// UnmarshalYAML reads the things with their reasons, or the list.
func (t *Things) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind != yaml.SequenceNode {
		return v.Decode((*map[string]string)(t))
	}
	var l []string
	err := v.Decode(&l)
	*t = Things{}
	for _, thing := range l {
		(*t)[thing] = "the module gives no reason"
	}
	return err
}

// Outside is an outside thing the module touches (AT1.5): what it is, and the
// reason it has no door, where it has none (B5).
type Outside struct {
	What   string `yaml:"what" json:"what"`
	NoDoor string `yaml:"nodoor,omitempty" json:"nodoor,omitempty"`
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
	Name    string            `yaml:"name" json:"name"`
	Purpose string            `yaml:"purpose" json:"purpose"`
	Help    string            `yaml:"help,omitempty" json:"help,omitempty"`
	Places  map[string]string `yaml:"places" json:"places"`
	Request string            `yaml:"request,omitempty" json:"request,omitempty"`
	// Fixed are arguments of the request that the caller does not give, as those of a tool file have (TF2).
	Fixed  map[string]any `yaml:"-" json:"-"`
	Inputs []Input        `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	// Words is what the usage line shows after the name of a command that reads its words itself. Such a command runs in
	// the shell only, in the process of the caller: it has no inputs and sends no request.
	Words    string   `yaml:"words,omitempty" json:"words,omitempty"`
	Replaces []string `yaml:"replaces,omitempty" json:"replaces,omitempty"`
	// ByHand says what an agent may not do by hand because this command does it: the block list of the module.
	ByHand *ByHand  `yaml:"by-hand,omitempty" json:"by_hand,omitempty"`
	Needs  []string `yaml:"needs,omitempty" json:"needs,omitempty"`
	// Reserved holds the conditions under which the command is a reserved act (F64, RG1.6): each maps an input to a
	// value, or to a prefix that ends in *. One condition met is enough.
	Reserved []map[string]string `yaml:"reserved,omitempty" json:"reserved,omitempty"`
	// NeedsAgent says that the typed /se:<name> needs the agent, its judgement or its context (AB6 T1). Commands
	// that need the agent go through the agent; others don't: they run before and without a model turn.
	NeedsAgent bool `yaml:"needs-agent,omitempty" json:"needs_agent,omitempty"`
}

// ByHand is a command's part of the block list: the sentinel rules of its module that refuse the act by hand and name the
// command, or why no act is refused. While the command cannot do the work (guard.Unless), its rules refuse nothing.
type ByHand struct {
	RefusedBy []string `yaml:"refused-by,omitempty" json:"refused_by,omitempty"`
	Free      string   `yaml:"free,omitempty" json:"free,omitempty"`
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
	// Path marks a text that names a file: a command takes it from the folder where it runs, as each other program does.
	Path bool `yaml:"path,omitempty" json:"path,omitempty"`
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
	// Project marks a setting that counts for the project only: a chat cannot set it.
	Project bool `yaml:"project,omitempty" json:"project,omitempty"`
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
	// PartOf names the rule that held this one's patterns before: a project that set the level of that rule, and none of this one,
	// keeps it here.
	PartOf string `yaml:"part-of,omitempty" json:"part-of,omitempty"`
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
// before the subcommand is a setting of git's (-c, --config-env, the GIT_CONFIG_* variables), and `<NAME>=` a variable that the line
// empties for git. The program `*` is any program but one that only shows or searches its words. {dev} is the default branch and
// {release} the release branch: the pattern matches when a push names it as its target. What Git itself does to a branch or a tag, its hooks tell (se/internal/guard/acts.go). In a cause or a
// remedy, {args} stands for the words of the command after those of the match. Remedy is the pattern's own remedy,
// where the rule's does not fit.
type Pattern struct {
	Pattern string `yaml:"pattern" json:"pattern"`
	Cause   string `yaml:"cause" json:"cause"`
	Remedy  string `yaml:"remedy,omitempty" json:"remedy,omitempty"`
	// Edits says that a path is guarded against an edit alone: its command writes the file and never removes it. A removal, a move
	// and what Git itself puts back pass.
	Edits bool `yaml:"edits,omitempty" json:"edits,omitempty"`
}

// Error is one entry of a module's register: an error that it gives, or a rule that it checks (#Error in manifest.cue).
type Error struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	Remedy      string `yaml:"remedy" json:"remedy"`
	Level       string `yaml:"level" json:"level"`
	Fixed       string `yaml:"fixed,omitempty" json:"fixed,omitempty"`
	Expects     string `yaml:"expects,omitempty" json:"expects,omitempty"`
	Was         string `yaml:"was,omitempty" json:"was,omitempty"`
}

// Entry is one help entry: a glossary term, a guidance topic or the help of a finding's rule (topic: the rule id,
// EX1.1 H7), or (in the published value) a command, a parameter, a guard or an error.
type Entry struct {
	Topic string   `yaml:"topic" json:"topic"`
	Kind  string   `yaml:"kind" json:"kind"`
	Text  string   `yaml:"text" json:"text"`
	See   []string `yaml:"see,omitempty" json:"see,omitempty"`
	// Was are the IDs that an entry of the register had before: se help <old ID> leads to the entry.
	Was []string `yaml:"-" json:"was,omitempty"`
}

// Path gives the manifest's path in the repository.
func (m *Manifest) Path() string { return m.path }

// Hash gives the first 12 hex digits of the SHA-256 of the manifest's file.
func (m *Manifest) Hash() string { return m.hash }

// At gives m as one that was read from the file at path with the hash.
func (m Manifest) At(path, hash string) *Manifest {
	m.path, m.hash = path, hash
	return &m
}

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
	expectation = "a manifest of template " + Template + " as #Module in se/internal/resolve/manifest.cue defines it"
	example     = "se/internal/resolve/testdata/example.yaml"
)

// decode reads one manifest strictly and checks no rule of #Module. A sentinel rule without level gets block.
func decode(path string, data []byte) (*Manifest, error) {
	bad := func(cause, remedy string) (*Manifest, error) {
		return nil, refuse(path, []broken{{field: "the file", cause: cause, remedy: remedy}})
	}
	dec := yaml.NewDecoder(bytes.NewReader(bytes.ReplaceAll(data, []byte("{cockpit}"), []byte(api.Cockpit))))
	dec.KnownFields(true)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		cause := api.YAMLCause(err)
		if errors.Is(err, io.EOF) {
			cause = "the file is empty"
		}
		return bad(cause, "remove or correct the field the line names")
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return bad("holds a second document", "keep one document in the file; remove the line ---")
	}
	sum := sha256.Sum256(data)
	m.path, m.hash = path, hex.EncodeToString(sum[:])[:12]
	for i := range m.Sentinel {
		m.Sentinel[i].Level = cmp.Or(m.Sentinel[i].Level, LevelBlock)
	}
	return &m, nil
}

// Answers gives the requests that the manifest data at the path p answers, sorted (MOD1.2): the names of its answer ports.
func Answers(p string, data []byte) ([]string, error) {
	m, err := decode(p, data)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, port := range m.Ports {
		if strings.HasPrefix(port.Port, "answer ") {
			out = append(out, port.Name...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// Load reads every manifest *.yaml at the top of fsys and checks them together: an element, a command, a
// parameter key, a sentinel rule or an error is declared once over all manifests, and each `see` names a command. root is the folder
// of fsys in the repository; it starts the path of each manifest.
//
// Load is for the manifests built into SE, so it leaves out the rules of #Module: a start of SE does not pay for them.
// TestBuiltinManifestsMeetTheRules holds each of those files to the rules. A project's manifest goes through a Checker.
//
// The files built into SE never change, so a process reads them once. Every caller gets the same manifests: nobody changes one.
func Load(fsys fs.FS, root string) ([]*Manifest, error) {
	if own, at := Builtin(); fsys == own && root == at {
		ms, err := builtin()
		return slices.Clone(ms), err
	}
	return load(fsys, root)
}

var builtin = sync.OnceValues(func() ([]*Manifest, error) { return load(Builtin()) })

func load(fsys fs.FS, root string) ([]*Manifest, error) {
	names := Files(fsys)
	var ms []*Manifest
	var errs []error
	for _, n := range names { // Files gives them sorted
		p := path.Join(root, n)
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			errs = append(errs, msg.Refuse(errid.ResolveManifestUnreadable, p+": "+err.Error(), "a readable file",
				"check the file's permissions"))
			continue
		}
		m, err := decode(p, data)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ms = append(ms, m)
	}
	if err := together(ms); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return ms, nil
}

// together checks that the manifests ms fit together: each thing is declared once, and each `see` names a command.
func together(ms []*Manifest) error {
	var errs []error
	owner := map[string]string{} // what is declared -> the path of the manifest that declares it
	clash := func(m *Manifest, what, name string) {
		key := what + " " + name
		if first, ok := owner[key]; ok {
			errs = append(errs, msg.Refuse(errid.ResolveDeclaredTwice,
				fmt.Sprintf("%s: the %s %q is declared in %s too", m.path, what, name, first),
				"each element, short name, command, parameter, sentinel rule and error is declared in one manifest",
				fmt.Sprintf("keep the %s %q in one of the two manifests", what, name)))
			return
		}
		owner[key] = m.path
	}
	for _, m := range ms {
		clash(m, "element", m.Element)
		if m.Short != "" { // #Module asks for it; Load does not pay for the rules
			clash(m, "short name", m.Short)
		}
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
			clash(m, "error name", e.Name)
		}
	}
	for _, m := range ms {
		for _, e := range m.Help {
			for _, s := range e.See {
				if _, ok := owner["command "+s]; !ok {
					errs = append(errs, msg.Refuse(errid.ResolveHelpSee,
						fmt.Sprintf("%s: the help entry %q sees %q, and no manifest declares that command", m.path, e.Topic, s),
						"each command a help entry sees is declared in a manifest",
						"correct the command's name, or declare the command"))
				}
			}
		}
	}
	return errors.Join(errs...)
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
		c.Sentinel = orEmpty(slices.Clone(c.Sentinel))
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
			kind := "rule"
			if e.Fixed != "" {
				kind = "error"
			}
			c.Help = append(c.Help, Entry{Topic: e.ID, Kind: kind, Text: e.Description + " Remedy: " + e.Remedy + ".", Was: orEmpty(slices.DeleteFunc([]string{e.Name, e.Was}, func(s string) bool { return s == "" }))})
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
