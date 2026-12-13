// Command acpspike is the SP12 spike client. It drives an ACP agent over stdio
// JSON-RPC (no SDK). The same binary is also a stub MCP server (-mcp) and a
// hook logger (-hook). Spike code: it may be thrown away.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var t0 = time.Now()

func stamp() string { return fmt.Sprintf("%8.3f", time.Since(t0).Seconds()) }

func main() {
	mcp := flag.Bool("mcp", false, "run as a stub MCP server on stdio")
	hook := flag.String("hook", "", "run as a hook logger; append to this file")
	agent := flag.String("agent", "claude-agent-acp", "agent command (space separated)")
	cwd := flag.String("cwd", ".", "session working directory")
	mode := flag.String("mode", "default", "mode to set after session/new; empty: keep")
	answer := flag.String("answer", "allow", "allow or reject permission requests")
	mcpCmd := flag.String("mcpcmd", "", "path of the stub MCP server binary; empty: none")
	linger := flag.Duration("linger", 0, "wait this long after session/close before closing stdin")
	prompts := flag.String("prompts", "Reply with the single word: ok", "prompts, separated by |||")
	flag.Parse()
	switch {
	case *mcp:
		runMCP()
	case *hook != "":
		runHook(*hook)
	default:
		os.Exit(runClient(*agent, *cwd, *mode, *answer, *mcpCmd, strings.Split(*prompts, "|||"), *linger))
	}
}

// ---- hook logger ----

func runHook(path string) {
	b, _ := io.ReadAll(os.Stdin)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		os.Exit(0)
	}
	defer f.Close()
	fmt.Fprintf(f, "%d %v %v\n", time.Now().UnixMilli(), m["hook_event_name"], m["tool_name"])
}

// ---- stub MCP server ----

func runMCP() {
	log, _ := os.OpenFile(os.Getenv("SPIKE_MCP_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<24)
	out := json.NewEncoder(os.Stdout)
	for in.Scan() {
		var req map[string]any
		if json.Unmarshal(in.Bytes(), &req) != nil {
			continue
		}
		method, _ := req["method"].(string)
		if log != nil {
			fmt.Fprintf(log, "%d %s\n", time.Now().UnixMilli(), method)
		}
		id, ok := req["id"]
		if !ok {
			continue
		}
		var res any
		switch method {
		case "initialize":
			res = map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{"name": "se", "version": "0"}}
		case "tools/list":
			res = map[string]any{"tools": []any{map[string]any{"name": "se_ping", "description": "Answers pong.",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}}}}
		case "tools/call":
			res = map[string]any{"content": []any{map[string]any{"type": "text", "text": "pong"}}}
		default:
			res = map[string]any{}
		}
		_ = out.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": res})
	}
}

// ---- ACP client ----

type conn struct {
	w       io.Writer
	mu      sync.Mutex
	next    int
	pending map[int]chan json.RawMessage
	answer  string
	perms   int
}

func (c *conn) send(v any) {
	b, _ := json.Marshal(v)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.w.Write(append(b, '\n'))
}

func (c *conn) call(method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	c.next++
	id := c.next
	ch := make(chan json.RawMessage, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	select {
	case r := <-ch:
		var env struct {
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		_ = json.Unmarshal(r, &env)
		if env.Error != nil {
			return nil, fmt.Errorf("%s: %s", method, env.Error)
		}
		return env.Result, nil
	case <-time.After(180 * time.Second):
		return nil, fmt.Errorf("%s: timeout", method)
	}
}

func (c *conn) read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		line := append([]byte(nil), sc.Bytes()...)
		var m struct {
			ID     *json.RawMessage `json:"id"`
			Method string           `json:"method"`
			Params json.RawMessage  `json:"params"`
		}
		if json.Unmarshal(line, &m) != nil {
			fmt.Printf("%s ?? %s\n", stamp(), trunc(string(line), 200))
			continue
		}
		switch {
		case m.Method == "" && m.ID != nil: // response
			var id int
			_ = json.Unmarshal(*m.ID, &id)
			c.mu.Lock()
			ch := c.pending[id]
			delete(c.pending, id)
			c.mu.Unlock()
			if ch != nil {
				ch <- line
			}
		case m.Method == "session/update":
			var p struct {
				Update map[string]any `json:"update"`
			}
			_ = json.Unmarshal(m.Params, &p)
			kind, _ := p.Update["sessionUpdate"].(string)
			detail := ""
			switch kind {
			case "agent_message_chunk":
				if ct, ok := p.Update["content"].(map[string]any); ok {
					detail = fmt.Sprint(ct["text"])
				}
			case "tool_call", "tool_call_update":
				detail = fmt.Sprintf("%v %v %v", p.Update["toolCallId"], p.Update["title"], p.Update["status"])
			case "current_mode_update":
				detail = fmt.Sprint(p.Update["currentModeId"])
			}
			if kind != "agent_thought_chunk" {
				fmt.Printf("%s update %s %s\n", stamp(), kind, trunc(detail, 120))
			}
		case m.ID != nil: // request from the agent
			c.handleRequest(*m.ID, m.Method, m.Params)
		default:
			fmt.Printf("%s notify %s %s\n", stamp(), m.Method, trunc(string(m.Params), 200))
		}
	}
}

func (c *conn) handleRequest(id json.RawMessage, method string, params json.RawMessage) {
	switch method {
	case "session/request_permission":
		c.perms++
		var p struct {
			ToolCall map[string]any `json:"toolCall"`
			Options  []struct {
				OptionID string `json:"optionId"`
				Kind     string `json:"kind"`
			} `json:"options"`
		}
		_ = json.Unmarshal(params, &p)
		kinds := []string{}
		pick := ""
		for _, o := range p.Options {
			kinds = append(kinds, o.Kind)
			if (c.answer == "allow" && o.Kind == "allow_once") || (c.answer == "reject" && o.Kind == "reject_once") {
				pick = o.OptionID
			}
		}
		fmt.Printf("%s PERMISSION %v options=%v -> %s\n", stamp(), p.ToolCall["title"], kinds, c.answer)
		c.send(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{
			"outcome": map[string]any{"outcome": "selected", "optionId": pick}}})
	case "fs/read_text_file":
		var p struct{ Path string }
		_ = json.Unmarshal(params, &p)
		b, err := os.ReadFile(p.Path)
		if err != nil {
			c.send(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": -32000, "message": err.Error()}})
			return
		}
		c.send(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"content": string(b)}})
	case "fs/write_text_file":
		var p struct{ Path, Content string }
		_ = json.Unmarshal(params, &p)
		_ = os.WriteFile(p.Path, []byte(p.Content), 0o644)
		c.send(map[string]any{"jsonrpc": "2.0", "id": id, "result": nil})
	default:
		fmt.Printf("%s request %s (unanswered: method not found)\n", stamp(), method)
		c.send(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": -32601, "message": "method not found"}})
	}
}

func trunc(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func runClient(agent, cwd, mode, answer, mcpCmd string, prompts []string, linger time.Duration) int {
	parts := strings.Fields(agent)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stderr = os.Stderr
	cmd.Dir = cwd
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		fmt.Println("start:", err)
		return 1
	}
	defer func() { _ = cmd.Process.Kill() }()
	c := &conn{w: stdin, pending: map[int]chan json.RawMessage{}, answer: answer}
	go c.read(stdout)

	r, err := c.call("initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{
		"fs": map[string]any{"readTextFile": true, "writeTextFile": true}, "terminal": false}})
	if err != nil {
		fmt.Println("ERROR", err)
		return 1
	}
	fmt.Printf("%s initialize %s\n", stamp(), trunc(string(r), 600))

	servers := []any{}
	if mcpCmd != "" {
		servers = append(servers, map[string]any{"name": "se", "command": mcpCmd, "args": []string{"-mcp"},
			"env": []any{map[string]any{"name": "SPIKE_MCP_LOG", "value": os.Getenv("SPIKE_MCP_LOG")}}})
	}
	r, err = c.call("session/new", map[string]any{"cwd": cwd, "mcpServers": servers})
	if err != nil {
		fmt.Println("ERROR", err)
		return 1
	}
	var sn struct {
		SessionID string `json:"sessionId"`
		Modes     struct {
			CurrentModeID  string `json:"currentModeId"`
			AvailableModes []struct {
				ID string `json:"id"`
			} `json:"availableModes"`
		} `json:"modes"`
	}
	_ = json.Unmarshal(r, &sn)
	ids := []string{}
	for _, m := range sn.Modes.AvailableModes {
		ids = append(ids, m.ID)
	}
	fmt.Printf("%s session/new id=%s mode=%s available=%v\n", stamp(), sn.SessionID, sn.Modes.CurrentModeID, ids)
	if mode != "" {
		if _, err := c.call("session/set_mode", map[string]any{"sessionId": sn.SessionID, "modeId": mode}); err != nil {
			fmt.Println("ERROR", err)
		} else {
			fmt.Printf("%s set_mode %s ok\n", stamp(), mode)
		}
	}
	for i, p := range prompts {
		start := time.Now()
		fmt.Printf("%s PROMPT %d: %s\n", stamp(), i, trunc(p, 100))
		r, err := c.call("session/prompt", map[string]any{"sessionId": sn.SessionID,
			"prompt": []any{map[string]any{"type": "text", "text": p}}})
		if err != nil {
			fmt.Println("ERROR", err)
			return 1
		}
		fmt.Printf("%s TURN %d done in %.2fs: %s\n", stamp(), i, time.Since(start).Seconds(), trunc(string(r), 200))
	}
	fmt.Printf("%s permissions asked: %d\n", stamp(), c.perms)
	if _, err := c.call("session/close", map[string]any{"sessionId": sn.SessionID}); err != nil {
		fmt.Println("close:", err)
	} else {
		fmt.Printf("%s session/close ok\n", stamp())
	}
	time.Sleep(linger)
	stdin.Close()
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	select {
	case <-done:
		fmt.Printf("%s agent exited on stdin close\n", stamp())
	case <-time.After(10 * time.Second):
		fmt.Printf("%s agent still running 10 s after stdin close\n", stamp())
	}
	return 0
}
