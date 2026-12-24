package release

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
)

// BranchKey is the setting of the release branch.
const BranchKey = "release.branch"

// The two kinds of place (CK5.6): a folder, and a branch of a Git remote, such as the one that a website is made from.

// Owner is who writes the files of a place.
const Owner = checks.ModuleName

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
		if no != nil { // no folder: a file that does not read
			return nil, err
		}
		for _, n := range below {
			names = append(names, path.Join(p, n))
		}
	}
	return out, nil
}

// Folder is a place that is a folder. At is the files port with the folder as its root.
type Folder struct {
	Place string
	At    sio.Files
}

// OpenFolder gives the place, when it can be read. A folder that is not there yet is made by the release.
func OpenFolder(place string, at sio.Files) (*Folder, error) {
	if _, err := at.List("."); err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	return &Folder{Place: place, At: at}, nil
}

func (d *Folder) Name() string                      { return d.Place }
func (d *Folder) Has(version string) (bool, error)  { return site{d.At}.has(version) }
func (d *Folder) Takes(r Release) error             { return site{d.At}.takes(r) }
func (d *Folder) Put(dir string, files Files) error { return site{d.At}.put(dir, files) }

func (d *Folder) Finish(file string, body []byte, _ string) error {
	return site{d.At}.add(file, body)
}

// OnBranch is a place that is a branch of a Git remote. It works in a repository of its own, At with Git, so the folder and
// the branches of the person stay as they are. One release is one commit, pushed without force.
type OnBranch struct {
	Place, Branch string
	At            sio.Files
	Git           sio.VersionControl

	puts []put // what Put took, for a push that has to begin anew
}

type put struct {
	dir   string
	files Files
}

// The remote of the repository of an OnBranch, and how often a push begins anew because the branch moved meanwhile.
const (
	origin = "origin"
	tries  = 3
)

// marker stands in the folder of the repository of an OnBranch. It makes the folder, and no commit takes it.
const marker = "se-publish.txt"

// OpenBranch gives the place, when the remote at url can be read: it fetches the branch, or begins it when the remote has
// none. at and git are the ports of one empty folder.
func OpenBranch(place, url, branch string, at sio.Files, git sio.VersionControl) (*OnBranch, error) {
	b := &OnBranch{Place: place, Branch: branch, At: at, Git: git}
	if err := at.Write(marker, []byte("SE makes the next commit of "+place+" here\n"), Owner); err != nil {
		return nil, err
	}
	if err := git.Init(branch); err != nil {
		return nil, err
	}
	if err := git.AddRemote(origin, url); err != nil {
		return nil, err
	}
	return b, b.fetch()
}

// fetch takes the branch as the remote has it now.
func (b *OnBranch) fetch() error {
	err := b.Git.Fetch(origin, b.Branch)
	if errors.Is(err, sio.ErrNotFound) {
		return nil // the first commit makes it
	}
	if err != nil {
		return err
	}
	id, err := b.Git.Tip("refs/remotes/" + origin + "/" + b.Branch)
	if err != nil {
		return err
	}
	return b.Git.Checkout(id)
}

func (b *OnBranch) Name() string                     { return b.Place }
func (b *OnBranch) Has(version string) (bool, error) { return site{b.At}.has(version) }

// Takes makes the commit of the release here, and looks whether it holds each file as it is: the branch can have a .gitignore that
// leaves one out, or a .gitattributes that changes its text. Nothing is pushed.
func (b *OnBranch) Takes(r Release) error {
	if err := (site{b.At}).takes(r); err != nil {
		return err
	}
	for dir, files := range r.parts() {
		if err := (site{b.At}).put(dir, files); err != nil {
			return err
		}
		b.keep(dir, files)
	}
	_, err := b.commit("release " + r.Version)
	return err
}

func (b *OnBranch) Put(dir string, files Files) error {
	b.keep(dir, files)
	return site{b.At}.put(dir, files)
}

// keep remembers the files of a folder of the release.
func (b *OnBranch) keep(dir string, files Files) {
	b.puts = append(slices.DeleteFunc(b.puts, func(p put) bool { return p.dir == dir }), put{dir, files})
}

func (b *OnBranch) Finish(file string, body []byte, version string) error {
	for i, p := range b.puts { // the notes are a file of their folder from now on
		if p.dir == path.Dir(file) {
			files := maps.Clone(p.files)
			if files == nil {
				files = Files{}
			}
			files[path.Base(file)] = body
			b.puts[i].files = files
		}
	}
	for n := 1; ; n++ {
		if err := (site{b.At}).add(file, body); err != nil {
			return err
		}
		id, err := b.commit("release " + version)
		if err != nil {
			return err
		}
		was, _ := b.Git.Tip("refs/remotes/" + origin + "/" + b.Branch)
		if id == was { // the branch has all of it
			return nil
		}
		if err = b.Git.Push(origin, id+":refs/heads/"+b.Branch); err == nil {
			return nil
		}
		if ferr := b.Git.Fetch(origin, b.Branch); ferr != nil {
			return err
		}
		now, terr := b.Git.Tip("refs/remotes/" + origin + "/" + b.Branch)
		switch {
		case terr != nil:
			return err
		case now == id: // the remote took it, and only its answer was lost
			return nil
		case now == was: // it did not move: the remote refuses the push itself
			return err
		case n == tries:
			return fmt.Errorf("%s moved %d times while SE pushed to it", b.Place, tries)
		}
		if err := b.Git.Checkout(now); err != nil {
			return err
		}
		for _, p := range b.puts {
			if err := (site{b.At}).put(p.dir, p.files); err != nil {
				return err
			}
		}
	}
}

// commit commits what differs, and gives the commit that is checked out then. It holds each file of the release, byte for byte.
func (b *OnBranch) commit(message string) (string, error) {
	paths := []string{ListFile}
	for _, p := range b.puts {
		paths = append(paths, p.dir)
	}
	in := func(p string) bool {
		return slices.ContainsFunc(paths, func(d string) bool { return p == d || strings.HasPrefix(p, d+"/") })
	}
	untracked, changed, err := b.state()
	if err != nil {
		return "", err
	}
	held, err := b.held()
	if err != nil {
		return "", err
	}
	sent := []string{ListFile}
	for _, p := range b.puts {
		for _, f := range slices.Sorted(maps.Keys(p.files)) {
			sent = append(sent, path.Join(p.dir, f))
		}
	}
	for _, f := range sent { // before the commit: Git names no file that it leaves out
		if !held[f] && !slices.Contains(untracked, f) {
			return "", fmt.Errorf("Git leaves out %s, by a .gitignore of the branch %s; take that line out there, or name another place", f, b.Branch)
		}
	}
	// a folder that is there on neither side is no path for Git
	paths = slices.DeleteFunc(paths, func(d string) bool {
		of := func(p string) bool { return p == d || strings.HasPrefix(p, d+"/") }
		return !slices.ContainsFunc(untracked, of) && !slices.ContainsFunc(changed, of)
	})
	if slices.ContainsFunc(untracked, in) || slices.ContainsFunc(changed, in) {
		if _, err := b.Git.Commit(message, nil, paths); err != nil {
			return "", err
		}
	}
	for _, p := range b.puts {
		for _, f := range slices.Sorted(maps.Keys(p.files)) {
			if got, err := b.Git.Show("HEAD", path.Join(p.dir, f)); err != nil || !bytes.Equal(got, p.files[f]) {
				return "", fmt.Errorf("Git changes %s, by a .gitattributes of the branch %s; take that line out there, or name another place", path.Join(p.dir, f), b.Branch)
			}
		}
	}
	return b.Git.Tip("HEAD")
}

// held gives the files of the last commit; none with no commit yet.
func (b *OnBranch) held() (map[string]bool, error) {
	out := map[string]bool{}
	if _, err := b.Git.Tip("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return out, nil
	}
	all, err := b.Git.Files("HEAD")
	for _, p := range all {
		out[p] = true
	}
	return out, err
}

// state gives the files that the last commit does not have as they are now; with no commit yet, each file is untracked.
func (b *OnBranch) state() (untracked, changed []string, err error) {
	if _, err := b.Git.Tip("HEAD"); errors.Is(err, sio.ErrNotFound) {
		untracked, err = b.Git.Untracked()
		return untracked, nil, err
	}
	return b.Git.Uncommitted()
}
