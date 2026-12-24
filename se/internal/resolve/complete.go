package resolve

import (
	"maps"
	"slices"
	"strings"

	"se/internal/msg/wiring"
)

// Complete gives the values that components.se.connect.<key> may take in the project p (MOD1.14, MOD1 D8): the
// catalog names whose kind and type match the port <module>.<port>, then the links <module>.<port> to another
// module's port of that type. Each value it gives passes Check with that connect: set. A key that is no port gives
// none. The language server (CK6.1) offers them in the editor.
func Complete(p Project, names wiring.Names, modules []*Manifest, key string) []string {
	mod, local, _ := strings.Cut(key, ".")
	var port Port
	for _, m := range modules {
		if m.Element == mod {
			port = m.Ports[local]
		}
	}
	spec, cause := wiring.ParsePort(port.Port, port.Relies)
	if cause != "" {
		return nil
	}
	value := spec.Dir == wiring.DirOut || spec.Dir == wiring.DirIn
	matches := func(n wiring.Name) bool {
		if value {
			return n.Kind == wiring.KindValue && n.Type == spec.Type
		}
		return n.Kind == wiring.KindRequest && n.Type == spec.Type && n.Answers == spec.Answers
	}
	var cands []string
	for _, n := range slices.Sorted(maps.Keys(names)) {
		if matches(names[n]) && (!wiring.IsFamily(n) || spec.Dir == wiring.DirIn) {
			cands = append(cands, n)
		}
	}
	if spec.Dir == wiring.DirIn || spec.Dir == wiring.DirCall { // a link reads or calls another module's port
		lead := map[wiring.Dir]wiring.Dir{wiring.DirIn: wiring.DirOut, wiring.DirCall: wiring.DirAnswer}[spec.Dir]
		var links []string
		for _, m := range modules {
			if m.Element == mod {
				continue
			}
			for l, pt := range m.Ports {
				if s, cause := wiring.ParsePort(pt.Port, nil); cause == "" && s.Dir == lead && s.Type == spec.Type && s.Answers == spec.Answers {
					links = append(links, m.Element+"."+l)
				}
			}
		}
		slices.Sort(links)
		cands = append(cands, links...)
	}
	var out []string
	for _, c := range cands {
		q := Project{Connect: maps.Clone(p.Connect)}
		if q.Connect == nil {
			q.Connect = map[string]string{}
		}
		q.Connect[key] = c
		if _, errs := Check(q, names, modules); len(errs) == 0 {
			out = append(out, c)
		}
	}
	return out
}
