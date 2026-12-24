package release

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io/port"
)

// BranchKey is the setting of the release branch.
const BranchKey = "release.branch"

// The two kinds of place (CK5.6): a folder, and a branch of a Git remote, such as the one that a website is made from. SE writes only
// into a place that is empty or holds its mark. All in a place with the mark is SE's, and the folders of a release are made anew there.

// Owner is who writes the files of a place: the release, and no module. A place is no path of a project, so no manifest names its owner.
const Owner = "release"

// MarkFile is the mark, at the top of a place: each folder that SE wrote there, with the hash of what it wrote.
const MarkFile = "se-published.yaml"

// Tree reads every file below the folder dir of the port. A folder that is not there is sio.ErrNotFound.
func Tree(f sio.Files, dir string) (Files, error) {
	out := Files{}
	names, err := f.List(dir)
	if err != nil {
		return nil, err
	}
	for len(names) > 0 {
		p := names[0]
		names = names[1:]
		b, err := f.Read(path.Join(dir, p))
		if err == nil {
			out[p] = b
			continue
		}
		below, no := f.List(path.Join(dir, p))
		if no != nil { // no folder: a file that does not read; or a folder that does not
			if errors.Is(err, sio.ErrNotFound) {
				err = no
			}
			return nil, err
		}
		for _, n := range below {
			names = append(names, path.Join(p, n))
		}
	}
	return out, nil
}

func (fs Files) hash() string {
	h := sha256.New()
	for _, p := range slices.Sorted(maps.Keys(fs)) {
		fmt.Fprintf(h, "%s\x00%d\x00%s", p, len(fs[p]), fs[p])
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// site is the files of a place.
type site struct{ at sio.Files }

// mark reads the mark; nil: there is none.
func (s site) mark() (map[string]string, error) {
	b, err := s.at.Read(MarkFile)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	m := map[string]string{}
	if err == nil {
		err = yaml.Unmarshal(b, &m)
	}
	if err != nil {
		return nil, fmt.Errorf("SE cannot read its mark %s there: %w", MarkFile, err)
	}
	return m, nil
}

// has says whether the notes of the version are there: they are the last file of a release.
func (s site) has(version string) (bool, error) {
	m, err := s.mark()
	if m == nil || err != nil {
		return false, err
	}
	_, err = s.at.Read(artifactsOf(version) + "/" + NotesFile)
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// takes says why the place cannot take the release, or nil. changed are the folders that the release makes anew, and that somebody
// changed since SE wrote them. It changes nothing.
func (s site) takes(r Release) (changed []string, err error) {
	m, err := s.mark()
	if err != nil {
		return nil, err
	}
	if m == nil {
		names, err := s.at.List(".")
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		if names = slices.DeleteFunc(names, func(n string) bool { return n == ".git" }); len(names) > 0 {
			return nil, fmt.Errorf("it holds %s, and no mark of SE; name a folder or a branch for the releases alone, or put an empty file %s there, and all in it is SE's", names[0], MarkFile)
		}
		return nil, nil
	}
	for _, dir := range slices.Sorted(maps.Keys(r.parts())) {
		there, err := Tree(s.at, dir)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		if len(there) > 0 && there.hash() != m[dir] {
			changed = append(changed, dir+"/")
		}
	}
	return changed, nil
}

// put makes the folders of the release anew. The mark comes first: what SE writes is never unknown to it. The notes come last.
func (s site) put(r Release) error {
	m, err := s.mark()
	if err != nil {
		return err
	}
	if m == nil {
		m = map[string]string{}
	}
	parts := r.parts()
	for dir, files := range parts {
		m[dir] = files.hash()
	}
	b, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	if err := s.at.Write(MarkFile, append([]byte("# SE publishes releases here (se release), and all in here is SE's.\n"), b...), Owner); err != nil {
		return err
	}
	notes := artifactsOf(r.Version) + "/" + NotesFile
	for _, dir := range slices.Sorted(maps.Keys(parts)) {
		if err := s.clear(dir); err != nil {
			return err
		}
		for _, p := range slices.Sorted(maps.Keys(parts[dir])) {
			if p = path.Join(dir, p); p == notes {
				continue
			}
			if err := s.at.Write(p, parts[dir][p[len(dir)+1:]], Owner); err != nil {
				return err
			}
		}
	}
	return s.at.Write(notes, []byte(r.Notes), Owner)
}

// clear removes p with all that is in it. It follows no link: a link goes itself.
func (s site) clear(p string) error {
	no := s.at.Remove(p, Owner)
	if no == nil || errors.Is(no, sio.ErrNotFound) {
		return nil
	}
	names, err := s.at.List(p)
	if err != nil { // a file that does not go, or a folder that does not read
		return errors.Join(no, err)
	}
	for _, n := range names {
		if err := s.clear(path.Join(p, n)); err != nil {
			return err
		}
	}
	if err := s.at.Remove(p, Owner); err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	return nil
}

// Folder is a place that is a folder. At is the files port with the folder as its root.
type Folder struct {
	Place string
	At    sio.Files
}

func (d *Folder) Name() string                      { return d.Place }
func (d *Folder) Has(version string) (bool, error)  { return site{d.At}.has(version) }
func (d *Folder) Takes(r Release) ([]string, error) { return site{d.At}.takes(r) }
func (d *Folder) Send(r Release) error              { return site{d.At}.put(r) }

// BranchGit is what a branch asks of version control (sio.VersionControl says what each answers).
type BranchGit interface {
	Init(branch string) error
	AddRemote(name, url string) error
	Fetch(remote, branch string) error
	Checkout(ref string) error
	Tip(ref string) (id string, err error)
	Push(remote, ref string) error
	Uncommitted() (untracked, changed []string, err error)
	Commit(message string, trailers sio.Trailers, paths []string) (string, error)
	Show(ref, path string) ([]byte, error)
	Log(ref string) ([]sio.Commit, error)
}

// OnBranch is a place that is a branch of a Git remote. It works in a repository of its own, At with Git, so the folder and
// the branches of the person stay as they are. One release is one commit, pushed without force.
type OnBranch struct {
	Place, Branch string
	At            sio.Files
	Git           BranchGit
}

// The remote of the repository of an OnBranch, and how often a push begins anew because the branch moved meanwhile.
const (
	origin = "origin"
	tries  = 3
)

// OpenBranch gives the place, when the remote at url can be read: it fetches the branch, or begins it when the remote has
// none. at and git are the ports of one empty folder.
func OpenBranch(place, url, branch string, at sio.Files, git BranchGit) (*OnBranch, error) {
	b := &OnBranch{Place: place, Branch: branch, At: at, Git: git}
	const first = "se-publish.txt" // it makes the folder
	if err := at.Write(first, nil, Owner); err != nil {
		return nil, err
	}
	if err := errors.Join(git.Init(branch), at.Remove(first, Owner)); err != nil {
		return nil, err
	}
	if err := git.AddRemote(origin, url); err != nil {
		return nil, err
	}
	err := git.Fetch(origin, branch)
	if errors.Is(err, sio.ErrNotFound) {
		return b, nil // the first commit makes it
	}
	if err != nil {
		return nil, err
	}
	id, err := b.far()
	if err != nil {
		return nil, err
	}
	return b, git.Checkout(id)
}

// far gives the commit of the branch as the remote was last read, "" for none.
func (b *OnBranch) far() (string, error) {
	id, err := b.Git.Tip("refs/remotes/" + origin + "/" + b.Branch)
	if errors.Is(err, sio.ErrNotFound) {
		return "", nil
	}
	return id, err
}

func (b *OnBranch) Name() string                     { return b.Place }
func (b *OnBranch) Has(version string) (bool, error) { return site{b.At}.has(version) }

// Takes makes the commit of the release here, for the branch can have a .gitignore that leaves a file out, or a .gitattributes that
// changes its text. Nothing is pushed.
func (b *OnBranch) Takes(r Release) ([]string, error) {
	changed, err := site{b.At}.takes(r)
	if err != nil {
		return nil, err
	}
	_, err = b.commit(r)
	return changed, err
}

func (b *OnBranch) Send(r Release) error {
	for n := 1; ; n++ {
		id, err := b.commit(r)
		if err != nil {
			return err
		}
		was, err := b.far()
		if err != nil {
			return err
		}
		if id == was { // the branch has all of it
			return nil
		}
		if err = b.Git.Push(origin, id+":refs/heads/"+b.Branch); err == nil {
			return nil
		}
		if b.Git.Fetch(origin, b.Branch) != nil {
			return err
		}
		now, no := b.far()
		switch {
		case no != nil:
			return no
		case now == id: // the remote took it, and only its answer was lost
			return nil
		case now == was: // it did not move: the remote refuses the push itself
			return err
		case n == tries:
			return fmt.Errorf("%s moved %d times while SE pushed to it", b.Place, tries)
		default:
			if err := b.Git.Checkout(now); err != nil {
				return err
			}
		}
	}
}

// commit writes the release, commits what differs, and gives the commit that is checked out then. It holds each file byte for byte.
func (b *OnBranch) commit(r Release) (string, error) {
	if err := (site{b.At}).put(r); err != nil {
		return "", err
	}
	parts := r.parts()
	_, err := b.Git.Tip("HEAD")
	differs := errors.Is(err, sio.ErrNotFound)
	if !differs {
		untracked, changed, err := b.Git.Uncommitted()
		if err != nil {
			return "", err
		}
		differs = len(untracked)+len(changed) > 0
	}
	said := ""
	if differs {
		if _, err := b.Git.Commit("release "+r.Version, nil, append(slices.Sorted(maps.Keys(parts)), MarkFile)); err != nil {
			said = ": " + err.Error()
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(parts)) {
		for _, p := range slices.Sorted(maps.Keys(parts[dir])) {
			got, err := b.Git.Show("HEAD", path.Join(dir, p))
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return "", err
			}
			if err != nil || !bytes.Equal(got, parts[dir][p]) {
				return "", fmt.Errorf("Git leaves out or changes %s; take the line that does it out of .gitignore or .gitattributes of the branch %s, or name another place%s", path.Join(dir, p), b.Branch, said)
			}
		}
	}
	return b.Git.Tip("HEAD")
}
