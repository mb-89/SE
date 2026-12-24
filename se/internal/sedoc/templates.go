package sedoc

// The templates that a project can use, by their reference (SET1.1, SET1.3, SET1.5): those of se-std, those of its own
// folder templates/, and those of the modules that se.yaml names. The requests on documents are in the package part.

import (
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sedoc/place"
	"se/internal/settings"
)

// ownRecord is the record that a setup writes after it built the editable components of this clone: only then a change of
// their templates counts.
const ownRecord = ".se/modules/components.json"

// The names of the requests, which the package part answers.
const (
	CreateName = "doc/create"
	PatchName  = "doc/patch"
	GetName    = "doc/get"
	RenderName = "doc/render"
	TrustName  = "doc/trust"
)

// Service finds the templates of the project whose files it reaches.
type Service struct {
	Files sio.Files
	Std   fs.FS   // the data module se-std
	Top   string  // the project's top folder, absolute: a relative editable tag begins there
	Fetch Fetcher // fetches a module of se.yaml's components; DevFetch when nil (SET1.3)

	mu        sync.Mutex
	templates map[string]*Template
	own       *ownSet   // the project's own templates; nil: not read yet (SET1.5)
	reg       *Registry // the registry of the se.yaml read last
	regSrc    string
}

// Template gives the template named by ref: pugh, se-std/pugh, se-std/pugh@1.0.0, or acme/risk@1.0.0 of a module that
// the components of se.yaml name (SET1.3).
func (s *Service) Template(ref string) (*Template, error) {
	mod, name, version := splitRef(ref)
	s.mu.Lock()
	defer s.mu.Unlock()
	if mod == ProjectSet {
		s.readOwn()
	}
	if version != "" && version != s.now(mod, name) { // a document stays on the version it started with (PS2.3)
		if t, _ := (archive{s.Files}).load(ref0(mod, name)+"@"+version, s.Std); t != nil {
			return t, nil
		}
		if t := older(name, version, s.Std); t != nil && mod == Module {
			return t, nil
		}
	}
	t, err := s.loaded(mod, name)
	if err == nil && version != "" && version != t.Version {
		newer := "update SE: the document is of a newer one"
		if mod != Module && mod != ProjectSet {
			newer = "update the module " + mod + " in se.yaml: the document is of a newer one"
		}
		return nil, otherVersion(ref, t.Version, newer)
	}
	return t, err
}

// loaded gives the template name of the module mod as it is now, loaded on first use. It holds s.mu.
func (s *Service) loaded(mod, name string) (t *Template, err error) {
	reg, key := &Registry{}, ref0(mod, name)
	if mod != Module {
		if reg, err = s.registry(); err != nil { // a changed se.yaml forgets what was loaded
			return nil, err
		}
	}
	if mod == ProjectSet {
		if reg, err = s.ownRegistry(reg, name); err != nil {
			return nil, err
		}
	}
	if t, ok := s.templates[key]; ok {
		return t, nil
	}
	if mod != Module {
		t, err = reg.Template(mod, name)
	} else if t, err = Load(s.Std, name); err != nil {
		err = msg.Refuse(errid.DocTemplate, "no template "+key+": "+err.Error(), "a template of "+Module+", such as pugh", "name the template pugh")
	}
	if err != nil {
		return nil, err
	}
	if s.templates == nil {
		s.templates = map[string]*Template{}
	}
	s.templates[key] = t
	return t, nil
}

func ref0(mod, name string) string { return mod + "/" + name }

// splitRef splits a template reference into module, path and version; a bare name is a template of se-std.
func splitRef(ref string) (mod, name, version string) {
	ref, version, _ = strings.Cut(ref, "@")
	mod, name, ok := strings.Cut(ref, "/")
	if !ok {
		return Module, ref, version
	}
	return mod, name, version
}

// registry gives the registry of the components in se.yaml; a changed se.yaml makes a new one, and the company
// templates are read again.
func (s *Service) registry() (*Registry, error) {
	if s.Files == nil { // SE's own templates alone
		return &Registry{Std: s.Std}, nil
	}
	b, _ := s.Files.Read("se.yaml")
	local, _ := s.Files.Read(settings.LocalFile) // the folders that stand for a component in this clone (ST1.7)
	record, _ := s.Files.Read(ownRecord)
	src := string(b) + "\x00" + string(local) + "\x00" + string(record)
	if s.reg != nil && s.regSrc == src {
		return s.reg, nil
	}
	cs, err := ReadComponents(b)
	if err != nil {
		return nil, msg.Refuse(errid.SettingsComponentList, err.Error(), "a se.yaml whose components are modules", "repair se.yaml")
	}
	if tags, bad := settings.Tags(sio.IO{Files: s.Files}); len(bad) == 0 {
		for name, p := range tags {
			if c, ok := cs[name]; ok {
				if !filepath.IsAbs(filepath.FromSlash(p)) && s.Top != "" {
					p = filepath.Join(s.Top, filepath.FromSlash(p))
				}
				c.Dev, c.Path = true, p
				cs[name] = c
			}
		}
	}
	for k := range s.templates {
		if !strings.HasPrefix(k, Module+"/") && !strings.HasPrefix(k, ProjectSet+"/") {
			delete(s.templates, k)
		}
	}
	s.reg, s.regSrc = &Registry{Std: s.Std, Components: cs, Fetch: s.Fetch}, src
	return s.reg, nil
}

// Module gives the module name of the components in se.yaml.
func (s *Service) Module(name string) (*Mod, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reg, err := s.registry()
	if err != nil {
		return nil, err
	}
	return reg.Module(name)
}

// Patches says whether doc/patch can change the data of the file p: a document with its data in one block, which holds good
// values. Any other file changes by an edit alone. It writes nothing.
func (s *Service) Patches(p string) bool {
	if !strings.HasSuffix(p, ".md") { // before the read: a log can be long
		return false
	}
	b, err := s.Files.Read(p)
	if err != nil || !bytes.Contains(b, []byte("\n```se:")) {
		return false
	}
	d, err := ReadHome(b)
	if err != nil {
		return false
	}
	t, err := s.Template(d.Template)
	return err == nil && t.HomeForm != HomeFrontMatter && len(t.Check(d.Instance, d.State)) == 0
}

// Next gives the end of the answer to a write of a draft: the first field that a complete document still needs, with what the
// template allows there and an example, so that the one who fills it in tries nothing out. "" for a complete document.
func (t *Template) Next(d Doc) string {
	if d.State != Draft {
		return ""
	}
	all := t.Check(clone(d.Instance), Complete)
	open := slices.DeleteFunc(slices.Clone(all), func(e Error) bool { return e.Rule != RuleMissing })
	if len(open) == 0 && len(all) > 0 { // a rule over several fields: each has its value, and they do not fit together
		return "; every field has a value, but not this yet: " + all[0].Path + ": " + all[0].Allowed + "; " + all[0].Remedy
	}
	if len(open) == 0 {
		return "; nothing is open: doc/patch with the state complete ends it"
	}
	order := place.Fields(t.schema) // a field can rest on one that the template has before it
	top := func(e Error) int {
		name, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		return slices.Index(order, name)
	}
	slices.SortStableFunc(open, func(a, b Error) int { return top(a) - top(b) })
	e := open[0]
	text := "; next: " + e.Path + ", which takes " + e.Allowed
	if e.Example != "" {
		text += ", such as " + e.Example
	}
	if n := len(open) - 1; n > 0 {
		text += fmt.Sprintf("; %d more open after it", n)
	}
	return text
}

// Seal makes the header of a document of the front-matter form agree with its instance: its ID is the instance's,
// and the instance names the template as the home does.
func (t *Template) Seal(d *Doc) {
	m, ok := d.Instance.(map[string]any)
	if t.HomeForm != HomeFrontMatter || !ok {
		return
	}
	m["template"] = d.Template
	if id, ok := m["id"].(string); ok {
		d.ID = id
	}
}
