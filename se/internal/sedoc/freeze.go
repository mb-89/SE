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
	sio "se/internal/io"
	"se/internal/keep"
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

// archive is the archive of the project whose files it reaches.
type archive struct{ files sio.Files }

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

// keep writes the files of t to the archive, unless a folder of it holds this version. wrote are the files.
func (a archive) keep(t *Template) (wrote []string, err error) {
	if t.Version == "" || len(a.folders(t.Ref())) > 0 { // a module in development can have no version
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
		if err := a.files.Write(q, set[p].Data, ModuleName); err != nil {
			return nil, msg.Refuse(errid.DocWrite, "the version "+t.Ref()+" cannot be kept: "+err.Error(),
				"SE keeps the template that a document started with", "check the folder "+FrozenDir)
		}
		wrote = append(wrote, q)
	}
	return wrote, nil
}

// ignoreFile is the file of the project that says what Git leaves out.
const ignoreFile = ".gitignore"

// exceptions gives the lines that bring the archive into Git, the fewest first. Git does not look into a folder that
// a line leaves out whole, so the second set opens .se/ first and leaves out what is in it.
func exceptions() [][]string {
	open := []string{"!/" + FrozenDir + "/", "!/" + FrozenDir + "/**"}
	return [][]string{open, append([]string{"!/.se/", "/.se/*"}, open...)}
}

// Keep keeps the version of t for a document that is written, and sees to it that Git takes the files: on another computer a
// document needs them. changed gives the files that Git sees as changed, and nil where there is no Git; it is asked only when a
// version was written. note is what Keep cannot repair, for the answer to the write.
func (s *Service) Keep(t *Template, changed func() ([]string, error)) (note string, err error) {
	wrote, err := archive{s.Files}.keep(t)
	if err != nil || len(wrote) == 0 || changed == nil {
		return "", err
	}
	ignored := func() bool {
		seen, err := changed()
		return err == nil && slices.ContainsFunc(wrote, func(p string) bool { return !slices.Contains(seen, p) })
	}
	if !ignored() {
		return "", nil
	}
	by := s.Files.Owner(ignoreFile)
	var was, now []byte
	for _, ls := range exceptions() {
		err := s.Files.Update(ignoreFile, by, func(old []byte) ([]byte, error) {
			if was == nil {
				was = append([]byte{}, old...)
			}
			text := string(was)
			if text != "" && !strings.HasSuffix(text, "\n") {
				text += "\n"
			}
			if len(now) > 0 && !bytes.Equal(old, now) {
				return nil, keep.ErrChanged
			}
			now = []byte(text + "# the template versions of the documents belong into Git\n" + strings.Join(ls, "\n") + "\n")
			return now, nil
		})
		if err != nil {
			break
		}
		if !ignored() {
			return "", nil
		}
	}
	if len(was) > 0 { // the lines did not help
		_ = keep.Replace(s.Files, ignoreFile, by, now, was)
	} else if is, err := s.Files.Read(ignoreFile); err == nil && bytes.Equal(is, now) {
		_ = s.Files.Remove(ignoreFile, by)
	}
	return "; Git ignores " + FrozenDir + "/, which other computers need: add the line " + exceptions()[0][1] + " where Git ignores it", nil
}

// folders gives the folders of the archive whose list names ref, each with its list.
func (a archive) folders(ref string) map[string]versions {
	out := map[string]versions{}
	if a.files == nil {
		return out
	}
	names, _ := a.files.List(FrozenDir) // no archive yet: no names
	for _, n := range names {
		b, err := a.files.Read(path.Join(FrozenDir, n, versionsFile))
		if err != nil {
			continue
		}
		var v versions
		if yaml.Unmarshal(b, &v) == nil && v.Template == ref {
			out[n] = v
		}
	}
	return out
}

// find gives the files that hold the version ref, or nil, and the folders of ref whose files are not the ones that
// SE wrote. Such a folder is not used.
func (a archive) find(ref string) (set fstest.MapFS, edited []string) {
	found := a.folders(ref)
	for _, n := range slices.Sorted(maps.Keys(found)) {
		got := fstest.MapFS{}
		for _, p := range append(found[n].Files, versionsFile) {
			if b, err := a.files.Read(path.Join(FrozenDir, n, p)); err == nil {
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

// load gives the template of the version ref as the archive holds it, or nil, and the edited folders (find). std is
// the se-std of now, where a page looks up the templates of its widgets.
func (a archive) load(ref string, std fs.FS) (*Template, []string) {
	set, edited := a.find(ref)
	if set == nil {
		return nil, edited
	}
	mod, name, version := splitRef(ref)
	old, err := fs.Sub(set, Module)
	if err != nil {
		return nil, edited
	}
	src, err := fs.Sub(set, mod)
	if err != nil {
		return nil, edited
	}
	var base *Template
	if ext, ok := strings.CutPrefix(extends(src, name), Module+"/"); ok && mod != Module {
		if base, err = Load(old, ext); err != nil {
			return nil, edited
		}
	}
	t, err := load(old, src, mod, name, base)
	if err != nil {
		return nil, edited
	}
	t.Version, t.std = version, std
	return t, edited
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
	set, edited := archive{s.Files}.find(ref0(mod, name) + "@" + version)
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
	if mod == Module {
		if t, err := s.standard(name); err == nil {
			return t.Version
		}
		return ""
	}
	if mod == ProjectSet {
		if t, err := s.ownTemplate(name); err == nil {
			return t.Version
		}
		return ""
	}
	if s.Files == nil {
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
func otherVersion(ref, now, newer string) error {
	mod, name, version := splitRef(ref)
	remedy := "make the document anew with se doc create, and take its answers over"
	if newerThan(version, now) {
		remedy = newer
	}
	return msg.Refuse(errid.DocTemplate, "the document needs "+ref+"; SE has "+ref0(mod, name)+"@"+now,
		"a document names a version of its template that SE has", remedy)
}
