package hubkit

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// fake is a T that records failures, so a test sees the kit fail an element.
type fake struct {
	*testing.T
	errs  []string
	fatal bool
}

func (f *fake) Helper() {}
func (f *fake) Errorf(format string, args ...any) {
	f.errs = append(f.errs, fmt.Sprintf(format, args...))
}
func (f *fake) Fatalf(format string, args ...any) {
	f.Errorf(format, args...)
	f.fatal = true
	panic(f)
}

// run runs body against a fake T and gives what it recorded.
func run(t *testing.T, body func(t T)) *fake {
	f := &fake{T: t}
	func() {
		defer func() {
			if r := recover(); r != nil && r != f {
				panic(r)
			}
		}()
		body(f)
	}()
	return f
}

func passes(t *testing.T, f *fake) {
	t.Helper()
	if len(f.errs) > 0 {
		t.Errorf("the kit failed a right element:\n%s", strings.Join(f.errs, "\n"))
	}
}

func fails(t *testing.T, f *fake, want ...string) {
	t.Helper()
	if len(f.errs) == 0 {
		t.Fatal("the kit passed a wrong element")
	}
	all := strings.Join(f.errs, "\n")
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("the failure does not name %q:\n%s", w, all)
		}
	}
}

func answerJSON(text string) []byte {
	return []byte(`{"answer": {"type": "answer", "v": 1, "text": "` + text + `", "needs_person": false}}`)
}

// F1: a reader gets the default, not provided.
func TestDefaultNotProvided(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "agent")
		v, err := h.Port().Read("work/state")
		if err != nil || v.Provided || len(v.Messages) != 1 {
			kt.Errorf("work/state: %+v %v", v, err)
		}
		if v, err := h.Port().Read("findings/sentinel"); err != nil || v.Provided || !v.Unknown {
			kt.Errorf("findings/sentinel: %+v %v", v, err)
		}
		h.Done()
	})
	passes(t, f)
}

// F2: a given value is read, provided.
func TestGivenIsRead(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "agent")
		h.Given("work/state", "state/se-status.yaml")
		v, err := h.Port().Read("work/state")
		if err != nil || !v.Provided || len(v.Messages) != 1 {
			kt.Fatalf("work/state: %+v %v", v, err)
		}
		if s := v.Messages[0].(*msg.State); s.Values["project"] != "brake-test-rig" || s.Source != "work" {
			kt.Errorf("the given value: %#v", s)
		}
		h.Done()
	})
	passes(t, f)
}

// F3: scripted calls are answered in order.
func TestScriptAnsweredInOrder(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "agent")
		h.Script(Call{Name: "release/start", Reply: answerJSON("one")}, Call{Name: "pages/form", Reply: answerJSON("FAIL")})
		p := h.Port()
		ask := kit.Load(kt, "request/se-next-in-story-3.yaml")[0].(*msg.Request)
		for _, c := range []struct{ name, text string }{{"release/start", "one"}, {"pages/form", "FAIL"}} {
			ask.Kind = c.name
			a, err := p.Call(c.name, ask)
			if err != nil || len(a) != 1 || a[0].(*msg.Answer).Text != c.text {
				kt.Errorf("%s: %v %v", c.name, a, err)
			}
		}
		if m := h.Made(); len(m) != 2 || m[0].Name != "release/start" || !strings.Contains(string(m[1].Ask), `"pages/form"`) {
			kt.Errorf("the calls made: %+v", m)
		}
		h.Done()
	})
	passes(t, f)
}

// F4: a call not in the script fails and is refused.
func TestUnscriptedCallFails(t *testing.T) {
	var callErr error
	f := run(t, func(kt T) {
		h := New(kt, "sentinel")
		ask := kit.Load(kt, "request/se-next-in-story-3.yaml")[0].(*msg.Request)
		ask.Kind = "vc/write"
		_, callErr = h.Port().Call("vc/write", ask)
		h.Done()
	})
	fails(t, f, "vc/write", "not in the script")
	var r *msg.Refusal
	if !errors.As(callErr, &r) {
		t.Errorf("the element got %v; want a refusal", callErr)
	}
}

// F5: a call out of order fails.
func TestCallOutOfOrderFails(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "agent")
		h.Script(Call{Name: "release/start", Reply: answerJSON("")}, Call{Name: "pages/form", Reply: answerJSON("")})
		ask := kit.Load(kt, "request/se-next-in-story-3.yaml")[0].(*msg.Request)
		ask.Kind = "pages/form"
		_, _ = h.Port().Call("pages/form", ask)
		ask.Kind = "release/start"
		_, _ = h.Port().Call("release/start", ask)
		h.Done()
	})
	fails(t, f, "pages/form", "release/start")
}

// F5b: an ask that differs from the scripted ask fails.
func TestAskDiffersFails(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "sentinel")
		h.Script(Call{Name: "vc/write", Ask: []byte(`{"type": "request", "kind": "vc/write", "args": {"op": "push"}}`),
			Reply: answerJSON("")})
		ask := kit.Load(kt, "request/se-next-in-story-3.yaml")[0].(*msg.Request)
		ask.Kind, ask.Args = "vc/write", map[string]any{"op": "commit"}
		_, _ = h.Port().Call("vc/write", ask)
		h.Done()
	})
	fails(t, f, "vc/write", "op")
}

// F6: a scripted call that never happens fails Done.
func TestMissingCallFails(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "sentinel")
		h.Script(Call{Name: "vc/write", Reply: answerJSON("")})
		h.Done()
	})
	fails(t, f, "vc/write", "did not happen")
}

// F7: log/append is answered for every caller; a listed log/append must happen.
func TestLogAppend(t *testing.T) {
	logLine := func(kt T) msg.Message { return kit.Load(kt, "log/an-operation.yaml")[0] }
	f := run(t, func(kt T) {
		h := New(kt, "settings")
		if a, err := h.Port().Call("log/append", logLine(kt)); err != nil || len(a) != 1 {
			kt.Errorf("an unscripted log/append: %v %v", a, err)
		}
		h.Done()
	})
	passes(t, f)
	f = run(t, func(kt T) {
		h := New(kt, "settings")
		h.Script(Call{Name: "log/append", Reply: answerJSON("")})
		h.Done()
	})
	fails(t, f, "log/append", "did not happen")
	f = run(t, func(kt T) {
		h := New(kt, "sentinel")
		h.Script(Call{Name: "vc/write", Reply: answerJSON("")}, Call{Name: "log/append", Reply: answerJSON("")})
		_, _ = h.Port().Call("log/append", logLine(kt))
		ask := kit.Load(kt, "request/se-next-in-story-3.yaml")[0].(*msg.Request)
		ask.Kind = "vc/write"
		_, _ = h.Port().Call("vc/write", ask)
		h.Done()
	})
	passes(t, f)
}

// F8: Ask drives the instance as a responder.
func TestAskDrivesTheResponder(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "sentinel")
		stop, err := h.Port().Answer("sentinel/check", func(ask msg.Message) ([]msg.Message, error) {
			return kit.Load(kt, "verdict/a-force-push-refused.yaml"), nil
		})
		if err != nil {
			kt.Fatalf("Answer: %v", err)
		}
		defer stop()
		a, err := h.Ask("sentinel/check", kit.Load(kt, "action/a-force-push-by-the-agent.yaml")[0])
		if err != nil || len(a) != 1 {
			kt.Fatalf("Ask: %v %v", a, err)
		}
		kit.Sends(kt, a[0], "verdict/a-force-push-refused.yaml")
		h.Done()
	})
	passes(t, f)
}

// F10: AskRaw sends bytes as they are: a newer ask is refused with Q5 before the responder sees it; a right ask
// reaches the responder and its answer comes back.
func TestAskRaw(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "sentinel")
		got := 0
		stop, err := h.Port().Answer("sentinel/check", func(ask msg.Message) ([]msg.Message, error) {
			got++
			return kit.Load(kt, "verdict/a-force-push-refused.yaml"), nil
		})
		if err != nil {
			kt.Fatalf("Answer: %v", err)
		}
		defer stop()
		_, err = h.AskRaw("sentinel/check", kit.Newer(kt, "action/a-force-push-by-the-agent.yaml"))
		if r := kit.Refused(kt, err); r != nil && !strings.Contains(r.Remedy, "update se") {
			kt.Errorf("the remedy: %q", r.Remedy)
		}
		if got != 0 {
			kt.Errorf("the responder got a newer ask")
		}
		data, _ := msg.Encode(kit.Load(kt, "action/a-force-push-by-the-agent.yaml")[0])
		a, err := h.AskRaw("sentinel/check", data)
		if err != nil || len(a) != 1 || got != 1 {
			kt.Fatalf("AskRaw of a right ask: %v %v (%d asks)", a, err, got)
		}
		kit.Sends(kt, a[0], "verdict/a-force-push-refused.yaml")
	})
	passes(t, f)
}

// F9: ScriptJSON reads the calls of contracts.cue; the Hub's sio.Hub opens only the instance's port.
func TestScriptJSONAndHub(t *testing.T) {
	f := run(t, func(kt T) {
		h := New(kt, "learn")
		h.ScriptJSON([]byte(`[{"name": "notes/local", "reply": {"answer": {"type": "note", "id": "n-3", "session": "w-12",
			"text": "the rig needs a second sensor", "v": 1}}}, {"name": "host/issues", "reply": {"answer": {"type": "item",
			"path": "issues/12", "template": "issue", "hash": "a1", "fields": {}, "body": "", "v": 1}}}]`))
		p, err := h.Hub().Port("learn")
		if err != nil {
			kt.Fatalf("Hub().Port: %v", err)
		}
		if _, err := h.Hub().Port("work"); err == nil {
			kt.Errorf("the kit opens the port of another instance")
		}
		note := kit.Load(kt, "note/two-open-notes.yaml")[0]
		if a, err := p.Call("notes/local", note); err != nil || a[0].(*msg.Note).ID != "n-3" {
			kt.Errorf("notes/local: %v %v", a, err)
		}
		ask := kit.Load(kt, "request/se-next-in-story-3.yaml")[0].(*msg.Request)
		ask.Kind = "host/issues"
		if a, err := p.Call("host/issues", ask); err != nil || a[0].(*msg.Item).Path != "issues/12" {
			kt.Errorf("host/issues: %v %v", a, err)
		}
		h.Done()
	})
	passes(t, f)
}
