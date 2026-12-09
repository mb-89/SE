package app

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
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
	if len(got) != 7 {
		t.Fatalf("want 7 answers (no answer to the notification): %s", out)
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
	for i, code := range map[int]int{4: -32602, 5: -32601, 6: -32700} {
		if got[i].Error == nil || got[i].Error.Code != code {
			t.Errorf("answer %d: %+v, want error %d", i, got[i], code)
		}
	}
	if b, _ := tree.Read("docs/raid.md"); !strings.Contains(string(b), "| R1 | risk | A |") || strings.Contains(string(b), "| B |") {
		t.Errorf("register: %s", b)
	}
}
