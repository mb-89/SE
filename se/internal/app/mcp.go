package app

import (
	"bufio"
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

// mcpVersions are the MCP protocol versions `se mcp` speaks, newest first.
func mcpVersions() []string { return []string{"2025-06-18", "2025-03-26", "2024-11-05"} }

// rpc is a JSON-RPC 2.0 message: a request (with an id), or a notification (no id).
type rpc struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// rpcError is a JSON-RPC 2.0 error.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// mcp is `se mcp` (C28 use 3): the tools of the registry as an MCP server on stdin and stdout (MCP stdio
// transport: one JSON-RPC 2.0 message per line). It answers initialize, ping, tools/list and tools/call; a call
// runs the command as the agent's `se <tool> <args>` does (C28 use 4) and gives its output. It ends when stdin ends.
func mcp(x sio.IO, args []string, t cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse("se mcp takes no arguments", "se mcp, started by the harness as an MCP server")
	}
	if t.In == nil {
		return cli.Result("")
	}
	in := bufio.NewScanner(t.In)
	in.Buffer(make([]byte, 0, 64*1024), 16<<20)
	out := json.NewEncoder(t.Out)
	out.SetEscapeHTML(false)
	for in.Scan() {
		line := bytes.TrimSpace(in.Bytes())
		if len(line) == 0 {
			continue
		}
		var m rpc
		if err := json.Unmarshal(line, &m); err != nil {
			_ = out.Encode(reply(json.RawMessage("null"), nil, &rpcError{-32700, "parse error"}))
			continue
		}
		if m.ID == nil {
			continue // a notification (notifications/initialized, cancelled): no answer
		}
		result, e := serve(x, m)
		if err := out.Encode(reply(m.ID, result, e)); err != nil {
			return cli.Fail("cannot answer the MCP client ("+err.Error()+")", "restart the MCP server")
		}
	}
	if err := in.Err(); err != nil {
		return cli.Fail("cannot read from the MCP client ("+err.Error()+")", "restart the MCP server")
	}
	return cli.Result("")
}

// reply is the JSON-RPC answer to the request id: the result, or the error.
func reply(id json.RawMessage, result any, e *rpcError) map[string]any {
	r := map[string]any{"jsonrpc": "2.0", "id": id}
	if e != nil {
		r["error"] = e
	} else {
		r["result"] = result
	}
	return r
}

// serve answers one MCP request.
func serve(x sio.IO, m rpc) (any, *rpcError) {
	switch m.Method {
	case "initialize":
		var p struct {
			Version string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &p) // no version asked: the newest
		v := mcpVersions()[0]
		if slices.Contains(mcpVersions(), p.Version) {
			v = p.Version
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "se", "version": state.Version},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		all := commands()
		var list []map[string]any
		for _, n := range mcpTools() {
			list = append(list, map[string]any{
				"name":        n,
				"description": all[n].help,
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{"args": map[string]any{
						"type": "array", "items": map[string]any{"type": "string"},
						"description": "the arguments, as on the command line after se " + n,
					}},
				},
			})
		}
		return map[string]any{"tools": list}, nil
	case "tools/call":
		var p struct {
			Name      string `json:"name"`
			Arguments struct {
				Args []string `json:"args"`
			} `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{-32602, "invalid params: " + err.Error()}
		}
		if !slices.Contains(mcpTools(), p.Name) {
			return nil, &rpcError{-32602, "unknown tool " + p.Name + "; closest: " + strings.Join(cli.Closest(p.Name, mcpTools()), ", ")}
		}
		var stdout, stderr bytes.Buffer
		agent := x
		agent.Harness = agentHarness{x.Harness}
		code := Run(append([]string{p.Name}, p.Arguments.Args...), nil, &stdout, &stderr, agent)
		text := strings.TrimRight(stdout.String()+stderr.String(), "\n")
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": text}},
			"isError": code != 0,
		}, nil
	}
	return nil, &rpcError{-32601, "method not found: " + m.Method}
}

// agentHarness names the agent as the caller of every tools/call (C28 use 4, CR-7 G1): the harness starts
// `se mcp`, so its environment names no chat, but only the agent calls its tools. The agent's limits hold there
// too (C04 error 2).
type agentHarness struct{ sio.Harness }

func (h agentHarness) Caller(env map[string]string) sio.Caller {
	c := h.Harness.Caller(env)
	c.By = "agent"
	return c
}

// mcpTools are the tools `se mcp` serves: the commands that are built, but mcp itself.
func mcpTools() []string {
	all := commands()
	return slices.DeleteFunc(tools(), func(n string) bool { return n == "mcp" || all[n].run == nil })
}
