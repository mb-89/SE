package vc

import (
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
)

// TrailerRecord names the record that a record's commit holds (R6).
const TrailerRecord = "SE-Record"

// The folder of the decisions (R2) and the prefix of their IDs.
const (
	decisionsDir = "docs/decisions"
	decisionPfx  = "D"
)

// Workspace is what each call gets: the project's ports and the owner the files are written as. The package keeps
// none of it between calls (R1, DEC-U46: no state in a module); the process keeps the IDs it gave, in IDs (U4).
type Workspace struct {
	Files sio.Files
	VCS   sio.VersionControl
	Rand  io.Reader // the random source of new IDs; nil: crypto/rand
	IDs   *IDs      // the IDs the process gave (NewIDs); nil: each take is atomic alone
	By    string    // the owner of the files written: docs/decisions/, se.yaml for a new prefix
	// Used says which of ids, of the prefix, the working tree uses or used, and how many IDs of the prefix there are:
	// the item index answers it (items/ids).
	Used func(prefix string, ids []string) (used []string, count int, err error)
	// Branches keeps what the takes read of the branches; nil: each take reads every branch.
	Branches *BranchIDs
}

// Option is one option of a decision; WhyNot says why a rejected option was not chosen.
type Option struct {
	Name   string `yaml:"name"`
	WhyNot string `yaml:"why not,omitempty"`
}

// Decision is one decision record (R2). Replaces names the decision it replaces, if any (R4).
type Decision struct {
	Title    string   `yaml:"title"`
	Options  []Option `yaml:"options"`
	Choice   string   `yaml:"choice"`
	Reason   string   `yaml:"reason"`
	By       string   `yaml:"by,omitempty"` // who decided: the person or an agent
	Replaces string   `yaml:"replaces,omitempty"`
	Body     string   `yaml:"-"` // more text, after the front matter
}

// Recorded is what a call wrote: the record's id and path, and its commit. Commit is "" when the record waits for
// the next checkpoint; Note then says why (R7).
type Recorded struct{ ID, Path, Commit, Note string }

// decisionFile is the front matter of the file of a decision.
type decisionFile struct {
	ID       string `yaml:"id"`
	Template string `yaml:"template"`
	Decision `yaml:",inline"`
}

// Decide records the decision d under a new ID D-<body> of the ID service (VC2.5, DEC-U85) and commits it at once, alone,
// with the trailer SE-Record (R2, R6). A decision with no title, fewer than two options, no reason, or a choice that no
// option names is refused before anything is written (R8). Off a work branch the file is written but not committed: it joins
// the next checkpoint (R7).
func Decide(w Workspace, d Decision) (Recorded, error) {
	d.Title, d.Choice, d.Reason = strings.TrimSpace(d.Title), strings.TrimSpace(d.Choice), strings.TrimSpace(d.Reason)
	d.Options = slices.Clone(d.Options)
	var names []string
	for i, o := range d.Options {
		d.Options[i] = Option{strings.TrimSpace(o.Name), strings.TrimSpace(o.WhyNot)}
		names = append(names, d.Options[i].Name)
	}
	lacks := func(cause, remedy string) (Recorded, error) {
		return Recorded{}, msg.Refuse(errid.VcDecisionIncomplete, cause, "a decision has a title, at least two options, the choice among them and a reason", remedy)
	}
	switch {
	case d.Title == "":
		return lacks("the decision has no title", "give it a title")
	case len(names) < 2 || slices.Contains(names, ""):
		return lacks("the decision names "+strconv.Itoa(len(names))+" options", "name each option you weighed, the chosen one included")
	case !slices.Contains(names, d.Choice):
		return lacks("the choice "+strconv.Quote(d.Choice)+" is none of the options", "choose one of "+strings.Join(names, ", "))
	case d.Reason == "":
		return lacks("the decision has no reason", "say why this option was chosen")
	}
	if d.Replaces != "" {
		if _, err := w.Files.Read(recordPath(d.Replaces)); err != nil || !strings.HasPrefix(d.Replaces, decisionPfx+"-") {
			return Recorded{}, msg.Refuse(errid.VcDecisionUnknown, "the decision replaces "+d.Replaces+", which is no decision of the project",
				"replaces names an earlier decision", "name an existing decision D-<id>, or leave replaces out")
		}
	}
	ids, err := Take(w, decisionPfx, 1, "")
	if err != nil {
		return Recorded{}, err
	}
	r := Recorded{ID: ids[0], Path: recordPath(ids[0])}
	head, err := yaml.Marshal(decisionFile{r.ID, "decision", d})
	if err != nil {
		return Recorded{}, err
	}
	text := "---\n" + string(head) + "---\n"
	if body := strings.TrimSpace(d.Body); body != "" {
		text += "\n" + body + "\n"
	}
	if err := keep.Replace(w.Files, r.Path, w.By, nil, []byte(text)); err != nil {
		return Recorded{}, msg.Refuse(errid.StateWrite, r.Path+" cannot be written: "+firstLine(err), "the caller owns "+decisionsDir,
			"call with the owner of "+decisionsDir)
	}
	if off := onDefault(w.VCS); off != nil {
		r.Note = "written, not committed (" + off.Cause + "); it joins the next checkpoint"
		return r, nil
	}
	r.Commit, err = w.VCS.Commit("decision "+r.ID+": "+d.Title, sio.Trailers{{Key: TrailerRecord, Value: r.ID}}, []string{r.Path})
	if err != nil {
		return r, msg.Refuse(errid.VcGit, r.ID+" is written, but its commit failed: "+firstLine(err),
			"a record is committed at once, alone", "commit "+r.Path+", or let the next checkpoint take it")
	}
	return r, nil
}

// ReadDecision gives the decision id back from its file.
func ReadDecision(w Workspace, id string) (Decision, error) {
	b, err := w.Files.Read(recordPath(id))
	if err != nil {
		return Decision{}, err
	}
	f, ok := keep.Cut(b)
	if !ok {
		return Decision{}, errors.New("no whole front matter")
	}
	var d decisionFile
	err = yaml.Unmarshal([]byte(f.Head), &d)
	d.Body = strings.TrimSpace(keep.LF(f.Body))
	return d.Decision, err
}

// recordPath gives the file of the record id.
func recordPath(id string) string { return decisionsDir + "/" + id + ".md" }
