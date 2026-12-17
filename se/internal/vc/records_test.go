package vc

import (
	"errors"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
)

// claims is a fake of the hub's claims: held names the claims of other claimers; mine the claims this caller holds.
type claims struct {
	held     map[string]bool
	mine     []string
	released []string
}

func (c *claims) Claim(resource string) (bool, error) {
	if c.held[resource] || slices.Contains(c.mine, resource) {
		return false, nil
	}
	c.mine = append(c.mine, resource)
	return true, nil
}

func (c *claims) Release(resource string) {
	c.mine = slices.DeleteFunc(c.mine, func(r string) bool { return r == resource })
	c.released = append(c.released, resource)
}

// by is the owner of the records' folders: the caller, process (R1).
const by = "Process"

// workspace is a fake project on the work branch wp-3, with the claims of the hub.
func workspace(t *testing.T) (Workspace, *vcs.Fake, *files.Fake, *claims) {
	t.Helper()
	o := files.Owners(resolve.BuiltinTable().Owners)
	o["docs/decisions/"], o["docs/changes/"] = by, by
	tree := files.NewFake(files.Rules{Owners: o})
	f := vcs.NewFake(tree)
	f.Init("main")
	if _, err := f.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	if err := f.CheckoutNew("wp-3"); err != nil {
		t.Fatal(err)
	}
	c := &claims{held: map[string]bool{}}
	return Workspace{Project: "photos", Files: tree, VCS: f, Claims: c, By: by}, f, tree, c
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
	w, f, tree, _ := workspace(t)
	r, err := Decide(w, photos())
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if r.ID != "D-1" || r.Path != "docs/decisions/D-1.md" || r.Commit == "" {
		t.Fatalf("recorded %+v; want D-1 in docs/decisions/D-1.md, committed", r)
	}
	got := readFile(t, tree, r.Path)
	for _, want := range []string{"id: D-1", "template: decision", "title: Store photos", "name: SQLite",
		"name: plain files", "why not: no query", "choice: SQLite", "reason: one file to back up", "by: person"} {
		if !strings.Contains(got, want) {
			t.Errorf("the record lacks %q:\n%s", want, got)
		}
	}
	back, err := ReadDecision(w, "D-1")
	if err != nil || back.Choice != "SQLite" || back.Reason != "one file to back up" || len(back.Options) != 2 ||
		back.Options[1].WhyNot != "no query" {
		t.Errorf("read back %+v, %v; want the same decision", back, err)
	}
	l, _ := f.Log("HEAD")
	if l[0].ID != r.Commit || strings.Join(l[0].Files, " ") != r.Path {
		t.Errorf("the last commit holds %v; want %s only", l[0].Files, r.Path)
	}
	if l[0].Trailers.Get(TrailerRecord) != "D-1" || !strings.HasPrefix(l[0].Message, "decision D-1: Store photos") {
		t.Errorf("the commit reads %q, trailers %v; want decision D-1 and SE-Record: D-1", l[0].Message, l[0].Trailers)
	}
}

// V-2 (card): a dropped idea's change request is closed with its reason, not deleted.
func TestDroppedRequestClosedNotDeleted(t *testing.T) {
	w, f, tree, _ := workspace(t)
	r, err := Request(w, ChangeRequest{Title: "count lines too", Chapter: "3"})
	if err != nil || r.ID != "CR-1" || r.Path != "docs/changes/CR-1.md" {
		t.Fatalf("Request: %+v, %v; want CR-1", r, err)
	}
	if got := readFile(t, tree, r.Path); !strings.Contains(got, "state: open") || !strings.Contains(got, "chapter: \"3\"") &&
		!strings.Contains(got, "chapter: 3") || !strings.Contains(got, "template: change-request") {
		t.Errorf("the open request reads:\n%s", got)
	}
	c, err := Close(w, "CR-1", "the person dropped it")
	if err != nil || c.Commit == "" {
		t.Fatalf("Close: %+v, %v", c, err)
	}
	got := readFile(t, tree, r.Path)
	if !strings.Contains(got, "state: closed") || !strings.Contains(got, "closed: the person dropped it") ||
		!strings.Contains(got, "title: count lines too") {
		t.Errorf("the closed request reads:\n%s", got)
	}
	l, _ := f.Log("HEAD")
	if !strings.HasPrefix(l[0].Message, "close CR-1: count lines too") || l[0].Trailers.Get(TrailerRecord) != "CR-1" {
		t.Errorf("the close commit reads %q", l[0].Message)
	}
	if _, err := Close(w, "CR-1", "again"); err == nil {
		t.Error("a closed request closed again; want a refusal")
	}
}

// V-3: other changes in the tree stay out of the record's commit, and stay changed.
func TestOtherChangesUntouched(t *testing.T) {
	w, f, tree, _ := workspace(t)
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

// V-4: the next number follows the highest in the tree and at HEAD.
func TestNextNumber(t *testing.T) {
	w, f, tree, _ := workspace(t)
	seed(t, tree, "docs/decisions/D-1.md", "---\nid: D-1\n---\n")
	if _, err := f.Commit("D-1", nil, []string{"docs/decisions/D-1.md"}); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/decisions/D-3.md", "---\nid: D-3\n---\n")
	seed(t, tree, "docs/decisions/notes.md", "not a record")
	r, err := Decide(w, photos())
	if err != nil || r.ID != "D-4" {
		t.Fatalf("Decide: %+v, %v; want D-4", r, err)
	}
	cr, err := Request(w, ChangeRequest{Title: "x"})
	if err != nil || cr.ID != "CR-1" {
		t.Errorf("Request: %+v, %v; want CR-1: decisions and change requests count apart", cr, err)
	}
}

// V-5 (R7): on the default branch the record is written, not committed; it joins the next checkpoint.
func TestOnDefaultBranchWrittenNotCommitted(t *testing.T) {
	w, f, tree, _ := workspace(t)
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
	w, f, tree, _ := workspace(t)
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
	if _, err := Close(w, "CR-1", ""); err == nil {
		t.Error("a close with no reason: done; want a refusal")
	} else {
		isRefusal(t, err)
	}
	if _, err := Close(w, "CR-9", "gone"); err == nil {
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
	w, _, tree, _ := workspace(t)
	if _, err := Decide(w, photos()); err != nil {
		t.Fatal(err)
	}
	_, err := Close(w, "D-1", "wrong")
	isRefusal(t, err)
	if !strings.Contains(err.Error(), "replaces") {
		t.Errorf("the refusal %q does not name replaces", err)
	}
	if got := readFile(t, tree, "docs/decisions/D-1.md"); strings.Contains(got, "closed") {
		t.Errorf("the decision changed:\n%s", got)
	}
}

// V-7 (R4): a new decision names the one it replaces; the old one stays as it was.
func TestReplacesNamesTheOld(t *testing.T) {
	w, _, tree, _ := workspace(t)
	if _, err := Decide(w, photos()); err != nil {
		t.Fatal(err)
	}
	old := readFile(t, tree, "docs/decisions/D-1.md")
	d := photos()
	d.Choice, d.Reason, d.Replaces = "plain files", "the person wants to read them", "D-1"
	d.Options[1].WhyNot, d.Options[0].WhyNot = "", "binary"
	r, err := Decide(w, d)
	if err != nil || r.ID != "D-2" {
		t.Fatalf("Decide: %+v, %v", r, err)
	}
	if got := readFile(t, tree, r.Path); !strings.Contains(got, "replaces: D-1") {
		t.Errorf("D-2 does not name D-1:\n%s", got)
	}
	if readFile(t, tree, "docs/decisions/D-1.md") != old {
		t.Error("D-1 changed")
	}
	d.Replaces = "D-7"
	if _, err := Decide(w, d); err == nil {
		t.Error("replaces a decision that does not exist: recorded; want a refusal")
	}
}

// V-8 (R5, DEC-U46 claims): a number another claimer holds is skipped; the claim is released after the commit.
func TestClaimedNumberSkipped(t *testing.T) {
	w, _, tree, c := workspace(t)
	seed(t, tree, "docs/decisions/D-3.md", "---\nid: D-3\n---\n")
	c.held["record:photos:D-4"] = true
	r, err := Decide(w, photos())
	if err != nil || r.ID != "D-5" {
		t.Fatalf("Decide: %+v, %v; want D-5", r, err)
	}
	if len(c.mine) != 0 || !slices.Contains(c.released, "record:photos:D-5") {
		t.Errorf("claims held %v, released %v; want record:photos:D-5 released", c.mine, c.released)
	}
}

var _ sio.VersionControl = (*vcs.Fake)(nil)
