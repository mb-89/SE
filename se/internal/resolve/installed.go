package resolve

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"se"
	"se/internal/msg"
)

// The IDs of the refusals about installed modules (MOD1.11).
const (
	IDComponentUnknown = "resolve.component.unknown" // se.yaml names a component that no installed module folder is
)

// ModuleFile is the name of the manifest inside an installed module's folder.
const ModuleFile = "module.yaml"

// Program is the program of an installed module: a file in the module's folder that the hub starts and that speaks
// the hub's module protocol (MOD1.11). A module without one is wiring, and its part, if any, runs in the module host.
type Program struct {
	File    string   `yaml:"file"`            // the program's file, relative to the module's folder (the system adds .exe)
	Args    []string `yaml:"args,omitempty"`  // its arguments
	Version string   `yaml:"version"`         // the declared version; the hub adds 8 hex of the program's SHA-256
	Names   []string `yaml:"names,omitempty"` // the standard names the program answers through the hub
}

// Dir gives the folder of an installed module, as the files door reads it; "" for a manifest read from another place.
func (m *Manifest) Dir() string { return m.dir }

// Installed reads the installed module folders of fsys: <module>/module.yaml, one folder per module (P2). The
// folder's name is the module's element. A folder without module.yaml is no module. dir names fsys in a refusal
// and is the folder each manifest's Dir gives. The modules are candidates of a project only where its components
// name them (Check).
func Installed(fsys fs.FS, dir string) ([]*Manifest, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, nil // no folder: nothing installed
	}
	var ms []*Manifest
	var errs []error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		file := path.Join(e.Name(), ModuleFile)
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			continue
		}
		p := path.Join(dir, file)
		m, err := Parse(p, data)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if m.Element != e.Name() {
			errs = append(errs, &msg.Refusal{ID: IDComponentUnknown,
				Cause:       fmt.Sprintf("%s: the element is %q, and the module's folder is %q", p, m.Element, e.Name()),
				Expectation: "an installed module's folder is named by its element",
				Remedy:      "run the installer again to repair " + e.Name()})
			continue
		}
		m.dir = path.Join(dir, e.Name())
		ms = append(ms, m)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return ms, nil
}

// Core gives the manifests of the hub and of its doors: what the hub needs to run at all. They are part of the hub
// and in every plan; no component list names them (MOD1.11).
func Core() ([]*Manifest, error) {
	ms, err := load(se.Core(), "se", false)
	for _, m := range ms {
		m.core = true
	}
	return ms, err
}

// Shipped gives SE's own modules as the installer writes them: the files of each module's folder, by their path
// <module>/<file> below ~/.se/modules. The hub never reads it: the installed folders are its one source (MOD1.11).
func Shipped() (map[string][]byte, error) {
	fsys := se.Modules()
	core, err := Core()
	if err != nil {
		return nil, err
	}
	ms, err := Load(fsys, "se")
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, m := range ms {
		if slices.ContainsFunc(core, func(c *Manifest) bool { return c.Element == m.Element }) {
			continue
		}
		folder := path.Dir(strings.TrimPrefix(m.path, "se/"))
		err := fs.WalkDir(fsys, folder, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(fsys, p)
			out[path.Join(m.Element, strings.TrimPrefix(p, folder+"/"))] = b
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// named gives the modules of ms that the project's component list names. One refusal names every component that no
// installed folder is. A component that names its own source (remote or path) needs no installed folder: it is a
// template module, which the document element loads from there (SET1.3).
func named(p Project, ms []*Manifest) ([]*Manifest, []*msg.Refusal) {
	var out []*Manifest
	var missing []string
	for _, c := range p.Components {
		i := slices.IndexFunc(ms, func(m *Manifest) bool { return !m.core && m.Element == c })
		if i < 0 && slices.Contains(p.Sourced, c) {
			continue
		}
		if i < 0 {
			missing = append(missing, c)
			continue
		}
		out = append(out, ms[i])
	}
	if len(missing) == 0 {
		return out, nil
	}
	return out, []*msg.Refusal{{ID: IDComponentUnknown,
		Cause:       "the component list names " + strings.Join(missing, ", ") + ", and no installed module folder has that name",
		Expectation: "each component, SE's own modules included, is a module folder in ~/.se/modules",
		Remedy:      "run RUNME setup install, which writes the module folders; or take a component you added out of se.yaml"}}
}
