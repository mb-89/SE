package vc

import (
	"errors"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
)

// seq is a random source that draws the bodies 00001, 00002 and so on: the records of a test get known IDs.
type seq struct{ n, at int }

func (q *seq) Read(b []byte) (int, error) {
	for i := range b {
		if q.at == 0 {
			q.n++
		}
		b[i] = byte(q.n >> (5 * (4 - q.at)) & 31)
		q.at = (q.at + 1) % 5
	}
	return len(b), nil
}

// by is the owner of the records' folders: the caller, process (R1).
const by = "Process"

// workspace is a fake project on the work branch wp-3, with no hub: its records get D-00001, D-00002 and so on.
func workspace(t *testing.T) (Workspace, *vcs.Fake, *files.Fake) {
	t.Helper()
	w, f, tree := idSpace(t)
	w.Rand = &seq{}
	return w, f, tree
}

func photos() Decision {
	return Decision{Title: "Store photos", Options: []Option{{Name: "SQLite"}, {Name: "plain files", WhyNot: "no query"}},
		Choice: "SQLite", Reason: "one file to back up", By: "person"}
}

func readFile(t *testing.T, tree *files.Fake, p string) string {
	t.Helper()
	b, err := tree.Read(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(b)
}

func isRefusal(t *testing.T, err error) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Fatalf("got %v; want a refusal with cause, expectation and remedy (Q5)", err)
	}
}

// V-1 (card): a decision keeps its options, its choice and its reason, and one commit holds only that file.
func TestDecisionKeepsOptionsAndReason(t *testing.T) {
	w, f, tree := workspace(t)
	r, err := Decide(w, photos())
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if r.ID != "D-00001" || r.Path != "docs/decisions/D-00001.md" || r.Commit == "" {
		t.Fatalf("recorded %+v; want D-00001 in docs/decisions/D-00001.md, committed", r)
	}
	got := readFile(t, tree, r.Path)
	for _, want := range []string{"id: D-00001", "template: decision", "title: Store photos", "name: SQLite",
		"name: plain files", "why not: no query", "choice: SQLite", "reason: one file to back up", "by: person"} {
		if !strings.Contains(got, want) {
			t.Errorf("the record lacks %q:\n%s", want, got)
		}
	}
	back, err := ReadDecision(w, "D-00001")
	if err != nil || back.Choice != "SQLite" || back.Reason != "one file to back up" || len(back.Options) != 2 ||
		back.Options[1].WhyNot != "no query" {
		t.Errorf("read back %+v, %v; want the same decision", back, err)
	}
	l, _ := f.Log("HEAD")
	if l[0].ID != r.Commit || strings.Join(l[0].Files, " ") != r.Path {
		t.Errorf("the last commit holds %v; want %s only", l[0].Files, r.Path)
	}
	if l[0].Trailers.Get(TrailerRecord) != "D-00001" || !strings.HasPrefix(l[0].Message, "decision D-00001: Store photos") {
		t.Errorf("the commit reads %q, trailers %v; want decision D-00001 and SE-Record: D-00001", l[0].Message, l[0].Trailers)
	}
}

// V-2 (card): a dropped idea's change request is closed with its reason, not deleted.
func TestDroppedRequestClosedNotDeleted(t *testing.T) {
	w, f, tree := workspace(t)
	r, err := Request(w, ChangeRequest{Title: "count lines too", Chapter: "3"})
	if err != nil || r.ID != "CR-00001" || r.Path != "docs/changes/CR-00001.md" {
		t.Fatalf("Request: %+v, %v; want CR-00001", r, err)
	}
	if got := readFile(t, tree, r.Path); !strings.Contains(got, "state: open") || !strings.Contains(got, "chapter: \"3\"") &&
		!strings.Contains(got, "chapter: 3") || !strings.Contains(got, "template: change-request") {
		t.Errorf("the open request reads:\n%s", got)
	}
	c, err := Close(w, "CR-00001", "the person dropped it")
	if err != nil || c.Commit == "" {
		t.Fatalf("Close: %+v, %v", c, err)
	}
	got := readFile(t, tree, r.Path)
	if !strings.Contains(got, "state: closed") || !strings.Contains(got, "closed: the person dropped it") ||
		!strings.Contains(got, "title: count lines too") {
		t.Errorf("the closed request reads:\n%s", got)
	}
	l, _ := f.Log("HEAD")
	if !strings.HasPrefix(l[0].Message, "close CR-00001: count lines too") || l[0].Trailers.Get(TrailerRecord) != "CR-00001" {
		t.Errorf("the close commit reads %q", l[0].Message)
	}
	if _, err := Close(w, "CR-00001", "again"); err == nil {
		t.Error("a closed request closed again; want a refusal")
	}
}

// V-3: other changes in the tree stay out of the record's commit, and stay changed.
func TestOtherChangesUntouched(t *testing.T) {
	w, f, tree := workspace(t)
	seed(t, tree, "docs/notes.md", "half a note")
	seed(t, tree, "scratch.txt", "x")
	r, err := Request(w, ChangeRequest{Title: "count lines too"})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	l, _ := f.Log("HEAD")
	if strings.Join(l[0].Files, " ") != r.Path {
		t.Errorf("committed %v; want %s only", l[0].Files, r.Path)
	}
	if got := changed(t, f); strings.Join(got, " ") != "docs/notes.md scratch.txt" {
		t.Errorf("left in the tree: %v; want docs/notes.md and scratch.txt", got)
	}
}

// V-5 (R7): on the default branch the record is written, not committed; it joins the next checkpoint.
func TestOnDefaultBranchWrittenNotCommitted(t *testing.T) {
	w, f, tree := workspace(t)
	if err := f.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	before, _ := f.Log("HEAD")
	r, err := Decide(w, photos())
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if r.Commit != "" || !strings.Contains(r.Note, "checkpoint") {
		t.Errorf("recorded %+v; want no commit and a note on the next checkpoint", r)
	}
	if after, _ := f.Log("HEAD"); len(after) != len(before) {
		t.Error("a commit on the default branch")
	}
	readFile(t, tree, r.Path)
}

// V-6 (R8): bad records are refused with Q5 before anything is written.
func TestBadRecordsRefused(t *testing.T) {
	w, f, tree := workspace(t)
	one := photos()
	one.Options = one.Options[:1]
	noReason := photos()
	noReason.Reason = " "
	noTitle := photos()
	noTitle.Title = ""
	strange := photos()
	strange.Choice = "a cloud"
	for name, d := range map[string]Decision{"one option": one, "no reason": noReason, "no title": noTitle,
		"a choice no option names": strange} {
		if _, err := Decide(w, d); err == nil {
			t.Errorf("%s: recorded; want a refusal", name)
		} else {
			isRefusal(t, err)
		}
	}
	if _, err := Request(w, ChangeRequest{Title: "  "}); err == nil {
		t.Error("a change request with no title: recorded; want a refusal")
	}
	if _, err := Request(w, ChangeRequest{Title: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Close(w, "CR-00001", ""); err == nil {
		t.Error("a close with no reason: done; want a refusal")
	} else {
		isRefusal(t, err)
	}
	if _, err := Close(w, "CR-00009", "gone"); err == nil {
		t.Error("a close of a request that does not exist: done; want a refusal")
	}
	if ls, _ := tree.List("docs/decisions"); len(ls) != 0 {
		t.Errorf("refused decisions wrote %v", ls)
	}
	if got := changed(t, f); len(got) != 0 {
		t.Errorf("refusals left changes %v", got)
	}
}

// V-6 (R4): a decision is never closed; a new one replaces it.
func TestDecisionCannotBeClosed(t *testing.T) {
	w, _, tree := workspace(t)
	if _, err := Decide(w, photos()); err != nil {
		t.Fatal(err)
	}
	_, err := Close(w, "D-00001", "wrong")
	isRefusal(t, err)
	if !strings.Contains(err.Error(), "replaces") {
		t.Errorf("the refusal %q does not name replaces", err)
	}
	if got := readFile(t, tree, "docs/decisions/D-00001.md"); strings.Contains(got, "closed") {
		t.Errorf("the decision changed:\n%s", got)
	}
}

// V-7 (R4): a new decision names the one it replaces; the old one stays as it was.
func TestReplacesNamesTheOld(t *testing.T) {
	w, _, tree := workspace(t)
	if _, err := Decide(w, photos()); err != nil {
		t.Fatal(err)
	}
	old := readFile(t, tree, "docs/decisions/D-00001.md")
	d := photos()
	d.Choice, d.Reason, d.Replaces = "plain files", "the person wants to read them", "D-00001"
	d.Options[1].WhyNot, d.Options[0].WhyNot = "", "binary"
	r, err := Decide(w, d)
	if err != nil || r.ID != "D-00002" {
		t.Fatalf("Decide: %+v, %v", r, err)
	}
	if got := readFile(t, tree, r.Path); !strings.Contains(got, "replaces: D-00001") {
		t.Errorf("D-00002 does not name D-00001:\n%s", got)
	}
	if readFile(t, tree, "docs/decisions/D-00001.md") != old {
		t.Error("D-00001 changed")
	}
	d.Replaces = "D-00007"
	if _, err := Decide(w, d); err == nil {
		t.Error("replaces a decision that does not exist: recorded; want a refusal")
	}
}

var _ sio.VersionControl = (*vcs.Fake)(nil)
