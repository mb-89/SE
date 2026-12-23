package sedoc

// Template modules on remotes (SET1.3). The registry reads the components of se.yaml (MOD1 D4); for each, the
// module's folder comes from its remote: a Git repository checked out at a tag, or a local folder in development.
// Data parts load through the module's files; code parts only when the module's entry carries a trust record whose
// version and hash match the module tree.

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/io/files"
	"se/internal/keep"
)

// Trust is the person's record that a module version may bring code: its version and the hash of its tree (M6).
type Trust struct {
	Version string `yaml:"version" json:"version"`
	Hash    string `yaml:"hash" json:"hash"`
}

// Component is one entry of `components` in se.yaml (M2): a module, with the Git address and tag of its remote, or
// a local folder with Dev.
type Component struct {
	Remote  string `yaml:"remote,omitempty"`
	Version string `yaml:"version,omitempty"`
	Dev     bool   `yaml:"dev,omitempty"`
	Path    string `yaml:"path,omitempty"` // the local folder of a dev module
	Trust   *Trust `yaml:"trust,omitempty"`
	SHA256  string `yaml:"sha256,omitempty"` // set: a tool file, which the module toolfile reads
}

// CodePart is one code part of a module (M1): a program of the given kind, such as an adapter.
type CodePart struct {
	Name    string `yaml:"name"`
	Kind    string `yaml:"kind"`
	Program string `yaml:"program"`
}

// Templates is the `templates:` section of a module's module.yaml (M1): the CUE package paths of its data parts and
// its code parts.
type Templates struct {
	Data []string   `yaml:"data"`
	Code []CodePart `yaml:"code"`
}

// ReadComponents reads the module entries of se.yaml's `components`. The entry se is SE's own (its connect and
// config) and no template module.
func ReadComponents(seYAML []byte) (map[string]Component, error) {
	var doc struct {
		Components map[string]yaml.Node `yaml:"components"`
	}
	if err := yaml.Unmarshal(seYAML, &doc); err != nil {
		return nil, fmt.Errorf("se.yaml: %w", err)
	}
	out := map[string]Component{}
	for name, n := range doc.Components {
		if name == "se" {
			continue
		}
		var c Component
		if err := n.Decode(&c); err != nil {
			return nil, fmt.Errorf("se.yaml: components.%s: %w", name, err)
		}
		if c.SHA256 != "" {
			continue
		}
		out[name] = c
	}
	return out, nil
}

// Fetcher gives the files of a module: the folder of c at its tag.
type Fetcher func(name string, c Component) (fs.FS, error)

// DevFetch is the Fetcher of SE: a dev module is its local folder. A module on a remote needs a checkout of a Git tag
// that SE's version control door does not offer yet, so it is refused with that cause (SET1.3, OP6).
func DevFetch(name string, c Component) (fs.FS, error) {
	if c.Dev {
		if c.Path == "" {
			return nil, fmt.Errorf("the module %s is dev: true and names no path", name)
		}
		return files.Folder(c.Path), nil
	}
	return nil, fmt.Errorf("the remote %s of the module %s cannot be checked out at %s: SE's version control door has no checkout of a remote tag; use dev: true with a local folder",
		c.Remote, name, c.Version)
}

// TreeHash gives the SHA-256 of a module tree as hex (M6): over every regular file in path order, each as its path,
// its size and its bytes. The .git folder is no part of the tree.
func TreeHash(fsys fs.FS) (string, error) {
	var ps []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ps = append(ps, p)
		return nil
	})
	if err != nil {
		return "", err
	}
	return files.TreeHash(func(p string) ([]byte, error) { return fs.ReadFile(fsys, p) }, ps)
}

// Registry finds the template modules named in the components of se.yaml. It loads nothing that components does not
// name (T7).
type Registry struct {
	Std        fs.FS // se-std
	Components map[string]Component
	Fetch      Fetcher // DevFetch when nil

	mods map[string]*Mod
}

// Mod is one loaded module: its files, its manifest, its tree hash.
type Mod struct {
	Name      string
	Component Component
	FS        fs.FS
	Templates Templates
	Hash      string
}

// Module gives the module name of the components, loaded on first use.
func (r *Registry) Module(name string) (*Mod, error) {
	if m, ok := r.mods[name]; ok {
		return m, nil
	}
	c, ok := r.Components[name]
	if !ok {
		return nil, refuse(errid.DocTemplate, "no module "+name+" in the components of se.yaml",
			"a template of se-std, or of a module that components names", "add the module to components in se.yaml")
	}
	fetch := r.Fetch
	if fetch == nil {
		fetch = DevFetch
	}
	fsys, err := fetch(name, c)
	if err != nil {
		return nil, refuse(errid.DocTemplate, "the module "+name+" cannot be fetched: "+err.Error(),
			"a module's remote that Git reaches at its version", "check the remote and the version in se.yaml")
	}
	m := &Mod{Name: name, Component: c, FS: fsys}
	b, err := fs.ReadFile(fsys, "module.yaml")
	if err != nil {
		return nil, refuse(errid.DocTemplate, "the module "+name+" has no module.yaml", "a module has a module.yaml (MOD1 D14)",
			"add module.yaml with a templates: section")
	}
	var man struct {
		Templates Templates `yaml:"templates"`
	}
	if err := yaml.Unmarshal(b, &man); err != nil {
		return nil, refuse(errid.DocTemplate, name+"/module.yaml: "+err.Error(), "a module.yaml with templates: {data, code}",
			"repair module.yaml")
	}
	m.Templates = man.Templates
	if m.Hash, err = TreeHash(fsys); err != nil {
		return nil, refuse(errid.DocTemplate, "the module "+name+": "+err.Error(), "a readable module tree", "check the module's folder")
	}
	if r.mods == nil {
		r.mods = map[string]*Mod{}
	}
	r.mods[name] = m
	return m, nil
}

// Code gives the code parts of the module name, or doc.code.untrusted: a code part loads only when the trust record
// of the module's entry has the module's version and its tree hash (M6).
func (r *Registry) Code(name string) ([]CodePart, error) {
	m, err := r.Module(name)
	if err != nil {
		return nil, err
	}
	if len(m.Templates.Code) == 0 {
		return nil, nil
	}
	tr := m.Component.Trust
	if tr == nil || tr.Version != m.Component.Version || tr.Hash != m.Hash {
		why := "has no trust record"
		if tr != nil {
			why = "has a trust record for another version or another content than the module's tree"
		}
		return nil, refuse(errid.DocCodeUntrusted, "the code of the module "+name+" does not load: its entry in se.yaml "+why,
			"a code part loads only from a module that the person trusts by version and hash",
			"se trust "+name+"@"+m.Component.Version)
	}
	return m.Templates.Code, nil
}

// ContradictionError is a company template that contradicts the template it extends (M5).
type ContradictionError struct {
	Base, Company string
	Err           error
}

func (e *ContradictionError) Error() string { return "conflict: " + e.Err.Error() }

// Template loads the template ref, <module>/<path>@<version>, of a module that components names. The version is the
// module's tag; a ref that names another is refused.
func (r *Registry) Template(mod, name, version string) (*Template, error) {
	m, err := r.Module(mod)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(m.Templates.Data, name) {
		return nil, refuse(errid.DocTemplate, "the module "+mod+" has no template "+name,
			"a data path that the templates.data of "+mod+"/module.yaml lists", "name one of "+strings.Join(m.Templates.Data, ", "))
	}
	tag := strings.TrimPrefix(m.Component.Version, "v")
	if version != "" && version != tag {
		return nil, otherVersion(ref0(mod, name)+"@"+version, tag, "update the module "+mod+" in se.yaml: the document is of a newer one")
	}
	var base *Template
	if ext := extends(m.FS, name); ext != "" {
		bm, bn, _ := strings.Cut(ext, "/")
		if bm != Module {
			return nil, refuse(errid.DocTemplate, mod+"/"+name+" extends "+ext, "a template extends one of "+Module,
				"extend a template of "+Module)
		}
		if base, err = Load(r.Std, bn); err != nil {
			return nil, refuse(errid.DocTemplate, "no template "+ext+": "+err.Error(), "an existing template of "+Module, "check template.extends")
		}
	}
	t, err := load(r.Std, m.FS, mod, name, base)
	var ce *ContradictionError
	if errors.As(err, &ce) {
		return nil, refuse(errid.DocTemplateConflict, mod+"/"+name+" contradicts "+ce.Base+" in "+ce.Company+": "+ce.Err.Error(),
			"a company template tightens the template it extends and never contradicts it",
			"make the company rule a tightening, or give the template its own name")
	}
	if err != nil {
		return nil, refuse(errid.DocTemplate, "no template "+mod+"/"+name+": "+err.Error(), "a template of the module "+mod,
			"repair the module's "+name+" folder")
	}
	if mod != ProjectSet { // the project's own template has the version of its header
		t.Version = tag
	}
	return t, nil
}

// extends reads template.extends of name/content.cue in fsys, or "".
func extends(fsys fs.FS, name string) string {
	b, err := fs.ReadFile(fsys, path.Join(name, "content.cue"))
	if err != nil {
		return ""
	}
	if m := extendsRe.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

var extendsRe = regexp.MustCompile(`(?m)\bextends:\s*"([^"]+)"`)

// Accepts checks the minor-version rule (M4): every valid example of the older version old passes t. It gives the
// examples that no longer pass.
func (t *Template) Accepts(old *Template) []string {
	var bad []string
	for _, n := range slices.Sorted(maps.Keys(old.Valid)) {
		if errs := t.Check(old.Valid[n], Complete); len(errs) > 0 {
			bad = append(bad, n+": "+errs[0].Path+" is "+errs[0].Observed+"; allowed: "+errs[0].Allowed)
		}
	}
	return bad
}

// SetTrust gives se.yaml with the trust record of the module in its entry (M6). The entry must exist.
func SetTrust(seYAML []byte, module string, tr Trust) ([]byte, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(seYAML, &root); err != nil || len(root.Content) == 0 {
		return nil, fmt.Errorf("se.yaml cannot be read")
	}
	top := root.Content[0]
	comps := mapValue(top, "components")
	entry := mapValue(comps, module)
	if entry == nil {
		return nil, fmt.Errorf("components of se.yaml has no entry %s", module)
	}
	var n yaml.Node
	if err := n.Encode(tr); err != nil {
		return nil, err
	}
	if old := mapValue(entry, "trust"); old != nil {
		*old = n
	} else {
		entry.Content = append(entry.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: "trust"}, &n)
	}
	return keep.YAML(seYAML, &root)
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// otherVersion refuses a document of the template ref, when SE has the version now: the way out is another one for a document
// of an older SE than for one of a newer.
func otherVersion(ref, now, newer string) error {
	mod, name, version := splitRef(ref)
	remedy := "write " + ref0(mod, name) + "@" + now + " into template: of the document; se check then names what does not fit"
	if newerThan(version, now) {
		remedy = newer
	}
	return refuse(errid.DocTemplate, "the document needs "+ref+"; SE has "+ref0(mod, name)+"@"+now,
		"a document names a version of its template that SE has", remedy)
}
