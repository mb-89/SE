package resolve

import (
	"maps"
	"slices"
	"strings"

	"se/internal/msg"
)

// Complete gives the values that components.se.connect.<key> may take in the project p (MOD1.14, MOD1 D8): the
// catalog names whose kind and type match the port <module>.<port>, then the links <module>.<port> to another
// module's port of that type. Each value it gives passes Check with that connect: set. A key that is no port gives
// none. The language server (CK6.1) offers them in the editor.
func Complete(p Project, names msg.Names, modules []*Manifest, key string) []string {
	mod, local, _ := strings.Cut(key, ".")
	var spec msg.Port
	found := false
	for _, m := range modules {
		if pt, ok := m.Ports[local]; ok && m.Element == mod {
			s, cause := msg.ParsePort(pt.Port, pt.Relies)
			spec, found = s, cause == ""
		}
	}
	if !found {
		return nil
	}
	value := spec.Dir == msg.DirOut || spec.Dir == msg.DirIn
	matches := func(n msg.Name) bool {
		if value {
			return n.Kind == msg.KindValue && n.Type == spec.Type
		}
		return n.Kind == msg.KindRequest && n.Type == spec.Type && n.Answers == spec.Answers
	}
	var cands []string
	for _, n := range slices.Sorted(maps.Keys(names)) {
		if matches(names[n]) && (!msg.IsFamily(n) || spec.Dir == msg.DirIn) {
			cands = append(cands, n)
		}
	}
	if spec.Dir == msg.DirIn || spec.Dir == msg.DirCall { // a link reads or calls another module's port
		lead := map[msg.Dir]msg.Dir{msg.DirIn: msg.DirOut, msg.DirCall: msg.DirAnswer}[spec.Dir]
		var links []string
		for _, m := range modules {
			if m.Element == mod {
				continue
			}
			for l, pt := range m.Ports {
				if s, cause := msg.ParsePort(pt.Port, nil); cause == "" && s.Dir == lead && s.Type == spec.Type && s.Answers == spec.Answers {
					links = append(links, m.Element+"."+l)
				}
			}
		}
		slices.Sort(links)
		cands = append(cands, links...)
	}
	var out []string
	for _, c := range cands {
		q := Project{Connect: maps.Clone(p.Connect), Components: p.Components}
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
