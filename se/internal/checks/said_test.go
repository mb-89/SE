package checks

import (
	"strings"
	"testing"

	"se/internal/checks/store"
	sio "se/internal/io"
	"se/internal/io/files"
)

// A chat hears a finding whole once. While it is open an edit brings its rule alone, and when it was gone in between it is told whole
// again. Another chat, and a chat that lost its context, hear it anew.
// serves: C29
func TestAFindingIsToldWholeOnce(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/a.md": "[gone](gone.md)\n"})
	var said Said
	edit := func(chat, text string) string {
		t.Helper()
		if err := x.Files.(*files.Fake).Seed("docs/a.md", []byte(text)); err != nil {
			t.Fatal(err)
		}
		return After(x, sio.Event{Name: "Edit", Chat: chat, Args: `{"file_path": "docs/a.md"}`}, &said, nil).Result
	}
	whole := func(what, got string, want bool) {
		t.Helper()
		if is := strings.Contains(got, "chk-030") && strings.Contains(got, "; remedy: "); is != want {
			t.Errorf("%s: %q; whole: %v", what, got, want)
		}
	}
	const gone = "[gone](gone.md)\n"
	whole("the first edit", edit("c1", gone), true)
	again := edit("c1", "One line more.\n\n"+gone)
	whole("the second edit, which moved it", again, false)
	if !strings.Contains(again, "still open after this change: 1 of chk-030") {
		t.Errorf("a finding that stays open: %q", again)
	}
	more := edit("c1", gone+"\n[lost](lost.md)\n")
	if whole("one more", more, true); !strings.Contains(more, "lost.md") || strings.Contains(more, "gone.md") || !strings.Contains(more, "1 finding\n") {
		t.Errorf("one more: %q; want the new one whole, and the old one in short", more)
	}
	whole("another chat", edit("c2", gone), true)
	if got := edit("c1", "All is well.\n"); strings.Contains(got, "chk-030") {
		t.Errorf("repaired: %q", got)
	}
	whole("it is back", edit("c1", gone), true)
	said.Forget("c1")
	whole("after a compaction", edit("c1", gone), true)
}

// What the project lacks is told once in a chat, whatever file the next edit changes: nobody repairs it there.
// serves: C29
func TestWhatTheProjectLacksIsToldOnce(t *testing.T) {
	var said Said
	lacks := func(p string) store.Finding {
		return store.Finding{Rule: "chk-028", Path: p, Severity: "warning", Cause: p + " serves nothing (no item R1)", Remedy: "name an existing item"}
	}
	first := store.Finding{Rule: "chk-028", Path: "c.go", Severity: "warning", Cause: "c.go has no serves line", Remedy: noItem}
	for _, c := range []struct {
		f    store.Finding
		want int
	}{{lacks("a.go"), 1}, {lacks("a.go"), 0}, {lacks("b.go"), 0}, {first, 1}, {first, 0},
		{store.Finding{Rule: "chk-028", Path: "a.go", Cause: "a.go serves nothing (no item R2)"}, 1},
		{store.Finding{Rule: "chk-028", Path: "a.go", Cause: "a.go has no serves line", Remedy: "add the comment line"}, 1},
		{store.Finding{Rule: "chk-028", Path: "b.go", Cause: "b.go has no serves line", Remedy: "add the comment line"}, 1}} {
		if fresh, open := said.sift("c1", c.f.Path, []store.Finding{c.f}); len(fresh) != c.want || open != "" {
			t.Errorf("%+v: %d told, %q; want %d", c.f, len(fresh), open, c.want)
		}
	}
	for _, short := range []bool{false, true} { // the author of a document can repair what it names
		if fresh, open := said.sift("c1", "docs/a.md", []store.Finding{lacks("docs/a.md")}); (len(fresh) == 0) != short || (open != "") != short {
			t.Errorf("a document that names no item: %d told, %q; in short: %v", len(fresh), open, short)
		}
	}
}
