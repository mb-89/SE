package cli

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
)

// The one decision for which project a call of se is, in the folder /w above the projects ant, bee and cat, of which se-flow
// alone manages cat.
func TestForWhichProjectACallIs(t *testing.T) {
	ps := []sio.Checkout{{Name: "ant", SE: true}, {Name: "bee", SE: true}, {Name: "cat"}}
	same := func(a, b string) bool { return a == "/w/bee" && b == "/link/bee" }
	for _, c := range []struct{ last, call, want string }{
		{"", "next", "ask ant bee cat"}, {"/w/bee", "next", "bee"}, {"/link/bee", "next", "bee"}, {"/w/cat", "next", "cat"},
		{"/w/gnu", "next", "ask ant bee cat"}, {"/other/bee", "next", "ask ant bee cat"},
		{"/w/bee", "--in ant next", "ant"}, {"/w/bee", "--chat c1 --in ant next", "ant"}, {"/w/bee", "--in gnu next", "ask ant bee cat"},
		{"/w/bee", "check ant/a.md", "ant"}, {"/w/bee", "check a.md", "bee"}, {"", "check a.md", "ask ant bee cat"}, {"", "check ant/a.md bee/b.md", "ant bee"},
		{"", "doc get ant/a.md bee/b.md", "ask ant bee"}, {"", "test ant/a_test.go::TestA", "ant"}, {"", "doc create pugh ../w/ant/a.md", "ant"},
		{"", "check antelope/a.md", "ask ant bee cat"}, {"", "check ant/../bee/b.md", "bee"},
		// only a file names a project: not the text of an option, a note or a setting
		{"", "config set guard.git.force-push off --project --reason ant", "ask ant bee cat"}, {"", "note ant/a.md", "ask ant bee cat"},
		{"", "check a.md --reason ant/x", "ask ant bee cat"}, {"", "doc get ant", "ask ant bee cat"},
		{"", "status", "ant bee cat"}, {"/w/bee", "status E", "ant bee cat"}, {"", "check --all", "ant bee"}, {"", "findings", "ant bee"},
		{"", "cfg get x", ""}, {"/w/bee", "cfg get x", "bee"}, {"", "cfg set x", "ask ant bee cat"}, {"", "id REQ", ""}, {"", "mode", ""},
		{"/w/bee", "nxt", ""}, {"/w/bee", "new rig", ""}, {"/w/bee", "next --help", ""}, {"/w/bee", "", ""},
	} {
		a := ActOf(strings.Fields(c.call), "/w", ps, c.last, same)
		got := strings.Join(a.Projects, " ")
		if a.Ask {
			got = "ask " + got
		}
		if got != c.want {
			t.Errorf("se %s after work in %q: %q; want %q", c.call, c.last, got, c.want)
		}
	}
	if a := ActOf([]string{"next"}, "/w", ps[:1], "", nil); !slices.Equal(a.Projects, []string{"ant"}) || a.Ask || a.Why == "" {
		t.Errorf("the only project: %+v", a)
	}
	flow := []sio.Checkout{{Name: "ant", SE: true, Flow: true}, {Name: "bee", SE: true}}
	if a := ActOf([]string{"next"}, "/w", flow, "", nil); len(a.Projects) != 0 || a.Ask {
		t.Errorf("next with a flow: %+v; want the word of the flow", a)
	}
	if a := ActOf([]string{"next"}, "/w", flow, "/w/bee", nil); !slices.Equal(a.Projects, []string{"bee"}) {
		t.Errorf("next with a flow, after work in bee: %+v", a)
	}
	if a := ActOf([]string{"next"}, "/w", ps[2:], "", nil); len(a.Projects) != 0 || a.Ask {
		t.Errorf("no project of SE: %+v", a) // the flow's own word names them
	}
}

// A project gets the words of its files as it names them, from its top, and those of no other project.
func TestTheWordsOfAProject(t *testing.T) {
	ps := []sio.Checkout{{Name: "ant", SE: true}, {Name: "bee", SE: true}}
	for call, want := range map[string]string{
		"doc create pugh ant/docs.md": "doc create pugh docs.md", "check ant": "check .", "check ant/a.md bee/b.md chk-035": "check a.md chk-035",
		"test /w/ant/x/a_test.go::TestA --all": "test x/a_test.go::TestA --all", "note ant/a.md": "note ant/a.md", "check a.md --reason ant/x": "check a.md --reason ant/x",
	} {
		if got := strings.Join(Within(strings.Fields(call), "/w", "ant", ps), " "); got != want {
			t.Errorf("se %s: %q; want %q", call, got, want)
		}
	}
}
