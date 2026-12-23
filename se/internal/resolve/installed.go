package resolve

import (
	"errors"
	"io/fs"
	"path"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/msg"
)

// Installed are the modules of the installation beside SE's own (MOD1.15): each is a folder <module>/ with its
// module.yaml, its contract.cue and its program. A project has the ones that its se.yaml names under components.
type Installed struct {
	Modules []*Manifest // sorted by name
	// Contracts gives the contract.cue of each module that brings one, by its name.
	Contracts map[string]string
	// Broken says why a folder gives no module. The others stay: an error in one module stops only that module.
	Broken []*msg.Refusal
}

// ModulesFolder is the folder of the installed modules, in the installation.
const ModulesFolder = "modules"

// element is the form of a module's name.
var element = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// contractFile is the contract of a module: the names that it answers and writes.
const contractFile = "contract.cue"

// ReadInstalled reads the folder of the installed modules. nil, or a folder that is not there: none is installed.
func ReadInstalled(folder fs.FS) Installed {
	in := Installed{Contracts: map[string]string{}}
	if folder == nil {
		return in
	}
	dirs, _ := fs.ReadDir(folder, ".") // sorted
	var checker *Checker
	var own []*Manifest
	drop := func(name string, err error) {
		var r *msg.Refusal
		if !errors.As(err, &r) {
			r = msg.Refuse(errid.ResolveManifestUnreadable, name+": "+err.Error(), "the folder of a module has a readable module.yaml",
				"install the module "+name+" again, or remove its folder")
		}
		in.Broken = append(in.Broken, r)
	}
	for _, d := range dirs {
		if !d.IsDir() || !element.MatchString(d.Name()) { // a dot: a folder on its way in or out
			continue
		}
		if checker == nil {
			checker = NewChecker()
			if own, _ = Load(Builtin()); own == nil { // they load: their tests say so
				return in
			}
		}
		file := path.Join(d.Name(), "module.yaml")
		b, err := fs.ReadFile(folder, file)
		if err != nil {
			drop(d.Name(), err)
			continue
		}
		m, err := checker.Parse(file, b)
		if err == nil && m.Element != d.Name() {
			err = refuse(file, []broken{{field: "element", cause: "the module " + m.Element + " is in the folder " + d.Name(), remedy: "name the folder as the module"}})
		}
		if err == nil && slices.Contains(programs(), m.Element) {
			err = refuse(file, []broken{{field: "element", cause: m.Element + " is a name of SE, for a program of its own", remedy: "give the module another name"}})
		}
		if err == nil {
			err = together(append(slices.Concat(own, in.Modules), m))
		}
		if err != nil {
			drop(d.Name(), err)
			continue
		}
		in.Modules = append(in.Modules, m)
		if b, err := fs.ReadFile(folder, path.Join(d.Name(), contractFile)); err == nil {
			in.Contracts[m.Element] = string(b)
		}
	}
	return in
}

// programs are the names of SE's own programs that run parts (module.HostName and module.GuardName). The hub gives the door
// and its trust by them, so no module has one.
func programs() []string { return []string{"modules", "guard"} }

// Without gives the installed modules without the one named, for the reason r.
func (in Installed) Without(name string, r *msg.Refusal) Installed {
	in.Modules = slices.DeleteFunc(slices.Clone(in.Modules), func(m *Manifest) bool { return m.Element == name })
	in.Broken = append(slices.Clone(in.Broken), r)
	return in
}

// Named gives the modules that the se.yaml of a project names under components, beside SE itself.
func Named(seYAML []byte) []string {
	var doc struct {
		Components map[string]any `yaml:"components"`
	}
	_ = yaml.Unmarshal(seYAML, &doc) // one that does not read names none; ReadProject tells of it
	var out []string
	for name := range doc.Components {
		if name != Self {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// OfProject gives the manifests of the project with this se.yaml: SE's own, and the installed modules that it names. more
// says whether there is one of these. The installed ones that are broken count as none.
func OfProject(folder fs.FS, seYAML []byte) (ms []*Manifest, more bool, err error) {
	if ms, err = Load(Builtin()); err != nil {
		return nil, false, err
	}
	names := Named(seYAML)
	if len(names) == 0 {
		return ms, false, nil
	}
	for _, m := range ReadInstalled(folder).Modules {
		if slices.Contains(names, m.Element) {
			ms, more = append(ms, m), true
		}
	}
	return ms, more, nil
}

// RegistryOf gives the commands of the project with this se.yaml: SE's own, and those of the installed modules that it names.
func RegistryOf(folder fs.FS, seYAML []byte) (*Registry, error) {
	ms, _, err := OfProject(folder, seYAML)
	if err != nil {
		return nil, err
	}
	return New(ms)
}
