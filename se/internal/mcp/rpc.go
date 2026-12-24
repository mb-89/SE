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
// number, a jsonrpc other than "2.0", a message that is too long), -32602 for params that are not an object.
func readRPC(line []byte) (m rpc, answer bool, e *rpcError) {
	var o map[string]json.RawMessage
	if len(line) > maxLine {
		return m, true, &rpcError{-32600, "invalid request: the message is longer than 16 MB"}
	}
	if !json.Valid(line) {
		return m, true, &rpcError{-32700, "parse error"}
	}
	if json.Unmarshal(line, &o) != nil {
		return m, true, &rpcError{-32600, "invalid request: not one JSON-RPC object (batches are not supported)"}
	}
	method, hasMethod := o["method"]
	m.ID, m.Params = o["id"], o["params"]
	var id any
	badID := m.ID != nil && (json.Unmarshal(m.ID, &id) != nil || !is[string](id) && !is[float64](id)) // null is no id in MCP
	if badID {
		m.ID = nil
	}
	var version, why string
	switch p := bytes.TrimSpace(m.Params); {
	case !hasMethod && (o["result"] != nil || o["error"] != nil):
		return m, false, nil // a response
	case badID:
		why = "the id must be a string or a number"
	case json.Unmarshal(o["jsonrpc"], &version) != nil || version != "2.0":
		why = `jsonrpc must be "2.0"`
	case !hasMethod || json.Unmarshal(method, &m.Method) != nil:
		why = "no method"
	case m.ID == nil:
		return m, false, nil // a notification (notifications/initialized, cancelled): no answer
	case len(p) > 0 && p[0] != '{':
		return m, true, &rpcError{-32602, "invalid params: params must be an object"}
	default:
		return m, true, nil
	}
	return m, true, &rpcError{-32600, "invalid request: " + why}
}

// maxLine bounds one message of the client.
const maxLine = 16 << 20

// lines gives fn each line of r that is not empty, until r ends or fn gives an error. Of a line longer than most it gives the start, which
// is longer than most too, and goes on with the next one; most 0: each line is whole.
func lines(r io.Reader, most int, fn func(line []byte) error) error {
	in := bufio.NewReader(r)
	var line []byte
	for {
		part, err := in.ReadSlice('\n')
		if most == 0 || len(line) <= most {
			line = append(line, part...)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if line = bytes.TrimSpace(line); len(line) > 0 {
			if err := fn(line); err != nil {
				return err
			}
		}
		if line = nil; err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// reply is the JSON-RPC answer to the request ID: the result, or the error. An error to a message whose id could
// not be read has no id.
type reply struct {
	Error   *rpcError       `json:"error,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
	JSONRPC string          `json:"jsonrpc"`
	Result  any             `json:"result,omitempty"`
}
