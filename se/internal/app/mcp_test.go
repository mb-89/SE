package app

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"se/internal/io/git"
)

// C28 use 3: `se mcp` serves the tools of the registry over MCP (JSON-RPC 2.0, one message per line); a call runs
// the command as the command line does.
func TestMCP(t *testing.T) {
	x, tree := world(t, true)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"raid","arguments":{"args":["add","risk","A","--p","1","--i","2"]}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"raid","arguments":{"args":["add","risk","B","--p","1","--i","4"]}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"hook"}}`,
		`{"jsonrpc":"2.0","id":6,"method":"nothing"}`,
		`not json`,
		`[{"jsonrpc":"2.0","id":7,"method":"ping"}]`,
		`{"jsonrpc":"2.0","id":8}`,
		`{"jsonrpc":"2.0","id":null,"method":"ping"}`,
		`{"jsonrpc":"1.0","id":9,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":10,"result":{}}`,
		`{"jsonrpc":"2.0","method":"nothing"}`,
		`{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"raid","arguments":{"args":"add"}}}`,
		`{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"arguments":{}}}`,
		`{"jsonrpc":"2.0","id":13,"method":"tools/call","params":{"name":"raid","arguments":[]}}`,
		`{"jsonrpc":"2.0","id":"s","method":"initialize","params":{"protocolVersion":"2099-01-01"}}`,
		`{"jsonrpc":"2.0","id":14,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
	}, "\n")
	code, out, errs := run(x, in, "mcp")
	if code != 0 || errs != "" {
		t.Fatalf("%d %q", code, errs)
	}
	type message struct {
		Result struct {
			Version string `json:"protocolVersion"`
			Tools   []struct{ Name, Description string }
			Content []struct{ Text string }
			IsError bool
		}
		Error *struct{ Code int }
	}
	var got []message
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		var m message
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		got = append(got, m)
	}
	if len(got) != 16 {
		t.Fatalf("want 16 answers (none to a notification or a response): %s", out)
	}
	if got[0].Result.Version != "2025-03-26" {
		t.Errorf("initialize: %+v", got[0])
	}
	var names []string
	for _, tl := range got[1].Result.Tools {
		names = append(names, tl.Name)
		if tl.Description == "" {
			t.Errorf("tool %s has no description", tl.Name)
		}
	}
	if !slices.Contains(names, "checkpoint") || slices.Contains(names, "mcp") || slices.Contains(names, "hook") {
		t.Errorf("tools: %v", names)
	}
	if c := got[2].Result; c.IsError || len(c.Content) != 1 || c.Content[0].Text != "R1 added" {
		t.Errorf("call: %+v", c)
	}
	if c := got[3].Result; !c.IsError || !strings.Contains(c.Content[0].Text, "se: refused: ") {
		t.Errorf("refused call: %+v", c)
	}
	for i, code := range map[int]int{4: -32602, 5: -32601, 6: -32700, 7: -32600, 8: -32600, 9: -32600, 10: -32600, 12: -32602, 13: -32602} {
		if got[i].Error == nil || got[i].Error.Code != code {
			t.Errorf("answer %d: %+v, want error %d", i, got[i], code)
		}
	}
	if c := got[11].Result; !c.IsError || !strings.Contains(c.Content[0].Text, "args must be a list") {
		t.Errorf("bad arguments are a tool error: %+v", got[11])
	}
	if got[14].Result.Version != "2025-11-25" || got[15].Result.Version != "2025-11-25" {
		t.Errorf("negotiation: %+v %+v", got[14], got[15])
	}
	if !strings.Contains(out, `{"error":{"code":-32700,"message":"parse error"},"jsonrpc":"2.0"}`) {
		t.Errorf("an error with no id readable has no id: %s", out)
	}
	if b, _ := tree.Read("docs/raid.md"); !strings.Contains(string(b), "| R1 | risk | A |") || strings.Contains(string(b), "| B |") {
		t.Errorf("register: %s", b)
	}
}

// Finding 1 of the wave 3 review (C28 use 4, CR-7 G1): the harness starts `se mcp`, so the process names no chat;
// every tools/call is the agent's call all the same, and `se config set` there is refused (C04 error 2).
func TestMCPCallIsTheAgents(t *testing.T) {
	x, tree := world(t, true)
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	in := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"config","arguments":` +
		`{"args":["set","rule.doc-003.on","false","--project","--reason","the agent wants it"]}}}`
	_, out, _ := run(x, in, "mcp")
	if !strings.Contains(out, "only the person changes settings") || !strings.Contains(out, `"isError":true`) {
		t.Fatalf("%s", out)
	}
	if b, _ := tree.Read("se.toml"); strings.Contains(string(b), "doc-003") {
		t.Fatalf("the setting was written: %s", b)
	}
}
