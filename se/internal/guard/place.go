package guard

import (
	"path"
	"slices"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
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
	for _, h := range rd.Standing(at.VCS, release, at.flow) {
		out = append(out, h.Entry)
	}
	if rd.Commits && at.Handover != nil { // HND1: a commit adds no handover file
		if cause := at.Handover(); cause != "" {
			out = append(out, line.Entry{Rule: handover, Cause: cause})
		}
	}
	if rd.Commits && at.Home != nil {
		if cause, remedy := at.Home(rd); cause != "" {
			out = append(out, line.Entry{Rule: home, Cause: cause, Remedy: remedy})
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
		return e.held(h)
	}
	if at.Files.Within(abs, at.Harness.WorkFolders(at.Env)) {
		return nil
	}
	return &line.Entry{Rule: Outside, Cause: abs + " is outside the repository"}
}

// lost finds the first script that the simple commands runs run from the temp folder of the machine (scripts.scratch):
// there it is lost with its session. A script that a repository holds is none, this project's included. A cd leads the
// commands after it.
func lost(runs []shell.Run, at Place) *line.Entry {
	if at.Files == nil {
		return nil
	}
	for _, r := range runs {
		if len(r.Words) == 2 && r.Words[0] == "cd" {
			at.Dir = at.Path(r.Words[1])
			continue
		}
		p := shell.ScriptOf(r.Words)
		if p == "" {
			continue
		}
		abs := at.Path(p)
		if _, err := at.Files.Rel(abs); err == nil || !at.Files.Within(abs, nil) {
			continue
		}
		if _, ok := at.Files.Holder(abs); !ok {
			return &line.Entry{Rule: scratch, Cause: "the script " + abs + " is in the temp folder, where it is lost"}
		}
	}
	return nil
}

// held judges a write to the place h in the repository that holds it: nil unless that is an SE project and the place is
// one of the guarded paths.
func (e *Element) held(h sio.Holder) *line.Entry {
	x := line.Named(e.writes, path.Clean(h.Path))
	if !h.SE || x == nil {
		return nil
	}
	y := x.At(path.Join(h.Top, h.Path))
	y.Cause += " (in the SE project " + h.Top + ")"
	return &y
}

// Foreign judges the action a from a folder of no SE project, at the place at: the SE project that holds a file the
// action writes guards it (#2943), so its settings stay the person's. The folder has no rules of its own, so any other
// call passes and nothing is logged (C13). A refusal here has no level: no project of the call could set one.
func (e *Element) Foreign(a *msg.Action, at Place) *msg.Verdict {
	var writes []string
	switch {
	case a.Tool == "bash" && len(a.Args) > 0:
		writes = line.Read(a.Args[0], at.Env, func(string) (string, bool) { return "", false }, nil, nil).Targets
	case slices.Contains(writeTools(), a.Tool):
		writes = a.Paths
	}
	for _, t := range writes {
		if h, ok := at.Files.Holder(at.Path(t)); ok {
			if x := e.held(h); x != nil {
				v := e.refusal(*x, at)
				v.Override = ""
				return v
			}
		}
	}
	return nil
}
