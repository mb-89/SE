package io

import (
	"path"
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

// Names gives the names of ps for a person.
func Names(ps []Checkout) string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return strings.Join(out, ", ")
}
