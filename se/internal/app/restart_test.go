package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/agent/bridgehead"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
)

// restarts is a chat of the harness in a project whose machine can start again.
type restarts struct {
	t    *testing.T
	x    doorset.IO
	tree *fakefiles.Fake
	desk *Desk
	log  []string
}

// deaf is a hub that does not answer.
type deaf struct{ sio.Hub }

func (deaf) Port(string) (sio.HubPort, error) { return nil, errors.New("deaf") }

const chat1 = ".se/sessions/c1.yaml"

func newRestarts(t *testing.T) *restarts {
	x := hubWorld(t)
	r := &restarts{t: t, x: x, tree: x.Files.(*fakefiles.Fake), desk: new(Desk)}
	r.installed("demo-notes")
	p, err := x.Hub.Port(settings.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := (&settings.Service{Port: p, Files: x.Files}).Serve(x.Clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return r
}

// installed makes the components names those of the machine.
func (r *restarts) installed(names ...string) {
	r.t.Helper()
	cs := map[string]any{}
	for _, n := range names {
		cs[n] = map[string]any{"version": "1.0.0"}
	}
	p, err := r.x.Hub.Port("install")
	if err == nil {
		err = p.Write("install/record", &msg.Item{Type: "item", V: 1, Path: "install/record", Template: "install-record/1", Hash: "1",
			Fields: map[string]any{"version": "1.0.0", "components": cs, "editable": []any{}}})
	}
	if err != nil {
		r.t.Fatal(err)
	}
}

// hook gives SE's answer to the event, as text.
func (r *restarts) hook(x doorset.IO, event string, more map[string]any) string {
	r.t.Helper()
	in := map[string]any{"hook_event_name": event, "session_id": "c1", "cwd": "/work"}
	for k, v := range more {
		in[k] = v
	}
	body, err := json.Marshal(in)
	if err != nil {
		r.t.Fatal(err)
	}
	b := bridgehead.Bridge{At: func(string) (bridgehead.Place, bool) {
		return bridgehead.Place{Hub: x.Hub, Files: x.Files, Work: func(ev sio.Event, env map[string]string) sio.Answer {
			y := x
			y.Env = env
			return r.desk.Answer(y, ev)
		}}, true
	}}
	var out struct{ Reason, SystemMessage string }
	_ = json.Unmarshal(b.Route("claude", body, func(string) string { return "" }), &out)
	return strings.TrimSpace(out.Reason + "\n" + out.SystemMessage)
}

// types types the line after /se:cfg in the chat; Claude Code writes it with SE's answer into the transcript.
func (r *restarts) types(x doorset.IO, line string) string {
	r.t.Helper()
	a := r.hook(x, "UserPromptExpansion", map[string]any{"command_name": "se:cfg", "command_args": line, "prompt": "/se:cfg " + line})
	e, _ := json.Marshal(map[string]any{"type": "system", "content": "UserPromptExpansion operation blocked by hook:\n" + a + "\n\nOriginal prompt: /se:cfg " + line})
	r.log = append(r.log, string(e))
	return a
}

// restart takes the machine away: a new daemon, and no file of the chat. The transcript stays.
func (r *restarts) restart() {
	r.desk = new(Desk)
	r.tree.Delete(chat1)
	r.x.Harness.(*harness.Fake).Chats["c1"] = slices.Clone(r.log)
}

func (r *restarts) file() string {
	b, _ := r.tree.Read(chat1)
	return string(b)
}

// forms are the lines that a person can type to change a setting of the chat: every input of both commands is in one of them.
var forms = []string{
	"set learn.retro_every 9",
	`set 'tests.exit' "on" --why "not in this chat"`,
	"set --scope session rule.chk-035.level warning",
	"set learn.retro_every 8 --Scope Session",
	"set rule.chk-122.level off --why spike",
	"set learn.overhaul_* 6 --batch",
	`set 'key.startsWith("rule.chk-02")' warning --batch`,
	`set 'value == "error"' info --batch`,
	`set 'source == "session" && value == "info"' off --batch`,
	"set component.demo-notes off",
	"reset learn.retro_every",
	"reset 'rule.chk-02*' --batch",
	"reset rule.chk-122.level --why done",
}

// Each form of a change of a chat's setting that the command accepts goes through a restart: the file of the chat is the same again,
// with each value and reason, whether the start of the session brings it back or the first prompt.
//
// serves: F11.b
func TestEachFormOfAChatSettingOutlastsARestart(t *testing.T) {
	tools, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cfg set", "cfg reset"} {
		tool, _ := tools.Get(name)
		for _, in := range tool.Inputs {
			if !in.Positional && !slices.ContainsFunc(forms, func(l string) bool {
				return strings.HasPrefix("cfg "+l, name) && strings.Contains(l, "--"+in.Name)
			}) && in.Name != "scope" {
				t.Errorf("no form has --%s of %s: add one", in.Name, name)
			}
		}
	}
	r := newRestarts(t)
	for i, line := range forms {
		if a := r.types(r.x, line); a == "" || strings.HasPrefix(a, "se: refused") {
			t.Fatalf("/se:cfg %s: %q; want it accepted", line, a)
		}
		was := r.file()
		r.restart()
		if i%2 == 0 {
			r.hook(r.x, "SessionStart", map[string]any{"source": "resume"})
		}
		if a := r.hook(r.x, "UserPromptSubmit", map[string]any{"prompt": "go on"}); a != "" || r.file() != was || was == "" {
			t.Errorf("after /se:cfg %s and a restart (%q):\n%s\nwant\n%s", line, a, r.file(), was)
		}
	}
}

// The first answer after a restart fails, and the next one works: the settings are back before a new one is made. A change that is
// typed meanwhile is refused, so it does not take the place of the others.
func TestASettingComesBackWithTheNextAnswer(t *testing.T) {
	r := newRestarts(t)
	r.types(r.x, "set learn.retro_every 9")
	r.restart()
	broken := r.x
	broken.Hub = deaf{r.x.Hub}
	for what, a := range map[string]string{
		"start":  r.hook(broken, "SessionStart", map[string]any{"source": "resume"}),
		"prompt": r.hook(broken, "UserPromptSubmit", map[string]any{"prompt": "go on"}),
		"change": r.types(broken, "set tests.exit on"),
	} {
		if !strings.Contains(a, "not back yet") || r.file() != "" {
			t.Errorf("%s with no hub: %q, the file %q; want it said and nothing written", what, a, r.file())
		}
	}
	r.types(r.x, "set tests.exit on")
	if got := r.file(); !strings.Contains(got, "learn.retro_every: {value: 9") || !strings.Contains(got, "tests.exit: {value: ") {
		t.Errorf("the file holds %q; want both settings", got)
	}
}

// What cannot come back is named once, in one line, with the command to type; the others are back.
func TestALostSettingIsNamedOnce(t *testing.T) {
	for _, others := range []bool{true, false} {
		r := newRestarts(t)
		r.types(r.x, "set component.demo-notes off")
		if others {
			r.types(r.x, "set learn.retro_every 9")
		}
		r.installed()
		r.restart()
		a := r.types(r.x, "get learn.retro_every")
		if want := fmt.Sprintf("learn.retro_every = %d", map[bool]int{true: 9, false: 20}[others]); !strings.HasPrefix(a, want) ||
			strings.Count(a, "\n") != 1 || !strings.Contains(a, "type again: /se:cfg set component.demo-notes off (") {
			t.Errorf("others %v: %q; want %s, and one line for the lost one", others, a, want)
		}
		r.desk = new(Desk) // the daemon starts again, and the machine does not
		if a := r.hook(r.x, "UserPromptSubmit", map[string]any{"prompt": "go on"}); a != "" {
			t.Errorf("others %v: named again: %q", others, a)
		}
	}
}
