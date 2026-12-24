package sedoc

// The frozen versions of the templates (PS2.3, F44.b). A document names the version of its template, and it stays on
// that version until a person writes another one into it. The first write of a document keeps the text of its
// template in the project, in a folder of the archive that is named after the hash of its files. The archive is a
// record that is committed, and nothing that SE could derive again.

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/msg"
)

// FrozenDir is the folder of the archive in the project.
const FrozenDir = ".se/frozen"

// versionsFile is the list in each folder of the archive: the version that the folder holds, and its files. It is
// written last, so a folder that has it is whole.
const versionsFile = "versions.yaml"

type versions struct {
	Template string   `yaml:"template"`
	Files    []string `yaml:"files"`
}

// recorder reads the files of a module and keeps the ones that make a template: all that load reads but the examples.
type recorder struct {
	fs.FS
	mod string
	got map[string][]byte // <module>/<path> -> its bytes
}

func (r recorder) ReadFile(p string) ([]byte, error) {
	b, err := fs.ReadFile(r.FS, p)
	if err == nil && !strings.Contains(p, "/examples/") {
		r.got[r.mod+"/"+p] = b
	}
	return b, err
}

// lines gives b with the line ends of Linux: Git on Windows can check a file out with others.
func lines(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

// folderName gives the name of the folder that holds set.
func folderName(set fstest.MapFS) (string, error) {
	h, err := TreeHash(set)
	if err != nil {
		return "", err
	}
	return h[:16], nil
}

// KeepVersion writes the files of t to the archive, unless a folder of it holds this version. wrote are the files.
func (s *Service) KeepVersion(t *Template) (wrote []string, err error) {
	if t.Version == "" || len(s.folders(t.Ref())) > 0 { // a module in development can have no version
		return nil, nil
	}
	set := fstest.MapFS{}
	for p, b := range t.files {
		set[p] = &fstest.MapFile{Data: lines(b)}
	}
	v := versions{Template: t.Ref(), Files: slices.Sorted(maps.Keys(set))}
	list, err := yaml.Marshal(v)
	if err != nil {
		return nil, err
	}
	set[versionsFile] = &fstest.MapFile{Data: list}
	dir, err := folderName(set)
	if err != nil {
		return nil, err
	}
	for _, p := range append(v.Files, versionsFile) {
		q := path.Join(FrozenDir, dir, p)
		if err := s.Files.Write(q, set[p].Data, ModuleName); err != nil {
			return nil, msg.Refuse(errid.DocWrite, "the version "+t.Ref()+" cannot be kept: "+err.Error(),
				"SE keeps the template that a document started with", "check the folder "+FrozenDir)
		}
		wrote = append(wrote, q)
	}
	return wrote, nil
}

// folders gives the folders of the archive whose list names ref, each with its files.
func (s *Service) folders(ref string) map[string][]string {
	out := map[string][]string{}
	if s.Files == nil {
		return out
	}
	names, _ := s.Files.List(FrozenDir) // no archive yet: no names
	for _, n := range names {
		b, err := s.Files.Read(path.Join(FrozenDir, n, versionsFile))
		var v versions
		if err == nil && yaml.Unmarshal(b, &v) == nil && v.Template == ref {
			out[n] = append(v.Files, versionsFile)
		}
	}
	return out
}

// find gives the files that hold the version ref, or nil, and the folders of ref whose files are not the ones that
// SE wrote. Such a folder is not used.
func (s *Service) find(ref string) (set fstest.MapFS, edited []string) {
	found := s.folders(ref)
	for _, n := range slices.Sorted(maps.Keys(found)) {
		got := fstest.MapFS{}
		for _, p := range found[n] {
			if b, err := s.Files.Read(path.Join(FrozenDir, n, p)); err == nil {
				got[p] = &fstest.MapFile{Data: lines(b)}
			}
		}
		if h, err := folderName(got); err != nil || h != n {
			edited = append(edited, path.Join(FrozenDir, n))
		} else if set == nil {
			set = got
		}
	}
	return set, edited
}

// load gives the template of the version ref as the archive holds it, or nil. A page looks up the templates of its widgets in
// the se-std of now.
func (s *Service) load(ref string) *Template {
	set, _ := s.find(ref)
	if set == nil {
		return nil
	}
	mod, name, version := splitRef(ref)
	std, err := fs.Sub(set, Module)
	src, no := fs.Sub(set, mod)
	if err != nil || no != nil {
		return nil
	}
	t, err := (&Registry{Std: std, mods: map[string]*Mod{mod: {FS: src, Templates: Templates{Data: []string{name}}}}}).Template(mod, name)
	if err != nil {
		return nil
	}
	t.Version, t.std = version, s.Std
	return t
}

// The states of a document's version of its template.
const (
	VersionCurrent = "current" // the version of now, or nothing to say: no version, or a template SE does not know
	VersionOld     = "old"     // the template has a newer version, and SE or the archive has the one of the document
	VersionMissing = "missing" // neither SE nor the archive has it
)

// Version says where the version of a document's template stands.
type Version struct {
	State  string
	Now    string   // the reference to the version of now
	Edited []string // the folders of the archive for this version that somebody edited
}

// Standing says where the version in the template reference ref of a document stands.
func (s *Service) Standing(ref string) Version {
	mod, name, version := splitRef(ref)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := ""
	if version != "" {
		now = s.now(mod, name)
	}
	if now == "" || now == version {
		return Version{State: VersionCurrent}
	}
	v := Version{State: VersionMissing, Now: ref0(mod, name) + "@" + now}
	set, edited := s.find(ref0(mod, name) + "@" + version)
	v.Edited = edited
	if set != nil || mod == Module && older(name, version, s.Std) != nil {
		v.State = VersionOld
		if newerThan(version, now) {
			v.State = VersionCurrent // written by a newer SE: there is nothing to move to
		}
	}
	return v
}

// now gives the version that the template name of the module mod has now, or "" when SE knows none. It holds s.mu.
func (s *Service) now(mod, name string) string {
	if mod == Module || mod == ProjectSet {
		if t, err := s.latest(mod, name); err == nil {
			return t.Version
		}
		return ""
	}
	reg, err := s.registry()
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(reg.Components[mod].Version, "v")
}

// newerThan says whether the version a comes after b; false when one is no version of three numbers.
func newerThan(a, b string) bool {
	read := func(s string) (v []int) {
		v = make([]int, 3)
		if n, _ := fmt.Sscanf(s, "%d.%d.%d", &v[0], &v[1], &v[2]); n < 3 {
			return nil
		}
		return v
	}
	x, y := read(a), read(b)
	return x != nil && y != nil && slices.Compare(x, y) > 0
}

// Pin gives the template reference that a write keeps: a write that names the template with no version leaves the item
// on the version it has. old is the reference in the item, asked the one of the write.
func Pin(old, asked string) string {
	if name, _, frozen := strings.Cut(old, "@"); frozen && name == asked {
		return old
	}
	return asked
}

// otherVersion refuses a document of the template ref, when SE has the version now: the way out is another one for a document
// of an older SE than for one of a newer.
func otherVersion(ref, now string) error {
	mod, name, version := splitRef(ref)
	remedy := "make the document anew with se doc create, and take its answers over"
	if newerThan(version, now) {
		from := "SE"
		if mod != Module && mod != ProjectSet {
			from = "the module " + mod + " in se.yaml"
		}
		remedy = "update " + from + ": the document is of a newer one"
	}
	return msg.Refuse(errid.DocTemplate, "the document needs "+ref+"; SE has "+ref0(mod, name)+"@"+now,
		"a document names a version of its template that SE has", remedy)
}
