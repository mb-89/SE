package guard

import (
	"cmp"
	"fmt"
	"path"
	"slices"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/resolve"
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
	at.Harness = &onceHarness{Harness: at.Harness}
	rel := func(t string) (string, bool) {
		p, err := at.Files.Rel(at.Path(t))
		return p, err == nil
	}
	var rd line.Reading
	switch {
	case a.Tool == "bash" && len(a.Args) > 0:
		rd = line.Read(a.Args[0], at.Env, rel, e.writes, e.commands)
	case slices.Contains(writeTools(), a.Tool) && len(a.Paths) > 0:
		for _, p := range a.Paths { // the tool writes one of them, and only the harness knows which
			w := line.Written(p, rel, e.writes)
			w.Hits, w.Targets = append(rd.Hits, w.Hits...), append(rd.Targets, w.Targets...)
			rd = w
		}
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
	for _, h := range rd.Standing(at.VCS, release, at.landing, at.flow) {
		out = append(out, h.Entry)
	}
	if at.Unhooked {
		out = append(out, e.unhooked(rd, rel, at)...)
	}
	if rd.Commits && at.Adds != nil {
		out = append(out, at.Adds(rd)...)
	}
	if rd.Commits && at.Home != nil {
		if cause, remedy := at.Home(rd); cause != "" {
			out = append(out, line.Entry{Rule: home, Cause: cause, Remedy: remedy})
		}
	}
	done := map[string]bool{}
	for _, t := range slices.Concat(rd.Targets, rd.Folders) { // git's own changes in the repository stay allowed
		if done[t] {
			continue
		}
		done[t] = true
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

// onceHarness is the harness of one check: it reads the settings of the harness once, however many files the line names.
type onceHarness struct {
	sio.Harness
	folders, work []string
	known         bool
}

func (h *onceHarness) look(env map[string]string) {
	if !h.known {
		h.folders, h.work, h.known = h.Harness.Folders(env), h.Harness.WorkFolders(env), true
	}
}

func (h *onceHarness) Folders(env map[string]string) []string     { h.look(env); return h.folders }
func (h *onceHarness) WorkFolders(env map[string]string) []string { h.look(env); return h.work }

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
	if _, err := at.Files.Rel(at.Path(".")); err != nil && at.Files.Within(abs, []string{at.Path(".")}) {
		return nil // the session's own folder, which lies above the project
	}
	return &line.Entry{Rule: Outside, Cause: abs + " is outside the repository"}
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

// Where gives the folders and files, absolute, that the action a works in or writes, with the environment env. The project
// that holds one of them judges the action.
func Where(a *msg.Action, env map[string]string) []string {
	var out []string
	switch {
	case (a.Tool == "bash" || a.Tool == "pwsh") && len(a.Args) > 0:
		text := a.Args[0]
		if a.Tool == "pwsh" {
			text = line.FromPwsh(text)
		}
		rd := line.Read(text, env, func(string) (string, bool) { return "", false }, nil, nil)
		out = slices.Concat(rd.Places, rd.Targets, rd.Folders)
	case slices.Contains(writeTools(), a.Tool):
		out = slices.Clone(a.Paths)
	}
	x := sio.IO{Dir: a.Cwd}
	for i, p := range out {
		out[i] = x.Path(cmp.Or(p, "."))
	}
	return out
}

// Foreign judges the action a from a folder of no SE project, at the place at: the SE project that holds a file the
// action writes guards it (#2943), so its settings stay the person's. The folder has no rules of its own, so any other
// call passes and nothing is logged (C13). The rule has the level of its manifest here: no project of the call could set one.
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
				if v.Allow = e.rules[x.Rule].Level != resolve.LevelBlock; v.Allow {
					v.Reason = fmt.Sprintf("%ssentinel rule %s warns and lets the action through: %s. Expected: %s. Remedy: %s.",
						lasting(x.Rule, x.Cause), x.Rule, v.Cause, v.Expectation, v.Remedy)
				}
				return v
			}
		}
	}
	return nil
}
