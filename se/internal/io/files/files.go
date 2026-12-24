// Package files is the files I/O module (C36): the real module on the disk and a fake that is a map.
// Both check the same rules: the owned paths of 6.2 (C02), the three areas SE may touch (Q16), and the read-only
// installation (C01).
package files

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	sio "se/internal/io"
)

// Owners maps an owned path to the element that owns it. A key that ends in "/" is a folder.
type Owners map[string]string

// The owners and the local paths come from the modules' owns: (MOD1.5): se main merges them (resolve.Owns) and
// hands them to the door in Rules. The door keeps no table of its own.

// IsLocal says whether p is one of the local paths: a path that ends in "/" is a folder.
func IsLocal(local []string, p string) bool {
	for _, l := range local {
		if p == l || (strings.HasSuffix(l, "/") && strings.HasPrefix(p, l)) {
			return true
		}
	}
	return false
}

// TempMark is in the name of each temp file that a write of this door makes: .<file>.tmp-<number>. Git never adds a file
// with such a name (exclude).
const TempMark = ".tmp-"

// TempNames is the pattern of these names for Git.
const TempNames = ".*" + TempMark + "[0-9]*"

// IsTemp says whether p is the name of a temp file of a write of this door. It lives for the write only.
func IsTemp(p string) bool {
	name := path.Base(p)
	i := strings.LastIndex(name, TempMark)
	return i > 0 && name[0] == '.' && strings.Trim(name[i+len(TempMark):], "0123456789") == ""
}

// Installer is the one module that writes the installation (C01).
const Installer = "install"

// Owner names the element that owns p, or "" if no element does.
// Root is the key of the owner of every path that no other key names: the shortest prefix (SET1.1, documents).
const Root = "/"

func (o Owners) Owner(p string) string {
	best, owner := "", ""
	for k, v := range o {
		ok := p == k || k == Root || (strings.HasSuffix(k, "/") && strings.HasPrefix(p, k))
		if ok && len(k) > len(best) {
			best, owner = k, v
		}
	}
	return owner
}

// Folder gives the folder dir of this machine as a read-only file system, for a reader that takes an fs.FS (such
// as the benchmark's recording folder).
func Folder(dir string) fs.FS { return os.DirFS(dir) }

// Rules are the checks both modules share.
type Rules struct {
	Owners  Owners
	Local   []string // the machine-local paths of the modules' owns: (MOD1.5), never committed
	Install string   // absolute path of the installation; "" for none
	Own     []string // absolute paths of SE's other folders on the machine (doorset.IO.Own)
	Home    string   // absolute path of the person's home folder, where E1 writes the harness files (C23); "" for none
	Temp    string   // absolute path of the temp folder; "" for none
	Clone   string   // absolute path of the copy of SE whose RUNME.cmd runs: where no other area is, it is only read; "" for none
	Repo    string   // absolute path of the repository: an absolute path in it is a path of the repository
	// NoRepo is a caller in no repository, such as the daemon for a call from a plain folder: a relative path is then
	// refused, and never read as a path of the folder that this process runs in.
	NoRepo bool
	// Links gives the real path of an absolute path: every symbolic link resolved, as far as the path exists
	// (the E6 design: targets are resolved through symbolic links). nil: the path as it is.
	Links func(p string) string
}

// Owner gives the module that owns p by the rules, or "".
func (r Rules) Owner(p string) string { return r.Owners.Owner(p) }

// IsLocal says whether p is a local path of the rules.
func (r Rules) IsLocal(p string) bool { return IsLocal(r.Local, p) }

type area int

const (
	repo area = iota
	install
	temp
	home
	clone
)

// where cleans p and says which area it is in. A relative path is in the repository, and so is an absolute path
// in Repo; it is made relative. An absolute path and the areas are compared as real paths, so a path through a
// symbolic link (macOS /tmp and /var, a linked home folder) is in the area it leads to.
func (r Rules) where(p string) (string, area, error) {
	q := clean(p)
	out := &sio.Refused{Msg: p + " is outside the repository, the installation and the temp folder"}
	if !abs(q) {
		if r.NoRepo || q == ".." || strings.HasPrefix(q, "../") {
			return "", 0, out
		}
		return q, repo, nil
	}
	q = r.realPath(q)
	// the most specific area wins: run from the home folder, the repository holds the installation (~/.se) and the
	// harness files (~/.claude). On a tie (the repository is the home folder) the other area wins (gate 8 r2, error 1)
	rel, inRepo := r.under(q, r.Repo)
	best, bestRel, found := area(0), "", false
	type root struct {
		root string
		area area
	}
	roots := []root{{r.Install, install}, {r.Temp, temp}, {r.Home, home}}
	for _, o := range r.Own {
		roots = append(roots, root{o, install})
	}
	for _, a := range roots {
		if sub, ok := r.under(q, a.root); ok && (!inRepo || len(sub) <= len(rel)) {
			if !found || len(sub) < len(bestRel) {
				best, bestRel, found = a.area, sub, true
			}
		}
	}
	switch {
	case found:
		return q, best, nil
	case inRepo:
		return rel, repo, nil
	}
	if _, ok := r.under(q, r.Clone); ok {
		return q, clone, nil
	}
	return "", 0, out
}

// Find cleans p, and says whether it is a path of the repository: relative then, else absolute. A path in no area is refused.
func (r Rules) Find(p string) (q string, project bool, err error) {
	q, a, err := r.where(p)
	return q, a == repo, err
}

// realPath gives the real path of the absolute path p.
func (r Rules) realPath(p string) string {
	if r.Links == nil {
		return p
	}
	return r.Links(p)
}

// under gives the real path q relative to the folder root, when q is in root ("" is no folder).
func (r Rules) under(q, root string) (string, bool) {
	if root == "" {
		return "", false
	}
	root = r.realPath(clean(root))
	if q == root {
		return ".", true
	}
	return strings.CutPrefix(q, strings.TrimSuffix(root, "/")+"/")
}

// Within says whether the absolute path p is in the temp folder or in one of dirs (sio.Files.Within).
func (r Rules) Within(p string, dirs []string) bool {
	q := clean(p)
	if !abs(q) {
		return false
	}
	q = r.realPath(q)
	for _, d := range append([]string{r.Temp}, dirs...) {
		if _, ok := r.under(q, d); ok {
			return true
		}
	}
	return false
}

// HolderOf gives the repository that holds the absolute path p outside this repository (sio.Files.Holder): the
// nearest folder above p, or p itself, that at says is the top of a Git repository, and whether it is an SE project.
func (r Rules) HolderOf(p string, at func(dir string) (repo, se bool)) (sio.Holder, bool) {
	q := clean(p)
	if !abs(q) {
		return sio.Holder{}, false
	}
	q = r.realPath(q)
	if _, in := r.under(q, r.Repo); in {
		return sio.Holder{}, false
	}
	for d := q; ; {
		if repo, se := at(d); repo {
			rel, _ := r.under(q, d)
			return sio.Holder{Top: d, Path: rel, SE: se}, true
		}
		up := path.Dir(d)
		if up == d || up == "." {
			return sio.Holder{}, false
		}
		d = up
	}
}

// abs says whether the cleaned path q is absolute, on any system: it starts with / or with a drive.
func abs(q string) bool { return path.IsAbs(q) || sio.Drive(q) }

// clean cleans a path with "/" for every separator.
func clean(p string) string { return path.Clean(strings.ReplaceAll(p, "\\", "/")) }

// Rel gives p as a path of the repository (sio.Files.Rel).
func (r Rules) Rel(p string) (string, error) {
	q, a, err := r.where(p)
	if err != nil || a != repo {
		return "", &sio.Refused{Msg: p + " is outside the repository"}
	}
	return q, nil
}

// OneLine checks the line of an append: one line, with no line break in it.
func OneLine(p, line string) error {
	if strings.ContainsAny(line, "\r\n") {
		return &sio.Refused{Msg: "an append to " + p + " is one line"}
	}
	return nil
}

// Whole checks the removal of the folder dir with all in it by the element by: only of a folder outside the repository, and
// never the person's home or the temp folder.
func (r Rules) Whole(dir, by string) (string, error) {
	q, err := r.CanWrite(dir, by)
	if err != nil {
		return "", err
	}
	home, _ := r.under(q, r.Home)
	temp, _ := r.under(q, r.Temp)
	if !abs(q) || home == "." || temp == "." || path.Dir(q) == q {
		return "", &sio.Refused{Msg: dir + " is no folder that SE removes with all in it"}
	}
	return q, nil
}

// CanWrite checks a write of p by the element by.
func (r Rules) CanWrite(p, by string) (string, error) {
	q, a, err := r.where(p)
	if err != nil {
		return "", err
	}
	switch a {
	case install, home:
		if by != Installer {
			return "", &sio.Refused{Msg: fmt.Sprintf("%s is in the installation; only %s writes there", p, Installer)}
		}
	case clone:
		return "", &sio.Refused{Msg: p + " is in the copy of SE that installs; SE only reads it"}
	case repo:
		if o := r.Owners.Owner(q); o != by {
			if o == "" {
				o = "no element"
			}
			return "", &sio.Refused{Msg: fmt.Sprintf("%s is owned by %s", q, o)}
		}
	}
	return q, nil
}

// Memory is what a process remembers of the files that it read (ondisk.Memory), as a part holds it that hands it on.
type Memory interface {
	// File gives the bytes of the file at the absolute path full: from the memory while the stamp of the file is the same.
	File(full string) ([]byte, error)
	// Beside gives what another door keeps in this process under name. make makes it the first time; nil: the answer is nil
	// then.
	Beside(name string, make func() any) any
	// Files gives the door of the folder top that reads through this memory.
	Files(top string) sio.Files
}

// Remembers is a door with a Memory (ondisk.Real). The functions below ask it, and do nothing for a door with none.
type Remembers interface {
	sio.Files
	Waits(patient bool) sio.Files
	Opened() []string
	Share(ps []string) []byte
	Learn(share []byte)
}

// Patient gives the files f for a reader that has time: it rather waits a moment than opens a file for nothing. It waits
// for the kept memory at a start, and for a file that changed just now.
func Patient(f sio.Files) sio.Files { return waits(f, true) }

// Hurried gives the files f for a reader in whose place an agent or a person waits, as after an edit: it opens a file that
// changed just now, and the next reader opens it once more.
func Hurried(f sio.Files) sio.Files { return waits(f, false) }

func waits(f sio.Files, patient bool) sio.Files {
	if r, ok := f.(Remembers); ok {
		return r.Waits(patient)
	}
	return f
}

// Opened gives the files of f that this process opened itself, for Share.
func Opened(f sio.Files) []string {
	if r, ok := f.(Remembers); ok {
		return r.Opened()
	}
	return nil
}

// Share gives what this process remembers of the files ps of f, for another process that reads them now (Learn): a file
// that changed is opened once on the machine, and not once in each process. It leaves out what no longer fits in a
// message; nil: nothing.
func Share(f sio.Files, ps []string) []byte {
	if r, ok := f.(Remembers); ok {
		return r.Share(ps)
	}
	return nil
}

// Learn takes in what another process shared of the files of f. A read still asks for the stamp of the file, so a share
// that comes late does no harm.
func Learn(f sio.Files, share []byte) {
	if r, ok := f.(Remembers); ok {
		r.Learn(share)
	}
}
