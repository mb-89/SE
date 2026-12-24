package sedoc

// The templates that a project has: those of se-std, those of the modules that se.yaml names (SET1.3), its own set (SET1.5), and
// the versions that its archive keeps (PS2.3). Everything that only reads templates and documents asks here; the package part
// answers the requests that write documents.

import (
	"bytes"
	"io/fs"
	"maps"
	"path/filepath"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// The names of the requests of documents.
const (
	CreateName = "doc/create"
	PatchName  = "doc/patch"
	GetName    = "doc/get"
	RenderName = "doc/render"
	TrustName  = "doc/trust"
)

// ownRecord is the record that a setup writes after it built the editable components of this clone: only then a change of
// their templates counts.
const ownRecord = ".se/modules/components.json"

// Service gives the templates of the project whose files it reaches.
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
	var t *Template
	var err error
	switch mod {
	case Module:
		if t, err = s.standard(name); err != nil {
			err = msg.Refuse(errid.DocTemplate, "no template "+ref+": "+err.Error(), "a template of "+Module+", such as pugh", "name the template pugh")
		}
	case ProjectSet:
		t, err = s.ownTemplate(name)
	default:
		var reg *Registry
		if reg, err = s.registry(); err == nil {
			t, err = s.loaded(ref0(mod, name), func() (*Template, error) { return reg.Template(mod, name, version) })
		}
	}
	if err != nil {
		return nil, err
	}
	if strings.Contains(ref, "@") && version != t.Version {
		return nil, otherVersion(ref, t.Version, "update SE: the document is of a newer one")
	}
	return t, nil
}

// standard gives the template name of se-std, loaded on first use. It holds s.mu.
func (s *Service) standard(name string) (*Template, error) {
	return s.loaded(ref0(Module, name), func() (*Template, error) { return Load(s.Std, name) })
}

// loaded gives the template of the key, which load reads on first use. It holds s.mu.
func (s *Service) loaded(key string, load func() (*Template, error)) (*Template, error) {
	if t, ok := s.templates[key]; ok {
		return t, nil
	}
	t, err := load()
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

// Component gives the module name that se.yaml names.
func (s *Service) Component(name string) (*Mod, error) {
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
	maps.DeleteFunc(s.templates, func(k string, _ *Template) bool {
		return !strings.HasPrefix(k, Module+"/") && !strings.HasPrefix(k, ProjectSet+"/")
	})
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
