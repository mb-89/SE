// Package settings is the element Settings (ST1). This file resolves each registered parameter to its effective
// value and its source: the session over the project (se.yaml) over the registered default (F11.e, DEC-U13). The
// order is old SE's (state/setting.go, Layers.Get); the walk of a dotted key through nested maps is quack5's
// (src/q/layers.go, Filed).
package settings

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// Name is the value this package writes.
const Name = "settings/effective"

// ProjectFile is the project's settings file at the top of the project (DEC-U13).
const ProjectFile = "se.yaml"

// The sources of a value (contracts.cue, #Settings.source).
const (
	FromDefault = "default"
	FromProject = "project"
	FromSession = "session"
)

// skipped gives the top keys of se.yaml that are no parameters of this package: per-step overrides (steps:), the
// template mark, and the components list (components.go).
func skipped() []string { return []string{"steps", "template", "components"} }

// Param is one registered parameter: its key and its schema, one CUE expression that holds the type, the allowed
// values, the range and (with the * mark) the default (ST1.8). Go keeps only which layer wins and where a value
// came from.
type Param struct {
	Key    string
	Schema string
	Guard  bool // a sentinel rule's key guard.<name>: a value above the default needs a reason
	// Module is the module that declares the key; Core marks a key of the core, at the top of se.yaml (MOD1.13).
	Module string
	Core   bool

	compiled *resolve.Schema // the schema, compiled by Params or by Resolve
}

// compile gives p with its schema compiled by c, or the refusal of a schema that is not usable.
func (p Param) compile(c *resolve.Compiler) (Param, *msg.Refusal) {
	if p.compiled != nil {
		return p, nil
	}
	s, err := c.Compile(p.Schema)
	if err != nil {
		return p, schemaRefusal(p.Key, err)
	}
	p.compiled = s
	return p, nil
}

// Default gives the value SE uses when nobody sets the key: the * value of its schema; nil for a schema that does
// not compile (Params refuses such a schema).
func (p Param) Default() any {
	p, r := p.compile(resolve.NewCompiler())
	if r != nil {
		return nil
	}
	return p.compiled.Default()
}

// Override is one session (chat) setting.
type Override struct {
	Key   string
	Value any
	By    string
	Why   string
}

// Entry is one value of se.yaml, with the reason and the setter of its long form.
type Entry struct {
	Value any
	Why   string
	By    string
	// Module is the module whose entry of se.yaml holds the key, components.se.config.<module> (MOD1.13); "" at
	// the top of the file.
	Module string
}

// The IDs of the refusals of a setting in the wrong place of se.yaml (MOD1.13).
const (
	IDKeyMoved      = "settings.key.moved"      // a module's key at the top of se.yaml
	IDModuleUnknown = "settings.module.unknown" // a key under a module that is no candidate, or not its module
)

// Params gives the registered parameters: those of the manifests (parameters, and guard.<name> for each sentinel rule),
// then one component.<name> for each installed component that no manifest declares.
func Params(manifests, install sio.Value) ([]Param, error) {
	var out []Param
	seen := map[string]bool{}
	schemas := resolve.NewCompiler()
	add := func(p Param) {
		if !seen[p.Key] {
			p, _ = p.compile(schemas) // the schemas of the manifests compiled already; the others are fixed text

			seen[p.Key] = true
			out = append(out, p)
		}
	}
	for _, m := range manifests.Messages {
		it, err := item("registry/manifests", m)
		if err != nil {
			return nil, err
		}
		for _, raw := range list(it.Fields["parameters"]) {
			p, _ := raw.(map[string]any)
			key := text(p["key"])
			if key == "" {
				continue
			}
			core, _ := p["core"].(bool)
			if _, err := schemas.Compile(text(p["schema"])); err != nil {
				return nil, schemaRefusal(key, err)
			}
			add(Param{Key: key, Schema: text(p["schema"]), Guard: strings.HasPrefix(key, "guard."),
				Module: text(it.Fields["element"]), Core: core})
		}
		for _, raw := range list(it.Fields["sentinel"]) { // the sentinel rules (PS3.1): guard.<name> is the level
			r, _ := raw.(map[string]any)
			name := text(r["name"])
			if name == "" {
				continue
			}
			def := text(r["level"])
			if def == "" {
				def = "block"
			}
			add(Param{Key: "guard." + name, Schema: levelSchema(def), Guard: true, Module: text(it.Fields["element"])})
		}
	}
	for _, m := range install.Messages {
		it, err := item("install/record", m)
		if err != nil {
			return nil, err
		}
		cs, _ := it.Fields["components"].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(cs)) {
			add(Param{Key: "component." + name, Schema: `*"on" | "off"`})
		}
	}
	return out, nil
}

// levelSchema is the schema of a guard.<name> key: the levels of a sentinel rule, with the rule's level as default (T5).
func levelSchema(def string) string {
	var alts []string
	for _, l := range resolve.Levels() {
		if l == def {
			l = "*" + strconv.Quote(l)
		} else {
			l = strconv.Quote(l)
		}
		alts = append(alts, l)
	}
	return strings.Join(alts, " | ")
}

// schemaRefusal is the refusal of a parameter whose schema is not usable: it names the key and CUE's message.
func schemaRefusal(key string, err error) *msg.Refusal {
	id := resolve.IDParamSchema
	var se *resolve.SchemaError
	if errors.As(err, &se) {
		id = se.ID
	}
	return &msg.Refusal{ID: id, Cause: "the parameter " + key + ": " + err.Error(),
		Expectation: "a parameter's schema is one CUE expression that compiles and marks its default with *",
		Remedy:      "fix the schema of " + key + " in its module.yaml, like int & >=1 & <=120 | *5"}
}

// item gives m as an item, or a refusal that names the value.
func item(name string, m msg.Message) (*msg.Item, error) {
	it, ok := m.(*msg.Item)
	if !ok {
		return nil, &msg.Refusal{Cause: name + " holds a " + msg.NameOf(m) + ", not an item",
			Expectation: name + " holds items (contracts.cue)",
			Remedy:      "fix the writer of " + name}
	}
	return it, nil
}

// ParseProject reads the bytes of se.yaml into dotted keys. A nested map adds its key to the path; a map with the
// field value is the long form {value, why, by}. Problems are refusals with Q5; what can be read is kept.
func ParseProject(data []byte) (map[string]Entry, []*msg.Refusal) {
	out := map[string]Entry{}
	var top map[string]any
	if err := yaml.Unmarshal(data, &top); err != nil {
		return out, []*msg.Refusal{{
			Cause:       ProjectFile + " is no YAML map: " + err.Error(),
			Expectation: ProjectFile + " holds settings as key-value pairs in YAML (DEC-U13)",
			Remedy:      "fix the line the cause names in " + ProjectFile + "; until then the defaults apply"}}
	}
	var probs []*msg.Refusal
	module := "" // the module whose entry walk reads; "" at the top
	var walk func(prefix string, m map[string]any)
	walk = func(prefix string, m map[string]any) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			if prefix == "" && slices.Contains(skipped(), k) {
				continue
			}
			v := m[k]
			sub, isMap := v.(map[string]any)
			switch {
			case isMap && hasValue(sub):
				e := Entry{Value: sub["value"], Why: text(sub["why"]), By: text(sub["by"]), Module: module}
				for f := range sub {
					if f != "value" && f != "why" && f != "by" {
						probs = append(probs, &msg.Refusal{
							Cause:       fmt.Sprintf("%s: the long form of %s has the field %s", ProjectFile, key, f),
							Expectation: "the long form of a setting has the fields value, why and by",
							Remedy:      "remove the field " + f + " from " + key + " in " + ProjectFile})
					}
				}
				put(out, key, e, &probs)
			case isMap:
				walk(key, sub)
			default:
				put(out, key, Entry{Value: v, Module: module}, &probs)
			}
		}
	}
	walk("", top)
	// each module's settings, under its entry (MOD1.13): components.se.config.<module>: {<key>: <value>}
	comps, _ := top["components"].(map[string]any)
	se, _ := comps["se"].(map[string]any)
	config, _ := se["config"].(map[string]any)
	for _, m := range slices.Sorted(maps.Keys(config)) {
		sub, _ := config[m].(map[string]any)
		module = m
		walk("", sub)
	}
	return out, probs
}

func hasValue(m map[string]any) bool { _, ok := m["value"]; return ok }

// put adds one entry; a key written twice (nested and dotted) is a problem, and the first one stays.
func put(out map[string]Entry, key string, e Entry, probs *[]*msg.Refusal) {
	if _, ok := out[key]; ok {
		*probs = append(*probs, &msg.Refusal{
			Cause:       ProjectFile + " sets " + key + " twice",
			Expectation: "each key once, nested or dotted",
			Remedy:      "keep one of the two lines of " + key + " in " + ProjectFile})
		return
	}
	out[key] = e
}

// ReadProject reads se.yaml from the top of fsys on each call, so a hand edit applies at the next read. A missing
// file is an empty project layer.
func ReadProject(fsys fs.FS) (map[string]Entry, []*msg.Refusal) {
	if fsys == nil {
		return map[string]Entry{}, nil
	}
	data, err := fs.ReadFile(fsys, ProjectFile)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]Entry{}, nil
	}
	if err != nil {
		return map[string]Entry{}, []*msg.Refusal{{
			Cause:       ProjectFile + " cannot be read: " + err.Error(),
			Expectation: ProjectFile + " at the top of the project is readable",
			Remedy:      "check the file's rights; until then the defaults apply"}}
	}
	return ParseProject(data)
}

// Resolve gives the effective value of each parameter, sorted by key, and the values it could not apply. The first
// layer that sets a key with a value the parameter takes wins: the session, then the project, then the default.
func Resolve(params []Param, project map[string]Entry, session []Override) ([]*msg.Settings, []*msg.Refusal) {
	var probs []*msg.Refusal
	byKey := map[string]Param{}
	schemas := resolve.NewCompiler()
	for _, p := range params {
		p, r := p.compile(schemas)
		if r != nil {
			probs = append(probs, r) // a schema that is no schema: the key is not registered
			continue
		}
		byKey[p.Key] = p
	}
	keys := slices.Sorted(maps.Keys(byKey))
	modules := map[string]bool{}
	for _, p := range params {
		modules[p.Module] = true
	}
	for _, k := range slices.Sorted(maps.Keys(project)) {
		p, ok := byKey[k]
		if !ok {
			probs = append(probs, unknown(keys, k, ProjectFile))
			continue
		}
		if r := placed(p, project[k], modules); r != nil {
			probs = append(probs, r)
			delete(project, k) // a key in the wrong place does not apply
		}
	}
	sess := map[string]Override{}
	for _, o := range session {
		if _, ok := byKey[o.Key]; !ok {
			probs = append(probs, unknown(keys, o.Key, "the session"))
			continue
		}
		sess[o.Key] = o
	}
	var out []*msg.Settings
	for _, k := range keys {
		p := byKey[k]
		s := &msg.Settings{Key: k, Value: p.compiled.Default(), Source: FromDefault, By: "se"}
		// apply takes a layer's value over the one below; a value the parameter does not take leaves that one
		apply := func(v any, by, why, where, source string) {
			v, r := p.take(v, why, where)
			if r != nil {
				probs = append(probs, r)
				return
			}
			s = &msg.Settings{Key: k, Value: v, Source: source, By: cmp.Or(by, "person"), Why: why} // DEC-7a: only a person writes the settings
		}
		if e, ok := project[k]; ok {
			apply(e.Value, e.By, e.Why, ProjectFile, FromProject)
		}
		if o, ok := sess[k]; ok {
			apply(o.Value, o.By, o.Why, "the session", FromSession)
		}
		out = append(out, s)
	}
	return out, probs
}

// unknown is the refusal of a key no element registers, with the closest keys (old SE's remedy, C43).
// placed checks that the project's key sits where se.yaml keeps it (MOD1.13): a core key at the top, a module's key
// under components.se.config.<its module>.
func placed(p Param, e Entry, modules map[string]bool) *msg.Refusal {
	if p.Module == "" { // a key no module declares (a test's own parameter) sits where it is
		return nil
	}
	where := "components.se.config." + p.Module
	switch {
	case e.Module == "" && !p.Core:
		return &msg.Refusal{ID: IDKeyMoved, Cause: ProjectFile + " sets " + p.Key + " at the top; it is a key of " + p.Module,
			Expectation: "a module's key sits under " + where, Remedy: "move " + p.Key + " under " + where + " in " + ProjectFile}
	case e.Module != "" && p.Core:
		return &msg.Refusal{ID: IDModuleUnknown, Cause: ProjectFile + " sets the core key " + p.Key + " under " + e.Module,
			Expectation: "a key of the core sits at the top of " + ProjectFile, Remedy: "move " + p.Key + " to the top of " + ProjectFile}
	case e.Module != "" && e.Module != p.Module:
		cause := ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is not its module " + p.Module
		if !modules[e.Module] {
			cause = ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is no module of the project"
		}
		return &msg.Refusal{ID: IDModuleUnknown, Cause: cause, Expectation: "a module's key sits under " + where,
			Remedy: "move " + p.Key + " under " + where + " in " + ProjectFile}
	}
	return nil
}

func unknown(keys []string, key, where string) *msg.Refusal {
	remedy := "remove " + key + " from " + where
	if near := Closest(keys, key); len(near) > 0 {
		remedy = "use " + strings.Join(near, " or ") + ", or " + remedy
	}
	return &msg.Refusal{
		Cause:       where + " sets " + key + ", which no element registers",
		Expectation: "a key that a manifest declares (se cfg get * lists them)",
		Remedy:      remedy}
}

// Closest gives the keys nearest to name: those with name as their dotted start or end, else the nearest by edit
// distance. Ported from old SE (state/setting.go, Schema.closest).
func Closest(keys []string, name string) []string {
	var near []string
	for _, k := range keys {
		if strings.HasPrefix(k, name+".") || strings.HasSuffix(k, "."+name) {
			near = append(near, k)
		}
	}
	if len(near) > 0 {
		return near
	}
	return cli.Closest(name, keys)
}

// take checks a value of a layer against the parameter's schema and gives it in its type, or a refusal that names
// what the schema allows. A guard away from its default needs a reason.
func (p Param) take(v any, why, where string) (any, *msg.Refusal) {
	p, r := p.compile(resolve.NewCompiler())
	if r != nil {
		return nil, r
	}
	sc := p.compiled
	got, err := sc.Check(v)
	if err != nil {
		want := sc.Allowed()
		return nil, &msg.Refusal{
			Cause:       fmt.Sprintf("%s sets %s to %v", where, p.Key, v),
			Expectation: p.Key + " takes " + want,
			Remedy:      "set " + p.Key + " to a value it takes (" + want + ") in " + where + "; until then the layer below applies"}
	}
	if p.Guard && fmt.Sprint(got) != fmt.Sprint(sc.Default()) && strings.TrimSpace(why) == "" {
		return nil, &msg.Refusal{
			Cause:       where + " sets the guard " + p.Key + " to " + fmt.Sprint(got) + " with no reason",
			Expectation: "a guard away from its default comes with a reason (why)",
			Remedy: "write it as " + p.Key + ": {value: " + fmt.Sprint(got) + ", why: <the reason>} in " + ProjectFile +
				", or give --why to se cfg set; until then the guard stays " + fmt.Sprint(sc.Default())}
	}
	return got, nil
}

// scalar gives a YAML scalar as text: a date as YYYY-MM-DD, a number or a bool as written.
func scalar(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case time.Time:
		if x.Equal(x.Truncate(24 * time.Hour)) {
			return x.Format(time.DateOnly), true
		}
		return x.Format(time.RFC3339), true
	case int, float64, bool:
		return fmt.Sprint(x), true
	}
	return "", false
}

func text(v any) string {
	s, _ := scalar(v)
	return s
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

func texts(v any) []string {
	var out []string
	for _, x := range list(v) {
		out = append(out, text(x))
	}
	return out
}

// Writer writes settings/effective for the instance settings.
type Writer struct {
	Port    sio.HubPort
	Project fs.FS             // the project's top folder; se.yaml is read on each Write
	Session func() []Override // the session layer; nil is none
}

// Write reads the manifests, the install record and se.yaml, resolves, and writes settings/effective. It gives the
// values it could not apply.
func (w Writer) Write() ([]*msg.Refusal, error) {
	manifests, err := w.Port.Read("registry/manifests")
	if err != nil {
		return nil, err
	}
	install, err := w.Port.Read("install/record")
	if err != nil {
		return nil, err
	}
	params, err := Params(manifests, install)
	if err != nil {
		return nil, err
	}
	project, probs := ReadProject(w.Project)
	var session []Override
	if w.Session != nil {
		session = w.Session()
	}
	ss, more := Resolve(params, project, session)
	probs = append(probs, more...)
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].Key < ss[j].Key })
	ms := make([]msg.Message, len(ss))
	for i, s := range ss {
		ms[i] = s
	}
	return probs, w.Port.Write(Name, ms...)
}
