// Package settings is the element Settings (ST1). This file resolves each registered parameter to its effective
// value and its source: the session over the project (se.yaml) over the registered default (F11.e, DEC-U13). The
// order is old SE's (state/setting.go, Layers.Get); the walk of a dotted key through nested maps is quack5's
// (src/q/layers.go, Filed).
package settings

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/components"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// Name is the value this package writes.
const Name = "settings/effective"

// ProjectFile is the project's settings file at the top of the project (DEC-U13).
const ProjectFile = sio.ProjectFile

// The sources of a value (contracts.cue, #Settings.source).
const (
	FromDefault = api.FromDefault
	FromProject = "project"
	FromSession = "session"
)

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
type Entry = components.Entry

// Params gives the registered parameters: those of the manifests (parameters, guard.<name> for each sentinel rule, and
// rule.<id>.level for each rule of the register), then one component.<name> for each installed component that no manifest declares.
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
		it, err := item(manifestsName, m)
		if err != nil {
			return nil, err
		}
		for _, raw := range list(it.Fields["parameters"]) {
			p, _ := raw.(map[string]any)
			key := components.Text(p["key"])
			if key == "" {
				continue
			}
			core, _ := p["core"].(bool)
			if _, err := schemas.Compile(components.Text(p["schema"])); err != nil {
				return nil, schemaRefusal(key, err)
			}
			add(Param{Key: key, Schema: components.Text(p["schema"]), Guard: IsGuard(key),
				Module: components.Text(it.Fields["element"]), Core: core})
		}
		for _, raw := range list(it.Fields["sentinel"]) { // the sentinel rules (PS3.1): guard.<name> is the level
			r, _ := raw.(map[string]any)
			name := components.Text(r["name"])
			if name == "" {
				continue
			}
			def := components.Text(r["level"])
			if def == "" {
				def = "block"
			}
			add(Param{Key: "guard." + name, Schema: levelSchema(def), Guard: true, Module: components.Text(it.Fields["element"])})
		}
	}
	es, err := register(manifests)
	if err != nil {
		return nil, err
	}
	for _, p := range levelParams(es) {
		add(p)
	}
	for _, m := range install.Messages {
		it, err := item(installName, m)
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
	var id errid.ID = errid.SettingsParamSchema
	var se *resolve.SchemaError
	if errors.As(err, &se) {
		id = se.ID
	}
	return msg.Refuse(id, "the parameter "+key+": "+err.Error(),
		"a parameter's schema is one CUE expression that compiles and marks its default with *",
		"fix the schema of "+key+" in its module.yaml, like int & >=1 & <=120 | *5")
}

// item gives m as an item, or a refusal that names the value.
func item(name string, m msg.Message) (*msg.Item, error) {
	it, ok := m.(*msg.Item)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, name+" holds a "+msg.NameOf(m)+", not an item",
			name+" holds items (contracts.cue)",
			"fix the writer of "+name)
	}
	return it, nil
}

// ParseProject reads the bytes of se.yaml into dotted keys (components.Parse).
func ParseProject(data []byte) (map[string]Entry, []*msg.Refusal) {
	return components.Parse(ProjectFile, data)
}

// Resolve gives the effective value of each parameter, sorted by key, and the values it could not apply. The first
// layer that sets a key with a value the parameter takes wins: the session, then the project, then the default.
func Resolve(params []Param, es []errid.Entry, project map[string]Entry, session []Override) ([]*msg.Settings, []*msg.Refusal) {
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
			probs = append(probs, unknown(keys, es, k, ProjectFile))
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
			probs = append(probs, unknown(keys, es, o.Key, "the session"))
			continue
		}
		sess[o.Key] = o
	}
	var out []*msg.Settings
	for _, k := range keys {
		p := byKey[k]
		s := &msg.Settings{Key: k, Value: p.compiled.Default(), Source: FromDefault, By: "se"}
		// apply takes a layer's value over the one below; a value the parameter does not take leaves that one. With no
		// word in the file of who set it, the setter is the layer: a program can write the file too
		apply := func(v any, by, why, where, source string) {
			v, r := p.take(v, why, where)
			if r != nil {
				probs = append(probs, r)
				return
			}
			s = &msg.Settings{Key: k, Value: v, Source: source, By: cmp.Or(by, source), Why: why}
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

// placed checks that the project's key sits where se.yaml keeps it (MOD1.13): a core key at the top, a module's key
// under components.se.config.<its module>.
func placed(p Param, e Entry, modules map[string]bool) *msg.Refusal {
	if p.Module == "" { // a key no module declares (a test's own parameter) sits where it is
		return nil
	}
	where := "components.se.config." + p.Module
	switch {
	case e.Module == "" && !p.Core:
		return msg.Refuse(errid.SettingsKeyMoved, ProjectFile+" sets "+p.Key+" at the top; it is a key of "+p.Module,
			"a module's key sits under "+where, useRenew)
	case e.Module != "" && p.Core:
		return msg.Refuse(errid.SettingsModuleUnknown, ProjectFile+" sets the core key "+p.Key+" under "+e.Module,
			"a key of the core sits at the top of "+ProjectFile, useRenew)
	case e.Module != "" && e.Module != p.Module:
		cause := ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is not its module " + p.Module
		if !modules[e.Module] {
			cause = ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is no module of the project"
		}
		return msg.Refuse(errid.SettingsModuleUnknown, cause, "a module's key sits under "+where,
			useRenew)
	}
	return nil
}

// unknown is the refusal of a key no element registers, with the closest keys (old SE's remedy, C43).
func unknown(keys []string, es []errid.Entry, key, where string) *msg.Refusal {
	if r := NoLevel(es, key, where); r != nil {
		return r
	}
	remedy := "remove " + key + " from " + where
	if near := Closest(keys, key); len(near) > 0 {
		remedy = "use " + strings.Join(near, " or ") + ", or " + remedy
	}
	return msg.Refuse(errid.SettingsKeyUnknown,
		where+" sets "+key+", which no element registers",
		"a key that a manifest declares (se cfg get * lists them)",
		remedy)
}

// Closest gives the keys near to name: those with name as their dotted start or end, else those that a slip of the hand
// makes of it (cli.Near); none when no key is near. Ported from old SE (state/setting.go, Schema.closest).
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
	return cli.Near(name, keys)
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
		return nil, msg.Refuse(errid.SettingsValue,
			fmt.Sprintf("%s sets %s to %v", where, p.Key, v),
			p.Key+" takes "+want,
			"set "+p.Key+" to a value it takes ("+want+") in "+where+"; until then the layer below applies")
	}
	if NeedsReason(p.Key, got, sc.Default(), why) {
		return nil, msg.Refuse(errid.SettingsNoReason,
			where+" sets the guard "+p.Key+" to "+fmt.Sprint(got)+" with no reason",
			"a guard away from its default comes with a reason (why)",
			"write it as "+p.Key+": {value: "+fmt.Sprint(got)+", why: <the reason>} in "+ProjectFile+
				", or give --why to se cfg set; until then the guard stays "+fmt.Sprint(sc.Default()))
	}
	return got, nil
}

// IsGuard says whether key is the level of a sentinel rule: guard.<name>.
func IsGuard(key string) bool { return strings.HasPrefix(key, "guard.") }

// NeedsReason says whether the value v of a layer does not apply because it has no reason: a guard away from its
// default def comes with one.
func NeedsReason(key string, v, def any, why string) bool {
	return IsGuard(key) && fmt.Sprint(v) != fmt.Sprint(def) && strings.TrimSpace(why) == ""
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}
