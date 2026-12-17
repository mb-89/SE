package mcp_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/mcp"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// slowHub is a hub whose calls take a time of the fake clock.
type slowHub struct {
	sio.Hub
	clock *clock.Fake
	takes time.Duration
}

func (h slowHub) Port(instance string) (sio.HubPort, error) {
	p, err := h.Hub.Port(instance)
	return slowPort{p, h}, err
}

type slowPort struct {
	sio.HubPort
	h slowHub
}

func (p slowPort) Call(name string, ask msg.Message) ([]msg.Message, error) {
	p.h.clock.Advance(p.h.takes)
	return p.HubPort.Call(name, ask)
}

// P6 of RG1.5: a call with a progressToken that takes two seconds gets notifications/progress with the token
// before its answer; a call with no token gets none.
func TestAgentGetsProgressNotifications(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	for _, token := range []any{"tok-1", nil} {
		h := fakehub.New(t, mcp.Instance)
		reply, _ := sample(t, "settings")
		h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
		s := mcp.Server{Tools: tools(t), Hub: slowHub{h.Hub(), c, 2 * time.Second}, Answered: func(string) bool { return true }, Clock: c}
		params := map[string]any{"name": "se_cfg_set", "arguments": map[string]any{"key": "a", "value": "b"}}
		if token != nil {
			params["_meta"] = map[string]any{"progressToken": token}
		}
		line, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 7, "method": "tools/call", "params": params})
		var out strings.Builder
		if err := s.Serve(strings.NewReader(string(line)), &out); err != nil {
			t.Fatal(err)
		}
		h.Done()
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if token == nil {
			if len(lines) != 1 || strings.Contains(lines[0], "notifications/progress") {
				t.Errorf("no token: %s; want the answer only", out.String())
			}
			continue
		}
		if len(lines) < 2 {
			t.Fatalf("with a token: %s; want a notification, then the answer", out.String())
		}
		var n struct {
			ID     any
			Method string
			Params struct {
				ProgressToken any
				Progress      float64
				Message       string
			}
		}
		if err := json.Unmarshal([]byte(lines[0]), &n); err != nil || n.ID != nil || n.Method != "notifications/progress" ||
			n.Params.ProgressToken != "tok-1" || n.Params.Progress <= 0 || n.Params.Message != "se_cfg_set, 1 s" {
			t.Errorf("the notification %s", lines[0])
		}
		if !strings.Contains(lines[len(lines)-1], `"id":7`) {
			t.Errorf("the answer is not last: %s", out.String())
		}
	}
}
