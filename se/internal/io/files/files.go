// Package files is the files I/O module (C36): the real module on the disk and a fake that is a map.
// Both check the same rules: the owned paths of 6.2 (C02), the three areas SE may touch (Q16), and the read-only
// installation (C01).
package files

import (
	"fmt"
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

// tempNames is the pattern of these names for Git.
const tempNames = ".*" + TempMark + "[0-9]*"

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

// Rules are the checks both modules share.
type Rules struct {
	Owners  Owners
	Local   []string // the machine-local paths of the modules' owns: (MOD1.5), never committed
	Install string   // absolute path of the installation; "" for none
	Own     []string // absolute paths of SE's other folders on the machine (sio.IO.Own)
	Seen    []string // absolute paths of folders outside all of these that are only read; no other area is lost to them
	Home    string   // absolute path of the person's home folder, where E1 writes the harness files (C23); "" for none
	Temp    string   // absolute path of the temp folder; "" for none
	Clone   string   // absolute path of the copy of SE whose RUNME.cmd runs: where no other area is, it is only read; "" for none
	Repo    string   // absolute path of the repository: an absolute path in it is a path of the repository
	// NoRepo is a caller in no repository, such as the daemon for a call from a plain folder: a relative path is then
	// refused, and never read as a path of the folder that this process runs in.
	NoRepo bool
	// real gives the real path of an absolute path: every symbolic link resolved, as far as the path exists
	// (the E6 design: targets are resolved through symbolic links). nil: the path as it is.
	real func(p string) string
}

// IsLocal says whether p is a local path of the rules.
func (r Rules) IsLocal(p string) bool { return IsLocal(r.Local, p) }

type area int

const (
	repo area = iota
	install
	temp
	home
	seen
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
	for _, d := range r.Seen {
		if _, ok := r.under(q, d); ok {
			return q, seen, nil
		}
	}
	if _, ok := r.under(q, r.Clone); ok {
		return q, clone, nil
	}
	return "", 0, out
}

// realPath gives the real path of the absolute path p.
func (r Rules) realPath(p string) string {
	if r.real == nil {
		return p
	}
	return r.real(p)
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

// within says whether the absolute path p is in the temp folder or in one of dirs (sio.Files.Within).
func (r Rules) within(p string, dirs []string) bool {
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

// holder gives the repository that holds the absolute path p outside this repository (sio.Files.Holder): the
// nearest folder above p, or p itself, that at says is the top of a Git repository, and whether it is an SE project.
func (r Rules) holder(p string, at func(dir string) (repo, se bool)) (sio.Holder, bool) {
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

// rel gives p as a path of the repository (sio.Files.Rel).
func (r Rules) rel(p string) (string, error) {
	q, a, err := r.where(p)
	if err != nil || a != repo {
		return "", &sio.Refused{Msg: p + " is outside the repository"}
	}
	return q, nil
}

// oneLine checks the line of an append: one line, with no line break in it.
func oneLine(p, line string) error {
	if strings.ContainsAny(line, "\r\n") {
		return &sio.Refused{Msg: "an append to " + p + " is one line"}
	}
	return nil
}

// whole checks the removal of the folder dir with all in it by the element by: only of a folder outside the repository, and
// never the person's home or the temp folder.
func (r Rules) whole(dir, by string) (string, error) {
	q, err := r.canWrite(dir, by)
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

// canWrite checks a write of p by the element by.
func (r Rules) canWrite(p, by string) (string, error) {
	q, a, err := r.where(p)
	if err != nil {
		return "", err
	}
	switch a {
	case seen:
		return "", &sio.Refused{Msg: p + " is only read by SE"}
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
