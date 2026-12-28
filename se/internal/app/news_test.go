package app

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/files"
)

// F51.a, Q1: what SE finds while no call runs waits, and the next answer takes it along, once, the errors first and five at most. A
// new session knows what is open; it hears of the changes of settings that no session heard of.
func TestNewsComesWithTheNextAnswer(t *testing.T) {
	x := hubWorld(t)
	n := &News{}
	tree := x.Files.(*files.Fake)
	found := func(sev string, paths ...string) {
		t.Helper()
		var fs []checks.Finding
		for _, p := range paths {
			fs = append(fs, checks.Finding{Rule: "chk-031", Path: p, Severity: sev, Cause: "c of " + p, Remedy: "r"})
		}
		if err := checks.Apply(x, fs); err != nil {
			t.Fatal(err)
		}
	}
	take := func(chat, edited string) string { t.Helper(); return strings.Join(n.Take(x, chat, edited, 1), "\n") }
	found("warning", "old.md")
	if _, err := checks.Whole(x, "", []string{}); err != nil {
		t.Fatal(err)
	}
	found("warning", "old.md")
	if got := take("s-1", ""); got != "" {
		t.Errorf("a new session: %q; want nothing", got)
	}
	found("warning", "a.md")
	if got := take("s-1", ""); !strings.Contains(got, "warning: chk-031 in a.md: c of a.md; remedy: r") || strings.Contains(got, "old.md") {
		t.Errorf("a finding meanwhile: %q", got)
	}
	if got := take("s-1", ""); got != "" {
		t.Errorf("again: %q; want it once", got)
	}
	found("warning", "mine.md")
	if got := take("s-1", "mine.md"); got != "" {
		t.Errorf("the file of the call: %q; its answer tells that itself", got)
	}
	var many []string
	for i := range 7 {
		many = append(many, fmt.Sprintf("m%d.md", i))
	}
	found("warning", many...)
	found("error", "bad.md")
	got := strings.Split(take("s-1", ""), "\n")
	if len(got) != maxNews+2 || !strings.HasPrefix(got[1], "error: chk-031 in bad.md") || got[maxNews+1] != "and 3 more: se findings --open" {
		t.Errorf("many: %q", got)
	}

	line := func(no int, by, session, value string) string {
		return fmt.Sprintf(`{"no":%d,"by":"%s","session":"%s","in":"se.yaml","key":"tests.quiet","was":5,"value":%s}`, no, by, session, value) + "\n"
	}
	_ = tree.Seed(".se/sessions/changes.jsonl", []byte(line(1, "hand", "", "7")+line(2, "agent", "s-2", "8")+line(3, "agent", "s-1", "9")+line(4, "person", "", "3")))
	said := take("s-1", "")
	for want, is := range map[string]bool{"somebody changed tests.quiet past the commands of SE, from 5 to 7; #1; undo: se cfg undo 1": true,
		"an agent in another session changed tests.quiet, from 5 to 8; #2": true, "#3": false, "#4": false} {
		if strings.Contains(said, want) != is {
			t.Errorf("the changes: %q; want %q: %v", said, want, is)
		}
	}
	if got := take("s-3", ""); got != "" {
		t.Errorf("a new session after them: %q", got)
	}
	n.Forget("s-1")
	if got := take("s-1", ""); got != "" {
		t.Errorf("the session again: %q", got)
	}
	_ = tree.Remove("se.yaml", "")
	if got := n.Take(sio.IO(x), "s-1", "", 1); got != nil {
		t.Errorf("no SE project: %q", got)
	}
}
