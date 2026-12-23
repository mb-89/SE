package vc

import (
	"errors"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/keep"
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

// Workspace is what each call gets: the project's ports and the owner the files are written as. The package keeps
// none of it between calls (R1, DEC-U46: no state in a module); the process keeps the IDs it gave, in IDs (U4).
type Workspace struct {
	Files sio.Files
	VCS   sio.VersionControl
	Rand  io.Reader // the random source of new IDs; nil: crypto/rand
	IDs   *IDs      // the IDs the process gave (NewIDs); nil: each take is atomic alone
	By    string    // the owner of the files written: docs/decisions/, docs/changes/, se.yaml for a new prefix
	// Used says which of ids, of the prefix, the working tree uses or used, and how many IDs of the prefix there are:
	// the item index answers it (items/ids).
	Used func(prefix string, ids []string) (used []string, count int, err error)
	// Branches keeps what the takes read of the branches; nil: each take reads every branch.
	Branches *BranchIDs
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

// Decide records the decision d under a new ID D-<body> and commits it at once, alone (R2, R6). A decision with no title,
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
		return Recorded{}, refuse(errid.VcDecisionIncomplete, "the decision has no title", expect, "give it a title")
	case len(d.Options) < 2 || slices.Contains(names, ""):
		return Recorded{}, refuse(errid.VcDecisionIncomplete, "the decision names "+strconv.Itoa(len(d.Options))+" options", expect,
			"name each option you weighed, the chosen one included")
	case !slices.Contains(names, d.Choice):
		return Recorded{}, refuse(errid.VcDecisionIncomplete, "the choice "+strconv.Quote(d.Choice)+" is none of the options", expect,
			"choose one of "+strings.Join(names, ", "))
	case d.Reason == "":
		return Recorded{}, refuse(errid.VcDecisionIncomplete, "the decision has no reason", expect, "say why this option was chosen")
	}
	if d.Replaces != "" {
		if _, err := w.Files.Read(recordPath(d.Replaces)); err != nil || !strings.HasPrefix(d.Replaces, decisionPfx) {
			return Recorded{}, refuse(errid.VcDecisionUnknown, "the decision replaces "+d.Replaces+", which is no decision of the project",
				"replaces names an earlier decision", "name an existing decision D-<id>, or leave replaces out")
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

// Request records the late idea cr under a new ID CR-<body>, state open, and commits it at once, alone (R3, R6). The
// current work goes on: no other file changes.
func Request(w Workspace, cr ChangeRequest) (Recorded, error) {
	title := strings.TrimSpace(cr.Title)
	if title == "" {
		return Recorded{}, refuse(errid.VcChangeIncomplete, "the change request has no title", "a change request names the idea in a title",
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
		return Recorded{}, refuse(errid.VcChangeOther, id+" is a decision; a decision is not closed",
			"a decision stays as it was decided, so its reason stays readable",
			"record a new decision whose replaces names "+id)
	case !strings.HasPrefix(id, changePfx):
		return Recorded{}, refuse(errid.VcChangeOther, id+" is no change request", "Close takes a CR-<id>", "name a change request")
	case reason == "":
		return Recorded{}, refuse(errid.VcChangeIncomplete, "closing "+id+" gives no reason", "a closed change request keeps why it was dropped",
			"say why the idea is dropped")
	}
	p := recordPath(id)
	b, err := w.Files.Read(p)
	if err != nil {
		return Recorded{}, refuse(errid.StateChangeUnknown, "no change request "+id+" ("+firstLine(err)+")", "Close takes an existing CR-<id>",
			"name a change request of "+changesDir)
	}
	var f changeFile
	if _, err := front(b, &f); err != nil {
		return Recorded{}, refuse(errid.StateFormat, p+" cannot be read: "+firstLine(err), "a change request is front matter, then text",
			"fix the front matter of "+p)
	}
	if f.State == "closed" {
		return Recorded{}, refuse(errid.StateChangeClosed, id+" is closed already", "Close takes an open change request", "nothing to do")
	}
	now, err := closed(b, reason)
	if err == nil {
		err = keep.Replace(w.Files, p, w.By, b, now)
	}
	if err != nil {
		return Recorded{}, refuse(errid.StateWrite, p+" cannot be written: "+firstLine(err), "a close changes the state and the reason alone",
			"repair "+p+" as the cause says, or close "+id+" again")
	}
	return commitRecord(w, id, "close "+id+": "+f.Title)
}

// closed gives the change request b with the state closed and the reason; all else in it stays.
func closed(b []byte, reason string) ([]byte, error) {
	f, _ := keep.Cut(b) // front has read it
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(f.Head), &doc); err != nil {
		return nil, err
	}
	m := doc.Content[0]
	for _, kv := range [][2]string{{"state", "closed"}, {"closed", reason}} {
		v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[1]}
		at := len(m.Content)
		for i := 0; i+1 < len(m.Content); i += 2 {
			if m.Content[i].Value == kv[0] {
				at = i
			}
		}
		m.Content = append(append(m.Content[:at:at], &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[0]}, v), m.Content[min(at+2, len(m.Content)):]...)
	}
	h, err := keep.YAML([]byte(f.Head), &doc)
	var lost keep.Lost
	if errors.As(err, &lost) {
		return nil, lost.Below(1)
	}
	f.Head = string(h)
	return f.Bytes(), err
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

// record takes a new ID of the prefix from the ID service (VC2.5, DEC-U85), then writes and commits the record that
// build gives for the id.
func record(w Workspace, prefix string, build func(id string) (head any, body, message string)) (Recorded, error) {
	ids, err := Take(w, strings.TrimSuffix(prefix, "-"), 1, "")
	if err != nil {
		return Recorded{}, err
	}
	head, body, message := build(ids[0])
	p := recordPath(ids[0])
	y, err := yaml.Marshal(head)
	if err != nil {
		return Recorded{}, err
	}
	text := "---\n" + string(y) + "---\n"
	if body = strings.TrimSpace(body); body != "" {
		text += "\n" + body + "\n"
	}
	if err := keep.Replace(w.Files, p, w.By, nil, []byte(text)); err != nil {
		return Recorded{}, refuse(errid.StateWrite, p+" cannot be written: "+firstLine(err), "the caller owns "+path.Dir(p),
			"call with the owner of "+path.Dir(p))
	}
	return commitRecord(w, ids[0], message)
}

// commitRecord commits the record id alone, with the trailer SE-Record (R6). Off a work branch the file is written but not
// committed: it joins the next checkpoint (R7).
func commitRecord(w Workspace, id, message string) (Recorded, error) {
	p := recordPath(id)
	r := Recorded{ID: id, Path: p}
	if off := onDefault(w.VCS); off != nil {
		r.Note = "written, not committed (" + off.Cause + "); it joins the next checkpoint"
		return r, nil
	}
	var err error
	r.Commit, err = w.VCS.Commit(message, sio.Trailers{{Key: TrailerRecord, Value: id}}, []string{p})
	if err != nil {
		return r, refuse(errid.VcGit, id+" is written, but its commit failed: "+firstLine(err),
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
	f, ok := keep.Cut(b)
	if !ok && !strings.HasPrefix(string(b), "---") {
		return "", errors.New("no front matter")
	}
	if !ok {
		return "", errors.New("the front matter has no end")
	}
	return strings.TrimSpace(keep.LF(f.Body)), yaml.Unmarshal([]byte(f.Head), v)
}
