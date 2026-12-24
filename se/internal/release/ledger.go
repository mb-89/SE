// Package release is the release of Checks (CK5): its record, its places and what goes to them.
package release

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
)

// What SE wrote at a place (CK5.6). A place is a folder of a person, such as their home folder: nothing that SE did not write
// itself is ever removed or written over there. The list at the place says what SE wrote, each file with its hash, so a file that
// a person changed since then is theirs too.

// ListFile is the list, at the top of a place.
const ListFile = "se-published.yaml"

const listFormat = "published/1"

// ledger is the list. A file has two hashes while SE writes it: a stop in the middle leaves one of the two there.
type ledger struct {
	Format string              `yaml:"format"`
	Files  map[string][]string `yaml:"files"`
}

func hash(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:12])
}

// site is the files of a place, with the list of those that are SE's.
type site struct{ at sio.Files }

// read reads the list; a place with none has no file of SE.
func (s site) read() (ledger, error) {
	l := ledger{Format: listFormat, Files: map[string][]string{}}
	b, err := s.at.Read(ListFile)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	var is ledger
	if yaml.Unmarshal(b, &is) != nil || is.Format != listFormat {
		return l, fmt.Errorf("%s there is no list that SE wrote; move it away, or name another place", ListFile)
	}
	if is.Files != nil {
		l.Files = is.Files
	}
	return l, nil
}

func (s site) write(l ledger) error {
	b, err := yaml.Marshal(l)
	if err != nil {
		return err
	}
	return s.at.Write(ListFile, append([]byte("# The files that SE wrote here (se release). SE changes and removes these alone.\n"), b...), Owner)
}

// ours says whether the file p holds what SE wrote there; there is false for no file, and where only files of SE stand in its way,
// which go before it comes. A disk can give one file under two
// spellings, so the case of the name does not count.
func (s site) ours(l ledger, p string) (there, ours bool, err error) {
	b, err := s.at.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return false, false, nil
	}
	if err == nil {
		return true, l.wrote(p, b), nil
	}
	for d := path.Dir(p); d != "."; d = path.Dir(d) { // a file of SE where the folder of p goes
		if b, no := s.at.Read(d); no == nil {
			return !l.wrote(d, b), false, nil
		}
	}
	below, no := Tree(s.at, p)
	if no != nil {
		return true, false, err
	}
	for q, b := range below { // a folder where p goes
		if !l.wrote(path.Join(p, q), b) {
			return true, false, nil
		}
	}
	return false, false, nil
}

// wrote says whether SE wrote these bytes to the file p.
func (l ledger) wrote(p string, b []byte) bool {
	h := hash(b)
	for q, hs := range l.Files {
		if strings.EqualFold(p, q) && slices.Contains(hs, h) {
			return true
		}
	}
	return false
}

// below gives the files of the list in the folder dir.
func (l ledger) below(dir string) (out []string) {
	for _, p := range slices.Sorted(maps.Keys(l.Files)) {
		if strings.HasPrefix(p, dir+"/") {
			out = append(out, p)
		}
	}
	return out
}

// free says why the files cannot go into the folder dir, or nil: a folder with files, none of which SE wrote, is a person's; and
// so is a file at the path of a new one that SE did not write, or that a person changed.
func (s site) free(l ledger, dir string, files Files) error {
	names, err := s.at.List(dir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return fmt.Errorf("%s there is no folder that SE can read: %w", dir, err)
	}
	if len(names) > 0 && len(l.below(dir)) == 0 {
		return fmt.Errorf("the folder %s/ there is not one that SE wrote (it holds %s), and SE deletes nothing of yours; move it away, or name another place", dir, names[0])
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		p = path.Join(dir, p)
		switch there, ours, err := s.ours(l, p); {
		case err != nil:
			return fmt.Errorf("SE cannot read %s there: %w", p, err)
		case there && !ours:
			return fmt.Errorf("the file %s there is not as SE wrote it, and SE does not write over it; move it away, or name another place", p)
		}
	}
	return nil
}

// put makes files the ones of SE in the folder dir. A file of SE that the new ones do not have goes; a file that SE did not write, or
// that a person changed since then, stays.
func (s site) put(dir string, files Files) error {
	l, err := s.read()
	if err != nil {
		return err
	}
	if err := s.free(l, dir, files); err != nil {
		return err
	}
	old := l.below(dir)
	for p, b := range files {
		p = path.Join(dir, p)
		if h := hash(b); !slices.Contains(l.Files[p], h) {
			l.Files[p] = append(l.Files[p], h)
		}
	}
	if err := s.write(l); err != nil { // before the files: what SE writes is never unknown to it
		return err
	}
	for _, p := range old { // before the new ones: a disk can take Readme.html and readme.html for one file
		if _, stays := files[strings.TrimPrefix(p, dir+"/")]; stays {
			continue
		}
		if _, ours, err := s.ours(l, p); err != nil {
			return err
		} else if ours {
			if err := s.at.Remove(p, Owner); err != nil {
				return err
			}
			s.tidy(dir, path.Dir(p))
		}
		delete(l.Files, p)
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := s.at.Write(path.Join(dir, p), files[p], Owner); err != nil {
			return err
		}
		l.Files[path.Join(dir, p)] = []string{hash(files[p])}
	}
	return s.write(l)
}

// tidy removes the folder d and those above it, up to dir, that a removed file of SE left empty.
func (s site) tidy(dir, d string) {
	for ; d == dir || strings.HasPrefix(d, dir+"/"); d = path.Dir(d) {
		if names, err := s.at.List(d); err != nil || len(names) > 0 || s.at.Remove(d, Owner) != nil {
			return
		}
	}
}

// add writes one more file of SE.
func (s site) add(p string, body []byte) error {
	l, err := s.read()
	if err != nil {
		return err
	}
	if there, ours, err := s.ours(l, p); err != nil {
		return err
	} else if there && !ours {
		return fmt.Errorf("the file %s there is not as SE wrote it, and SE does not write over it", p)
	}
	l.Files[p] = append(l.Files[p], hash(body))
	if err := s.write(l); err != nil {
		return err
	}
	if err := s.at.Write(p, body, Owner); err != nil {
		return err
	}
	l.Files[p] = []string{hash(body)}
	return s.write(l)
}

// has says whether the notes of the version are there and SE's: they are the last file of a release.
func (s site) has(version string) (bool, error) {
	l, err := s.read()
	if err != nil {
		return false, err
	}
	_, ours, err := s.ours(l, artifactsOf(version)+"/"+NotesFile)
	return ours, err
}

// takes says why the place cannot take the release, or nil. It changes nothing.
func (s site) takes(r Release) error {
	l, err := s.read()
	if err != nil {
		return err
	}
	for dir, files := range r.parts() {
		if err := s.free(l, dir, files); err != nil {
			return err
		}
	}
	return nil
}
