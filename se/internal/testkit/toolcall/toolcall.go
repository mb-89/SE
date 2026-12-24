// Package toolcall answers a tool call of the agent in a test as SE's daemon does: the harness's PreToolUse event
// through the bridgehead to the sentinel, over a bus of its own, on the I/O parts the test gives.
package toolcall

import (
	"encoding/json"
	"net/url"
	"se/internal/checks/edits"
	"se/internal/checks/takes"
	sentinelpart "se/internal/sentinel/part"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/gate"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/localdoor/talk"
	"se/internal/items"
	selog "se/internal/log"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testsel/byhand"
)

// bus is one bus as the hub of a workspace.
type bus struct{ b *hub.Bus }

func (h bus) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h bus) Close()                             {}

// SE is what the daemon reads of SE at its start: the contracts. A test that makes many calls reads it once (Read), so that a
// table of a hundred calls costs a hundred verdicts.
type SE struct{ contracts hub.Contracts }

// Read reads SE.
func Read() (*SE, error) {
	c, err := hub.Embedded()
	return &SE{c}, err
}

// Hook answers one event with an SE of its own (SE.Hook).
func Hook(t testing.TB, x sio.IO, event string) (code int, out, errs string, log []string) {
	t.Helper()
	s, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	return s.Hook(t, x, event)
}

// Hook answers the hook event on the project x: the answer that the harness gets, as code 2 with the reason for a refusal and else the JSON, "" for one that says nothing,
// and the lines of the sentinel's log (its kind and its text).
func (s *SE) Hook(t testing.TB, x sio.IO, event string) (code int, out, errs string, log []string) {
	t.Helper()
	clk := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(clk), clk, "proj-0000abcd", s.contracts, hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if p, err := b.Port(selog.ModuleName); err != nil {
		t.Fatal(err)
	} else if stop, err := p.Answer(sentinel.LogName, func(m msg.Message) ([]msg.Message, error) {
		l := m.(*msg.Log)
		log = append(log, l.Kind+" "+l.Text)
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	} else {
		defer stop()
	}
	p, err := b.Port(sentinel.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	var ms []*resolve.Manifest // nil: SE's own
	if x.Modules != nil {      // with the modules that the project installed, as the daemon reads them
		project, _ := x.Files.Read(sio.ProjectFile)
		if ms, _, err = resolve.OfProject(x.Modules, project); err != nil {
			t.Fatal(err)
		}
	}
	// The owner of the settings, as the daemon starts it (cmd/se/settings.go): the levels of the rules come from it.
	op, err := b.Port(settings.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	owner := &settings.Service{Port: op, Files: x.Files}
	stopOwner, err := owner.Serve(clk)
	if err != nil {
		t.Fatal(err)
	}
	defer stopOwner()
	x.Refused = func(err error) { t.Error(err) }
	x = gate.For(sentinel.ModuleName, x)
	e, err := sentinelpart.Sentinel(p, ms, edits.NewIn, takes.LineTakes, func(cwd string) (sio.IO, func()) {
		y := x
		if cwd != "" {
			if x.At != nil {
				y = x.At(cwd)
			}
			y.Dir = cwd
		}
		return y, func() {}
	})
	if err != nil {
		t.Fatal(err)
	}
	e.Unless(func(step sentinel.Step, at sentinel.Place) string { // as the daemon does, but every language of tests runs
		if step.Rule == "tests.direct" {
			return ""
		}
		return sentinelpart.HandWay(x, step, at, byhand.Why, func(string) bool { return true })
	})
	stop, err := e.WithSettings(owner.Follow).Serve()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	place := bridgehead.Place{Hub: bus{b}, Files: x.Files, InRepo: func() bool { return state.InRepo(x.VCS) }, Foreign: sentinelpart.Foreign(x), Mark: items.Mark}
	bridge := bridgehead.Bridge{Env: x.Env, At: func(string) (bridgehead.Place, bool) { return place, true },
		Missed: &bridgehead.Missed{Tell: func(int) { t.Errorf("the sentinel gave no verdict on %s", event) }}}
	header := func(key string) string { return url.PathEscape(x.Env[talk.Headers()[key]]) } // what the harness sends of the session
	answer := bridge.Route("claude", []byte(event), header)
	var a struct {
		Spec struct {
			Permission string `json:"permissionDecision"`
			Reason     string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(answer, &a); err != nil {
		t.Fatalf("%s: %v", answer, err)
	}
	if a.Spec.Permission == "deny" {
		return 2, "", a.Spec.Reason, log
	}
	return 0, strings.TrimPrefix(string(answer), "{}"), "", log
}

// Answer answers the event ev on the project x: a refusal with its cause and remedy, or done with the warnings of
// the rules at warn and the input that takes the call's place.
func (s *SE) Answer(t testing.TB, x sio.IO, ev sio.Event) (cli.Answer, []string) {
	t.Helper()
	event, err := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": ev.Chat, "cwd": ev.Cwd,
		"tool_name": ev.Name, "tool_input": json.RawMessage(ev.Args)})
	if err != nil {
		t.Fatal(err)
	}
	code, out, errs, log := s.Hook(t, x, string(event))
	if code != 0 {
		cause, remedy, _ := strings.Cut(strings.TrimSpace(errs), "; remedy: ")
		return cli.Refuse(errid.TestkitRefused, cause, remedy), log
	}
	a := cli.Result("")
	if out == "" {
		return a, log
	}
	var o struct {
		Spec struct {
			Context string          `json:"additionalContext"`
			Input   json.RawMessage `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &o); err != nil {
		t.Fatalf("%q: %v", out, err)
	}
	a.Input = string(o.Spec.Input)
	for l := range strings.Lines(o.Spec.Context) {
		cause, remedy, _ := strings.Cut(strings.TrimSpace(l), " Remedy: ")
		a = a.Warn(cause, strings.TrimSuffix(remedy, "."))
	}
	return a, log
}
