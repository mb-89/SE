package worktree

import (
	"path"
	"slices"

	sio "se/internal/io"
)

// Before gives the files of the project as they were at the commit rev.
type Before struct {
	sio.Files
	git     sio.VersionControl
	rev     string
	Changed []string // the files that differ from rev now
}

func (f *Before) Read(p string) ([]byte, error) {
	if slices.Contains(f.Changed, p) {
		return f.git.Show(f.rev, p)
	}
	return f.Files.Read(p)
}

func (f *Before) List(dir string) ([]string, error) {
	names, _ := f.Files.List(dir) // a folder that is gone now can have been there
	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(f.Changed, path.Join(dir, n)) })
	for _, p := range f.Changed {
		if path.Dir(p) == path.Clean(dir) {
			if _, err := f.Read(p); err == nil {
				names = append(names, path.Base(p))
			}
		}
	}
	return names, nil
}

// Before gives the files of the project as they were at the commit rev: Git shows those that differ now.
func (t *Run) Before(rev string) (*Before, error) {
	changed, err := t.Since(rev)
	if err != nil {
		return nil, err
	}
	return &Before{Files: t.X.Files, git: t.X.VCS, rev: rev, Changed: changed}, nil
}

// AsAt gives a run on the project as it was at the commit rev.
func (t *Run) AsAt(rev string) (*Run, error) {
	f, err := t.Before(rev)
	if err != nil {
		return nil, err
	}
	x := t.X
	x.Files = f
	was := NewRun(x)
	was.Also = f.Changed
	return was, nil
}
