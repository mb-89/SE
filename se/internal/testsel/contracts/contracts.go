// Package contracts says whose contract a file is of, and what a change reaches when a contract stands before the code (F29).
package contracts

import (
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
)

// manifestName is the file that makes a folder a module (manifest/1).
const manifestName = "module.yaml"

// contractFile says whether a file of the name, in the folder of a module.yaml, is of the contract of that module.
func contractFile(name string) bool {
	return name == manifestName || name == "examples.cue" || name == "contract_test.go" || name == "suite_test.go" ||
		strings.HasSuffix(name, "_contract_test.go")
}

// contractOf gives the folder of the module whose contract the file p is of; false for any other file. The module is one
// of modules.yaml, where its suite is the contract, or a folder with a module.yaml. It reads a file only for a name that
// a contract has.
func contractOf(f sio.Files, modules []checks.Module, p string) (string, bool) {
	for _, m := range modules {
		if m.Suite == p {
			return strings.TrimSuffix(m.Folder, "/"), true
		}
	}
	if !contractFile(path.Base(p)) {
		return "", false
	}
	if path.Base(p) != manifestName { // a module.yaml that is gone was one
		if _, err := f.Read(path.Join(path.Dir(p), manifestName)); err != nil {
			return "", false
		}
	}
	return path.Dir(p), true
}

// Of gives for each of the files changed that is of a contract the folder of its module.
func Of(f sio.Files, modules []checks.Module, changed []string) map[string]string {
	out := map[string]string{}
	for _, c := range changed {
		if folder, ok := contractOf(f, modules, c); ok {
			out[c] = folder
		}
	}
	return out
}

// Under says whether the path p is the path top, or lies below it: se/ab is not below se/a.
func Under(p, top string) bool { return top == "." || p == top || strings.HasPrefix(p, top+"/") }

// Bound is the module that a package is in: its folder, "" for none, and whether a contract stands before its code. A
// module.yaml alone promises nothing.
type Bound struct {
	folder   string
	contract bool
}

// BoundOf gives the module of the package in the folder dir: the nearest folder with a module.yaml, else the module of
// modules.yaml.
func BoundOf(f sio.Files, modules []checks.Module, dir string) Bound {
	for d := dir; d != "."; d = path.Dir(d) {
		if _, err := f.Read(path.Join(d, manifestName)); err != nil {
			continue
		}
		names, _ := f.List(d)
		return Bound{d, slices.ContainsFunc(names, func(n string) bool { return n != manifestName && contractFile(n) })}
	}
	if m, ok := checks.ModuleOf(modules, dir+"/"); ok {
		return Bound{strings.TrimSuffix(m.Folder, "/"), m.Suite != ""}
	}
	return Bound{}
}

// Package is a package of the project, as Reached reads it: its folder, its files as built for use, the packages it
// builds from, and its module.
type Package struct {
	Dir   string
	Files []string
	Deps  []string
	In    Bound
}

// open says why a change behind dep reaches the package p, which builds from it: no contract stands between the two. "" where one does.
func (p Package) open(dep Package) string {
	switch {
	case dep.In.folder == "":
		return "it is in no module"
	case dep.In.folder == p.In.folder:
		return "both are in the module " + p.In.folder
	case !dep.In.contract:
		return "its module " + dep.In.folder + " has no contract"
	}
	return ""
}

// Reached says whether a change of the files changed reaches the leg of the paths, with a line for each file that
// decides: a file of the leg; one of ruling, the files that rule the build of each package; a file of a package that the
// code of the leg builds from, with no contract between the two; or the contract of another module that it builds from.
// contracts gives for a changed file of a contract the folder of its module.
func Reached(paths, changed, ruling []string, pkgs map[string]Package, contracts map[string]string) []string {
	why := func(c string) string {
		if at := slices.IndexFunc(paths, func(p string) bool { return Under(c, p) }); at >= 0 {
			return "it is below " + paths[at]
		}
		if slices.Contains(ruling, c) {
			return "it rules the build of every package"
		}
		reached := ""
		for _, ip := range slices.Sorted(maps.Keys(pkgs)) {
			own := pkgs[ip]
			if !slices.ContainsFunc(paths, func(p string) bool { return Under(own.Dir, p) }) {
				continue // no package of the leg
			}
			for _, d := range own.Deps {
				dep, ok := pkgs[d]
				if !ok { // a package of Go, or of another project
					continue
				}
				switch open := own.open(dep); {
				case open == "" && dep.In.folder == contracts[c]:
					return "it is of the contract of " + contracts[c] + ", and " + own.Dir + " builds from that module"
				case open != "" && reached == "" && slices.Contains(dep.Files, c):
					reached = own.Dir + " builds from it, and " + open
				}
			}
		}
		return reached
	}
	var out []string
	for _, c := range changed {
		if w := why(c); w != "" {
			out = append(out, c+": "+w)
		}
	}
	return out
}
