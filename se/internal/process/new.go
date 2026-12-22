package process

import (
	"fmt"
	"maps"
	"slices"

	sio "se/internal/io"
	"se/internal/msg"
	registry "se/internal/resolve"
)

// moduleFile is the mark of a module repository: it names the module (MOD1, SET1.3).
const moduleFile = "module.yaml"

// ModuleFiles gives the files that make a repository the one of the module name, by path (PS6.1): its module.yaml, and
// its folder of skills, which Git keeps only with a file in it. A name that a module.yaml cannot have is refused.
func ModuleFiles(name string) (map[string][]byte, error) {
	mark := fmt.Appendf(nil, "# This repository is a module of SE. This file names it.\ntemplate: %s\nelement: %q\ntitle: %q\n",
		registry.Template, name, name)
	if _, err := registry.Parse(moduleFile, mark); err != nil {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("%q is not a module name", name),
			Expectation: "lower-case letters, digits and -, with a letter first", Remedy: "se new --module <name>, with a name such as my-module"}
	}
	return map[string][]byte{moduleFile: mark, "skills/.gitkeep": {}}, nil
}

// Module gives the starter of se new --module: it writes the module's files beside those of a project (state.Starter).
func Module(name string) (func(f sio.Files) ([]string, error), error) {
	files, err := ModuleFiles(name)
	if err != nil {
		return nil, err
	}
	return func(f sio.Files) ([]string, error) {
		paths := slices.Sorted(maps.Keys(files))
		for _, p := range paths {
			if err := f.Write(p, files[p], ModuleName); err != nil {
				return nil, err
			}
		}
		return paths, nil
	}, nil
}
