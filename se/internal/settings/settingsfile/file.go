// Package settingsfile reads the files that hold settings: se.yaml and the file of each chat. Who only looks into one of them needs no more
// of the module settings.
package settingsfile

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/api/phrase"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// The requests the owner answers.
const (
	GetName   = "cfg/get"
	SetName   = "cfg/set"
	ResetName = "cfg/reset"
)

// Chats is the folder of the chat layers: <chat>.yaml.
const Chats = ".se/sessions/"

// ChatFile is the file of the chat layer, or "" when the chat names no file.
func ChatFile(chat string) string {
	if chat == "" || chat == "." || chat == ".." || strings.ContainsAny(chat, `/\`) {
		return ""
	}
	return Chats + chat + ".yaml"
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

// skipped gives the top keys of se.yaml that are no parameters of this package: per-step overrides (steps:), the
// template mark, the components list (component.ReadList), the section of the start file RUNME.cmd, and the one that says
// that the project is a module (PS6.1).
func skipped() []string { return []string{"steps", "template", "components", "runme", "module"} }

// ParseProject reads the bytes of se.yaml into dotted keys. A nested map adds its key to the path; a map with the
// field value is the long form {value, why, by}. Problems are refusals with Q5; what can be read is kept.
func ParseProject(data []byte) (map[string]Entry, []*msg.Refusal) {
	return Parse(sio.ProjectFile, data)
}

// Beside is the module of a key that stands beside the modules, in components.se.config itself.
const Beside = "config"

// Parse is ParseProject for the settings file name.
func Parse(name string, data []byte) (map[string]Entry, []*msg.Refusal) {
	out := map[string]Entry{}
	var top map[string]any
	if err := yaml.Unmarshal(data, &top); err != nil {
		return out, []*msg.Refusal{msg.Refuse(errid.SettingsFileForm,
			name+" is no YAML map: "+phrase.YAMLCause(err),
			name+" holds settings as key-value pairs in YAML (DEC-U13)",
			"fix the line the cause names in "+name+"; until then the defaults apply")}
	}
	var probs []*msg.Refusal
	put := func(key string, e Entry) {
		if _, ok := out[key]; ok { // the first one stays
			probs = append(probs, msg.Refuse(errid.SettingsKeyTwice, name+" sets "+key+" twice", "each key once, nested or dotted",
				"keep one of the two lines of "+key+" in "+name))
			return
		}
		out[key] = e
	}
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
			value, long := sub["value"]
			switch {
			case long:
				for f := range sub {
					if f != "value" && f != "why" && f != "by" {
						probs = append(probs, msg.Refuse(errid.SettingsFileField,
							fmt.Sprintf("%s: the long form of %s has the field %s", name, key, f),
							"the long form of a setting has the fields value, why and by",
							"remove the field "+f+" from "+key+" in "+name))
					}
				}
				put(key, Entry{Value: value, Why: text(sub["why"]), By: text(sub["by"]), Module: module})
			case isMap:
				walk(key, sub)
			default:
				put(key, Entry{Value: v, Module: module})
			}
		}
	}
	walk("", top)
	// each module's settings, under its entry (MOD1.13): components.se.config.<module>: {<key>: <value>}
	comps, _ := top["components"].(map[string]any)
	se, _ := comps["se"].(map[string]any)
	config, _ := se["config"].(map[string]any)
	for _, m := range slices.Sorted(maps.Keys(config)) {
		sub, isMap := config[m].(map[string]any)
		_, long := sub["value"]
		if module = m; config[m] != nil && !isMap || long { // a key where a module stands: it applies to nothing, and that is told (placed)
			module, sub = Beside, map[string]any{m: config[m]}
		}
		walk("", sub)
	}
	return out, probs
}

// NeedsReason says whether the value v of a layer does not apply because it has no reason: a rule that blocks by its default def
// comes with one, when somebody turns it down.
func NeedsReason(v, def any, why string) bool {
	return def == resolve.LevelBlock && fmt.Sprint(v) != fmt.Sprint(def) && strings.TrimSpace(why) == ""
}

// Levels are the values of rule.<id>.level, weakest first: off says nothing, and only block refuses an act.
func Levels() []string { return []string{"off", "info", "warning", "error", "critical", "block"} }

// NoLevel gives the refusal of a key that sets the level of an entry that is fixed, which says why; nil for any other key. where is the
// place of the key.
func NoLevel(es []register.Entry, key, where string) *msg.Refusal {
	i := slices.IndexFunc(es, func(e register.Entry) bool { return e.Fixed != "" && key == api.LevelKey(e.ID.String()) })
	if i < 0 {
		return nil
	}
	return msg.Refuse(errid.SettingsLevelFixed, where+" sets the level of "+es[i].ID.String()+", which is fixed: "+es[i].Fixed,
		"the level of a rule; an error that stops what you asked has nothing to turn down", "remove "+key+" from "+where)
}

// text gives a YAML scalar as text, "" for a map or a list: a date as YYYY-MM-DD, a number or a bool as written.
func text(v any) string {
	switch v.(type) {
	case nil, map[string]any, []any:
		return ""
	}
	return fmt.Sprint(resolve.Plain(v))
}
