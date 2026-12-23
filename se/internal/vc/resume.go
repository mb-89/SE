package vc

import (
	"errors"
	"fmt"
	"strings"

	sio "se/internal/io"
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
	if err == nil {
		err = r.last(g)
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return Report{}, fmt.Errorf("resume: the last checkpoint cannot be read: %w", err)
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
	far, err := sio.WithTrailer(g, "HEAD.."+remote+"/"+branch, TrailerVersion, 0)
	if err != nil {
		return // the branch is not on the remote yet
	}
	for _, c := range far {
		if cp, ok := Read(c); ok {
			r.Newer, r.NewerID = &cp, c.ID
			return
		}
	}
}

// last notes the newest checkpoint, and the titles of the commits after it.
func (r *Report) last(g sio.VersionControl) error {
	cs, err := sio.WithTrailer(g, "HEAD", TrailerVersion, 0)
	for _, c := range cs {
		cp, ok := Read(c)
		if !ok {
			continue
		}
		r.Found, r.Last, r.ID = true, cp, c.ID
		after, err := g.Log(c.ID + "..HEAD")
		for _, a := range after {
			r.After = append(r.After, title(a.Message))
		}
		return err
	}
	return err
}

// Short gives the status bar words (R7): "3.2 done, next 3.3", then the markers "after it: …", "remote has …, pull
// first" or "remote not checked", joined with "; ".
func (r Report) Short() string {
	var parts []string
	if !r.Found {
		parts = append(parts, "no checkpoint yet")
		if n := len(r.Changed); n > 0 {
			parts = append(parts, count(n, "file")+" changed")
		}
		return strings.Join(append(parts, r.remoteWords()...), "; ")
	}
	head := r.Last.Step + " done"
	if r.Last.Step == "" {
		head = "handover"
		if o := word(r.Last.Handover.Open); o != "" {
			head = o + " open"
		}
	}
	if n := word(r.Last.Handover.Next); n != "" {
		head += ", next " + n
	} else {
		head += ", nothing next"
	}
	parts = append(parts, head)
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
	return strings.Join(append(parts, r.remoteWords()...), "; ")
}

func (r Report) remoteWords() []string {
	switch {
	case r.Warning != "":
		return []string{"remote not checked"}
	case r.Newer != nil && r.Newer.Step != "":
		return []string{"remote has " + r.Newer.Step + ", pull first"}
	case r.Newer != nil:
		return []string{"remote has a newer handover, pull first"}
	}
	return nil
}

// Lines gives the longer form, on demand (R6): at most four lines.
func (r Report) Lines() []string {
	var lines []string
	if r.Found {
		name := r.Last.Title
		if r.Last.Step != "" && !strings.HasPrefix(name, r.Last.Step+" ") {
			name = r.Last.Step + " " + name
		}
		lines = append(lines, "last checkpoint: "+name+" ("+short(r.ID)+")",
			"done: "+none(r.Last.Handover.Done)+" / open: "+none(r.Last.Handover.Open)+" / next: "+none(r.Last.Handover.Next))
		commits := count(len(r.After), "commit")
		if len(r.After) > 0 {
			titles := r.After
			if len(titles) > 5 {
				titles = append(titles[:5:5], "...")
			}
			commits += " (" + strings.Join(titles, "; ") + ")"
		}
		lines = append(lines, "after it: "+commits+", "+r.changedText())
	} else {
		lines = append(lines, "no checkpoint yet")
		if len(r.Changed) > 0 {
			lines = append(lines, r.changedText())
		}
	}
	switch {
	case r.Warning != "":
		lines = append(lines, "remote "+r.Remote+" not checked: "+r.Warning)
	case r.Newer != nil:
		name := "a handover"
		if r.Newer.Step != "" {
			name = r.Newer.Step + " " + strings.TrimPrefix(r.Newer.Title, r.Newer.Step+" ")
		}
		lines = append(lines, "remote "+r.Remote+" has a newer checkpoint: "+name+" ("+short(r.NewerID)+"); pull the branch first")
	}
	return lines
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
