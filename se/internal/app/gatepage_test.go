package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"se/internal/testkit/golden"
)

// gateIssue is the text of the issue of a gate, whole: with fixes, a finding, two open points and a backlog.
const gateIssue = "testdata/gate-issue.md"

// serves: F61.d, F53.d
// The person reads this text on a phone, so it stands here as they get it.
func TestTheTextOfAGate(t *testing.T) {
	x, write := gates(t, nil, true)
	write("docs/f12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\nIt starts below zero.\n")
	if _, err := x.VCS.Commit("items", nil, []string{"docs/f12.md"}); err != nil {
		t.Fatal(err)
	}
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	const fix = "Fix: name the unit of the light"
	report := "The review by kim.lee@corp.org.\n\n## Rating\n\n- The light is late at dusk, impact L, difficulty L: say so in the text.\n\n" +
		review("passed with fixes", "The colour of the case", "backlog", "Who pays the licence of the map?", "chapter 6")
	write("ch5/gate/r.md", report+fix+"\n")
	ends(t, x, "", "gate-5", "committed")
	write("ch5/a/a.md", "the text of the chapter, with the unit")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over with the unit")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", report+fix+". Done: a.md:1\n")
	ends(t, x, "", "gate-5", "ready for the person, as an issue")
	got, err := x.Files.Read(issuePath("gate-5"))
	if err != nil {
		t.Fatal(err)
	}
	if golden.Renew() {
		if err := os.WriteFile(gateIssue, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want, err := os.ReadFile(gateIssue); err != nil || !bytes.Equal(got, want) {
		t.Errorf("%v; the text is not %s; remedy: %s\n%s", err, gateIssue, golden.Remedy(t), got)
	}
	if bytes.Contains(got, []byte("corp.org")) {
		t.Error("the text holds a mail address")
	}
}

// serves: F61.d
// The flow tool of this repository takes that text, with no warning for the person.
func TestTheFlowToolTakesTheIssueOfAGate(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real node: set SE_REAL=1")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed; remedy: install Node.js 22")
	}
	text, err := filepath.Abs(gateIssue)
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(node, filepath.FromSlash(".flow/flow.html"), "check", text, "--state", "wait-output")
	c.Dir = filepath.FromSlash("../../..")
	if out, err := c.CombinedOutput(); err != nil || bytes.Contains(out, []byte("warning")) {
		t.Errorf("%v\n%s", err, out)
	}
}
