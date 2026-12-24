package mcp_test

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/mcp"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/msg/wiring"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// The tests of RG1.3: the agent's MCP tools, generated from the registry.

func tools(t *testing.T) *resolve.Registry {
	t.Helper()
	r, err := resolve.Default()
	if err != nil {
		t.Fatalf("the built-in registry does not build: %v", err)
	}
	return r
}

// answer is one JSON-RPC answer of the server.
type answer struct {
	ID     json.RawMessage
	Result struct {
		Version string `json:"protocolVersion"`
		Tools   []struct {
			Name, Description string
			InputSchema       map[string]any
		}
		Content []struct{ Type, Text string }
		IsError bool
	}
	Error *struct {
		Code    int
		Message string
	}
}

// serve sends the lines to the server and gives its answers, one per line it wrote.
func serve(t *testing.T, s mcp.Server, lines ...string) ([]answer, string) {
	t.Helper()
	var out strings.Builder
	if err := s.Serve(strings.NewReader(strings.Join(lines, "\n")), &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	var got []answer
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var a answer
		if err := json.Unmarshal([]byte(l), &a); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		got = append(got, a)
	}
	return got, out.String()
}

// call gives the JSON-RPC line of a tools/call.
func call(id int, name string, args any) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}})
	return string(b)
}

// text gives the text of a tools/call answer.
func text(a answer) string {
	var parts []string
	for _, c := range a.Result.Content {
		parts = append(parts, c.Text)
	}
	return strings.Join(parts, "\n")
}

// sampleArgs gives arguments for each required input of the tool, and the args the request then carries.
func sampleArgs(tl resolve.Tool) (map[string]any, map[string]any) {
	give, want := map[string]any{}, map[string]any{}
	for _, in := range tl.Inputs {
		k := strings.ReplaceAll(in.Name, "-", "_")
		if in.Default != nil {
			want[k] = in.Default
		}
		if !in.Required {
			continue
		}
		var v any = "x"
		switch {
		case len(in.Values) > 0:
			v = in.Values[0]
		case in.Type == "int":
			v = 1
		case in.Type == "number":
			v = 1.5
		case in.Type == "bool":
			v = true
		case in.Type == "list":
			v = []any{"x"}
		}
		give[k], want[k] = v, v
	}
	return give, want
}

// answerType gives the type of the answer of each request (contracts.json).
func answerTypes(t *testing.T) map[string]string {
	t.Helper()
	var doc struct {
		Requests map[string]struct{ Answers string }
	}
	if err := json.Unmarshal(hubkit.ContractsJSON(t), &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for k, r := range doc.Requests {
		out[k] = r.Answers
	}
	return out
}

// sample gives a reply of the type: the first recorded fixture of the kit that has a text, as the reply's answer,
// and the text the tool result must show of it.
func sample(t *testing.T, typ string) (json.RawMessage, string) {
	t.Helper()
	for _, f := range kit.Fixtures() {
		if filepath.Dir(f) != typ {
			continue
		}
		m := kit.Load(t, f)[0]
		b, err := msg.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		show := ""
		switch a := m.(type) {
		case *msg.Answer:
			show = a.Text
		case *msg.Settings:
			show = a.Key + " = "
		case *msg.Verdict:
			show = a.Cause
		}
		if show == "" {
			continue // a fixture with no text to show
		}
		return json.RawMessage(`{"answer":` + string(b) + `}`), show
	}
	t.Fatalf("the kit has no fixture of %s", typ)
	return nil, ""
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	if m, ok := v.(map[string]any); ok && len(m) == 0 {
		v = nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const initialize = `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`

// M1 (card): each registered tool is reachable over MCP with its schema. tools/list gives exactly the tools of
// In("tool"), by agent name, with a description and the generated schema; a call of each reaches the hub with the
// tool's request and gives the answer.
func TestEachToolIsReachableWithItsSchema(t *testing.T) {
	reg := tools(t)
	want := reg.In(resolve.PlaceTool)
	if len(want) == 0 {
		t.Fatal("the registry has no agent tool")
	}
	got, _ := serve(t, mcp.Server{Tools: reg}, initialize, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if len(got) != 2 || got[1].Error != nil {
		t.Fatalf("tools/list: %+v", got)
	}
	listed := got[1].Result.Tools
	var names, wantNames []string
	for _, tl := range listed {
		names = append(names, tl.Name)
	}
	for _, tl := range want {
		wantNames = append(wantNames, tl.AgentName())
	}
	if !slices.Equal(names, wantNames) {
		t.Fatalf("tools/list gives %v, want %v", names, wantNames)
	}
	types := answerTypes(t)
	for i, tl := range want {
		t.Run(tl.AgentName(), func(t *testing.T) {
			l := listed[i]
			if !strings.Contains(l.Description, tl.Purpose) || !strings.Contains(l.Description, tl.Places[resolve.PlaceTool]) {
				t.Errorf("description %q lacks the purpose or the place", l.Description)
			}
			if asJSON(t, l.InputSchema) != asJSON(t, mcp.Schema(tl)) || l.InputSchema["type"] != "object" {
				t.Errorf("schema %v, want %v", l.InputSchema, mcp.Schema(tl))
			}
			h := hubkit.New(t, mcp.Instance)
			reply, show := sample(t, types[tl.Request])
			h.Script(hubkit.Call{Name: tl.Request, Reply: reply})
			give, args := sampleArgs(tl)
			s := mcp.Server{Tools: reg, Hub: h.Hub(), Session: "s-41"}
			got, out := serve(t, s, call(1, tl.AgentName(), give))
			h.Done()
			if len(got) != 1 || got[0].Error != nil || !strings.Contains(text(got[0]), show) {
				t.Fatalf("call: %s; want the text %q", out, show)
			}
			made := h.Made()
			if len(made) != 1 {
				t.Fatalf("%d calls, want 1", len(made))
			}
			var sent msg.Request
			if err := json.Unmarshal(made[0].Ask, &sent); err != nil {
				t.Fatal(err)
			}
			kit.Sends(t, &sent, "request/the-agent-pushes-wp-12.yaml")
			if sent.Kind != tl.Request || asJSON(t, sent.Args) != asJSON(t, args) || sent.Actor != "agent" ||
				sent.Proof != "" || sent.Session != "s-41" {
				t.Errorf("sent %s, want args %v", made[0].Ask, args)
			}
		})
	}
}

// M2: the schema is generated from the inputs, property by property.
func TestSchemaIsGenerated(t *testing.T) {
	reg := tools(t)
	set, _ := reg.Get("cfg set")
	want := `{"additionalProperties":false,"properties":{` +
		`"batch":{"description":"allow a pattern that matches more than one key","type":"boolean"},` +
		`"key":{"description":"the key, or a pattern with * together with --batch","type":"string"},` +
		`"scope":{"default":"session","description":"where the setting holds - the chat (session), or the project in se.yaml; --project is short for --scope project","enum":["session","project"],"type":"string"},` +
		`"value":{"description":"the new value","type":"string"},` +
		`"why":{"description":"the reason; a project setting needs it, and in a chat a rule that blocks by default","type":"string"}},` +
		`"required":["key","value"],"type":"object"}`
	if got := asJSON(t, mcp.Schema(set)); got != want {
		t.Errorf("cfg set:\n got %s\nwant %s", got, want)
	}
	probe := resolve.Tool{Command: resolve.Command{Name: "probe", Inputs: []resolve.Input{
		{Name: "head", Type: "int"}, {Name: "no-ask", Type: "bool"}}}}
	props, _ := mcp.Schema(probe)["properties"].(map[string]any)
	if head, _ := props["head"].(map[string]any); head["type"] != "integer" {
		t.Errorf("a whole number is no integer: %v", props)
	}
	if _, ok := props["no_ask"]; !ok {
		t.Errorf("the input no-ask is not the property no_ask: %v", props)
	}
	for _, tl := range reg.In(resolve.PlaceTool) {
		if _, ok := mcp.Schema(tl)["required"]; ok && len(mcp.Schema(tl)["required"].([]string)) == 0 {
			t.Errorf("%s: an empty required list", tl.Name)
		}
	}
}

// M3: the arguments are checked against the inputs; a bad one is a tool error with cause, expectation and remedy;
// a default fills an input not given.
func TestArgumentsAreChecked(t *testing.T) {
	reg := tools(t)
	cases := map[string]struct {
		name string
		args any
		want string
	}{
		"unknown":  {"se_cfg_get", map[string]any{"query": "*", "project": true}, "se_cfg_get has no input project"},
		"type":     {"se_id", map[string]any{"prefix": "RSK", "n": "three"}, "n takes a whole number"},
		"fraction": {"se_id", map[string]any{"prefix": "RSK", "n": 2.5}, "n takes a whole number"},
		"bool":     {"se_cfg_set", map[string]any{"key": "a", "value": "b", "batch": "yes"}, "batch takes true or false"},
		"values":   {"se_cfg_set", map[string]any{"key": "a", "value": "b", "scope": "machine"}, "scope takes one of session, project"},
		"missing":  {"se_cfg_set", map[string]any{"key": "a"}, "se_cfg_set needs value"},
		"no args":  {"se_cfg_get", nil, "se_cfg_get needs query"},
		"list":     {"se_cfg_get", []any{"*"}, "arguments must be an object"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, out := serve(t, mcp.Server{Tools: reg}, call(1, c.name, c.args))
			if name == "list" {
				if len(got) != 1 || got[0].Error == nil || got[0].Error.Code != -32602 {
					t.Fatalf("%s", out)
				}
				return
			}
			if len(got) != 1 || !got[0].Result.IsError {
				t.Fatalf("%s: want a tool error", out)
			}
			s := text(got[0])
			if !strings.HasPrefix(s, "se: refused: ") || !strings.Contains(s, c.want) ||
				!strings.Contains(s, "; expected: ") || !strings.Contains(s, "; remedy: ") {
				t.Errorf("%q; want a refusal with %q", s, c.want)
			}
		})
	}
	h := hubkit.New(t, mcp.Instance)
	reply, _ := sample(t, "settings")
	h.Script(hubkit.Call{Name: "cfg/set", Reply: reply})
	s := mcp.Server{Tools: reg, Hub: h.Hub()}
	if got, out := serve(t, s, call(1, "se_cfg_set", map[string]any{"key": "a", "value": "b"})); len(got) != 1 || got[0].Result.IsError {
		t.Fatalf("a good call: %s", out)
	}
	h.Done()
	var sent msg.Request
	if err := json.Unmarshal(h.Made()[0].Ask, &sent); err != nil || sent.Args["scope"] != "session" {
		t.Errorf("the default scope is not filled: %s", h.Made()[0].Ask)
	}
}

// M4 (contracts.md, the agent's callers): for each example whose ask is the agent's and whose request an agent
// tool sends, the server sends that ask, from the example's args, and shows the answer.
func TestAgentCallsTheContractExamples(t *testing.T) {
	reg := tools(t)
	var doc struct {
		Requests map[string]struct {
			Answers  string
			Examples map[string]struct{ Ask json.RawMessage }
		}
	}
	if err := json.Unmarshal(hubkit.ContractsJSON(t), &doc); err != nil {
		t.Fatal(err)
	}
	byRequest := map[string]resolve.Tool{}
	for _, tl := range reg.In(resolve.PlaceTool) {
		byRequest[tl.Request] = tl
	}
	n := 0
	for req, r := range doc.Requests {
		tl, ok := byRequest[req]
		if !ok {
			continue
		}
		for name, ex := range r.Examples {
			var ask msg.Request
			if err := json.Unmarshal(ex.Ask, &ask); err != nil || ask.Actor != "agent" {
				continue
			}
			n++
			t.Run(req+"/"+name, func(t *testing.T) {
				h := hubkit.New(t, mcp.Instance)
				reply, show := sample(t, r.Answers)
				h.Script(hubkit.Call{Name: req, Reply: reply})
				var used []string
				s := mcp.Server{Tools: reg, Hub: h.Hub(), Session: ask.Session, Used: func(name string) { used = append(used, name) }}
				got, out := serve(t, s, call(1, tl.AgentName(), ask.Args))
				h.Done()
				if len(used) != 1 || used[0] != tl.Name { // F22.g
					t.Errorf("used: %q; want %s", used, tl.Name)
				}
				if len(got) != 1 || !strings.Contains(text(got[0]), show) {
					t.Fatalf("%s; want %q", out, show)
				}
				var sent msg.Request
				if err := json.Unmarshal(h.Made()[0].Ask, &sent); err != nil {
					t.Fatal(err)
				}
				if sent.Kind != ask.Kind || asJSON(t, sent.Args) != asJSON(t, ask.Args) || sent.Actor != ask.Actor ||
					sent.Session != ask.Session || sent.Proof != ask.Proof {
					t.Errorf("sent %s, the example asks %s", h.Made()[0].Ask, ex.Ask)
				}
			})
		}
	}
	if n == 0 {
		t.Fatal("no example of an agent's call")
	}
}

// M5: a command that waits for its element is no tool of the agent; a responder's refusal and a verdict that
// refuses are se: refused. Each is a tool error, not a protocol error.
func TestNotBuiltAndRefused(t *testing.T) {
	reg := tools(t)
	got, out := serve(t, mcp.Server{Tools: reg}, call(1, "se_benchmark_run", nil))
	if len(got) != 1 || got[0].Error == nil || got[0].Error.Code != -32602 {
		t.Errorf("a tool that waits for its element is no tool: %s", out)
	}
	h := hubkit.New(t, mcp.Instance)
	h.Script(hubkit.Call{Name: "cfg/set", Reply: json.RawMessage(`{"refused":{"cause":"a project setting by the agent",` +
		`"expectation":"only a person sets the project","remedy":"ask the person"}}`)})
	s := mcp.Server{Tools: reg, Hub: h.Hub()}
	got, out = serve(t, s, call(1, "se_cfg_set", map[string]any{"key": "a", "value": "b", "scope": "project"}))
	h.Done()
	if len(got) != 1 || !got[0].Result.IsError || text(got[0]) != "se: refused: a project setting by the agent; expected: "+
		"only a person sets the project; remedy: ask the person" {
		t.Errorf("refused: %s", out)
	}
	h = hubkit.New(t, mcp.Instance)
	reply, _ := sample(t, "verdict")
	h.Script(hubkit.Call{Name: "push/package", Reply: reply})
	s.Hub = h.Hub()
	got, out = serve(t, s, call(1, "se_push", nil))
	h.Done()
	if len(got) != 1 || !got[0].Result.IsError || !strings.HasPrefix(text(got[0]), "se: refused: ") {
		t.Errorf("a verdict that refuses: %s", out)
	}
	got, out = serve(t, mcp.Server{Tools: reg}, call(1, "se_next", nil))
	if len(got) != 1 || !got[0].Result.IsError || !strings.Contains(text(got[0]), "no hub") {
		t.Errorf("no hub: %s", out)
	}
	got, out = serve(t, mcp.Server{Tools: reg}, call(1, "se_status", nil), call(2, "se_nothing", nil))
	if len(got) != 2 || got[0].Error == nil || got[0].Error.Code != -32602 || !strings.Contains(got[0].Error.Message, "se_status") ||
		got[1].Error == nil || got[1].Error.Code != -32602 {
		t.Errorf("a tool that is not the agent's, and no tool: %s", out)
	}
}

// M6 (SP12): the server tolerates methods it does not know. server/discover before initialize gets -32601, and the
// session goes on.
func TestUnknownMethodsAreTolerated(t *testing.T) {
	got, out := serve(t, mcp.Server{Tools: tools(t)},
		`{"jsonrpc":"2.0","id":"d","method":"server/discover","params":{}}`,
		initialize,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"notifications/something/new"}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"resources/list"}`,
		call(3, "se_next", nil))
	if len(got) != 5 {
		t.Fatalf("want 5 answers: %s", out)
	}
	if got[0].Error == nil || got[0].Error.Code != -32601 || string(got[0].ID) != `"d"` {
		t.Errorf("server/discover: %+v", got[0])
	}
	if got[1].Result.Version != "2025-06-18" || len(got[2].Result.Tools) == 0 || got[3].Error == nil || got[3].Error.Code != -32601 ||
		!got[4].Result.IsError {
		t.Errorf("the session did not go on: %s", out)
	}
}

// M7: the protocol of the old se mcp (app TestMCP): errors, notifications, responses and version negotiation.
func TestProtocol(t *testing.T) {
	got, out := serve(t, mcp.Server{Tools: tools(t), Version: "0.9.0"},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"nothing"}`,
		`not json`,
		`[{"jsonrpc":"2.0","id":4,"method":"ping"}]`,
		`{"jsonrpc":"2.0","id":5}`,
		`{"jsonrpc":"2.0","id":null,"method":"ping"}`,
		`{"jsonrpc":"1.0","id":6,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":7,"result":{}}`,
		`{"jsonrpc":"2.0","method":"nothing"}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"arguments":{}}}`,
		`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":[]}`,
		`{"jsonrpc":"2.0","id":"s","method":"initialize","params":{"protocolVersion":"2099-01-01"}}`,
		`{"jsonrpc":"2.0","id":10,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
		``)
	if len(got) != 12 {
		t.Fatalf("want 12 answers (none to a notification or a response): %s", out)
	}
	if got[0].Result.Version != "2025-03-26" || !strings.Contains(out, `"serverInfo":{"name":"se","version":"0.9.0"}`) {
		t.Errorf("initialize: %s", out)
	}
	if got[1].Error != nil {
		t.Errorf("ping: %+v", got[1])
	}
	for i, code := range map[int]int{2: -32601, 3: -32700, 4: -32600, 5: -32600, 6: -32600, 7: -32600, 8: -32602, 9: -32602} {
		if got[i].Error == nil || got[i].Error.Code != code {
			t.Errorf("answer %d: %+v, want error %d", i, got[i], code)
		}
	}
	if got[10].Result.Version != "2025-11-25" || got[11].Result.Version != "2025-11-25" || string(got[10].ID) != `"s"` {
		t.Errorf("negotiation: %+v %+v", got[10], got[11])
	}
	if !strings.Contains(out, `{"error":{"code":-32700,"message":"parse error"},"jsonrpc":"2.0"}`) {
		t.Errorf("an error with no id readable has no id: %s", out)
	}
}

// M8: each agent tool's request is one the instance agent calls in the wiring.
func TestToolRequestsAreTheAgents(t *testing.T) {
	c := hubkit.Contracts(t)
	names, err := c.Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	_ = names
	w := c.Wiring
	for _, tl := range tools(t).In(resolve.PlaceTool) {
		if !slices.ContainsFunc(w.Followers(tl.Request), func(p wiring.PortRef) bool { return p.Instance == mcp.Instance }) {
			t.Errorf("%s sends %s, which the instance %s does not call (its module.yaml)", tl.AgentName(), tl.Request, mcp.Instance)
		}
	}
}

// T2 (PS3.6, card): an answer with a warn verdict gives a text with the warning line, and the call is no error.
func TestMCPShowsAWarning(t *testing.T) {
	reg := tools(t)
	tl, _ := reg.Get("push") // its request, push/package, answers a verdict
	h := hubkit.New(t, mcp.Instance)
	b, _ := json.Marshal(map[string]any{"answer": &msg.Verdict{Type: "verdict", V: 1, Allow: true, Rule: "git.no-verify",
		Cause:       "--no-verify skips the pre-push checks",
		Expectation: "every push runs the pre-push checks", Remedy: "call se push", Reason: "sentinel rule git.no-verify warns"}})
	h.Script(hubkit.Call{Name: tl.Request, Reply: b})
	give, _ := sampleArgs(tl)
	s := mcp.Server{Tools: reg, Hub: h.Hub(), Session: "s-41"}
	got, out := serve(t, s, call(1, tl.AgentName(), give))
	h.Done()
	if len(got) != 1 || got[0].Error != nil || got[0].Result.IsError ||
		!strings.Contains(text(got[0]), "warning: git.no-verify: --no-verify skips the pre-push checks") {
		t.Errorf("call: %s; want the warning line and isError false", out)
	}
}

// A message that is too long gets an error, and the session goes on with the next one: the server of se mcp stands behind Follow, whose
// end is the end of the session.
func TestAMessageTooLongEndsAlone(t *testing.T) {
	ping := `{"jsonrpc":"2.0","id":2,"method":"ping"}`
	got, _ := serve(t, mcp.Server{Tools: tools(t)}, `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"x":"`+strings.Repeat("x", 17<<20)+`"}}`, ping)
	if len(got) != 2 || got[0].Error == nil || !strings.Contains(got[0].Error.Message, "longer than 16 MB") || string(got[1].ID) != "2" || got[1].Error != nil {
		t.Errorf("%d answers; want an error for the long message, then the answer to the next one", len(got))
	}
}
