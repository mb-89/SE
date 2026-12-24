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
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/api/phrase"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/resolve/spelling"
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

// skipped gives the top keys of se.yaml that are no parameters of this package: per-step overrides (steps:), the
// template mark, the components list (components.go), the section of the start file RUNME.cmd, and the one that says
// that the project is a module (PS6.1).
func skipped() []string { return []string{"steps", "template", "components", "runme", "module"} }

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

// Entry is one value of se.yaml, with the reason and the setter of its long form.
type Entry struct {
	Value any
	Why   string
	By    string
	// Module is the module whose entry of se.yaml holds the key, components.se.config.<module> (MOD1.13); "" at
	// the top of the file.
	Module string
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
			key := text(p["key"])
			if key == "" {
				continue
			}
			core, _ := p["core"].(bool)
			project, _ := p["project"].(bool)
			if _, err := schemas.Compile(text(p["schema"])); err != nil {
				return nil, schemaRefusal(key, err)
			}
			add(Param{Key: key, Schema: text(p["schema"]), Module: text(it.Fields["element"]), Core: core, Project: project})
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

// ParseProject reads the bytes of se.yaml into dotted keys. A nested map adds its key to the path; a map with the
// field value is the long form {value, why, by}. Problems are refusals with Q5; what can be read is kept.
func ParseProject(data []byte) (map[string]Entry, []*msg.Refusal) { return parse(ProjectFile, data) }

// parse is ParseProject for the settings file name.
func parse(name string, data []byte) (map[string]Entry, []*msg.Refusal) {
	out := map[string]Entry{}
	var top map[string]any
	if err := yaml.Unmarshal(data, &top); err != nil {
		return out, []*msg.Refusal{msg.Refuse(errid.SettingsFileForm,
			name+" is no YAML map: "+phrase.YAMLCause(err),
			name+" holds settings as key-value pairs in YAML (DEC-U13)",
			"fix the line the cause names in "+name+"; until then the defaults apply")}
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
			if key == "project" && v == nil {
				continue // the mark alone (sio.MarkOf)
			}
			sub, isMap := v.(map[string]any)
			switch {
			case isMap && hasValue(sub):
				e := Entry{Value: sub["value"], Why: text(sub["why"]), By: text(sub["by"]), Module: module}
				for f := range sub {
					if f != "value" && f != "why" && f != "by" {
						probs = append(probs, msg.Refuse(errid.SettingsFileField,
							fmt.Sprintf("%s: the long form of %s has the field %s", name, key, f),
							"the long form of a setting has the fields value, why and by",
							"remove the field "+f+" from "+key+" in "+name))
					}
				}
				put(name, out, key, e, &probs)
			case isMap:
				walk(key, sub)
			default:
				put(name, out, key, Entry{Value: v, Module: module}, &probs)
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
func put(name string, out map[string]Entry, key string, e Entry, probs *[]*msg.Refusal) {
	if _, ok := out[key]; ok {
		*probs = append(*probs, msg.Refuse(errid.SettingsKeyTwice,
			name+" sets "+key+" twice",
			"each key once, nested or dotted",
			"keep one of the two lines of "+key+" in "+name))
		return
	}
	out[key] = e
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
			probs = append(probs, cmp.Or(oldLevel(es, k, project[k].Value, ProjectFile), unknown(keys, es, k, ProjectFile)))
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
			probs = append(probs, cmp.Or(oldLevel(es, o.Key, o.Value, "the session"), unknown(keys, es, o.Key, "the session")))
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
	switch {
	case e.Module == "" && !p.Core:
		return msg.Refuse(errid.SettingsKeyMoved, ProjectFile+" sets "+p.Key+" at the top; it is a key of "+p.Module,
			"a module's key sits under "+where, UseRenew)
	case e.Module != "" && p.Core:
		return msg.Refuse(errid.SettingsModuleUnknown, ProjectFile+" sets the core key "+p.Key+" under "+e.Module,
			"a key of the core sits at the top of "+ProjectFile, UseRenew)
	case e.Module == oldModule:
		return msg.Refuse(errid.SettingsOldName, ProjectFile+" sets "+p.Key+" under components.se.config."+oldModule+", a name of an older SE, so it does not count",
			"a module's key sits under "+where, UseRenew)
	case e.Module != "" && e.Module != p.Module:
		cause := ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is not its module " + p.Module
		if !modules[e.Module] {
			cause = ProjectFile + " sets " + p.Key + " under " + e.Module + ", which is no module of the project"
		}
		return msg.Refuse(errid.SettingsModuleUnknown, cause, "a module's key sits under "+where, UseRenew)
	}
	return nil
}

// The names of an older SE: the module that is sentinel now, and the start of the key of a rule that has rule.<id>.level now.
const (
	oldModule = "checks"
	oldStart  = "guard."
)

// renamed gives the key of now for the level of a rule under a key of an older SE: guard.<name>, finding.<name>, rule.<name>.level and
// rule.<name or ID>.on. "" is any other key, and one of an entry that is fixed: it has no level.
func renamed(es []errid.Entry, key string) string {
	name, old := strings.CutPrefix(key, oldStart)
	if !old {
		name, old = strings.CutPrefix(key, "finding.")
	}
	rest, isRule := strings.CutPrefix(key, "rule.")
	on := false
	if isRule {
		if name, on = strings.CutSuffix(rest, onEnd); !on {
			name, old = strings.CutSuffix(rest, ".level")
		}
	}
	i := slices.IndexFunc(es, func(e errid.Entry) bool {
		return e.Fixed == "" && ((old || on) && name == e.Name || on && name == e.ID.String())
	})
	if i < 0 {
		return ""
	}
	return api.LevelKey(es[i].ID.String())
}

// onEnd ends the key of the switch of a rule in an older SE: false is the level off now, and true says nothing.
const onEnd = ".on"

// oldLevel is the refusal of the key of a rule in an older SE, with what writes the value under its key of now; nil for any other key. A
// stricter rule must not fall back in silence. where is the file or the session.
func oldLevel(es []errid.Entry, key string, value any, where string) *msg.Refusal {
	now := renamed(es, key)
	if now == "" {
		return nil
	}
	remedy := UseRenew
	if where != ProjectFile {
		level := fmt.Sprint(value)
		if was, ok := oldLevels()[level]; ok {
			level = was
		}
		remedy = "the person sends /se:cfg set " + now + " " + level + ` --why "<why>" in the chat; that takes the old one out`
	}
	return msg.Refuse(errid.SettingsOldName, where+" sets "+key+", the key of an older SE, so the rule has its usual level", "the key "+now, remedy)
}

// oldLevels gives the level of now for the word of an older SE.
func oldLevels() map[string]string {
	return map[string]string{"warn": "warning", "information": "info", "false": "off"}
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
	if r := NoLevel(es, key, where); r != nil {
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
	if NeedsReason(got, sc.Default(), why) {
		return nil, msg.Refuse(errid.SettingsNoReason,
			where+" sets the sentinel "+p.Key+" to "+fmt.Sprint(got)+" with no reason",
			"a rule away from its default comes with a reason (why)",
			"write it as "+p.Key+": {value: "+fmt.Sprint(got)+", why: <the reason>} in "+ProjectFile+
				", or give --why to se cfg set; until then the sentinel stays "+fmt.Sprint(sc.Default()))
	}
	return got, nil
}

// NeedsReason says whether the value v of a layer does not apply because it has no reason: a rule that blocks by its default def
// comes with one, when somebody turns it down.
func NeedsReason(v, def any, why string) bool {
	return def == resolve.LevelBlock && fmt.Sprint(v) != fmt.Sprint(def) && strings.TrimSpace(why) == ""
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
