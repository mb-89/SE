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
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/resolve/spelling"
	"se/internal/settings/settingsfile"
)

// Name is the value this package writes.
const Name = "settings/effective"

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
	Rule   bool // the level of a rule at block: a value above the default needs a reason
	// Module is the module that declares the key; Core marks a key of the core, at the top of se.yaml (MOD1.13).
	Module string
	Core   bool
	// Project marks a setting that counts for the project only: a chat has no value of it.
	Project bool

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

// Params gives the registered parameters: those of the manifests (parameters, and rule.<id>.level for each rule of the register), then
// one component.<name> for each installed component that no manifest declares, and for each of own, the components that the project
// names. The switch of those counts for the project: the setup reads it (On).
func Params(manifests, install sio.Value, own ...string) ([]Param, error) {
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
			key := str(p["key"])
			if key == "" {
				continue
			}
			core, _ := p["core"].(bool)
			project, _ := p["project"].(bool)
			if _, err := schemas.Compile(str(p["schema"])); err != nil {
				return nil, schemaRefusal(key, err)
			}
			add(Param{Key: key, Schema: str(p["schema"]), Module: str(it.Fields["element"]), Core: core, Project: project})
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
	for _, name := range own {
		add(Param{Key: "component." + name, Schema: `*"on" | "off"`, Project: true})
	}
	return out, nil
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
			probs = append(probs, cmp.Or(oldLevel(es, k, project[k].Value, ProjectFile, ` --project`), unknown(keys, es, k, ProjectFile)))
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
			probs = append(probs, cmp.Or(oldLevel(es, o.Key, o.Value, "the session", ""), unknown(keys, es, o.Key, "the session")))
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
		if o, ok := sess[k]; ok && p.Project {
			probs = append(probs, projectOnly(k, "the session"))
		} else if ok {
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
	there := "take it out there, and write " + p.Key + ": <value> under " + where + ", whole as it is here"
	switch {
	case e.Module == "" && !p.Core:
		return msg.Refuse(errid.SettingsKeyMoved, ProjectFile+" sets "+p.Key+" at the top; it is a key of "+p.Module,
			"a module's key sits under "+where, there)
	case e.Module != "" && p.Core:
		return msg.Refuse(errid.SettingsModuleUnknown, ProjectFile+" sets the core key "+p.Key+" under "+e.Module,
			"a key of the core sits at the top of "+ProjectFile, "move "+p.Key+" to the top of "+ProjectFile+" by hand")
	case e.Module == oldModule:
		return msg.Refuse(errid.SettingsOldName, ProjectFile+" sets "+p.Key+" under components.se.config."+oldModule+", a name of an older SE, so it does not count",
			"a module's key sits under "+where, fmt.Sprintf(`the person sends /se:cfg set %s '%v' --project --why "<why>" in the chat; that takes the old one out`, p.Key, e.Value))
	case e.Module != "" && e.Module != p.Module:
		cause := ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is not its module " + p.Module
		if !modules[e.Module] {
			cause = ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is no module of the project"
		}
		return msg.Refuse(errid.SettingsModuleUnknown, cause, "a module's key sits under "+where, there)
	}
	return nil
}

// The names of an older SE: the module that is sentinel now, and the start of the key of a rule that has rule.<id>.level now.
const (
	oldModule = "checks"
	oldStart  = "guard."
)

// oldLevel is the refusal of the key of a rule in an older SE, with the line that writes the value under its key of now; nil for any
// other key. A stricter rule must not fall back in silence.
func oldLevel(es []errid.Entry, key string, value any, where, scope string) *msg.Refusal {
	i := slices.IndexFunc(es, func(e errid.Entry) bool { return key == oldStart+e.Name })
	if i < 0 {
		return nil
	}
	now, level := api.LevelKey(es[i].ID.String()), fmt.Sprint(value)
	if level == "warn" {
		level = "warning"
	}
	return msg.Refuse(errid.SettingsOldName, where+" sets "+key+", the key of an older SE, so the rule has its usual level", "the key "+now,
		"the person sends /se:cfg set "+now+" "+level+scope+` --why "<why>" in the chat; that takes the old one out`)
}

// oldNames gives where an older SE kept the setting key in a settings file: the rule by its name in the entry of any module, and any other
// key in the entry of the old module.
func oldNames(params []Param, es []errid.Entry, key string) []string {
	const config = "components.se.config."
	out := []string{config + oldModule + "." + key}
	for _, e := range es {
		if api.LevelKey(e.ID.String()) != key {
			continue
		}
		out = append(out, oldStart+e.Name, config+oldModule+"."+oldStart+e.Name)
		for _, p := range params {
			if p.Module != "" {
				out = append(out, config+p.Module+"."+oldStart+e.Name)
			}
		}
	}
	return out
}

// ruleLevel is the key of the level of a rule by its ID.
var ruleLevel = regexp.MustCompile(`^rule\.[a-z]{3}-[0-9]{3}\.level$`)

// unknown is the refusal of a key no element registers, with the closest keys (old SE's remedy, C43).
func unknown(keys []string, es []errid.Entry, key, where string) *msg.Refusal {
	if r := settingsfile.NoLevel(es, key, where); r != nil {
		return r
	}
	remedy := "remove " + key + " from " + where
	if ruleLevel.MatchString(key) { // the level of a rule that is gone: no other rule is what it meant
		return msg.Refuse(errid.SettingsKeyUnknown, where+" sets "+key+", the level of a rule that SE does not have",
			"the ID of a rule of SE (se help <ID> says what a rule is)", remedy)
	}
	if near := Closest(keys, key); len(near) > 0 {
		remedy = "use " + strings.Join(near, " or ") + ", or " + remedy
	}
	return msg.Refuse(errid.SettingsKeyUnknown,
		where+" sets "+key+", which no element registers",
		"a key that a manifest declares (se cfg get * lists them)",
		remedy)
}

// Closest gives the keys near to name: those with name as their dotted start or end, else those that a slip of the hand
// makes of it (spelling.Near); none when no key is near. Ported from old SE (state/setting.go, Schema.closest).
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
	return spelling.Near(name, keys)
}

// setCommand is where a value comes from that a person sets with the command.
const setCommand = "se cfg set"

// take checks a value of a layer against the parameter's schema and gives it in its type, or a refusal that names
// what the schema allows. A rule away from its default needs a reason.
func (p Param) take(v any, why, where string) (any, *msg.Refusal) {
	p, r := p.compile(resolve.NewCompiler())
	if r != nil {
		return nil, r
	}
	sc := p.compiled
	got, err := sc.Check(v)
	if err != nil {
		want := sc.Allowed()
		remedy := "set " + p.Key + " to a value it takes (" + want + ") in " + where + "; until then the layer below applies"
		if where == setCommand { // nothing is in a file yet
			remedy = "give " + want + "; what was set before stays"
		}
		return nil, msg.Refuse(errid.SettingsValue, fmt.Sprintf("%s sets %s to %v", where, p.Key, v), p.Key+" takes "+want, remedy)
	}
	if settingsfile.NeedsReason(got, sc.Default(), why) {
		return nil, msg.Refuse(errid.SettingsNoReason,
			where+" sets the sentinel "+p.Key+" to "+fmt.Sprint(got)+" with no reason",
			"a rule away from its default comes with a reason (why)",
			"write it as "+p.Key+": {value: "+fmt.Sprint(got)+", why: <the reason>} in "+ProjectFile+
				", or give --why to se cfg set; until then the sentinel stays "+fmt.Sprint(sc.Default()))
	}
	return got, nil
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}
