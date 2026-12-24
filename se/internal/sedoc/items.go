package sedoc

// The templates of items (SET1.5): those of se-std below item, and the project's own set, which is the folder templates/
// of the project in the form of a company's module: a module.yaml with templates.data, and a folder for each template.
// The own set comes last: an item that names a template by its bare name gets the one of the project where it has one.

import (
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
)

const (
	// ProjectSet is the name of the project's own set, as the module of its templates. No component has the name.
	ProjectSet = "project"
	// ProjectDir is the folder of the project's own set.
	ProjectDir = "templates"
	// itemDir is where se-std has the templates of items.
	itemDir = "item"
)

// ErrNoTemplate says that neither the project's set nor se-std has the template of an item.
var ErrNoTemplate = errors.New("no such template")

// ownSet is the project's set as it was read last; mod is nil for a project that has none.
type ownSet struct {
	mod *Mod
	err error // why the set does not read
}

// Own reads the project's set again and gives its hash, "" for none: a changed file counts from the next call on.
func (s *Service) Own() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readOwn()
}

func (s *Service) readOwn() string {
	was := ""
	if s.own != nil && s.own.mod != nil {
		was = s.own.mod.Hash
	}
	s.own = &ownSet{}
	if s.Files != nil {
		s.own.mod, s.own.err = s.loadOwn()
	}
	now := ""
	if s.own.mod != nil {
		now = s.own.mod.Hash
	}
	if now != was {
		for k := range s.templates {
			if strings.HasPrefix(k, ProjectSet+"/") {
				delete(s.templates, k)
			}
		}
	}
	return now
}

// loadOwn reads the files of the project's set that its module.yaml lists. A folder with no module.yaml, or with one
// that lists no template, is no set: templates/ can hold other files.
func (s *Service) loadOwn() (*Mod, error) {
	b, err := s.Files.Read(ProjectDir + "/module.yaml")
	if err != nil {
		return nil, nil
	}
	var man struct {
		Templates Templates `yaml:"templates"`
	}
	if err := yaml.Unmarshal(b, &man); err != nil {
		return nil, refuse(errid.DocTemplate, ProjectDir+"/module.yaml: "+err.Error(), "a module.yaml with templates: {data}",
			"repair "+ProjectDir+"/module.yaml")
	}
	if len(man.Templates.Data) == 0 {
		return nil, nil
	}
	set := fstest.MapFS{"module.yaml": {Data: b}}
	read := func(p string) {
		if b, err := s.Files.Read(path.Join(ProjectDir, p)); err == nil {
			set[p] = &fstest.MapFile{Data: b}
		}
	}
	for _, n := range man.Templates.Data {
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
	return &Mod{Name: ProjectSet, FS: set, Templates: man.Templates, Hash: h}, nil
}

// ownTemplate gives the template name of the project's set. It holds s.mu.
func (s *Service) ownTemplate(name string) (*Template, error) {
	if s.own == nil {
		s.readOwn()
	}
	if reg, err := s.registry(); err != nil {
		return nil, err
	} else if _, taken := reg.Components[ProjectSet]; taken {
		return nil, refuse(errid.DocTemplate, "se.yaml has a component with the name "+ProjectSet,
			"the name "+ProjectSet+" is that of the project's own templates, the folder "+ProjectDir+"/", "give the component another name in se.yaml")
	}
	switch {
	case s.own.err != nil:
		return nil, s.own.err
	case s.own.mod == nil || !slices.Contains(s.own.mod.Templates.Data, name):
		return nil, refuse(errid.DocTemplate, "the project has no template "+name, "a template that "+ProjectDir+"/module.yaml lists",
			"add "+name+" to templates.data in "+ProjectDir+"/module.yaml, with its folder")
	}
	key := ref0(ProjectSet, name)
	if t, ok := s.templates[key]; ok {
		return t, nil
	}
	if twin := path.Join(itemDir, name); s.standing(twin) && extends(s.own.mod.FS, name) != ref0(Module, twin) {
		return nil, refuse(errid.DocTemplateConflict, ProjectDir+"/"+name+"/content.cue has the name of a template of SE and does not start from it",
			"a template of the project adds to the template of SE or makes it stricter",
			`write extends: "`+ref0(Module, twin)+`" in its header, or give it another name`)
	}
	t, err := (&Registry{Std: s.Std, mods: map[string]*Mod{ProjectSet: s.own.mod}}).Template(ProjectSet, name, "")
	if err != nil {
		return nil, err
	}
	s.keepLoaded(key, t)
	return t, nil
}

// standing says whether se-std has the template name.
func (s *Service) standing(name string) bool {
	_, err := fs.Stat(s.Std, name+"/content.cue")
	return err == nil
}

// ItemName gives the bare name of the template that an item names, such as requirement for requirement@708ee71f and for
// se-std/item/requirement@1.0.0; false for a template of a document.
func ItemName(ref string) (string, bool) {
	name, _, _ := strings.Cut(strings.TrimSpace(ref), "@")
	name = strings.ToLower(strings.TrimSpace(name))
	if name == Module+"/"+itemDir {
		return itemDir, true
	}
	for _, set := range []string{Module + "/" + itemDir + "/", ProjectSet + "/"} {
		name = strings.TrimPrefix(name, set)
	}
	return name, name != "" && !strings.Contains(name, "/")
}

// ItemTemplate gives the template that an item names in its field template. A bare name, such as requirement, is the
// project's template of that name, else se-std/item/requirement; the old version mark behind it, as in
// requirement@708ee71f, says nothing. A full name is one of se-std or of the project. ErrNoTemplate: there is none.
func (s *Service) ItemTemplate(ref string) (*Template, error) {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, Module+"/") || strings.HasPrefix(ref, ProjectSet+"/") {
		return s.template(ref)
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
	if s.own.mod != nil && slices.Contains(s.own.mod.Templates.Data, name) {
		return s.ownTemplate(name)
	}
	if full := path.Join(itemDir, name); name != itemDir && s.standing(full) {
		return s.standard(full)
	}
	if name == itemDir && s.standing(itemDir) {
		return s.standard(itemDir)
	}
	if s.own.err != nil { // the set may have it
		return nil, s.own.err
	}
	return nil, ErrNoTemplate
}

// ItemTemplates gives the templates that an item can name by its bare name, by that name. A template that does not load
// is left out: the check of the items that name it tells why.
func (s *Service) ItemTemplates() map[string]*Template {
	s.mu.Lock()
	names := []string{itemDir}
	es, _ := fs.ReadDir(s.Std, itemDir)
	for _, e := range es {
		if s.standing(path.Join(itemDir, e.Name())) {
			names = append(names, e.Name())
		}
	}
	s.readOwn()
	if s.own.mod != nil {
		names = append(names, s.own.mod.Templates.Data...)
	}
	s.mu.Unlock()
	out := map[string]*Template{}
	for _, n := range names {
		if t, err := s.ItemTemplate(n); err == nil {
			out[n] = t
		}
	}
	return out
}

// CheckItem gives the errors of an item under t: its fields, and its body as parts where the template has a body.
func (s *Service) CheckItem(t *Template, fields map[string]any, body string) []Error {
	return s.checkAs(t, fields, body, Complete)
}

// CheckDraft is CheckItem for a draft: what is missing or still empty is no error.
func (s *Service) CheckDraft(t *Template, fields map[string]any, body string) []Error {
	some, _ := filled(fields).(map[string]any)
	return s.checkAs(t, some, body, Draft)
}

// filled gives v without its empty texts, lists and maps.
func filled(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if e = filled(e); e != nil {
				out[k] = e
			}
		}
		if len(out) > 0 {
			return out
		}
		return nil
	case []any:
		if len(x) == 0 {
			return nil
		}
	case string:
		if strings.TrimSpace(x) == "" {
			return nil
		}
	}
	return v
}

func (s *Service) checkAs(t *Template, fields map[string]any, body, state string) []Error {
	inst := make(map[string]any, len(fields)+1)
	for k, v := range fields {
		inst[k] = v
	}
	if t.Has(BodyField) && (state == Complete || strings.TrimSpace(body) != "") {
		inst[BodyField] = Parts(body)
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
	d, err := ReadHome(b)
	if err != nil {
		return "", false
	}
	is, err := s.ItemTemplate(d.Template)
	if err != nil {
		return d.Template, false
	}
	full := func(t *Template) string { return ref0(t.module(), t.Name) }
	return d.Template, full(is) == full(t) || slices.ContainsFunc(is.Ancestry, func(a string) bool {
		name, _, _ := strings.Cut(a, "@")
		return name == full(t)
	})
}
