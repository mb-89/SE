package settings

import (
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io/port"
	"se/internal/resolve"
)

// The level of a finding (ER1.7): each entry of the register that is not fixed has the setting rule.<id>.level, for the modules
// of SE and for those from outside. The person sets it; the entry gives its default.

// registered gives the entries of the rules: of the manifests.
func registered(manifests sio.Value) ([]register.Entry, error) {
	var out []register.Entry
	for _, m := range manifests.Messages {
		it, err := item(manifestsName, m)
		if err != nil {
			return nil, err
		}
		for _, raw := range list(it.Fields["rules"]) {
			e, _ := raw.(map[string]any)
			if id := str(e["id"]); id != "" {
				x := register.Entry{ID: errid.Read(id), Name: str(e["name"]), Level: str(e["level"]), Fixed: str(e["fixed"])}
				for _, d := range list(e["doors"]) {
					x.Doors = append(x.Doors, str(d))
				}
				out = append(out, x)
			}
		}
	}
	return out, nil
}

// levelParams gives the parameter of each entry that is not fixed.
func levelParams(es []register.Entry) []Param {
	var out []Param
	for _, e := range es {
		if e.Fixed != "" {
			continue
		}
		alts := Levels()
		if len(e.Doors) == 0 { // it sees what is done already, so critical is the highest
			alts = alts[:len(alts)-1]
		}
		for i, l := range alts {
			if alts[i] = strconv.Quote(l); l == e.Level {
				alts[i] = "*" + alts[i]
			}
		}
		out = append(out, Param{Key: api.LevelKey(e.ID.String()), Schema: strings.Join(alts, " | "), Core: true, Rule: e.Level == resolve.LevelBlock})
	}
	return out
}
