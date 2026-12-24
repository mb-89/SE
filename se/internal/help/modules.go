package help

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"se/internal/msg/wiring"
	"se/internal/resolve"
)

// kindModule is the kind of the entry of a module: se help <module>. A search leaves these entries out.
const kindModule = "module"

// modules gives an entry for each module, from its manifest alone: what it collects, what it does with it, what it puts out and
// who uses that.
func modules(ms []resolve.Manifest) []Entry {
	ports := func(m resolve.Manifest, dirs ...wiring.Dir) (names []string) {
		for _, p := range m.Ports {
			if slices.ContainsFunc(dirs, func(d wiring.Dir) bool { return strings.HasPrefix(p.Port, string(d)+" ") }) {
				names = append(names, p.Name...)
			}
		}
		slices.Sort(names)
		return slices.Compact(names)
	}
	var out []Entry
	for _, m := range ms {
		var collects, does, puts []string
		for _, thing := range slices.Sorted(maps.Keys(m.IO)) {
			collects = append(collects, thing+": "+m.IO[thing])
		}
		if in := ports(m, wiring.DirIn); len(in) > 0 {
			collects = append(collects, "from the other modules: "+strings.Join(in, ", "))
		}
		for _, c := range m.Commands {
			does = append(does, "se "+c.Name+": "+c.Purpose)
		}
		for _, name := range ports(m, wiring.DirOut, wiring.DirAnswer) {
			var users []string
			for _, o := range ms {
				if o.Element != m.Element && slices.ContainsFunc(ports(o, wiring.DirIn, wiring.DirCall), func(n string) bool { return n == name || n == wiring.Family(name) }) {
					users = append(users, o.Element)
				}
			}
			slices.Sort(users)
			puts = append(puts, name+": for "+cmp.Or(strings.Join(users, ", "), "no other module"))
		}
		if len(collects)+len(does)+len(puts) == 0 {
			continue // a door: the modules name what it leads to
		}
		text := "The module " + m.Element + " of SE."
		for _, part := range []struct {
			title string
			lines []string
		}{{"It collects:", collects}, {"It does:", does}, {"It puts out:", puts}} {
			if len(part.lines) > 0 {
				text += "\n" + part.title + "\n- " + strings.Join(part.lines, "\n- ")
			}
		}
		out = append(out, Entry{Element: m.Element, Topic: m.Element, Kind: kindModule, Text: text})
	}
	return out
}
