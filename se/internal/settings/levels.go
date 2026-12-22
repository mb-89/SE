package settings

import (
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The level of a finding (ER1.7): each entry of the register that is not fixed has the setting rule.<id>.level, for the modules
// of SE and for those from outside. The person sets it; the entry gives its default.

// Levels are the values of rule.<id>.level. off drops the finding.
func Levels() []string { return []string{"off", "info", "warning", "error", "critical"} }

// levelKey is the key of the level of the entry id.
func levelKey(id string) string { return "rule." + id + ".level" }

// register gives the entries of the errors: of the manifests.
func register(manifests sio.Value) ([]errid.Entry, error) {
	var out []errid.Entry
	for _, m := range manifests.Messages {
		it, err := item(manifestsName, m)
		if err != nil {
			return nil, err
		}
		for _, raw := range list(it.Fields["errors"]) {
			e, _ := raw.(map[string]any)
			if id := text(e["id"]); id != "" {
				out = append(out, errid.Entry{ID: errid.Read(id), Name: text(e["name"]), Level: text(e["level"]),
					Fixed: text(e["fixed"]), Was: text(e["was"])})
			}
		}
	}
	return out, nil
}

// levelParams gives the parameter of each entry that is not fixed.
func levelParams(es []errid.Entry) []Param {
	var out []Param
	for _, e := range es {
		if e.Fixed != "" {
			continue
		}
		alts := Levels()
		for i, l := range alts {
			if alts[i] = strconv.Quote(l); l == e.Level {
				alts[i] = "*" + alts[i]
			}
		}
		out = append(out, Param{Key: levelKey(e.ID.String()), Schema: strings.Join(alts, " | "), Core: true})
	}
	return out
}

// NoLevel gives the refusal of a key that sets the level of an entry in a way that is gone or cannot be: by its old ID, which
// names the new key, or of an entry that is fixed, which says why. nil is any other key. where is the place of the key.
func NoLevel(es []errid.Entry, key, where string) *msg.Refusal {
	old, finding := strings.CutPrefix(key, "finding.")
	part := "level"
	if !finding {
		rest, ok := strings.CutPrefix(key, "rule.")
		i := strings.LastIndex(rest, ".")
		if !ok || i < 0 {
			return nil
		}
		old, part = rest[:i], rest[i+1:]
	}
	i := slices.IndexFunc(es, func(e errid.Entry) bool {
		return old != "" && (old == e.Was || old == e.Name) || !finding && old == e.ID.String() && e.Fixed != ""
	})
	switch {
	case i < 0:
		return nil
	case es[i].Fixed != "":
		return msg.Refuse(errid.SettingsLevelFixed, where+" sets the level of "+es[i].ID.String()+", which is fixed: "+es[i].Fixed,
			"the level of a rule; an error that stops what you asked has nothing to turn down", "remove "+key+" from "+where)
	}
	now := "rule." + es[i].ID.String() + "." + part
	return msg.Refuse(errid.SettingsKeyUnknown, where+" sets "+key+", and "+old+" is "+es[i].ID.String()+" now",
		"the ID of the rule, as its finding shows it", "write "+now+" in place of "+key)
}

// Leveled gives fs at the levels that the person set in settings (LevelOf): a finding set off is dropped.
func Leveled(fs []msg.Finding, settings sio.Value) []msg.Finding {
	out := make([]msg.Finding, 0, len(fs))
	for _, f := range fs {
		level, ok := LevelOf(settings, f.Rule, f.Severity)
		if !ok {
			continue
		}
		f.Severity = level
		out = append(out, f)
	}
	return out
}

// LevelOf gives the level of a finding of rule from settings/effective: off drops the finding (false). With no value of the
// person, the level that the check reported. The level of the project counts, never one of a chat: a push is for everyone.
func LevelOf(settings sio.Value, rule, reported string) (string, bool) {
	for _, m := range settings.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || s.Session != "" || s.Key != levelKey(rule) || s.Source == FromDefault {
			continue
		}
		l, _ := s.Value.(string)
		return l, l != "off"
	}
	return reported, true
}
