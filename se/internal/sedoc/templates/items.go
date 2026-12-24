package templates

// The templates of items (SET1.5): those of se-std below item, and the project's own set, which is the folder templates/
// of the project in the form of a company's module: a module.yaml with templates.data, and a folder for each template.
// The own set comes last: an item that names a template by its bare name gets the one of the project where it has one.

import (
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/sedoc/value"
)

const (
	// ProjectDir is the folder of the project's own set.
	ProjectDir = "templates"
)

// ErrNoTemplate says that neither the project's set nor se-std has the template of an item.
var ErrNoTemplate = errors.New("no such template")

// ownSet is the project's set as it was read last; mod is nil for a project that has none.
type ownSet struct {
	mod *Mod
	err error // why the set does not read
}

func (o *ownSet) has(name string) bool {
	return o.mod != nil && slices.Contains(o.mod.Templates.Data, name)
}

// Own reads the project's set again and gives its hash, "" for none: a changed file counts from the next call on.
func (s *Service) Own() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readOwn()
}

func (s *Service) readOwn() string {
	hash := func() string {
		if s.own == nil || s.own.mod == nil {
			return ""
		}
		return s.own.mod.Hash
	}
	was := hash()
	s.own = &ownSet{}
	if s.Files != nil {
		s.own.mod, s.own.err = s.loadOwn()
	}
	if hash() != was {
		s.forget(func(mod string) bool { return mod == sedoc.ProjectSet })
	}
	return hash()
}

// loadOwn reads the files of the project's set that its module.yaml lists. A folder with no module.yaml, or with one
// that lists no template, is no set: templates/ can hold other files.
func (s *Service) loadOwn() (*Mod, error) {
	b, err := s.Files.Read(ProjectDir + "/module.yaml")
	if err != nil {
		return nil, nil
	}
	man, err := templatesOf(b)
	if err != nil {
		return nil, msg.Refuse(errid.DocTemplate, ProjectDir+"/module.yaml: "+err.Error(), "a module.yaml with templates: {data}",
			"repair "+ProjectDir+"/module.yaml")
	}
	if len(man.Data) == 0 {
		return nil, nil
	}
	set := fstest.MapFS{"module.yaml": {Data: b}}
	read := func(p string) {
		if b, err := s.Files.Read(path.Join(ProjectDir, p)); err == nil {
			set[p] = &fstest.MapFile{Data: b}
		}
	}
	for _, n := range man.Data {
		read(n + "/content.cue")
		read(n + "/layout.cue")
		names, _ := s.Files.List(path.Join(ProjectDir, n, "examples/valid")) // a template with no example is one too
		for _, e := range names {
			read(path.Join(n, "examples/valid", e))
		}
	}
	h, err := TreeHash(set)
	if err != nil {
		return nil, err
	}
	return &Mod{Name: sedoc.ProjectSet, FS: set, Templates: man, Hash: h}, nil
}

// ownRegistry gives the registry that holds the project's set, for its template name. It holds s.mu.
func (s *Service) ownRegistry(name string) (*Registry, error) {
	if s.own == nil {
		s.readOwn()
	}
	if reg, err := s.registry(); err != nil {
		return nil, err
	} else if _, taken := reg.Components[sedoc.ProjectSet]; taken {
		return nil, msg.Refuse(errid.DocTemplate, "se.yaml has a component with the name "+sedoc.ProjectSet,
			"the name "+sedoc.ProjectSet+" is that of the project's own templates, the folder "+ProjectDir+"/", "give the component another name in se.yaml")
	}
	switch twin := path.Join(sedoc.ItemDir, name); {
	case s.own.err != nil:
		return nil, s.own.err
	case !s.own.has(name):
		return nil, msg.Refuse(errid.DocTemplate, "the project has no template "+name, "a template that "+ProjectDir+"/module.yaml lists",
			"add "+name+" to templates.data in "+ProjectDir+"/module.yaml, with its folder")
	case s.standing(twin) && extends(s.own.mod.FS, name) != ref0(sedoc.Module, twin):
		return nil, msg.Refuse(errid.DocTemplateConflict, ProjectDir+"/"+name+"/content.cue has the name of a template of SE and does not start from it",
			"a template of the project adds to the template of SE or makes it stricter",
			`write extends: "`+ref0(sedoc.Module, twin)+`" in its header, or give it another name`)
	}
	return &Registry{Std: s.Std, mods: map[string]*Mod{sedoc.ProjectSet: s.own.mod}}, nil
}

// standing says whether se-std has the template name.
func (s *Service) standing(name string) bool {
	_, err := fs.Stat(s.Std, name+"/content.cue")
	return err == nil
}

// ItemTemplate gives the template that an item names in its field template. A bare name, such as requirement, is the
// project's template of that name, else se-std/item/requirement; the old version mark behind it, as in
// requirement@708ee71f, says nothing. A full name is one of se-std or of the project. ErrNoTemplate: there is none.
func (s *Service) ItemTemplate(ref string) (*sedoc.Template, error) {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, sedoc.Module+"/") || strings.HasPrefix(ref, sedoc.ProjectSet+"/") {
		return s.Template(ref)
	}
	name, _, _ := strings.Cut(ref, "@")
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" || strings.Contains(name, "/") {
		return nil, ErrNoTemplate
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.own == nil {
		s.readOwn()
	}
	if s.own.has(name) {
		return s.latest(sedoc.ProjectSet, name)
	}
	full := path.Join(sedoc.ItemDir, name)
	if name == sedoc.ItemDir {
		full = sedoc.ItemDir
	}
	if s.standing(full) {
		return s.latest(sedoc.Module, full)
	}
	if s.own.err != nil { // the set may have it
		return nil, s.own.err
	}
	return nil, ErrNoTemplate
}

// ItemTemplates gives the templates that an item can name by its bare name, by that name. A template that does not load
// is left out: the check of the items that name it tells why.
func (s *Service) ItemTemplates() map[string]*sedoc.Template {
	s.mu.Lock()
	names := []string{sedoc.ItemDir}
	es, _ := fs.ReadDir(s.Std, sedoc.ItemDir)
	for _, e := range es {
		if s.standing(path.Join(sedoc.ItemDir, e.Name())) {
			names = append(names, e.Name())
		}
	}
	s.readOwn()
	if s.own.mod != nil {
		names = append(names, s.own.mod.Templates.Data...)
	}
	s.mu.Unlock()
	out := map[string]*sedoc.Template{}
	for _, n := range names {
		if t, err := s.ItemTemplate(n); err == nil {
			out[n] = t
		}
	}
	return out
}

// CheckItem gives the errors of an item under t: its fields, and its body as parts where the template has a body.
func (s *Service) CheckItem(t *sedoc.Template, fields map[string]any, body string) []sedoc.Error {
	return s.checkAs(t, fields, body, sedoc.Complete)
}

// CheckDraft is CheckItem for a draft: what is missing or still empty is no error.
func (s *Service) CheckDraft(t *sedoc.Template, fields map[string]any, body string) []sedoc.Error {
	some, _ := value.Filled(fields).(map[string]any)
	return s.checkAs(t, some, body, sedoc.Draft)
}

func (s *Service) checkAs(t *sedoc.Template, fields map[string]any, body, state string) []sedoc.Error {
	inst := map[string]any{}
	maps.Copy(inst, fields)
	if t.Has(sedoc.BodyField) && (state == sedoc.Complete || strings.TrimSpace(body) != "") {
		inst[sedoc.BodyField] = sedoc.Parts(body)
	}
	s.mu.Lock()
	defer s.mu.Unlock() // CUE's context is not safe for use by several goroutines
	return t.Check(inst, state)
}

// MadeFrom gives the template that the file b names, "" for none, and says whether it is the template want or one that
// starts from it. ok is true too when there is no template want: then this says nothing.
func (s *Service) MadeFrom(b []byte, want string) (got string, ok bool) {
	t, err := s.ItemTemplate(want)
	if err != nil {
		return "", true
	}
	d, err := sedoc.ReadHome(b)
	if err != nil {
		return "", false
	}
	is, err := s.ItemTemplate(d.Template)
	if err != nil {
		return d.Template, false
	}
	bare := func(ref string) string { name, _, _ := strings.Cut(ref, "@"); return name }
	return d.Template, slices.ContainsFunc(append([]string{is.Ref()}, is.Ancestry...), func(a string) bool { return bare(a) == bare(t.Ref()) })
}

// Choices gives the values that the template ref of an item lists for the field at the path (CK6.2); ok is false when it
// lists none, or when there is no such template.
func (s *Service) Choices(ref string, path []string) (sedoc.Choices, bool) {
	t, err := s.ItemTemplate(ref)
	if err != nil {
		return sedoc.Choices{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock() // CUE's context is not safe for use by several goroutines
	return t.Choices(path...)
}
