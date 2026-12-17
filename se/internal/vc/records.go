package vc

import (
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
)

// TrailerRecord names the record that a record's commit holds (R6).
const TrailerRecord = "SE-Record"

// The folders of the records (R2, R3) and the prefixes of their ids.
const (
	decisionsDir = "docs/decisions"
	changesDir   = "docs/changes"
	decisionPfx  = "D-"
	changePfx    = "CR-"
)

// Claims is what the records need of the hub's claims (DEC-U46): a resource is free at zero claims, and a claim
// dies with its claimer. Claim answers false when another claimer holds the resource.
type Claims interface {
	Claim(resource string) (bool, error)
	Release(resource string)
}

// Workspace is what each call gets: the project, its ports, the hub's claims and the owner the files are written as.
// The package keeps none of it between calls (R1, DEC-U46: no state in a module).
type Workspace struct {
	Project string // the project's name: it scopes the claims, record:<project>:<id>
	Files   sio.Files
	VCS     sio.VersionControl
	Claims  Claims // nil: no hub; the number is not claimed
	By      string // the owner of docs/decisions/ and docs/changes/: the caller
}

// Option is one option of a decision; WhyNot says why a rejected option was not chosen.
type Option struct{ Name, WhyNot string }

// Decision is one decision record (R2). Replaces names the decision it replaces, if any (R4).
type Decision struct {
	Title    string
	Options  []Option
	Choice   string
	Reason   string
	By       string // who decided: the person or an agent
	Replaces string
	Body     string // more text, after the front matter
}

// ChangeRequest is one change request (R3): a late idea. Chapter is the earliest chapter it touches, when known.
type ChangeRequest struct{ Title, Chapter, Body string }

// Recorded is what a call wrote: the record's id and path, and its commit. Commit is "" when the record waits for
// the next checkpoint; Note then says why (R7).
type Recorded struct{ ID, Path, Commit, Note string }

// The front matter of the files.
type optionFile struct {
	Name   string `yaml:"name"`
	WhyNot string `yaml:"why not,omitempty"`
}

type decisionFile struct {
	ID       string       `yaml:"id"`
	Template string       `yaml:"template"`
	Title    string       `yaml:"title"`
	Options  []optionFile `yaml:"options"`
	Choice   string       `yaml:"choice"`
	Reason   string       `yaml:"reason"`
	By       string       `yaml:"by,omitempty"`
	Replaces string       `yaml:"replaces,omitempty"`
}

type changeFile struct {
	ID       string `yaml:"id"`
	Template string `yaml:"template"`
	Title    string `yaml:"title"`
	Chapter  string `yaml:"chapter,omitempty"`
	State    string `yaml:"state"`
	Closed   string `yaml:"closed,omitempty"`
}

// Decide records the decision d as the next D-<n> and commits it at once, alone (R2, R6). A decision with no title,
// fewer than two options, no reason, or a choice that no option names is refused before anything is written (R8).
func Decide(w Workspace, d Decision) (Recorded, error) {
	d.Title, d.Choice, d.Reason = strings.TrimSpace(d.Title), strings.TrimSpace(d.Choice), strings.TrimSpace(d.Reason)
	const expect = "a decision has a title, at least two options, the choice among them and a reason"
	names := make([]string, len(d.Options))
	for i, o := range d.Options {
		names[i] = strings.TrimSpace(o.Name)
	}
	switch {
	case d.Title == "":
		return Recorded{}, refuse("the decision has no title", expect, "give it a title")
	case len(d.Options) < 2 || slices.Contains(names, ""):
		return Recorded{}, refuse("the decision names "+strconv.Itoa(len(d.Options))+" options", expect,
			"name each option you weighed, the chosen one included")
	case !slices.Contains(names, d.Choice):
		return Recorded{}, refuse("the choice "+strconv.Quote(d.Choice)+" is none of the options", expect,
			"choose one of "+strings.Join(names, ", "))
	case d.Reason == "":
		return Recorded{}, refuse("the decision has no reason", expect, "say why this option was chosen")
	}
	if d.Replaces != "" {
		if _, err := w.Files.Read(recordPath(d.Replaces)); err != nil || !strings.HasPrefix(d.Replaces, decisionPfx) {
			return Recorded{}, refuse("the decision replaces "+d.Replaces+", which is no decision of the project",
				"replaces names an earlier decision", "name an existing D-<n>, or leave replaces out")
		}
	}
	f := decisionFile{Template: "decision", Title: d.Title, Choice: d.Choice, Reason: d.Reason, By: d.By,
		Replaces: d.Replaces}
	for i, o := range d.Options {
		f.Options = append(f.Options, optionFile{Name: names[i], WhyNot: strings.TrimSpace(o.WhyNot)})
	}
	return record(w, decisionPfx, func(id string) (any, string, string) {
		f.ID = id
		return f, d.Body, "decision " + id + ": " + d.Title
	})
}

// Request records the late idea cr as the next CR-<n>, state open, and commits it at once, alone (R3, R6). The
// current work goes on: no other file changes.
func Request(w Workspace, cr ChangeRequest) (Recorded, error) {
	title := strings.TrimSpace(cr.Title)
	if title == "" {
		return Recorded{}, refuse("the change request has no title", "a change request names the idea in a title",
			"give it a title")
	}
	f := changeFile{Template: "change-request", Title: title, Chapter: strings.TrimSpace(cr.Chapter), State: "open"}
	return record(w, changePfx, func(id string) (any, string, string) {
		f.ID = id
		return f, cr.Body, "change request " + id + ": " + title
	})
}

// Close closes the change request id with the reason: state closed, the reason in closed. The file stays; SE never
// deletes a record (R4). A decision is never closed: a new decision replaces it.
func Close(w Workspace, id, reason string) (Recorded, error) {
	reason = strings.TrimSpace(reason)
	switch {
	case strings.HasPrefix(id, decisionPfx):
		return Recorded{}, refuse(id+" is a decision; a decision is not closed",
			"a decision stays as it was decided, so its reason stays readable",
			"record a new decision whose replaces names "+id)
	case !strings.HasPrefix(id, changePfx):
		return Recorded{}, refuse(id+" is no change request", "Close takes a CR-<n>", "name a change request")
	case reason == "":
		return Recorded{}, refuse("closing "+id+" gives no reason", "a closed change request keeps why it was dropped",
			"say why the idea is dropped")
	}
	p := recordPath(id)
	b, err := w.Files.Read(p)
	if err != nil {
		return Recorded{}, refuse("no change request "+id+" ("+firstLine(err)+")", "Close takes an existing CR-<n>",
			"name a change request of "+changesDir)
	}
	var f changeFile
	body, err := front(b, &f)
	if err != nil {
		return Recorded{}, refuse(p+" cannot be read: "+firstLine(err), "a change request is front matter, then text",
			"fix the front matter of "+p)
	}
	if f.State == "closed" {
		return Recorded{}, refuse(id+" is closed already", "Close takes an open change request", "nothing to do")
	}
	f.State, f.Closed = "closed", reason
	return commitRecord(w, id, f, body, "close "+id+": "+f.Title)
}

// ReadDecision gives the decision id back from its file.
func ReadDecision(w Workspace, id string) (Decision, error) {
	b, err := w.Files.Read(recordPath(id))
	if err != nil {
		return Decision{}, err
	}
	var f decisionFile
	body, err := front(b, &f)
	if err != nil {
		return Decision{}, err
	}
	d := Decision{Title: f.Title, Choice: f.Choice, Reason: f.Reason, By: f.By, Replaces: f.Replaces, Body: body}
	for _, o := range f.Options {
		d.Options = append(d.Options, Option(o))
	}
	return d, nil
}

// record takes the next free number of the prefix, claims it on the hub, writes and commits the record that build
// gives for the id, and releases the claim (R5).
func record(w Workspace, prefix string, build func(id string) (head any, body, message string)) (Recorded, error) {
	n, err := highest(w, prefix)
	if err != nil {
		return Recorded{}, err
	}
	var id string
	for tries := 0; id == ""; tries++ {
		n++
		cand := prefix + strconv.Itoa(n)
		if w.Claims == nil {
			id = cand
			break
		}
		res := "record:" + w.Project + ":" + cand
		ok, err := w.Claims.Claim(res)
		if err != nil {
			return Recorded{}, refuse("the number "+cand+" cannot be claimed on the hub: "+firstLine(err),
				"a record claims its number before it is written", "start the hub, then record again")
		}
		if ok {
			id = cand
			defer w.Claims.Release(res)
		} else if tries > 1000 {
			return Recorded{}, refuse("no free number after "+cand, "a record finds a free number",
				"release the hub's record claims, then record again")
		}
	}
	head, body, message := build(id)
	return commitRecord(w, id, head, body, message)
}

// highest gives the highest number of the prefix among the records in the working tree and at HEAD.
func highest(w Workspace, prefix string) (int, error) {
	dir := path.Dir(recordPath(prefix + "0"))
	names, err := w.Files.List(dir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return 0, refuse(dir+" cannot be listed: "+firstLine(err), "the records are files of "+dir, "check the folder")
	}
	if at, err := w.VCS.Files("HEAD"); err == nil { // a repository with no commit has none at HEAD
		for _, p := range at {
			if path.Dir(p) == dir {
				names = append(names, path.Base(p))
			}
		}
	}
	top := 0
	for _, name := range names {
		num, ok := strings.CutPrefix(strings.TrimSuffix(path.Base(name), ".md"), prefix)
		if k, err := strconv.Atoi(num); ok && err == nil && strings.HasSuffix(name, ".md") && k > top {
			top = k
		}
	}
	return top, nil
}

// commitRecord writes the record and commits its path alone, with the trailer SE-Record (R6). Off a work branch the
// file is written but not committed: it joins the next checkpoint (R7).
func commitRecord(w Workspace, id string, head any, body, message string) (Recorded, error) {
	p := recordPath(id)
	y, err := yaml.Marshal(head)
	if err != nil {
		return Recorded{}, err
	}
	text := "---\n" + string(y) + "---\n"
	if body = strings.TrimSpace(body); body != "" {
		text += "\n" + body + "\n"
	}
	if err := w.Files.Write(p, []byte(text), w.By); err != nil {
		return Recorded{}, refuse(p+" cannot be written: "+firstLine(err), "the caller owns "+path.Dir(p),
			"call with the owner of "+path.Dir(p))
	}
	r := Recorded{ID: id, Path: p}
	if off := onDefault(w.VCS); off != nil {
		r.Note = "written, not committed (" + off.Cause + "); it joins the next checkpoint"
		return r, nil
	}
	r.Commit, err = w.VCS.Commit(message, sio.Trailers{{Key: TrailerRecord, Value: id}}, []string{p})
	if err != nil {
		return r, refuse(id+" is written, but its commit failed: "+firstLine(err),
			"a record is committed at once, alone", "commit "+p+", or let the next checkpoint take it")
	}
	return r, nil
}

// recordPath gives the file of the record id.
func recordPath(id string) string {
	if strings.HasPrefix(id, changePfx) {
		return changesDir + "/" + id + ".md"
	}
	return decisionsDir + "/" + id + ".md"
}

// front reads the front matter of b into v and gives the text after it.
func front(b []byte, v any) (string, error) {
	s, ok := strings.CutPrefix(string(b), "---\n")
	if !ok {
		return "", errors.New("no front matter")
	}
	head, body, ok := strings.Cut(s, "\n---\n")
	if !ok {
		return "", errors.New("the front matter has no end")
	}
	return strings.TrimSpace(body), yaml.Unmarshal([]byte(head), v)
}
