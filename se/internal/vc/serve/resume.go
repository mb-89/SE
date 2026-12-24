package serve

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/vc"
)

// Report is where the work stands at the start of a session (VC2.2, F4.c): the last checkpoint on HEAD, what
// follows it, and a newer checkpoint on the remote. Short gives the status bar words, Lines the longer form.
type Report struct {
	Found   bool        // a checkpoint is on HEAD
	Last    Checkpoint  // the last checkpoint on HEAD (R2)
	ID      string      // its commit id
	After   []string    // the titles of the commits after it on HEAD, newest first (R3)
	Changed []string    // the files not committed (R3)
	Remote  string      // the remote that was looked at; "" when the project has none (R4)
	Newer   *Checkpoint // the newest checkpoint of the remote's branch that HEAD lacks (R4)
	NewerID string      // its commit id
	Warning string      // why the remote could not be looked at; the local result stands (R4)
}

// Resume reads the last checkpoint through g and what follows it (VC2.2). With fetch, it fetches the branch
// checked out from the project's remote, that one branch only (DEC-U60); a failed fetch is a warning in the
// report. The caller passes fetch at session start and after a checkpoint only; else Resume compares with what the
// last fetch brought, with no network. It changes no branch and no file. A branch with no checkpoint is no error (R5).
func Resume(g sio.VersionControl, fetch bool) (Report, error) {
	var r Report
	tip, err := g.Tip("HEAD")
	var cs, after []sio.Commit
	if err == nil {
		cs, err = sio.WithTrailer(g, "HEAD", vc.TrailerVersion, 0)
	}
	for _, c := range cs {
		if cp, ok := Read(c); ok {
			r.Found, r.Last, r.ID = true, cp, c.ID
			after, err = g.Log(c.ID + "..HEAD")
			break
		}
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return Report{}, fmt.Errorf("resume: the last checkpoint cannot be read: %w", err)
	}
	for _, c := range after {
		r.After = append(r.After, title(c.Message))
	}
	if tip == "" { // no commit yet: every file is new
		r.Changed, err = g.Untracked()
	} else {
		r.Changed, err = g.Changed("HEAD")
	}
	if err != nil {
		return Report{}, fmt.Errorf("resume: the changed files cannot be read: %w", err)
	}
	r.remote(g, fetch)
	return r, nil
}

// remote fetches the branch checked out from the project's remote, when fetch is set, and looks for a checkpoint
// on the remote's branch that HEAD lacks (R4).
func (r *Report) remote(g sio.VersionControl, fetch bool) {
	_, remote, err := g.DefaultBranch()
	if err != nil || remote == "" {
		return
	}
	r.Remote = remote
	branch, err := g.Branch()
	if err != nil {
		return // no branch checked out: nothing to compare
	}
	if fetch {
		err := g.Fetch(remote, branch)
		switch {
		case errors.Is(err, sio.ErrNotFound):
			return // the branch is not on the remote yet
		case err != nil:
			r.Warning = firstLine(err)
			return
		}
	}
	far, err := sio.WithTrailer(g, "HEAD.."+remote+"/"+branch, vc.TrailerVersion, 0)
	if err != nil && !errors.Is(err, sio.ErrNotFound) { // else the branch is not on the remote yet
		r.Warning = firstLine(err)
	}
	for _, c := range far {
		if cp, ok := Read(c); ok && err == nil {
			r.Newer, r.NewerID = &cp, c.ID
			return
		}
	}
}

// Short gives the status bar words (R7): "3.2 done, next 3.3", then the markers "after it: …", "remote has …, pull
// first" or "remote not checked", joined with "; ".
func (r Report) Short() string {
	parts := []string{"no checkpoint yet"}
	if r.Found {
		h := r.Last.Handover
		done, next := r.Last.Step+" done", "nothing next"
		if r.Last.Step == "" {
			done = "handover"
			if o := word(h.Open); o != "" {
				done = o + " open"
			}
		}
		if n := word(h.Next); n != "" {
			next = "next " + n
		}
		parts[0] = done + ", " + next
		var after []string
		if n := len(r.After); n > 0 {
			after = append(after, count(n, "commit"))
		}
		if n := len(r.Changed); n > 0 {
			after = append(after, count(n, "file"))
		}
		if len(after) > 0 {
			parts = append(parts, "after it: "+strings.Join(after, ", "))
		}
	} else if n := len(r.Changed); n > 0 {
		parts = append(parts, count(n, "file")+" changed")
	}
	switch {
	case r.Warning != "":
		parts = append(parts, "remote not checked")
	case r.Newer != nil:
		parts = append(parts, "remote has "+cmp.Or(r.Newer.Step, "a newer handover")+", pull first")
	}
	return strings.Join(parts, "; ")
}

// Lines gives the longer form, on demand (R6): at most four lines.
func (r Report) Lines() []string {
	lines := []string{"no checkpoint yet"}
	if r.Found {
		h, titles := r.Last.Handover, r.After
		commits := count(len(titles), "commit")
		if len(titles) > 5 {
			titles = append(titles[:5:5], "...")
		}
		if len(titles) > 0 {
			commits += " (" + strings.Join(titles, "; ") + ")"
		}
		lines = []string{"last checkpoint: " + r.Last.name() + " (" + short(r.ID) + ")",
			"done: " + none(h.Done) + " / open: " + none(h.Open) + " / next: " + none(h.Next),
			"after it: " + commits + ", " + r.changedText()}
	} else if len(r.Changed) > 0 {
		lines = append(lines, r.changedText())
	}
	switch {
	case r.Warning != "":
		lines = append(lines, "remote "+r.Remote+" not checked: "+r.Warning)
	case r.Newer != nil:
		name := "a handover"
		if r.Newer.Step != "" {
			name = r.Newer.name()
		}
		lines = append(lines, "remote "+r.Remote+" has a newer checkpoint: "+name+" ("+short(r.NewerID)+"); pull the branch first")
	}
	return lines
}

// name gives the title of the checkpoint, which begins with its step.
func (c Checkpoint) name() string {
	if c.Step == "" || strings.HasPrefix(c.Title, c.Step+" ") {
		return c.Title
	}
	return c.Step + " " + c.Title
}

func (r Report) changedText() string {
	s := count(len(r.Changed), "changed file")
	if len(r.Changed) > 0 {
		s += ": " + strings.Join(r.Changed, ", ")
	}
	return s
}

// count gives "1 file", "2 files".
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// word gives the first word of a handover field: the step id of "3.3 qualities"; "" for none.
func word(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 || f[0] == "none" {
		return ""
	}
	return strings.TrimRight(f[0], ",;")
}

func title(message string) string {
	t, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(t)
}

func short(id string) string {
	if len(id) > 7 {
		return id[:7]
	}
	return id
}
