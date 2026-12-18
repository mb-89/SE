package resolve

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/msg"
)

// IDOwnedTwice is the refusal of a path that two modules own (MOD1.5 O2).
const IDOwnedTwice = "resolve.owns.two"

// Table is the merge of every module's owns: and door: (MOD1.5): the owner, format and local flag of each path, the
// paths items/put writes for a module, and the door map of the boundary check.
type Table struct {
	Owners  map[string]string   // path -> the module that writes it; a folder ends in /
	Formats map[string]string   // path -> the format its files name (C41)
	Local   []string            // the machine-local paths, sorted: never committed
	Items   map[string]string   // path -> the module items/put writes it for
	Remedy  map[string]string   // module -> the remedy of its refused items/put
	Doors   map[string][]string // door folder -> the outside things it leads to
	NoDoor  map[string]string   // outside thing -> the reason it has no door
	Git     map[string]string   // file (from se/) -> the reason it may run git
	// Blocklists are the doors' shell block lists (MOD1.6), in the order of the modules: the files door's lists
	// paths, the others commands.
	Blocklists []Blocklist
	// Hooks are the rows of the hook table H, in the order of the modules; Agents the agent files: name -> the path
	// of the file below se/ (MOD1.7).
	Hooks  []Hook
	Agents map[string]string
	// Parts are the modules with a part, in the order of the modules: the module host runs them (MOD1.9.2).
	Parts []string
}

// Owns merges the modules' owns:, door: and outside: entries. A path owned twice gives a refusal that names both
// modules; the table then holds the first.
func Owns(ms []*Manifest) (Table, []*msg.Refusal) {
	t := Table{Owners: map[string]string{}, Formats: map[string]string{}, Items: map[string]string{}, Remedy: map[string]string{},
		Doors: map[string][]string{}, Agents: map[string]string{}, NoDoor: map[string]string{}, Git: map[string]string{}}
	var errs []*msg.Refusal
	twice := func(p, a, b string) {
		errs = append(errs, &msg.Refusal{ID: IDOwnedTwice,
			Cause:       fmt.Sprintf("%s is owned by %s and by %s", p, a, b),
			Expectation: "each path has one owner",
			Remedy:      "remove the path from the owns: of one of the two modules"})
	}
	for _, m := range ms {
		for _, o := range m.Owns {
			table := t.Owners
			if o.Items {
				table = t.Items
			}
			if prev, ok := table[o.Path]; ok {
				twice(o.Path, prev, m.Element)
				continue
			}
			table[o.Path] = m.Element
			if o.Format != "" {
				t.Formats[o.Path] = o.Format
			}
			if o.Remedy != "" {
				t.Remedy[m.Element] = o.Remedy
			}
			if o.Local {
				t.Local = append(t.Local, o.Path)
			}
		}
		t.Hooks = append(t.Hooks, m.Hooks...)
		if m.Part {
			t.Parts = append(t.Parts, m.Element)
		}
		for _, a := range m.Agents {
			t.Agents[path.Base(a)] = path.Join(path.Dir(strings.TrimPrefix(m.Path(), "se/")), a)
		}
		if m.Blocklist != nil {
			t.Blocklists = append(t.Blocklists, *m.Blocklist)
		}
		if m.Door != nil {
			t.Doors[m.Element] = slices.Clone(m.Door.Leads)
			for f, why := range m.Door.Git {
				t.Git["internal/io/"+m.Element+"/"+f] = why
			}
		}
		for _, thing := range slices.Sorted(maps.Keys(m.Outside)) {
			if why := m.Outside[thing].NoDoor; why != "" {
				t.NoDoor[thing] = why
			}
		}
	}
	slices.Sort(t.Local)
	return t, errs
}

// BuiltinTable gives the table of the modules built into SE. The built-in modules own each path once, so it has no
// error; a module.yaml that does not load is a broken build.
func BuiltinTable() Table {
	fsys, root := Builtin()
	ms, err := Load(fsys, root)
	if err != nil {
		panic("the built-in modules do not load: " + err.Error())
	}
	t, _ := Owns(ms)
	return t
}

// Owner gives the module that owns p in the table owners: the longest path that is p or a folder above it.
func Owner(owners map[string]string, p string) string {
	best, owner := "", ""
	for k, o := range owners {
		ok := p == k || len(k) > 0 && k[len(k)-1] == '/' && len(p) > len(k) && p[:len(k)] == k
		if ok && len(k) > len(best) {
			best, owner = k, o
		}
	}
	return owner
}
