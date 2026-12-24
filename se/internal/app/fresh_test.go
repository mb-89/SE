package app

import (
	"errors"
	"strings"
	"testing"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/testkit/fivesteps"
)

// stuck is a disk with one file that nobody can write.
type stuck struct {
	sio.Files
	at string
}

func (s stuck) Write(p string, b []byte, by string) error {
	if p == s.at {
		return errors.New("stuck")
	}
	return s.Files.Write(p, b, by)
}

const itemF12 = "---\nid: F12\nkind: requirement\n---\n\nIt dims.\n"

func inBacklog(item string) string {
	return strings.Replace(item, "---\n\n", "state: backlogged\nreason: not for the first customer\n---\n\n", 1)
}

// briefOf gives the brief of gate-3, without the notes of the method.
func briefOf(t *testing.T, out string) string {
	t.Helper()
	_, b, ok := strings.Cut(out, "give it only this:\n")
	if !ok {
		t.Fatalf("no brief:\n%s", out)
	}
	return b
}

// F53.b: the brief of a gate names what is in the backlog as left out, and a cut copy of each page that holds some of it. With
// nothing in the backlog it says nothing of it.
// serves: F53.b, F61.b
func TestTheBriefLeavesTheBacklogOut(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, threeGates)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	const page = "# Requirements\n\n- F1: It counts the photos.\n- F2: It dims by a wheel (serves F12).\n"
	write("ch3/notes/n.md", "How we work on it.\n")
	write("ch3/notes/lamp.py", "# serves: F12\n")
	write("ch3/notes/test_lamp.py", "# serves: F12\ndef test_lamp():\n    assert lamp()\n\n\n# serves: F1\ndef test_count():\n    assert count()\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/reqs/r.md", page)
	write("ch3/reqs/F12.md", itemF12)
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "3.5", "committed")
	_, plain, _ := run(x, "", "gate-3")
	disk := x.Files.(*files.Fake)
	copies := func() (ps []string) {
		for p := range disk.Snapshot() {
			if strings.HasPrefix(p, ".se/review/") {
				ps = append(ps, p)
			}
		}
		return ps
	}
	if strings.Contains(briefOf(t, plain), "backlog") || len(copies()) > 0 {
		t.Errorf("nothing is in the backlog: %v\n%s", copies(), plain)
	}

	write("ch3/reqs/F12.md", inBacklog(itemF12))
	write(".se/review/gate-3/ch3/old.md", "a copy of an earlier brief")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "committed")
	_, out, errs := run(x, "", "gate-3")
	first, method, _ := strings.Cut(briefOf(t, plain), "\n")
	want := first + "\nThese are in the backlog. Do not read them: ch3/notes/lamp.py, ch3/notes/test_lamp.py::test_lamp, ch3/reqs/F12.md." +
		"\nA part of these pages is in the backlog. Read the copy without it, and name the page in the report: .se/review/gate-3/ch3/reqs/r.md for ch3/reqs/r.md.\n" + method
	if got := briefOf(t, out); got != want {
		t.Errorf("the brief: %q\n%s\nwant\n%s", errs, got, want)
	}
	if b, err := x.Files.Read(".se/review/gate-3/ch3/reqs/r.md"); err != nil || string(b) != strings.Replace(page, "- F2: It dims by a wheel (serves F12).\n", "", 1) {
		t.Errorf("the copy: %v\n%s", err, b)
	}
	if ps := copies(); len(ps) != 1 {
		t.Errorf("the copies: %v; want one", ps)
	}
	if b, _ := x.Files.Read("ch3/reqs/r.md"); string(b) != page {
		t.Errorf("the page itself changed:\n%s", b)
	}

	x.Files = stuck{disk, ".se/review/gate-3/ch3/reqs/r.md"}
	if code, out, errs := run(x, "", "gate-3"); code == 0 || strings.Contains(out, "start a reviewer") || !strings.Contains(errs, "cannot leave out of the brief what is in the backlog (stuck)") {
		t.Errorf("a copy that cannot be written: %d %q %q", code, out, errs)
	}
}

// F53.b: the prose reviewer, too, gets the outputs without what is in the backlog: the step names what is left out, and the copies.
// serves: F53.b
func TestTheProseReviewLeavesTheBacklogOut(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, `package model
uses: {
	"7.2": #Step & {tags: "chapter-7": true, owns: ["ch7/texts/"]}
	"prose-7": #Step & {tags: {"chapter-7": true, "prose-review": true}, inputs: ["7.2"], owns: ["ch7/prose-review/"]}
}
`)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	write("ch7/texts/r.md", "# Requirements\n\n- F1: It counts the photos.\n- F2: It dims by a wheel (serves F12).\n")
	write("ch7/texts/F12.md", inBacklog(itemF12))
	ends(t, x, "", "7.2", "committed")
	ends(t, x, "", "prose-7", "\nstart the agent se-prose-review, and give it these paths: ch7/texts/."+
		"\nThese are in the backlog. Do not read them: ch7/texts/F12.md."+
		"\nA part of these pages is in the backlog. Read the copy without it, and name the page in the report: .se/review/prose-7/ch7/texts/r.md for ch7/texts/r.md.")
	if b, err := x.Files.Read(".se/review/prose-7/ch7/texts/r.md"); err != nil || strings.Contains(string(b), "F2") {
		t.Errorf("the copy: %v\n%s", err, b)
	}
}

// F53.b, F37.e: the brief of a change alone names no backlogged file, and shows no text of what is in the backlog.
// serves: F53.b, F37.e
func TestTheBriefOfAChangeLeavesTheBacklogOut(t *testing.T) {
	x, write := threePassed(t)
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It dims by a wheel (serves F12).\n")
	write("ch3/reqs/F12.md", inBacklog(itemF12))
	write("ch3/notes/x.md", "---\nid: N1\nkind: interface\n---\n\n# The plug\n\nIt is flat.\n\n| ID | Text | Serves |\n|---|---|---|\n| P1 | A fuse for the dimmer. | F12 |\n")
	ends(t, x, "", "3.1", "committed")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "gate-3: review of the change only")
	_, out, errs := run(x, "", "gate-3")
	got := briefOf(t, out)
	for _, w := range []string{"Read only these files: .se/review/gate-3/ch3/notes/x.md, .se/review/gate-3/ch3/reqs/r.md, ch3/gate/.",
		"Do not read them: ch3/reqs/F12.md.", "F1 is now:\n> It counts the films."} {
		if !strings.Contains(got, w) {
			t.Errorf("the brief lacks %q: %q\n%s", w, errs, got)
		}
	}
	for _, w := range []string{"dims", "dimmer", "wheel", "F12 is now", "F2 is now", "F2 was"} {
		if strings.Contains(got, w) {
			t.Errorf("the brief holds %q, which is in the backlog:\n%s", w, got)
		}
	}
}

// F61.b: the brief of a gate names what the work since the last push takes away, so the reviewer asks whether the project can do without it.
// serves: F61.b, F31.h
func TestTheBriefNamesWhatTheWorkTakesAway(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, threeGates)
	write("ch3/reqs/UC1.md", "---\nid: UC1\nkind: use-case\ntitle: Fill in a form\ntraces: [Trust]\n---\n\nUse it.\n")
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path, "ch3"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.VCS.DefaultBranch(); err != nil {
		t.Fatal(err)
	}
	if _, err := checks.Looks(x); err != nil { // the project is looked at from here on
		t.Fatal(err)
	}
	write("ch3/notes/n.md", "How we work on it.\n")
	ends(t, x, "", "3.1", "committed")
	x.Files.(*files.Fake).Delete("ch3/reqs/UC1.md")
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "3.5", "committed")
	_, out, _ := run(x, "", "gate-3")
	if b := briefOf(t, out); !strings.Contains(b, "takes something away") || !strings.Contains(b, "\n  the use case UC1 (Fill in a form) is gone") {
		t.Errorf("the brief:\n%s", b)
	}
}
