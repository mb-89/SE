package release

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
)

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

// replace makes files the content of the folder dir of the port. The new files come first, so a reader of the place never
// meets a folder that is empty.
func replace(f sio.Files, dir string, files Files) error {
	old, err := Tree(f, dir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := f.Write(path.Join(dir, p), files[p], Owner); err != nil {
			return err
		}
	}
	for _, p := range slices.Sorted(maps.Keys(old)) {
		if _, stays := files[p]; stays {
			continue
		}
		if err := f.Remove(path.Join(dir, p), Owner); err != nil {
			return err
		}
		for d := path.Dir(p); d != "."; d = path.Dir(d) { // the folders that it leaves empty; one with files stays
			if f.Remove(path.Join(dir, d), Owner) != nil {
				break
			}
		}
	}
	return nil
}

// has says whether the port holds the notes of the version, the last file of a release.
func has(f sio.Files, version string) (bool, error) {
	_, err := f.Read(artifactsOf(version) + "/" + NotesFile)
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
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
func (d *Folder) Has(version string) (bool, error)  { return has(d.At, version) }
func (d *Folder) Put(dir string, files Files) error { return replace(d.At, dir, files) }

func (d *Folder) Finish(file string, body []byte, _ string) error {
	return d.At.Write(file, body, Owner)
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
func (b *OnBranch) Has(version string) (bool, error) { return has(b.At, version) }

func (b *OnBranch) Put(dir string, files Files) error {
	b.puts = append(b.puts, put{dir, files})
	return replace(b.At, dir, files)
}

func (b *OnBranch) Finish(file string, body []byte, version string) error {
	paths := []string{file}
	for _, p := range b.puts {
		paths = append(paths, p.dir)
	}
	for n := 1; ; n++ {
		if err := b.At.Write(file, body, Owner); err != nil {
			return err
		}
		id, err := b.commit("release "+version, paths)
		if err != nil {
			return err
		}
		if id == "" { // a try before this one brought all of it
			return nil
		}
		if err = b.Git.Push(origin, id+":refs/heads/"+b.Branch); err == nil {
			return nil
		}
		was, _ := b.Git.Tip("refs/remotes/" + origin + "/" + b.Branch)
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
			if err := replace(b.At, p.dir, p.files); err != nil {
				return err
			}
		}
	}
}

// commit commits what differs below the paths; "" when nothing does.
func (b *OnBranch) commit(message string, paths []string) (string, error) {
	untracked, changed, err := b.state()
	if err != nil {
		return "", err
	}
	in := func(p string) bool {
		return slices.ContainsFunc(paths, func(d string) bool { return p == d || strings.HasPrefix(p, d+"/") })
	}
	if !slices.ContainsFunc(untracked, in) && !slices.ContainsFunc(changed, in) {
		return "", nil
	}
	return b.Git.Commit(message, nil, paths)
}

// state gives the files that the last commit does not have as they are now; with no commit yet, each file is untracked.
func (b *OnBranch) state() (untracked, changed []string, err error) {
	if _, err := b.Git.Tip("HEAD"); errors.Is(err, sio.ErrNotFound) {
		untracked, err = b.Git.Untracked()
		return untracked, nil, err
	}
	return b.Git.Uncommitted()
}
