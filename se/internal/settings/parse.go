package settings

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
	"se/internal/errid"
	"se/internal/msg"
)

// skipped gives the top keys of se.yaml that are no parameters of this package: per-step overrides (steps:), the
// template mark, the components list (components.go), the section of the start file RUNME.cmd, and the one that says
// that the project is a module (PS6.1).
func skipped() []string { return []string{"steps", "template", "components", "runme", "module"} }

// Entry is one value of se.yaml, with the reason and the setter of its long form.
type Entry struct {
	Value any
	Why   string
	By    string
	// Module is the module whose entry of se.yaml holds the key, components.se.config.<module> (MOD1.13); "" at
	// the top of the file.
	Module string
}

// ParseProject reads the bytes of se.yaml into dotted keys. A nested map adds its key to the path; a map with the
// field value is the long form {value, why, by}. Problems are refusals with Q5; what can be read is kept.
func ParseProject(data []byte) (map[string]Entry, []*msg.Refusal) { return Parse(ProjectFile, data) }

// parse is ParseProject for the settings file name.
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
				e := Entry{Value: sub["value"], Why: Text(sub["why"]), By: Text(sub["by"]), Module: module}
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

// Text gives a YAML scalar as text: a date as YYYY-MM-DD, a number or a bool as written; "" for any other value.
func Text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case time.Time:
		if x.Equal(x.Truncate(24 * time.Hour)) {
			return x.Format(time.DateOnly)
		}
		return x.Format(time.RFC3339)
	case int, float64, bool:
		return fmt.Sprint(x)
	}
	return ""
}
