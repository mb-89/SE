package resolve

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"se/internal/msg"
)

// ModuleFile is the name of the manifest in the folder of an installed module, <module>/module.yaml.
const ModuleFile = "module.yaml"

// Program is the program of an installed module: a file in the module's folder that the hub starts and that speaks the
// hub's module protocol. SE's own modules have none: their parts run in the module host.
type Program struct {
	File    string   `yaml:"file"`           // the file, in the module's folder; on Windows it may end in .exe
	Args    []string `yaml:"args,omitempty"` // its arguments
	Version string   `yaml:"version"`        // the version it says at its start
	Names   []string `yaml:"names"`          // the requests it answers through the hub
}

// check checks the program of a manifest.
func (r *Program) check(p *problems) {
	if r.File == "" || r.File != path.Base(r.File) || strings.Contains(r.File, `\`) || r.File == "." || r.File == ".." {
		p.add("program.file", fmt.Sprintf("%q is not a file name", r.File), "name the program's file in the module's folder, with no folder")
	}
	p.text("program.version", r.Version)
	if len(r.Names) == 0 {
		p.add("program.names", "is missing", "name at least one request that the program answers, like echo/ask")
	}
	seen := map[string]bool{}
	for i, n := range r.Names {
		f := fmt.Sprintf("program.names[%d]", i)
		p.pattern(f, n, requestPattern, "a standard name of two parts, like echo/ask")
		p.once(f, n, seen)
	}
}

// Installed reads the installed modules of fsys: each folder with a module.yaml, named by the module's element. A
// folder that breaks a rule is a refusal and no module; it takes no other one down. taken gives who answers a request
// already: SE's own modules. where names fsys in a refusal.
func Installed(fsys fs.FS, where string, taken map[string]string) ([]*Manifest, []*msg.Refusal) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, nil // no folder: nothing is installed
	}
	owner := map[string]string{}
	for n, m := range taken {
		owner[n] = m
	}
	var out []*Manifest
	var bad []*msg.Refusal
	for _, e := range entries {
		file := e.Name() + "/" + ModuleFile
		data, err := fs.ReadFile(fsys, file)
		if errors.Is(err, fs.ErrNotExist) || !e.IsDir() {
			continue
		}
		refuse := func(cause, expectation string) {
			bad = append(bad, &msg.Refusal{Cause: "the module folder " + where + "/" + e.Name() + ": " + cause,
				Expectation: expectation, Remedy: "install " + e.Name() + " again, or remove its folder"})
		}
		if err != nil {
			refuse(err.Error(), "the hub can read each module.yaml")
			continue
		}
		m, err := Parse(where+"/"+file, data)
		if err != nil {
			refuse(err.Error(), "a module.yaml of the format manifest/1")
			continue
		}
		if m.Element != e.Name() {
			refuse(fmt.Sprintf("the element is %q", m.Element), "a module's folder has the name of its element")
			continue
		}
		var names []string
		if m.Program != nil {
			names = m.Program.Names
		}
		if i := slices.IndexFunc(names, func(n string) bool { return owner[n] != "" }); i >= 0 {
			refuse(names[i]+" has an answer already, from "+owner[names[i]], "one module answers each request")
			continue
		}
		for _, n := range names {
			owner[n] = m.Element
		}
		out = append(out, m)
	}
	return out, bad
}

// Answers gives for each request that a module of ms answers the module's element.
func Answers(ms []*Manifest) map[string]string {
	out := map[string]string{}
	for _, m := range ms {
		for _, p := range m.Ports {
			if strings.HasPrefix(p.Port, "answer ") {
				for _, n := range p.Name {
					out[n] = m.Element
				}
			}
		}
	}
	return out
}
