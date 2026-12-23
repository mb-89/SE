package work

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/vc"
	"se/internal/work/state"
)

// back is how far the history is read for the commit that broke the state.
const back = "HEAD~50"

// History is what Recovery reads of version control.
type History interface {
	state.Git
	Log(ref string) ([]sio.Commit, error)
	Show(ref, p string) ([]byte, error)
	Unmerged() ([]string, error)
}

// Recovery says of a broken state how plain Git goes back (WQ1.5, F4.e). faults are the faults of the process model: each
// gets the last commit that changed the model, the last good checkpoint before it, and the revert. Each changed file of a
// step with a conflict is a fault of its own, with the checkpoint that holds the file without one. A file that did
// not change since the step's checkpoint is not read. It changes nothing, and what Git does not answer is left out.
func Recovery(g History, f sio.Files, st state.States, steps []state.Step, faults []Fault) []Fault {
	if len(faults) > 0 {
		faults = lastChange(g, f, faults)
	}
	if f == nil {
		return faults
	}
	asked, open := false, []string(nil)
	unmerged := func(p string) bool { // Git is asked once, and only for a file with a marker
		if !asked {
			asked = true
			open, _ = g.Unmerged() // no answer: the text alone decides
		}
		return slices.Contains(open, p)
	}
	for _, s := range steps {
		faults = append(faults, conflicts(g, f, s, st.Changed[s.ID], unmerged)...)
	}
	return faults
}

// lastChange adds to the faults the last commit that changed the process model. It adds nothing while a change of the model
// is not committed, and nothing to a checkpoint of an unknown step that is newer than that commit: the commit did not do it.
func lastChange(g History, f sio.Files, faults []Fault) []Fault {
	if now, err := g.Changed("HEAD"); err != nil || slices.ContainsFunc(now, process.ModelFile) {
		return faults
	}
	ref := "HEAD"
	old, err := g.Head(back)
	if err == nil {
		ref = old.ID + "..HEAD"
	} else if !errors.Is(err, sio.ErrNotFound) {
		return faults
	}
	log, err := g.Log(ref)
	if err != nil || len(log) == 0 {
		return faults
	}
	seen, cause, remedy := log, "", ""
	if i := slices.IndexFunc(log, func(c sio.Commit) bool { return slices.ContainsFunc(c.Files, process.ModelFile) }); i >= 0 {
		seen = log[:i+1]
		cause = fmt.Sprintf("; the last commit that changed the process is %.10s %q%s", log[i].ID, title(log[i]), goodBefore(g, log[i].ID))
		remedy = "; or, on the person's yes, run git revert --no-edit " + short(log[i].ID)
	} else if m, err := process.ModelFiles(f); old.ID == "" || err != nil || len(m) == 0 {
		return faults // no commit of the project changed a model
	} else {
		cause = fmt.Sprintf("; no commit in %.10s..%.10s changed the process", old.ID, log[0].ID)
	}
	out := slices.Clone(faults)
	for i, x := range out {
		if x.unknown == "" || !slices.ContainsFunc(vc.Marks(seen), func(c sio.Commit) bool { return c.Trailers.Get(vc.TrailerStep) == x.unknown }) {
			out[i].Cause += cause
			out[i].Remedy += remedy
		}
	}
	return out
}

// goodBefore names the newest checkpoint that is older than the commit id.
func goodBefore(g History, id string) string {
	marks, _, err := g.Trailed(id, vc.TrailerStep)
	if err != nil {
		return ""
	}
	marks = vc.Marks(marks)
	i := slices.IndexFunc(marks, func(c sio.Commit) bool { return c.ID != id })
	if i < 0 {
		return "; no checkpoint is older"
	}
	return good(g, marks[i])
}

// good names a checkpoint: its id, its step and its title.
func good(g History, c sio.Commit) string {
	h, err := g.Head(c.ID) // Trailed gives no message
	if err != nil {
		return ""
	}
	return fmt.Sprintf("; the last good checkpoint is %.10s (step %s, %q)", c.ID, c.Trailers.Get(vc.TrailerStep), title(h))
}

// conflicts gives a fault for the changed files of the step s that hold a conflict now: one for each checkpoint that they
// go back to. A file with a marker holds one when Git says that it is unmerged, or when its text has the whole conflict.
func conflicts(g History, f sio.Files, s state.Step, changed []string, unmerged func(p string) bool) []Fault {
	var bad []string
	for _, p := range changed {
		if b, err := f.Read(p); err == nil && marker(b) && (whole(p, b) || unmerged(p)) {
			bad = append(bad, p)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	marks, _, err := g.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		marks = nil
	}
	marks = slices.DeleteFunc(vc.Marks(marks), func(c sio.Commit) bool {
		id := c.Trailers.Get(vc.TrailerStep)
		return id != s.ID && !slices.Contains(s.RenamedFrom, id)
	})
	var out []Fault
	fault := func(paths []string, more, remedy string) {
		out = append(out, Fault{Cause: "conflict marker in " + strings.Join(paths, ", ") + " (step " + s.ID + ")" + more, Remedy: remedy})
	}
	for _, c := range marks {
		var here, words []string
		bad = slices.DeleteFunc(bad, func(p string) bool {
			b, err := g.Show(c.ID, p)
			if err != nil || whole(p, b) {
				return false
			}
			here, words = append(here, p), append(words, word(p))
			return true
		})
		if len(here) > 0 {
			fault(here, good(g, c), "on the person's yes, run git checkout "+short(c.ID)+" -- "+strings.Join(words, " ")+", then git commit")
		}
	}
	if len(bad) > 0 {
		fault(bad, "; no checkpoint of the step holds it without one", "solve the conflict, then git commit")
	}
	return out
}

// marker says whether a line of the text is a conflict marker of Git.
func marker(b []byte) bool {
	for _, m := range []string{"<<<<<<< ", ">>>>>>> "} {
		if bytes.HasPrefix(b, []byte(m)) || bytes.Contains(b, []byte("\n"+m)) {
			return true
		}
	}
	return false
}

// whole says whether the text of the file p holds a conflict as Git writes it: its three marks in their order, each at the
// start of a line. A test file and a code block of a Markdown file hold examples: there it says no.
func whole(p string, b []byte) bool {
	if checks.IsTest(p) {
		return false
	}
	md, fence, seen := path.Ext(p) == ".md", false, 0
	for l := range strings.Lines(string(b)) {
		l = strings.TrimRight(l, "\r\n")
		if t := strings.TrimSpace(l); md && seen == 0 && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			fence = !fence
		}
		switch {
		case fence:
		case strings.HasPrefix(l, "<<<<<<< "):
			seen = 1
		case seen == 1 && l == "=======":
			seen = 2
		case seen == 2 && strings.HasPrefix(l, ">>>>>>> "):
			return true
		}
	}
	return false
}

// word gives the path as one word of a command line.
func word(p string) string {
	if strings.ContainsAny(p, " \t'&;()$`") {
		return `"` + p + `"`
	}
	return p
}

func short(id string) string { return id[:min(10, len(id))] }

func title(c sio.Commit) string {
	t, _, _ := strings.Cut(c.Message, "\n")
	return t
}
