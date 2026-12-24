package settings

import (
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The level of a finding (ER1.7): each entry of the register that is not fixed has the setting rule.<id>.level, for the modules
// of SE and for those from outside. The person sets it; the entry gives its default.

// Levels are the values of rule.<id>.level. off drops the finding.
func Levels() []string { return []string{"off", "info", "warning", "error", "critical"} }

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
		out = append(out, Param{Key: api.LevelKey(e.ID.String()), Schema: strings.Join(alts, " | "), Core: true})
	}
	return out
}

// NoLevel gives the refusal of a key that sets the level of an entry in a way that is gone or cannot be: by its old ID, which
// names the new key, or of an entry that is fixed, which says why. nil is any other key. where is the place of the key.
func NoLevel(es []errid.Entry, key, where string) *msg.Refusal {
	e, now, ok := renamed(es, key)
	switch {
	case !ok:
		return nil
	case e.Fixed != "":
		return msg.Refuse(errid.SettingsLevelFixed, where+" sets the level of "+e.ID.String()+", which is fixed: "+e.Fixed,
			"the level of a rule; an error that stops what you asked has nothing to turn down", "remove "+key+" from "+where)
	case len(now) == 0:
		return nil
	}
	names := strings.Join(now, " and ")
	remedy := "write " + names + " in place of " + key
	if strings.HasSuffix(key, ".on") {
		remedy = "set " + names + " to off in place of " + key + " false"
	}
	return msg.Refuse(errid.SettingsKeyUnknown, where+" sets "+key+", which is "+names+" now",
		"the ID of the rule, as its finding shows it", remedy)
}

// renamed gives the entry of the register es that an old key of a level names, or a key of an entry that is fixed, and the
// keys it has now: more than one where a rule of before is several now, and none where the entry is fixed.
func renamed(es []errid.Entry, key string) (e errid.Entry, now []string, ok bool) {
	old, finding := strings.CutPrefix(key, "finding.")
	part := "level"
	if !finding {
		rest, isRule := strings.CutPrefix(key, "rule.")
		i := strings.LastIndex(rest, ".")
		if !isRule || i < 0 {
			return e, nil, false
		}
		old, part = rest[:i], rest[i+1:]
	}
	for _, x := range es {
		if (old == "" || old != x.Was && old != x.Name) && (finding || old != x.ID.String() || x.Fixed == "" && part != "on") {
			continue
		}
		if !ok {
			e, ok = x, true
		}
		if x.Fixed == "" && (part == "level" || part == "on") {
			now = append(now, api.LevelKey(x.ID.String())) // rule.<id>.on of an older SE is the level off
		}
	}
	return e, now, ok
}
