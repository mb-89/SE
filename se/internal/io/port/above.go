package port

import (
	"path"
	"slices"
)

// Checkout is a project one folder down from a folder that is no repository: a cloud session with several repositories starts
// in such a folder.
type Checkout struct {
	Name string
	SE   bool // an SE project; else one that se-flow manages alone
	Flow bool // it has the tool of se-flow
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
		tools, err := f.List(path.Join(n, path.Dir(FlowTool)))
		flow := err == nil && slices.Contains(tools, path.Base(FlowTool))
		b, err := f.Read(path.Join(n, ProjectFile))
		if slices.Contains(in, ProjectFile) && (err != nil || MarkOf(b) != Foreign) {
			out = append(out, Checkout{n, true, flow})
			continue
		}
		if flow {
			out = append(out, Checkout{n, false, true})
		}
	}
	return out
}
