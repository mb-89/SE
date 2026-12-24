package worktree

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
)

const (
	ModulesPath   = "modules.yaml"
	modulesFormat = "modules/1"
)

// ManifestName is the file name of an element's manifest (manifest/1).
const ManifestName = "module.yaml"

// SuitesPath is the file of the passes of the I/O modules' suites, which chk-036 rests on.
const SuitesPath = ".se/io-suites.yaml"

// Tree gives the files of the working tree that Git tracks or would track: the files of HEAD and the files changed
// since, the untracked ones that are not ignored included (a deleted file is in it: its check removes its findings).
func Tree(g sio.VersionControl) ([]string, error) {
	changed, first, err := SinceHead(g)
	if err != nil || first {
		return changed, err
	}
	committed, err := g.Files("HEAD")
	if err != nil {
		return nil, err
	}
	return slices.Compact(slices.Sorted(slices.Values(append(committed, changed...)))), nil
}

// SinceHead gives the files changed since HEAD. In a repository with no commit yet, first is true and they are every
// file Git would track. A folder with no repository gives sio.NotChecked.
func SinceHead(g sio.VersionControl) (changed []string, first bool, err error) {
	changed, err = g.Changed("HEAD")
	if err == nil {
		return changed, false, nil
	}
	_, none := g.Tip("HEAD")
	if errors.Is(none, sio.ErrNotFound) {
		first = true
		changed, none = g.Untracked()
		err = none
	}
	if errors.Is(none, gitwords.ErrNoRepo) {
		err = sio.NotChecked{Input: "the Git repository", Remedy: "git init makes this folder a repository"}
	}
	return changed, first, err
}

// Exists says whether the file p is there.
func Exists(f sio.Files, p string) bool {
	_, err := f.Read(p)
	return !errors.Is(err, sio.ErrNotFound)
}

// IsDir says whether the folder p holds files.
func IsDir(f sio.Files, p string) bool {
	names, err := f.List(p)
	return err == nil && len(names) > 0
}

// Module is one module of `modules.yaml` (C17, modules/1): its folder, whether it is an I/O module, its contract
// suite, and its block list (texts that only code in its folder may hold).
type Module struct {
	Name   string   `yaml:"name"`
	Folder string   `yaml:"folder"`
	Suite  string   `yaml:"suite"`
	IO     bool     `yaml:"io"`
	Blocks []string `yaml:"blocks"`
}

// Modules reads `modules.yaml` (ST1.9): `format`, then `module:`, a list of modules in order. No file, or one that does
// not read, gives sio.NotChecked: the project named no modules, and that is not the same as a project with none. Other tools
// have a modules.yaml too: a file that reads and has neither key is theirs, and SE's own is missing.
func Modules(f sio.Files) ([]Module, error) {
	not := sio.NotChecked{Input: ModulesPath, Remedy: "list the project's modules in " + ModulesPath + " (format: " + modulesFormat + ")"}
	b, err := f.Read(ModulesPath)
	if err != nil {
		not.Err = err
		return nil, not
	}
	var file struct {
		Format string   `yaml:"format"`
		Module []Module `yaml:"module"`
	}
	if not.Err = api.YAML(ModulesPath, modulesFormat, b, &file); not.Err != nil {
		if OtherModules(b) {
			return nil, sio.NotChecked{Input: "SE's list of the modules (" + ModulesPath + " is of another tool)",
				Remedy: "nothing to do while the project has no modules of SE; the rules can be switched off (/se:cfg set rule.<id>.level off --project --why <why>)"}
		}
		return nil, not
	}
	return file.Module, nil
}

// OtherModules says whether b is the modules.yaml of another tool: it reads, and has neither key of SE's list.
func OtherModules(b []byte) bool {
	var top any
	err := yaml.Unmarshal(b, &top)
	keys, _ := top.(map[string]any)
	return err == nil && top != nil && keys["format"] == nil && keys["module"] == nil
}

// ModuleOf gives the module whose folder holds p.
func ModuleOf(ms []Module, p string) (Module, bool) {
	for _, m := range ms {
		if strings.HasPrefix(p, strings.TrimSuffix(m.Folder, "/")+"/") {
			return m, true
		}
	}
	return Module{}, false
}

// madeBy is the line of a file that a program wrote.
var madeBy = regexp.MustCompile(`Code generated .* DO NOT EDIT|@generated`)

// Made says whether the file that starts so says that a program wrote it.
func Made(start []byte) bool { return madeBy.Match(start) }
