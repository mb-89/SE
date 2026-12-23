package io

import (
	"encoding/json"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Checkout is a project one folder down from a folder that is no repository: a cloud session with several repositories starts
// in such a folder.
type Checkout struct {
	Name string
	SE   bool // an SE project; else one that se-flow manages alone
}

// ProjectsBelow gives the projects below the folder of f, by their names. It reads files and starts no program.
func ProjectsBelow(f interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}) []Checkout {
	var out []Checkout
	for _, n := range Below(f, func(string) bool { return true }) {
		in, err := f.List(n)
		if err != nil || !slices.Contains(in, ".git") { // a file, or a folder that is no checkout
			continue
		}
		b, err := f.Read(path.Join(n, ProjectFile))
		if slices.Contains(in, ProjectFile) && (err != nil || MarkOf(b) != Foreign) {
			out = append(out, Checkout{n, true})
			continue
		}
		if tools, err := f.List(path.Join(n, path.Dir(FlowTool))); err == nil && slices.Contains(tools, path.Base(FlowTool)) {
			out = append(out, Checkout{n, false})
		}
	}
	return out
}

// Pick gives the project of ps, in the folder at, for an act that names none: the one at last, where the session worked last,
// or the only one. why says which of the two it was. "": nobody knows, and the act has to ask. same says whether two names
// are of one folder.
func Pick(ps []Checkout, at, last string, same func(a, b string) bool) (name, why string) {
	if last != "" {
		for _, p := range ps {
			top := path.Join(filepath.ToSlash(at), p.Name)
			if top == filepath.ToSlash(last) || path.Base(filepath.ToSlash(last)) == p.Name && same != nil && same(top, last) {
				return p.Name, "this session worked there last"
			}
		}
		return "", "" // it worked in another repository since, so none of these is the one it means
	}
	if len(ps) == 1 {
		return ps[0].Name, "it is the only project here"
	}
	return "", ""
}

// Names gives the names of ps for a person.
func Names(ps []Checkout) string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return strings.Join(out, ", ")
}

// WorkedFile holds, in the installation, the project in which each session worked last. The hook door writes it, and an act
// in a folder above several projects reads it.
const WorkedFile = "worked.json"

// Worked is one entry of WorkedFile. The one that changed last stands last.
type Worked struct {
	Chat string `json:"chat"`
	Top  string `json:"top"` // the top folder of the repository
}

// WorkedIn gives the top folder of the repository in which the session chat worked last, from the bytes of WorkedFile; ""
// when nobody knows.
func WorkedIn(data []byte, chat string) string {
	var all []Worked
	if chat == "" || json.Unmarshal(data, &all) != nil {
		return ""
	}
	for _, w := range all {
		if w.Chat == chat {
			return w.Top
		}
	}
	return ""
}
