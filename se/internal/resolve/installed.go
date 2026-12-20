package resolve

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"

	"se/internal/msg"
)

// The IDs of the refusals about installed modules (MOD1.11).
const (
	IDComponentUnknown = "resolve.component.unknown" // se.yaml names a component that no installed module folder is
	IDComponentClash   = "resolve.component.clash"   // an installed module has the element of a built-in module
)

// ModuleFile is the name of the manifest inside an installed module's folder.
const ModuleFile = "module.yaml"

// Program is the program of an installed module: a file in the module's folder that the hub starts and that speaks
// the hub's module protocol (MOD1.11). A built-in module has none; its parts run in the module host.
type Program struct {
	File    string   `yaml:"file"`            // the program's file, relative to the module's folder (the system adds .exe)
	Args    []string `yaml:"args,omitempty"`  // its arguments
	Version string   `yaml:"version"`         // the declared version; the hub adds 8 hex of the program's SHA-256
	Names   []string `yaml:"names,omitempty"` // the standard names the program answers through the hub
}

// Dir gives the folder of an installed module, as the files door reads it; "" for a built-in module.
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
		m.installed, m.dir = true, path.Join(dir, e.Name())
		ms = append(ms, m)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return ms, nil
}

// Named gives the installed modules of ms that the project's components name, and refuses a component that no
// installed module is.
func Named(p Project, ms []*Manifest) ([]*Manifest, []*msg.Refusal) {
	var out []*Manifest
	var errs []*msg.Refusal
	for _, c := range p.Components {
		i := slices.IndexFunc(ms, func(m *Manifest) bool { return m.installed && m.Element == c })
		if i < 0 {
			errs = append(errs, &msg.Refusal{ID: IDComponentUnknown,
				Cause:       fmt.Sprintf("se.yaml names the component %s, and no module of that name is installed", c),
				Expectation: "each component of se.yaml, other than se, is an installed module folder in ~/.se/modules",
				Remedy:      "install the module with RUNME setup, or take the component out of se.yaml"})
			continue
		}
		if slices.ContainsFunc(ms, func(m *Manifest) bool { return !m.installed && m.Element == c }) {
			errs = append(errs, &msg.Refusal{ID: IDComponentClash,
				Cause:       fmt.Sprintf("the installed module %s has the element of a built-in module", c),
				Expectation: "an installed module's element is no element of SE",
				Remedy:      "remove the module with RUNME setup, or install it under another name"})
			continue
		}
		out = append(out, ms[i])
	}
	return out, errs
}
