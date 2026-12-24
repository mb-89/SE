package state

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// The person is who starts SE outside every session. The mark of a session counts on the command and on each program above it; a session
// that runs beside, in the same editor, is above nothing.
//
// serves: F64.a
func TestWhoActs(t *testing.T) {
	const mark, session = "CLAUDE_CODE_CHILD_SESSION", "CLAUDE_CODE_SESSION_ID"
	editor := map[string]string{"TERM_PROGRAM": "vscode", "CLAUDECODE": "1", // its extension sets it there
		"PATH": "/bin"}
	for name, c := range map[string]struct {
		own    map[string]string
		above  []map[string]string
		person bool
	}{
		"a terminal": {nil, []map[string]string{{"TERM": "xterm"}}, true},
		"a terminal in an editor, a session beside": {editor, []map[string]string{editor, editor, {}}, true},
		"a system that does not tell what is above": {nil, nil, true},
		"in a session":                    {map[string]string{mark: "1", session: "s"}, nil, false},
		"the marks taken away":            {nil, []map[string]string{{}, {mark: "1", session: "s"}, {}}, false},
		"the marks taken away, far above": {nil, []map[string]string{{}, {}, {}, {session: "s"}}, false},
	} {
		p := programs.NewFake()
		p.Over = c.above
		if got := ByPerson(sio.IO{Programs: p, Harness: harness.NewFake(nil), Env: c.own}); got != c.person {
			t.Errorf("%s: the person %v, want %v", name, got, c.person)
		}
	}
}
