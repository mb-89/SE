// Package resolve reads the element manifests (DEC-U21) and publishes them as the value registry/manifests.
//
// Each element declares one manifest, a YAML file with template manifest/1 (MF1.1). It holds the element's commands
// with their places, its parameters, its sentinel rules and its help entries. A manifest is read strictly: an unknown field,
// a duplicate key, a second document or a broken rule is refused with cause, expectation and remedy (Q5). The rules
// are the CUE definition #Module in manifest.cue (MSG1.5): Go decodes the file, unifies it with #Module and binds
// the result; a refusal takes its cause from CUE and its remedy from the field's @remedy.
//
// Each element's manifest built into SE is <element folder>/module.yaml (MOD1.3). testdata/example.yaml shows every field.
package resolve

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"gopkg.in/yaml.v3"

	"se"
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
	// Blocklist is a door's shell block list (C29, MOD1.6): the commands or paths the guard refuses or warns of.
	Blocklist *Blocklist `yaml:"blocklist,omitempty" json:"blocklist,omitempty"`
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

// Blocklist is a shell block list (blocklist/1, C29): its module, as the guard's findings name it, and its entries.
type Blocklist struct {
	Module string       `yaml:"module" json:"module"`
	Entry  []BlockEntry `yaml:"entry" json:"entry"`
}

// BlockEntry is one entry of a block list: the command or path it matches, what it does (refuse, warn, or the
// setting step.<id>.manual that decides), cause and remedy. The form of a match is in se/internal/io/vcs/module.yaml.
type BlockEntry struct {
	Match  string `yaml:"match" json:"match"`
	Do     string `yaml:"do" json:"do"`
	Cause  string `yaml:"cause" json:"cause"`
	Remedy string `yaml:"remedy" json:"remedy"`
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

// Parameter is one setting the element reads, with its default.
type Parameter struct {
	Key     string   `yaml:"key" json:"key"`
	Type    string   `yaml:"type" json:"type"`
	Default any      `yaml:"default" json:"default"`
	Values  []string `yaml:"values,omitempty" json:"values,omitempty"`
	Help    string   `yaml:"help" json:"help"`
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

// Levels gives the levels of a sentinel rule, weakest first.
func Levels() []string { return []string{LevelOff, LevelWarn, LevelBlock} }

// Rule is one sentinel rule a module brings: the actions it matches, the level it has when nobody sets
// guard.<name>, and the texts of its verdict. A rule without match is checked by the code of its module (the shell
// rules of SH1.1) or by a check before a push (a finding).
type Rule struct {
	Name        string    `yaml:"name" json:"name"`
	Help        string    `yaml:"help" json:"help"`
	Level       string    `yaml:"level,omitempty" json:"level"`
	Match       []Pattern `yaml:"match,omitempty" json:"match"`
	Expectation string    `yaml:"expectation" json:"expectation"`
	Remedy      string    `yaml:"remedy" json:"remedy"`
}

// Pattern is one match pattern of a sentinel rule and the cause the verdict gives when it matches. The syntax is
// that of se/internal/guard (Match): the program, then its words.
type Pattern struct {
	Pattern string `yaml:"pattern" json:"pattern"`
	Cause   string `yaml:"cause" json:"cause"`
}

// Entry is one help entry: a glossary term, a guidance topic or the help of a finding's rule (topic: the rule id,
// EX1.1 H7), or (in the published value) a command, a parameter or a guard.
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
	expectation = "a manifest of template " + Template + " as #Module in se/internal/resolve/manifest.cue defines it"
	example     = "se/internal/resolve/testdata/example.yaml"
	// IDManifest is the ID of the refusal of a manifest that breaks a rule (DEC-U81).
	IDManifest = "resolve.manifest"
	// IDSchema is the ID of the refusal when manifest.cue does not compile in the catalog's scope: a broken build.
	IDSchema = "resolve.manifest.schema"
)

// The schema of a manifest, #Module (MSG1.5). Go decodes the file and binds the result; every rule is in CUE.
//
//go:embed manifest.cue
var schemaCUE string

var unknownField = regexp.MustCompile(`field (\S+) not found in type \S+`)

// schema is #Module, compiled in the scope of the catalog. A cue.Context is not safe for concurrent use and SE keeps
// no package state, so each Load and each Parse compiles its own: once, for all the files it reads.
type schema struct {
	ctx    *cue.Context
	module cue.Value
}

func newSchema() (*schema, error) {
	ctx := cuecontext.New()
	catalog := ctx.CompileString(msg.ContractsCUE, cue.Filename("contracts.cue"))
	v := ctx.CompileString(schemaCUE, cue.Filename("manifest.cue"), cue.Scope(catalog))
	if err := v.Err(); err != nil {
		return nil, &msg.Refusal{ID: IDSchema,
			Cause:       "the schema of a manifest does not compile: " + err.Error(),
			Expectation: "manifest.cue compiles in the scope of contracts.cue with the CUE of this se",
			Remedy:      "fix se/internal/resolve/manifest.cue"}
	}
	return &schema{ctx: ctx, module: v.LookupPath(cue.MakePath(cue.Def("#Module")))}, nil
}

// refuse gives the refusal of one file with the problems as causes and their remedies, each once.
func refuse(path string, causes, remedies []string) error {
	return &msg.Refusal{ID: IDManifest,
		Cause:       path + ": " + strings.Join(causes, "; "),
		Expectation: expectation,
		Remedy:      strings.Join(slices.Compact(remedies), "; ") + " (see " + example + ")",
	}
}

// Parse reads one manifest. path is the file's path in the repository; it names the file in a refusal.
func Parse(path string, data []byte) (*Manifest, error) {
	s, err := newSchema()
	if err != nil {
		return nil, err
	}
	return s.parse(path, data)
}

// parse decodes one manifest strictly, checks it against #Module and binds the result: the defaults of #Module
// (a sentinel rule's level) are in the manifest it gives.
func (s *schema) parse(path string, data []byte) (*Manifest, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		cause := strings.TrimPrefix(strings.ReplaceAll(err.Error(), "\n ", ""), "yaml: ")
		cause = strings.Replace(cause, "unmarshal errors: ", "", 1)
		cause = unknownField.ReplaceAllString(cause, "the field $1 is not a field of "+Template)
		if errors.Is(err, io.EOF) {
			cause = "the file is empty"
		}
		return nil, refuse(path, []string{"the file: " + cause}, []string{"remove or correct the field the line names"})
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, refuse(path, []string{"the file: holds a second document"},
			[]string{"keep one document in the file; remove the line ---"})
	}
	var raw any
	_ = yaml.Unmarshal(data, &raw) // the strict decode above has read it
	v := s.module.Unify(s.ctx.Encode(raw))
	if err := v.Validate(cue.Concrete(true)); err != nil {
		causes, remedies := s.explain(v, err)
		return nil, refuse(path, causes, remedies)
	}
	b, err := v.MarshalJSON()
	if err == nil {
		m = Manifest{}
		err = yaml.Unmarshal(b, &m) // JSON is YAML; the computed fields of #Module have no Go field
	}
	if err != nil {
		return nil, refuse(path, []string{"the file: " + err.Error()}, []string{"correct the field the cause names"})
	}
	sum := sha256.Sum256(data)
	m.path, m.hash = path, hex.EncodeToString(sum[:])[:12]
	return &m, nil
}

// explain gives one cause per field that breaks a rule of #Module, in the order CUE gives them, and the remedy of
// each: the @remedy of the nearest field on its path that has one. CUE gives a value that is none of the
// alternatives of a field as one error per alternative; explain gives them as one cause.
func (s *schema) explain(v cue.Value, err error) (causes, remedies []string) {
	var order []string
	paths := map[string][]string{}
	msgs := map[string][]cueerrors.Error{}
	for _, e := range cueerrors.Errors(err) {
		path := fieldPath(e.Path())
		f := fieldName(path)
		if _, ok := msgs[f]; !ok {
			order = append(order, f)
			paths[f] = path
		}
		msgs[f] = append(msgs[f], e)
	}
	for _, f := range order {
		causes = append(causes, f+": "+cause(msgs[f]))
		remedies = append(remedies, remedyAt(v, paths[f]))
	}
	if len(causes) == 0 { // CUE gives an error with no detail
		causes, remedies = []string{"the file: " + err.Error()}, []string{"correct the file as #Module defines it"}
	}
	return causes, remedies
}

// cause gives the cause of the errors of one field: a value that is none of the alternatives as one sentence,
// else each message once.
func cause(es []cueerrors.Error) string {
	var alts, texts []string
	given := ""
	for _, e := range es {
		format, args := e.Msg()
		if format == "conflicting values %s and %s" && len(args) == 2 {
			alts = append(alts, fmt.Sprint(args[0]))
			given = fmt.Sprint(args[1])
		}
		if t := fmt.Sprintf(format, args...); !strings.Contains(t, "errors in empty disjunction") && !slices.Contains(texts, t) {
			texts = append(texts, t)
		}
	}
	if len(alts) > 1 && len(alts) == len(texts) {
		return given + " is not one of " + strings.Join(alts, ", ")
	}
	return strings.Join(texts, "; ")
}

// fieldPath gives the path of a field in the manifest: CUE's path without the definitions it passes, such as #Module.
func fieldPath(path []string) []string {
	var out []string
	for _, p := range path {
		if !strings.HasPrefix(p, "#") {
			out = append(out, p)
		}
	}
	return out
}

// fieldName writes a path as the manifest's field, list positions in brackets: commands[0].purpose.
func fieldName(path []string) string {
	var b strings.Builder
	for _, p := range path {
		if _, err := strconv.Atoi(p); err == nil {
			b.WriteString("[" + p + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteString(".")
		}
		b.WriteString(strings.Trim(p, `"`))
	}
	if b.Len() == 0 {
		return "the file"
	}
	return b.String()
}

// remedyAt gives the @remedy of the nearest field on path, from the field itself up to the top, that has one.
func remedyAt(v cue.Value, path []string) string {
	for n := len(path); n > 0; n-- {
		var sels []cue.Selector
		for _, p := range path[:n] {
			if i, err := strconv.Atoi(p); err == nil {
				sels = append(sels, cue.Index(i))
			} else {
				sels = append(sels, cue.Str(strings.Trim(p, `"`)))
			}
		}
		f := v.LookupPath(cue.MakePath(sels...))
		if !f.Exists() {
			f = v.LookupPath(cue.MakePath(append(sels[:len(sels)-1], sels[len(sels)-1].Optional())...))
		}
		if a := f.Attribute("remedy"); a.Err() == nil {
			if r, err := a.String(0); err == nil && r != "" {
				return r
			}
		}
	}
	return "correct the field as #Module defines it"
}

// Load reads every manifest *.yaml at the top of fsys and checks them together: an element, a command, a
// parameter key or a sentinel rule is declared once over all manifests, and each `see` names a command. root is the folder
// of fsys in the repository; it starts the path of each manifest.
func Load(fsys fs.FS, root string) ([]*Manifest, error) {
	names := Files(fsys)
	s, err := newSchema()
	if err != nil {
		return nil, err
	}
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
		m, err := s.parse(p, data)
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
				Expectation: "each element, command, parameter and sentinel rule is declared in one manifest",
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
// parameters, sentinel and help. help holds one entry per command, parameter and sentinel rule, then the manifest's own
// entries. No list is null.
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
