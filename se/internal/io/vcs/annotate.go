package vcs

import (
	"fmt"
	"strconv"
	"strings"
)

// noteTries is how often Annotate starts again after another machine wrote a note between its fetch and its push.
const noteTries = 3

// noteRef is the ref of the notes name. It is no branch and no tag: a clone and a pull do not bring it.
func noteRef(name string) string { return "refs/notes/" + name }

// fetchNotes brings the notes name of the remote in place of those here; none there leaves those here.
func (r *Real) fetchNotes(remote, name string) error {
	_, err := r.git("", "fetch", "-q", "--no-tags", remote, "+"+noteRef(name)+":"+noteRef(name))
	if err != nil && strings.Contains(err.Error(), "couldn't find remote ref") {
		return nil
	}
	return err
}

// Annotations: see sio.VersionControl. Git reads the notes with the commits, in one start.
func (r *Real) Annotations(remote, name, ref string, n int) ([]string, error) {
	if err := r.fetchNotes(remote, name); err != nil {
		return nil, err
	}
	out, err := r.git("", "log", "-n", strconv.Itoa(n), "--no-standard-notes", "--notes="+noteRef(name), "--format=%x00%N", ref, "--")
	if err != nil {
		return nil, err
	}
	var notes []string
	for _, t := range strings.Split(out, "\x00") {
		if t = strings.TrimSpace(t); t != "" {
			notes = append(notes, t)
		}
	}
	return notes, nil
}

// Annotate: see sio.VersionControl. A push that comes second starts again from the notes of the first one.
func (r *Real) Annotate(remote, name, id, text string) (err error) {
	for range noteTries {
		if err = r.fetchNotes(remote, name); err != nil {
			return err
		}
		if err = r.run(text+"\n", "notes", "--ref="+noteRef(name), "append", "-F", "-", id); err != nil {
			return err
		}
		out, e := r.git("", "push", "--porcelain", remote, noteRef(name)+":"+noteRef(name))
		if err = e; err == nil || !stale(out, noteRef(name)) {
			return err
		}
	}
	return err
}

// Annotations: see sio.VersionControl.
func (f *Fake) Annotations(remote, name, ref string, n int) ([]string, error) {
	log, err := f.Newest(ref, n)
	if err != nil {
		return nil, err
	}
	defer f.lock()()
	b, _, err := f.far(remote)
	if err != nil {
		return nil, err
	}
	var notes []string
	for _, c := range log {
		if t := strings.TrimSpace(b.Notes[name+" "+c.ID]); t != "" {
			notes = append(notes, t)
		}
	}
	return notes, nil
}

// Annotate: see sio.VersionControl.
func (f *Fake) Annotate(remote, name, id, text string) error {
	defer f.lock()()
	id, err := f.resolve(id)
	if err != nil {
		return err
	}
	b, url, err := f.far(remote)
	switch {
	case err != nil:
		return err
	case b.refused:
		return fmt.Errorf("remote: %s\nerror: failed to push some refs to '%s'", b.reason, url)
	case b.Notes == nil:
		b.Notes = map[string]string{}
	}
	b.Notes[name+" "+id] += text + "\n\n"
	return nil
}
