package app

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// C28 use 3, RG1.3: `se mcp` serves the agent tools of the manifests over MCP, not the old commands. A call whose
// element is not built gives the not-built refusal as a tool error. The protocol is tested in internal/mcp.
func TestMCP(t *testing.T) {
	x, _ := world(t, true)
	defer answering(t, x, nil)()
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":0,"method":"server/discover"}`,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"se_push","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"raid","arguments":{"args":["add","risk","A"]}}}`,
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
	if len(got) != 5 {
		t.Fatalf("want 5 answers: %s", out)
	}
	if got[0].Error == nil || got[0].Error.Code != -32601 || got[1].Result.Version != "2025-03-26" {
		t.Errorf("discover, then initialize: %s", out)
	}
	var names []string
	for _, tl := range got[2].Result.Tools {
		names = append(names, tl.Name)
	}
	if !slices.Contains(names, "se_cfg_set") || !slices.Contains(names, "se_push") || slices.Contains(names, "raid") ||
		slices.Contains(names, "checkpoint") || slices.Contains(names, "se_mcp") || slices.Contains(names, "se_status") {
		t.Errorf("tools: %v", names)
	}
	if c := got[3].Result; !c.IsError || !strings.Contains(c.Content[0].Text, "has no remote") {
		t.Errorf("se_push (the Work module answers; this project has no remote): %+v", c)
	}
	if got[4].Error == nil || got[4].Error.Code != -32602 {
		t.Errorf("an old command is no tool: %+v", got[4])
	}
}
