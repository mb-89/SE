package worktree

import (
	"go.yaml.in/yaml/v3"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
)

const (
	ModulesPath   = "modules.yaml"
	modulesFormat = "modules/1"
	// SuitesPath is the file of the passes of the I/O modules' suites, which chk-036 rests on.
	SuitesPath = ".se/io-suites.yaml"
)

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

// ManifestName is the file name of an element's manifest (manifest/1).
const ManifestName = "module.yaml"
