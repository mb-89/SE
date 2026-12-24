package vc

import (
	"errors"
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/vc/trail"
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
	var last *Checkpoint
	_, err := g.Tip("HEAD") // with no commit yet, git log answers no plain "not found"
	if err == nil {
		last, r.ID, err = newest(g, "HEAD")
	}
	if last != nil {
		r.Found, r.Last = true, *last
		var after []sio.Commit
		after, err = g.Log(r.ID + "..HEAD")
		for _, c := range after {
			title, _, _ := strings.Cut(c.Message, "\n")
			r.After = append(r.After, strings.TrimSpace(title))
		}
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return Report{}, fmt.Errorf("resume: the last checkpoint cannot be read: %w", err)
	}
	if r.Changed, err = differs(g, "HEAD"); err != nil {
		return Report{}, fmt.Errorf("resume: the changed files cannot be read: %w", err)
	}
	r.remote(g, fetch)
	return r, nil
}

// newest gives the newest checkpoint of ref and the ID of its commit; nil for none.
func newest(g sio.VersionControl, ref string) (*Checkpoint, string, error) {
	cs, err := sio.WithTrailer(g, ref, trail.TrailerVersion, 0)
	for _, c := range cs {
		if cp, ok := Read(c); ok {
			return &cp, c.ID, nil
		}
	}
	return nil, "", err
}

// remote fetches the branch checked out from the project's remote, when fetch is set, and looks for a checkpoint
// on the remote's branch that HEAD lacks (R4).
func (r *Report) remote(g sio.VersionControl, fetch bool) {
	_, remote, none := g.DefaultBranch()
	if none != nil || remote == "" {
		return
	}
	r.Remote = remote
	branch, none := g.Branch()
	if none != nil {
		return // no branch checked out: nothing to compare
	}
	var err error
	if fetch {
		err = g.Fetch(remote, branch)
	}
	if err == nil {
		r.Newer, r.NewerID, err = newest(g, "HEAD.."+remote+"/"+branch)
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) { // else the branch is not on the remote yet
		r.Warning = firstLine(err)
	}
}

// Short gives the status bar words (R7): "3.2 done, next 3.3", then the markers "after it: …", "remote has …, pull
// first" or "remote not checked", joined with "; ".
func (r Report) Short() string {
	open, next := word(r.Last.Handover.Open), "nothing next"
	if n := word(r.Last.Handover.Next); n != "" {
		next = "next " + n
	}
	var parts, after []string
	if n := len(r.After); n > 0 {
		after = append(after, count(n, "commit"))
	}
	if n := len(r.Changed); n > 0 {
		after = append(after, count(n, "file"))
	}
	switch {
	case !r.Found:
		parts = append(parts, "no checkpoint yet")
	case r.Last.Step != "":
		parts = append(parts, r.Last.Step+" done, "+next)
	case open != "":
		parts = append(parts, open+" open, "+next)
	default:
		parts = append(parts, "handover, "+next)
	}
	switch {
	case len(after) == 0:
	case !r.Found:
		parts = append(parts, after[0]+" changed")
	default:
		parts = append(parts, "after it: "+strings.Join(after, ", "))
	}
	switch {
	case r.Warning != "":
		parts = append(parts, "remote not checked")
	case r.Newer != nil && r.Newer.Step != "":
		parts = append(parts, "remote has "+r.Newer.Step+", pull first")
	case r.Newer != nil:
		parts = append(parts, "remote has a newer handover, pull first")
	}
	return strings.Join(parts, "; ")
}

// Lines gives the longer form, on demand (R6): at most four lines.
func (r Report) Lines() []string {
	lines := []string{"no checkpoint yet"}
	changed := count(len(r.Changed), "changed file")
	if len(r.Changed) > 0 {
		changed += ": " + strings.Join(r.Changed, ", ")
	}
	if r.Found {
		h, commits := r.Last.Handover, count(len(r.After), "commit")
		if n := len(r.After); n > 5 {
			commits += " (" + strings.Join(r.After[:5], "; ") + "; ...)"
		} else if n > 0 {
			commits += " (" + strings.Join(r.After, "; ") + ")"
		}
		lines = []string{"last checkpoint: " + r.Last.name(r.Last.Title) + fmt.Sprintf(" (%.7s)", r.ID),
			"done: " + none(h.Done) + " / open: " + none(h.Open) + " / next: " + none(h.Next),
			"after it: " + commits + ", " + changed}
	} else if len(r.Changed) > 0 {
		lines = append(lines, changed)
	}
	switch {
	case r.Warning != "":
		lines = append(lines, "remote "+r.Remote+" not checked: "+r.Warning)
	case r.Newer != nil:
		lines = append(lines, "remote "+r.Remote+" has a newer checkpoint: "+r.Newer.name("a handover")+fmt.Sprintf(" (%.7s); pull the branch first", r.NewerID))
	}
	return lines
}

// name gives the step and the title of a checkpoint, the step once; bare for a checkpoint of no step.
func (c Checkpoint) name(bare string) string {
	if c.Step == "" {
		return bare
	}
	return c.Step + " " + strings.TrimPrefix(c.Title, c.Step+" ")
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
