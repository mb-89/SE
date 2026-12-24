package resolve

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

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
	// Hooks are the rows of the hook table H, in the order of the modules; Agents the agent files: name -> the path
	// of the file below se/ (MOD1.7).
	Hooks  []Hook
	Agents map[string]string
	// Parts are the modules with a part: the module host runs them (MOD1.9.2). A module comes after those whose requests it
	// asks, as it may ask them at its start.
	Parts []string
	Apart []Apart // the parts that run in a program of their own each
}

// Apart is a part Name of the module Module that runs in a program of its own.
type Apart struct{ Name, Module string }

// Owns merges the modules' owns:, door: and outside: entries. A path owned twice gives a refusal that names both
// modules; the table then holds the first.
func Owns(ms []*Manifest) (Table, []*msg.Refusal) {
	t := Table{Owners: map[string]string{}, Formats: map[string]string{}, Items: map[string]string{}, Remedy: map[string]string{},
		Doors: map[string][]string{}, Agents: map[string]string{}, NoDoor: map[string]string{}, Git: map[string]string{}}
	var errs []*msg.Refusal
	twice := func(p, a, b string) {
		errs = append(errs, msg.Refuse(errid.ResolveOwnsTwo,
			fmt.Sprintf("%s is owned by %s and by %s", p, a, b),
			"each path has one owner",
			"remove the path from the owns: of one of the two modules"))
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
		for _, a := range m.Agents {
			t.Agents[path.Base(a)] = path.Join(path.Dir(strings.TrimPrefix(m.Path(), "se/")), a)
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
	t.Parts = partsInOrder(ms)
	for _, m := range ms {
		for _, name := range m.Apart {
			t.Apart = append(t.Apart, Apart{name, m.Element})
		}
	}
	return t, errs
}

// partsInOrder gives the modules of ms with a part, each after those that answer the requests of its call ports. In a
// circle the module that comes first in ms is asked for first. A port with the name of a part of its own program (apart) sets no
// order: that program answers it.
func partsInOrder(ms []*Manifest) []string {
	answers := map[string]*Manifest{}
	for _, m := range ms {
		for local, p := range m.Ports {
			if strings.HasPrefix(p.Port, string(msg.DirAnswer)+" ") && len(p.Name) == 1 && !slices.Contains(m.Apart, local) {
				answers[p.Name[0]] = m
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	var visit func(m *Manifest)
	visit = func(m *Manifest) {
		if m == nil || seen[m.Element] {
			return
		}
		seen[m.Element] = true
		for _, local := range slices.Sorted(maps.Keys(m.Ports)) {
			if p := m.Ports[local]; strings.HasPrefix(p.Port, string(msg.DirCall)+" ") && len(p.Name) == 1 {
				visit(answers[p.Name[0]])
			}
		}
		if m.Part {
			out = append(out, m.Element)
		}
	}
	for _, m := range ms {
		visit(m)
	}
	return out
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
