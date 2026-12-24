package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
)

// The JSON-RPC 2.0 base of MCP's stdio transport: one message per line. Ported from the old app/mcp.go (M7).

// rpc is a JSON-RPC 2.0 message: a request (with an id), or a notification (no id).
type rpc struct {
	ID     json.RawMessage
	Method string
	Params json.RawMessage
}

// rpcError is a JSON-RPC 2.0 error.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// readRPC reads one message of the client. It gives the request, false for a message that gets no answer (a
// notification, or a response: the server sends no request), or the error to answer: -32700 for text that is not
// JSON, -32600 for JSON that is not one request object (a batch, no method, an id that is not a string or a
// number, a jsonrpc other than "2.0"), -32602 for params that are not an object.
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
	_ = json.Unmarshal(m.ID, &id)
	_, text := id.(string)
	_, number := id.(float64)
	if m.ID != nil && !text && !number { // null too: MCP allows none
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

// lines gives fn each line of r that is not empty, until r ends or fn gives an error.
func lines(r io.Reader, fn func(line []byte) error) error {
	in := bufio.NewReader(r)
	for {
		line, err := in.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			if err := fn(line); err != nil {
				return err
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// reply is the JSON-RPC answer to the request id: the result, or the error. An error to a message whose id could
// not be read has no id.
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
