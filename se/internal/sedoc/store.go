package sedoc

import (
	"bytes"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// ownRecord is the record that a setup writes after it built the editable components of this clone: only then a change of
// their templates counts.
const ownRecord = ".se/modules/components.json"

// The names of the requests that the package part answers.
const (
	CreateName = "doc/create"
	PatchName  = "doc/patch"
	GetName    = "doc/get"
	RenderName = "doc/render"
	TrustName  = "doc/trust"
)

// Service gives the templates to the project whose files it reaches: those of SE, of the project and of its components, each
// in the version that a document names. It writes only the kept versions (KeepVersion).
type Service struct {
	Files sio.Files
	Std   fs.FS   // the data module se-std
	Top   string  // the project's top folder, absolute: a relative editable tag begins there
	Fetch Fetcher // fetches a module of se.yaml's components; GitFetch when nil (SET1.3)

	mu        sync.Mutex
	templates map[string]*Template // loaded, by <module>/<name>
	own       *ownSet              // the project's own templates; nil: not read yet (SET1.5)
	reg       *Registry            // the registry of the se.yaml read last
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
		if t := s.load(ref0(mod, name) + "@" + version); t != nil {
			return t, nil
		}
		if t := older(name, version, s.Std); t != nil && mod == Module {
			return t, nil
		}
	}
	t, err := s.latest(mod, name)
	if err != nil && mod == Module {
		return nil, msg.Refuse(errid.DocTemplate, "no template "+ref+": "+err.Error(),
			"a template of "+Module+", such as pugh", "name the template pugh")
	}
	if err != nil {
		return nil, err
	}
	if version != "" && version != t.Version {
		return nil, otherVersion(ref, t.Version)
	}
	return t, nil
}

// latest gives the template name of the module mod as it is now, loaded on first use. It holds s.mu.
func (s *Service) latest(mod, name string) (t *Template, err error) {
	reg := &Registry{Std: s.Std}
	switch {
	case mod == ProjectSet:
		if reg, err = s.ownRegistry(name); err != nil {
			return nil, err
		}
	case mod != Module:
		if reg, err = s.registry(); err != nil {
			return nil, err
		}
	}
	key := ref0(mod, name)
	if t := s.templates[key]; t != nil {
		return t, nil
	}
	if t, err = reg.Template(mod, name); err != nil {
		return nil, err
	}
	if s.templates == nil {
		s.templates = map[string]*Template{}
	}
	s.templates[key] = t
	return t, nil
}

// forget drops the loaded templates that gone says yes to, by their module. It holds s.mu.
func (s *Service) forget(gone func(mod string) bool) {
	for k := range s.templates {
		if mod, _, _ := strings.Cut(k, "/"); gone(mod) {
			delete(s.templates, k)
		}
	}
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

// Module gives the module name that the components of se.yaml name.
func (s *Service) Module(name string) (*Mod, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reg, err := s.registry()
	if err != nil {
		return nil, err
	}
	return reg.Module(name)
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
	src := string(bytes.Join([][]byte{b, local, record}, []byte{0}))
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
	s.forget(func(mod string) bool { return mod != Module && mod != ProjectSet })
	s.reg, s.regSrc = &Registry{Std: s.Std, Components: cs, Fetch: s.Fetch}, src
	return s.reg, nil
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
