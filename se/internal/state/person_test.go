package state

import (
	"strings"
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
	const mark, session = "CLAUDECODE", "CLAUDE_CODE_SESSION_ID"
	editor := map[string]string{"TERM_PROGRAM": "vscode", "PATH": "/bin"}
	marked := map[string]string{"TERM_PROGRAM": "vscode", mark: "1"} // an extension of the editor can set it there
	shell := func(env map[string]string) sio.Running { return sio.Running{PID: 12, Name: "bash", Env: env} }
	claude, sshd := sio.Running{PID: 9, Name: "claude"}, sio.Running{PID: 1, Name: "sshd"} // of the second the system tells no variables
	for name, c := range map[string]struct {
		own   map[string]string
		above []sio.Running
		says  string // how the person gets on; "" for the person
	}{
		"a terminal": {nil, []sio.Running{shell(nil), sshd}, ""},
		"a terminal in an editor, a session beside": {editor, []sio.Running{shell(editor), {PID: 7, Name: "code", Env: editor}}, ""},
		"an editor that marks its terminal":         {marked, []sio.Running{shell(marked), {PID: 7, Name: "code", Env: marked}}, "below code (PID 7)"},
		"a system that does not tell what is above": {nil, nil, ""},
		"in a session":                              {map[string]string{mark: "1", session: "s"}, nil, "this terminal has the marks of an agent's session"},
		"the marks taken away":                      {nil, []sio.Running{{Name: "script"}, shell(map[string]string{mark: "1", session: "s"}), claude, shell(nil)}, "below claude (PID 9)"},
		"the shell with the marks is gone":          {nil, []sio.Running{{Name: "script"}, claude, shell(nil)}, "below claude (PID 9)"},
		"a tmux server that a session started once": {map[string]string{session: "s"}, []sio.Running{shell(map[string]string{session: "s"}), {PID: 5, Name: "tmux: server", Env: map[string]string{session: "s"}}}, "below tmux: server (PID 5)"},
	} {
		p := programs.NewFake()
		p.Over = c.above
		x := sio.IO{Programs: p, Harness: harness.NewFake(nil), Env: c.own}
		if says := Caller(x).Below(); ByPerson(x) != (c.says == "") || (says == "") != (c.says == "") || !strings.Contains(says, c.says) {
			t.Errorf("%s: the person %v, %q; want %q", name, ByPerson(x), says, c.says)
		}
	}
}
