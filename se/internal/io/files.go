// Package io holds the contracts of SE's I/O modules (E10, C36 to C40, C44): the only code that reaches the outside
// world (C8). Each contract is a Go interface. Each module is one package below this one (files, vcs, programs,
// harness, clock, osdoor) with the real module and its fake side by side, and one contract suite run against both
// (C9). Two contracts are apart, for what changes them often would else reach each user of a clock or a file: vcport is the port of
// version control, and doorset is all doors together, as `se` main hands them on.
package io

import (
	"errors"
	"path"
	"path/filepath"
	"strings"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNotImplemented = errors.New("not implemented")
	ErrNotInstalled   = errors.New("is not installed")
)

// The folders of the one-off scripts of a session (F54.e). ScratchDir is where a session writes and runs them, with their
// output: each checkout has its own, and Git ignores it. ScriptsDir is where se push commits them. No check
// and no test run reads that folder: a script stays as it ran.
const (
	ScratchDir = ".se/scratch/"
	ScriptsDir = "docs/scripts/"
)

// Refused is the error of a module that will not do what was asked (an owned path, a program not on the list).
// The text is the contract's text.
type Refused struct{ Msg string }

func (r *Refused) Error() string { return r.Msg }

// Files (C36). A write names the element that asks; the module checks the owned paths (C02).
type Files interface {
	Read(path string) ([]byte, error)
	// Write replaces the file whole: a reader at the same time reads the old or the new bytes, never a part.
	Write(path string, data []byte, by string) error
	// Update changes a file under the file's lock: change gets the bytes there (nil for no file) and gives the new
	// bytes (nil: no change). Updates of one file at the same time wait for each other, so none is lost.
	Update(path, by string, change func(old []byte) ([]byte, error)) error
	// Append adds one line (no line break in it) and its line break to the end of the file, in one append; it
	// never rewrites the file. It makes a missing file.
	Append(path, line, by string) error
	// Head gives the first line of the file (no line break). A missing file is made with first as its first line
	// in one step, so callers at the same time make it once and no line comes before it. It reads no more of the
	// file than its first line.
	Head(path, first, by string) (string, error)
	// Look gives the size of the file and its first bytes, at most most of them; it reads no more of the file. With most 0 it does not open the
	// file. A link, a folder, a pipe or a device is refused: only a file has a size, and a pipe would never answer.
	Look(path string, most int) (size int64, start []byte, err error)
	List(dir string) ([]string, error)
	// Owner gives the module that owns the path p by the owns: of the modules (MOD1.5), or "" for the person's.
	Owner(p string) string
	// Remove removes the file or the empty folder; a missing one is no error, a folder with files in it is. The same
	// owners as Write.
	Remove(path, by string) error
	// RemoveAll removes the absolute folder dir with all that is in it; it follows no link. A missing one is no error.
	// The same owners as Write. A folder of the repository is refused: SE removes no file of the person at once.
	RemoveAll(dir, by string) error
	// In gives the module of the folder dir of the repository (a new project's folder), with the same rules; its
	// paths are relative to dir.
	In(dir string) (Files, error)
	// Rel gives p as a path of the repository: cleaned and relative; an absolute path in the repository is made
	// relative. Any other path is refused: "<p> is outside the repository".
	Rel(p string) (string, error)
	// Within says whether the absolute path p is in the temp folder or in one of the folders dirs ("" is none).
	// Paths are compared as real paths, as Rel does.
	Within(p string, dirs []string) bool
	// Holder gives the Git repository that holds the absolute path p outside this repository: its top folder, p as
	// a path in it, and whether it is an SE project (its se.yaml marks it, C13). ok is false when no repository holds
	// p. Paths are compared as real paths, as Rel does.
	Holder(p string) (r Holder, ok bool)
	// Folder says whether the absolute path p is a folder now, in this repository or not. It tells nothing of what is in it.
	Folder(p string) bool
}

// Holder is a Git repository that holds a path outside this repository (Files.Holder).
type Holder struct {
	Top  string // the top folder, absolute
	Path string // the path in it, relative, with "/"
	SE   bool   // an SE project: its se.yaml marks it (MarkOf)
}

// At gives the path p as a call in the working folder dir names it: a relative path is taken from dir (C17, C29). Where dir has a
// drive, /c/a is the name that Git Bash has for C:/a.
func At(dir, p string) string {
	if len(p) > 1 && p[0] == '/' && letter(p[1]) && (len(p) == 2 || p[2] == '/') && Drive(dir) {
		return strings.ToUpper(p[1:2]) + ":" + p[2:] + strings.Repeat("/", 3-min(3, len(p)))
	}
	if dir == "" || p == "" || path.IsAbs(p) || Drive(p) || filepath.IsAbs(p) {
		return p
	}
	return filepath.ToSlash(filepath.Join(dir, p))
}

// Drive says whether p starts with the drive of a Windows path and a slash of either kind, on any system: SE's paths come
// from the person's machine (CI1.1: a Windows install path read as a project path).
func Drive(p string) bool {
	return len(p) > 2 && letter(p[0]) && p[1] == ':' && (p[2] == '/' || p[2] == '\\')
}

func letter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
