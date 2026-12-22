package guard

import (
	"path"
	"slices"

	"se/internal/msg"
	"se/internal/process/guards/line"
)

// writeTools are the harness tools that write the file their input names; any other tool with a path reads it.
func writeTools() []string { return []string{"Write", "Edit", "MultiEdit", "NotebookEdit"} }

// read gives what the rules of a write, a link, a push and a commit find in the action: a line of bash, or a tool
// that writes a file. A shell target is taken in its real folder: ~, $HOME, cd, env -C, sudo -D and git -C lead it
// there. Without a place, or for any other tool, it finds nothing.
func (e *Element) read(a *msg.Action, at Place) []line.Entry {
	if at.Files == nil {
		return nil
	}
	rel := func(t string) (string, bool) {
		p, err := at.Files.Rel(at.Path(t))
		return p, err == nil
	}
	var rd line.Reading
	switch {
	case a.Tool == "bash" && len(a.Args) > 0:
		rd = line.Read(a.Args[0], at.Env, rel, e.writes, e.commands)
	case slices.Contains(writeTools(), a.Tool) && len(a.Paths) > 0:
		rd = line.Written(a.Paths[0], rel, e.writes)
	default:
		return nil
	}
	var out []line.Entry
	release := ""
	if len(rd.Hits) > 0 && at.Release != nil {
		release = at.Release()
	}
	for _, h := range rd.Standing(at.VCS, release) {
		out = append(out, h.Entry)
	}
	if rd.Commits && at.Handover != nil { // HND1: a commit adds no handover file
		if cause := at.Handover(); cause != "" {
			out = append(out, line.Entry{Rule: handover, Cause: cause})
		}
	}
	for _, t := range slices.Concat(rd.Targets, rd.Folders) { // git's own changes in the repository stay allowed
		if x := e.outside(at, at.Path(t)); x != nil {
			out = append(out, *x)
		}
	}
	for _, l := range rd.Links { // E6: a link in the repository to outside it
		_, in := rel(l[0])
		if _, to := rel(l[1]); in && !to {
			out = append(out, line.Entry{Rule: link, Cause: l[0] + " would be a link to " + at.Path(l[1]) + ", outside the repository"})
		}
	}
	return out
}

// outside judges a write of the file abs outside the repository; nil: it passes. The repository that holds abs judges
// it (#2943): an SE project by the same guarded paths, as its own guard does; any other repository lets it through, as
// a foreign project does (C13). A folder in no repository is allowed in the temp folder, the harness's own folders and
// the session's working folders. Any other write breaks the rule files.outside (Q16, CR-7 G3).
func (e *Element) outside(at Place, abs string) *line.Entry {
	if _, err := at.Files.Rel(abs); err == nil || at.Files.Within(abs, at.Harness.Folders(at.Env)) {
		return nil
	}
	if h, ok := at.Files.Holder(abs); ok {
		if x := line.Named(e.writes, path.Clean(h.Path)); h.SE && x != nil {
			y := x.At(path.Join(h.Top, h.Path))
			y.Cause += " (in the SE project " + h.Top + ")"
			return &y
		}
		return nil
	}
	if at.Files.Within(abs, at.Harness.WorkFolders(at.Env)) {
		return nil
	}
	return &line.Entry{Rule: Outside, Cause: abs + " is outside the repository"}
}
