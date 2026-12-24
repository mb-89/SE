package testsel

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/testsel/contracts"
)

// A platform leg is a test run on one system, such as Windows. `se test --leg <path>...` says whether a change reaches
// it (F29.c): it runs when its module, the contract of its module or the contract of a module that it uses changed. The
// code behind an unchanged contract does not reach it: the tests of that contract look at it.

// modulesOf gives the modules of modules.yaml; none for a project with no such list.
func modulesOf(x sio.IO) ([]checks.Module, error) {
	modules, err := checks.Modules(x.Files)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	return modules, err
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
	changes := contracts.Of(x.Files, modules, changed)
	var why []string
	for _, m := range mods {
		plain, _, dirs, err := goPackages(x, m)
		if err != nil {
			return cli.Fail(errid.TestselFailed, "cannot say what the leg builds from ("+err.Error()+")", "repair it, or run the leg")
		}
		pkgs := map[string]contracts.Package{}
		for ip, p := range plain {
			q := contracts.Package{Dir: dirs[ip], Deps: p.Deps, In: contracts.BoundOf(x.Files, modules, dirs[ip])}
			for _, f := range p.Sources() {
				q.Files = append(q.Files, path.Join(q.Dir, f))
			}
			pkgs[ip] = q
		}
		for c, dir := range goneFiles(x, changed, dirs) { // go names only the files that are there
			for ip, p := range pkgs {
				if p.Dir == dir && !strings.HasSuffix(c, "_test.go") {
					p.Files = append(p.Files, c)
					pkgs[ip] = p
				}
			}
		}
		why = append(why, contracts.Reached(paths, changed, moduleFiles(m), pkgs, changes)...)
	}
	if slices.Sort(why); len(why) == 0 {
		return cli.Result(fmt.Sprintf("skip\nno changed file reaches it (%d changed since %s)", len(changed), since))
	}
	return cli.Result("run\n" + strings.Join(slices.Compact(why), "\n"))
}
