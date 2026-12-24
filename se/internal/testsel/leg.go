package testsel

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
)

// A platform leg is a test run on one system, such as Windows. `se test --leg <path>...` says whether a change reaches
// it (F29.c): it runs when its module, the contract of its module or the contract of a module that it uses changed. The
// code behind an unchanged contract does not reach it: the tests of that contract look at it.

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

// contractsOf gives for each of the files changed that is of a contract the folder of its module.
func contractsOf(f sio.Files, modules []checks.Module, changed []string) map[string]string {
	out := map[string]string{}
	for _, c := range changed {
		if folder, ok := contractOf(f, modules, c); ok {
			out[c] = folder
		}
	}
	return out
}

// modulesOf gives the modules of modules.yaml; none for a project with no such list.
func modulesOf(x sio.IO) ([]checks.Module, error) {
	modules, err := checks.Modules(x.Files)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	return modules, err
}

// under says whether the path p is the path top, or lies below it: se/ab is not below se/a.
func under(p, top string) bool { return top == "." || p == top || strings.HasPrefix(p, top+"/") }

// bound is the module that a package is in: its folder, "" for none, and whether a contract stands before its code. A
// module.yaml alone promises nothing.
type bound struct {
	folder   string
	contract bool
}

// boundOf gives the module of the package in the folder dir: the nearest folder with a module.yaml, else the module of
// modules.yaml.
func boundOf(f sio.Files, modules []checks.Module, dir string) bound {
	for d := dir; d != "."; d = path.Dir(d) {
		if _, err := f.Read(path.Join(d, manifestName)); err != nil {
			continue
		}
		names, _ := f.List(d)
		return bound{d, slices.ContainsFunc(names, func(n string) bool { return n != manifestName && contractFile(n) })}
	}
	if m, ok := checks.ModuleOf(modules, dir+"/"); ok {
		return bound{strings.TrimSuffix(m.Folder, "/"), m.Suite != ""}
	}
	return bound{}
}

// legPackage is a package of the project, as legDecide reads it: its folder, its files as built for use, the packages it
// builds from, and its module.
type legPackage struct {
	dir   string
	files []string
	deps  []string
	in    bound
}

// open says why a change behind dep reaches the package p, which builds from it: no contract stands between the two. "" where one does.
func (p legPackage) open(dep legPackage) string {
	switch {
	case dep.in.folder == "":
		return "it is in no module"
	case dep.in.folder == p.in.folder:
		return "both are in the module " + p.in.folder
	case !dep.in.contract:
		return "its module " + dep.in.folder + " has no contract"
	}
	return ""
}

// legDecide says whether a change of the files changed reaches the leg of the paths, with a line for each file that
// decides: a file of the leg; one of ruling, the files that rule the build of each package; a file of a package that the
// code of the leg builds from, with no contract between the two; or the contract of another module that it builds from.
// contracts gives for a changed file of a contract the folder of its module.
func legDecide(paths, changed, ruling []string, pkgs map[string]legPackage, contracts map[string]string) []string {
	why := func(c string) string {
		if at := slices.IndexFunc(paths, func(p string) bool { return under(c, p) }); at >= 0 {
			return "it is below " + paths[at]
		}
		if slices.Contains(ruling, c) {
			return "it rules the build of every package"
		}
		reached := ""
		for _, ip := range slices.Sorted(maps.Keys(pkgs)) {
			own := pkgs[ip]
			if !slices.ContainsFunc(paths, func(p string) bool { return under(own.dir, p) }) {
				continue // no package of the leg
			}
			for _, d := range own.deps {
				dep, ok := pkgs[d]
				if !ok { // a package of Go, or of another project
					continue
				}
				switch open := own.open(dep); {
				case open == "" && dep.in.folder == contracts[c]:
					return "it is of the contract of " + contracts[c] + ", and " + own.dir + " builds from that module"
				case open != "" && reached == "" && slices.Contains(dep.files, c):
					reached = own.dir + " builds from it, and " + open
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

// leg is `se test --leg <path>... [--since <commit>]`: "run" or "skip" on the first line, then why. It runs no test,
// keeps nothing and asks no hub. In doubt it says run.
func leg(x sio.IO, paths []string, since string) cli.Answer {
	for i, p := range paths {
		paths[i] = path.Clean(p)
		_, no := x.Files.Read(paths[i])
		if names, err := x.Files.List(paths[i]); no != nil && (err != nil || len(names) == 0) {
			return cli.Refuse(errid.TestselUnknown, "the leg names "+p+", and there is no such file or folder", "name each path from the top of the repository")
		}
	}
	changed, err := x.VCS.Changed(since)
	if err != nil {
		if _, none := x.VCS.Head("HEAD"); none != nil {
			return cli.Refuse(errid.VcNoRepository, err.Error(), "run se test --leg in a Git repository with a commit")
		}
		return cli.Result("run\nGit does not know the commit " + since + ", so SE cannot say what changed")
	}
	modules, err := modulesOf(x) // none: the folders with a module.yaml
	mods, gone := goModules(x, changed)
	if err != nil || gone != nil {
		return cli.Result("run\nSE cannot say what the leg reaches (" + cmp.Or(gone, err).Error() + ")")
	}
	contracts := contractsOf(x.Files, modules, changed)
	var why []string
	for _, m := range mods {
		plain, _, dirs, err := goPackages(x, m)
		if err != nil {
			return cli.Fail(errid.TestselFailed, "cannot say what the leg builds from ("+err.Error()+")", "repair it, or run the leg")
		}
		pkgs := map[string]legPackage{}
		for ip, p := range plain {
			q := legPackage{dir: dirs[ip], deps: p.Deps, in: boundOf(x.Files, modules, dirs[ip])}
			for _, f := range p.sources() {
				q.files = append(q.files, path.Join(q.dir, f))
			}
			pkgs[ip] = q
		}
		for c, dir := range goneFiles(x, changed, dirs) { // go names only the files that are there
			for ip, p := range pkgs {
				if p.dir == dir && !strings.HasSuffix(c, "_test.go") {
					p.files = append(p.files, c)
					pkgs[ip] = p
				}
			}
		}
		why = append(why, legDecide(paths, changed, moduleFiles(m), pkgs, contracts)...)
	}
	if slices.Sort(why); len(why) == 0 {
		return cli.Result(fmt.Sprintf("skip\nno changed file reaches it (%d changed since %s)", len(changed), since))
	}
	return cli.Result("run\n" + strings.Join(slices.Compact(why), "\n"))
}
