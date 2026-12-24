package guard

import (
	"cmp"
	"path"
	"slices"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/line"
)

// writeTools are the harness tools that write the file their input names; any other tool with a path reads it.
func writeTools() []string { return []string{"Write", "Edit", "MultiEdit", "NotebookEdit"} }

// read gives what the rules of a write, a link, a push and a commit find in the action: a line of a shell, or a tool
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
	switch l, sh := line.Of(a); {
	case sh:
		there := func(t string) bool { return at.Files.Folder(at.Path(cmp.Or(t, "."))) }
		rd = line.Read(l, at.Env, rel, there, e.writes, e.commands)
	case slices.Contains(writeTools(), a.Tool) && len(a.Paths) > 0:
		rd = line.Written(a.Paths[0], rel, e.writes)
	default:
		return nil
	}
	var out []line.Entry
	if rd.Unread {
		out = append(out, line.Entry{Rule: unparsed, Cause: "the line has too much to read", Remedy: plainer})
	}
	release := ""
	if len(rd.Hits) > 0 && at.Release != nil {
		release = at.Release()
	}
	_, own := rel(".")
	for _, h := range rd.Standing(at.VCS, release, at.flow) {
		if h.Taken != "" && !own && at.scratch(at.Path(h.Taken)) {
			continue
		}
		out = append(out, h.Entry)
	}
	if rd.Commits && at.Adds != nil {
		out = append(out, at.Adds(rd)...)
	}
	if rd.Commits && at.Home != nil {
		if cause, remedy := at.Home(rd); cause != "" {
			out = append(out, line.Entry{Rule: home, Cause: cause, Remedy: remedy})
		}
	}
	for _, t := range rd.Targets { // a document that goes, or gets another name, keeps its data
		if p, in := rel(t); in && !a.Words && !slices.Contains(rd.Gone, t) && at.document("", p) {
			out = append(out, patched(p, p))
		}
	}
	for _, t := range slices.Concat(rd.Targets, rd.Folders) { // git's own changes in the repository stay allowed
		if x := e.outside(at, at.Path(t), slices.Contains(rd.Gone, t)); x != nil {
			x.Hint = rd.Hints[t]
			out = append(out, *x)
		}
	}
	for _, l := range rd.Links { // E6: a link in the repository to outside it
		_, in := rel(l[0])
		if _, to := rel(l[1]); in && !to {
			out = append(out, line.Entry{Rule: link, Cause: l[0] + " would be a link to " + at.Path(l[1]) + ", outside the repository", Hint: rd.Hints[l[0]]})
		}
	}
	return out
}

// document says whether se doc patch can change the file p of the SE project at top ("": the project of the call).
func (p Place) document(top, file string) bool { return p.Document != nil && p.Document(top, file) }

// scratch says whether the absolute path abs is in the temp folder. What an agent made there it may take away, also a whole
// project of SE; in the project where the session works a removal stays judged.
func (p Place) scratch(abs string) bool { return p.Files.Within(abs, nil) }

// patched is the entry of a write to the document at the path p, which the refusal calls name.
func patched(p, name string) line.Entry {
	return line.Entry{Rule: document, Match: p, Cause: "se doc patch changes the data of a document of SE",
		Remedy: "se doc patch " + p + " --patch <JSON Patch>; se doc get " + p + " gives its data now; its words around the data change with the Edit tool"}.At(name)
}

// outside judges a write of the file abs outside the repository; nil: it passes. The repository that holds abs judges
// it (#2943): an SE project by the same guarded paths, as its own guard does; any other repository lets it through, as
// a foreign project does (C13). A folder in no repository is allowed in the temp folder, the harness's own folders and
// the session's working folders. Any other write breaks the rule files.outside (Q16, CR-7 G3).
func (e *Element) outside(at Place, abs string, gone bool) *line.Entry {
	if _, err := at.Files.Rel(abs); err == nil || at.Files.Within(abs, at.Harness.Folders(at.Env)) {
		return nil
	}
	if h, ok := at.Files.Holder(abs); ok {
		return e.held(at, h, gone)
	}
	if at.Files.Within(abs, at.Harness.WorkFolders(at.Env)) {
		return nil
	}
	if _, err := at.Files.Rel(at.Path(".")); err != nil && at.Files.Within(abs, []string{at.Path(".")}) {
		return nil // the session's own folder, which lies above the project
	}
	return &line.Entry{Rule: Outside, Cause: abs + " is outside the repository"}
}

// held judges a write to the place h in the repository that holds it: nil unless that is an SE project and the place is
// one of the guarded paths.
func (e *Element) held(at Place, h sio.Holder, gone bool) *line.Entry {
	x := line.Named(e.writes, path.Clean(h.Path))
	if x != nil && gone && (x.Edits || at.scratch(path.Join(h.Top, h.Path))) {
		return nil
	}
	if x == nil && h.SE && !gone && at.document(h.Top, h.Path) {
		y := patched(h.Path, path.Join(h.Top, h.Path))
		x = &y
		x.Cause += " (in the SE project " + h.Top + ")"
		return x
	}
	if !h.SE || x == nil {
		return nil
	}
	y := x.At(path.Join(h.Top, h.Path))
	y.Cause += " (in the SE project " + h.Top + ")"
	return &y
}

// Calls gives the calls of se in the shell line of a, each with its folder absolute, with the environment env. there says
// whether an absolute path is a folder; nil: each is.
func Calls(a *msg.Action, env map[string]string, there func(abs string) bool) []line.Call {
	l, ok := line.Of(a)
	if !ok {
		return nil
	}
	x := sio.IO{Dir: a.Cwd}
	cs := line.Calls(l, env, func(t string) bool { return there == nil || there(x.Path(cmp.Or(t, "."))) })
	for i := range cs {
		cs[i].Dir = x.Path(cmp.Or(cs[i].Dir, "."))
	}
	return cs
}

// Where gives the folders and files, absolute, that the action a works in or writes, with the environment env. The project
// that holds one of them judges the action. there says whether an absolute path is a folder; nil: each is.
func Where(a *msg.Action, env map[string]string, there func(abs string) bool) []string {
	var out []string
	x := sio.IO{Dir: a.Cwd}
	in := func(t string) bool { return there == nil || there(x.Path(cmp.Or(t, "."))) }
	switch l, sh := line.Of(a); {
	case sh:
		rd := line.Read(l, env, func(string) (string, bool) { return "", false }, in, nil, nil)
		out = slices.Concat(rd.Places, rd.Targets, rd.Folders)
	case slices.Contains(writeTools(), a.Tool):
		out = slices.Clone(a.Paths)
	}
	for i, p := range out {
		out[i] = x.Path(cmp.Or(p, "."))
	}
	return out
}

// Foreign judges the action a from a folder of no SE project, at the place at: the SE project that holds a file the
// action writes guards it (#2943), so its settings stay the person's; and nothing private goes to a public host (WQ4.4). The
// folder has no rules of its own, so any other call passes and nothing is logged (C13). A refusal here has no level: no project of the call could set one.
func (e *Element) Foreign(a *msg.Action, at Place) *msg.Verdict {
	if x := personAct(a, simple(a, at.Env), at); x != nil { // the flow tool and gh work from any folder, also for another repository
		v := e.refusal(*x, at)
		v.Override = ""
		return v
	}
	var writes, gone []string
	switch l, sh := line.Of(a); {
	case sh:
		rd := line.Read(l, at.Env, func(string) (string, bool) { return "", false }, nil, nil, nil)
		writes, gone = rd.Targets, rd.Gone
	case slices.Contains(writeTools(), a.Tool):
		writes = a.Paths
	}
	for _, t := range writes {
		if h, ok := at.Files.Holder(at.Path(t)); ok {
			if x := e.held(at, h, slices.Contains(gone, t)); x != nil {
				v := e.refusal(*x, at)
				v.Override = ""
				return v
			}
		}
	}
	if x := e.sends(a, at); x != nil {
		v := e.refusal(*x, at)
		v.Override = ""
		return v
	}
	return nil
}
