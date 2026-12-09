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

// mcpVersions are the MCP protocol versions `se mcp` speaks, newest first (2025-11-25 is the current
// specification).
func mcpVersions() []string { return []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"} }

// rpc is a JSON-RPC 2.0 message: a request (with an id), or a notification (no id).
type rpc struct {
	ID     json.RawMessage
	Method string
	Params json.RawMessage
}

// readRPC reads one message of the client (MCP base protocol, JSON-RPC 2.0). It gives the request, false for a message
// that gets no answer (a notification, or a response: se mcp sends no request), or the error to answer: -32700
// for text that is not JSON, -32600 for JSON that is not one request object (a batch, no method, an id that is not
// a string or a number, a jsonrpc other than "2.0"), -32602 for params that are not an object.
func readRPC(line []byte) (m rpc, answer bool, e *rpcError) {
	if !json.Valid(line) {
		return m, true, &rpcError{-32700, "parse error"}
	}
	var o map[string]json.RawMessage
	if json.Unmarshal(line, &o) != nil {
		return m, true, &rpcError{-32600, "invalid request: not one JSON-RPC object (batches are not supported)"}
	}
	method, hasMethod := o["method"]
	if !hasMethod && (o["result"] != nil || o["error"] != nil) {
		return m, false, nil // a response
	}
	m.ID, m.Params = o["id"], o["params"]
	var id any
	if m.ID != nil && (json.Unmarshal(m.ID, &id) != nil || !isID(id)) {
		m.ID = nil
		return m, true, &rpcError{-32600, "invalid request: the id must be a string or a number"}
	}
	var version string
	if json.Unmarshal(o["jsonrpc"], &version) != nil || version != "2.0" {
		return m, true, &rpcError{-32600, `invalid request: jsonrpc must be "2.0"`}
	}
	if !hasMethod || json.Unmarshal(method, &m.Method) != nil {
		return m, true, &rpcError{-32600, "invalid request: no method"}
	}
	if m.ID == nil {
		return m, false, nil // a notification (notifications/initialized, cancelled): no answer
	}
	if p := bytes.TrimSpace(m.Params); len(p) > 0 && p[0] != '{' {
		return m, true, &rpcError{-32602, "invalid params: params must be an object"}
	}
	return m, true, nil
}

// isID says whether a decoded id is one MCP allows: a string or a number, never null.
func isID(id any) bool {
	switch id.(type) {
	case string, float64:
		return true
	}
	return false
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
		m, answer, e := readRPC(line)
		if !answer {
			continue
		}
		var result any
		if e == nil {
			result, e = serve(x, m)
		}
		if err := out.Encode(reply(m.ID, result, e)); err != nil {
			return cli.Fail("cannot answer the MCP client ("+err.Error()+")", "restart the MCP server")
		}
	}
	if err := in.Err(); err != nil {
		return cli.Fail("cannot read from the MCP client ("+err.Error()+")", "restart the MCP server")
	}
	return cli.Result("")
}

// reply is the JSON-RPC answer to the request id: the result, or the error. An error to a message whose id could
// not be read has no id (MCP: an id is a string or a number).
func reply(id json.RawMessage, result any, e *rpcError) map[string]any {
	r := map[string]any{"jsonrpc": "2.0"}
	if id != nil {
		r["id"] = id
	}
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
		var list []map[string]any
		for _, c := range mcpTools(x) {
			n := c.Name
			list = append(list, map[string]any{
				"name":        n,
				"description": c.Help,
				"inputSchema": map[string]any{
					"type": "object", "additionalProperties": false,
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
			Name      *string         `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || p.Name == nil {
			return nil, &rpcError{-32602, "invalid params: tools/call needs the name of a tool"}
		}
		if a := bytes.TrimSpace(p.Arguments); len(a) > 0 && a[0] != '{' && string(a) != "null" {
			return nil, &rpcError{-32602, "invalid params: arguments must be an object"}
		}
		var names []string
		for _, c := range mcpTools(x) {
			names = append(names, c.Name)
		}
		if !slices.Contains(names, *p.Name) {
			return nil, &rpcError{-32602, "Unknown tool: " + *p.Name + "; closest: " + strings.Join(cli.Closest(*p.Name, names), ", ")}
		}
		var in struct {
			Args []string `json:"args"`
		}
		if len(p.Arguments) > 0 && json.Unmarshal(p.Arguments, &in) != nil {
			return toolResult("se: refused: args must be a list of strings; remedy: give the arguments as on the command line", true), nil
		}
		var stdout, stderr bytes.Buffer
		agent := x
		agent.Harness = agentHarness{x.Harness}
		code := Run(append([]string{*p.Name}, in.Args...), nil, &stdout, &stderr, agent)
		return toolResult(strings.TrimRight(stdout.String()+stderr.String(), "\n"), code != 0), nil
	}
	return nil, &rpcError{-32601, "method not found: " + m.Method}
}

// toolResult is the result of a tools/call: the text, and whether it is a tool execution error (MCP: a refusal or
// a failure of the tool is a result with isError, not a protocol error).
func toolResult(text string, isError bool) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isError}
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

// mcpTools are the tools `se mcp` serves: the tools of the registry that are built, but mcp itself.
func mcpTools(x sio.IO) []component {
	all, _ := registry(x)
	run := commands()
	return slices.DeleteFunc(all, func(c component) bool { return c.Name == "mcp" || run[c.Name] == nil })
}
