// Package mcp is SE's MCP server (RG1.3): the agent's tools, generated from the registry. Each registered tool that
// declares the place tool is the MCP tool Tool.AgentName. Its input schema comes from the tool's inputs. A call
// sends the tool's request on the hub as the instance agent and gives the answer as the tool's text.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"se/internal/agent/agentname"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/resolve"
)

// Instance is the agent's instance in the wiring.
const Instance = agentname.ModuleName

// Versions are the MCP protocol versions the server speaks, newest first.
func Versions() []string { return []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"} }

// Server serves the agent tools of a registry over MCP.
type Server struct {
	// Tools is the registry the agent tools come from.
	Tools *resolve.Registry
	// Here gives the requests that this process answers itself, by name: they need the session's folder or chat.
	Here map[string]cli.Here
	// Used hears the name of each tool that another part answers, for the op log; Here logs its own. nil: nobody.
	Used func(name string)
	// Hub is the machine's hub. nil: this run has none.
	Hub sio.Hub
	// Clock times the progress reports of a hub call (RG1.5). nil: no report.
	Clock resolve.Timer
	// Session is the agent's session (its chat), as the harness names it; "" when it names none.
	Session string
	// Project gives the project that a call of the command words is for, in a folder above several (cli.ActOf). name is the one
	// that the call names, "" for none. A project with no name: the call works where the server stands. nil: the session
	// stands in a project.
	Project func(name string, words []string) (Project, error)
	// Stands is the folder name of the project in which the session stands: a call may name it too, since the hook names the
	// project where the shell is above it. Another project is refused: its sentinel judged the call, and this server works here.
	Stands string
	// Version is SE's version, for serverInfo.
	Version string
}

// Project is a project below the folder of the session, for one call.
type Project struct {
	Name, Why string // Why says why this one, when the call named none
	Here      map[string]cli.Here
	Hub       sio.Hub
}

// projectKey is the argument of each tool that names the project, in a folder above several.
const projectKey = "project"

// of says whether a call of the tool can be for a project.
func of(t resolve.Tool) bool { return cli.OfProject(strings.Fields(t.Name)) }

// above gives the server for one call of t in a folder above several projects, the args without the project, and the line
// that says which project it is.
func (s Server) above(t resolve.Tool, given map[string]any) (Server, map[string]any, string, error) {
	if !of(t) {
		return s, given, "", nil
	}
	name, _ := given[projectKey].(string)
	if s.Project == nil && (name == "" || name != s.Stands) {
		return s, given, "", nil // Args refuses the word
	}
	given = maps.Clone(given)
	delete(given, projectKey)
	if s.Project == nil {
		return s, given, "", nil
	}
	p, err := s.Project(name, strings.Fields(t.Name))
	if err != nil || p.Name == "" {
		return s, given, "", err
	}
	s.Here, s.Hub, s.Project = p.Here, p.Hub, nil
	line := "in " + p.Name
	if p.Why != "" {
		line += ": " + p.Why
	}
	return s, given, line, nil
}

// Serve reads the client's messages from in, one per line (MCP stdio transport), and writes the answers to out,
// until in ends. A method the server does not know gets -32601, and the session goes on (M6, SP12).
func (s Server) Serve(in io.Reader, out io.Writer) error {
	read := bufio.NewReaderSize(in, 64*1024) // no limit for a line: the harness starts the server once, so a long message must not end it
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	for {
		line, err := read.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			if err := s.answer(line, enc); err != nil {
				return fmt.Errorf("cannot answer the MCP client: %w", err)
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("cannot read from the MCP client: %w", err)
		}
	}
}

// answer answers one message of the client. A message at which SE breaks gets an error, and the next one its answer.
func (s Server) answer(line []byte, enc *json.Encoder) error {
	m, answer, e := readRPC(line)
	if !answer {
		return nil
	}
	var result any
	if e == nil {
		if broke := host.Caught(func() { result, e = s.serve(m, func(n any) error { return enc.Encode(n) }) }); broke != nil {
			result, e = nil, &rpcError{-32603, "internal error: SE broke at this request: " + broke.Error()}
		}
	}
	return enc.Encode(reply(m.ID, result, e))
}

// caught runs op, which can run in a goroutine of its own, and gives a panic of it as its error.
func caught(op func() error) error {
	var err error
	if broke := host.Caught(func() { err = op() }); broke != nil {
		return fmt.Errorf("SE broke at this call: %w", broke)
	}
	return err
}

// serve answers one request.
// notify sends a notification to the client (RG1.5: notifications/progress).
func (s Server) serve(m rpc, notify func(any) error) (any, *rpcError) {
	switch m.Method {
	case "initialize":
		var p struct {
			Version string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &p) // no version asked: the newest
		v := Versions()[0]
		if slices.Contains(Versions(), p.Version) {
			v = p.Version
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": true}},
			"serverInfo":      map[string]any{"name": "se", "version": s.Version},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		list := []map[string]any{}
		for _, t := range s.Tools.In(resolve.PlaceTool) {
			schema := Schema(t)
			if s.Project != nil && of(t) {
				schema["properties"].(map[string]any)[projectKey] = map[string]any{"type": "string",
					"description": "the folder of the project that this is for; without it, the project in which this session worked last"}
			}
			list = append(list, map[string]any{"name": t.AgentName(), "description": Description(t), "inputSchema": schema})
		}
		return map[string]any{"tools": list}, nil
	case "tools/call":
		var p struct {
			Name      *string         `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Meta      struct {
				ProgressToken any `json:"progressToken"`
			} `json:"_meta"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || p.Name == nil {
			return nil, &rpcError{-32602, "invalid params: tools/call needs the name of a tool"}
		}
		var args map[string]any
		if a := bytes.TrimSpace(p.Arguments); len(a) > 0 && json.Unmarshal(a, &args) != nil {
			return nil, &rpcError{-32602, "invalid params: arguments must be an object"}
		}
		t, ok := s.Tools.Agent(*p.Name)
		if !ok || !t.In(resolve.PlaceTool) {
			return nil, &rpcError{-32602, "Unknown tool: " + *p.Name + "; the tools are " + strings.Join(s.names(), ", ")}
		}
		report := func(time.Duration) {}
		if tok := p.Meta.ProgressToken; tok != nil { // MCP: progress only for a call that gave a token (RG1.5)
			report = func(d time.Duration) {
				_ = notify(map[string]any{"jsonrpc": "2.0", "method": "notifications/progress", "params": map[string]any{
					"progressToken": tok, "progress": d.Seconds(), "message": fmt.Sprintf("%s, %d s", t.AgentName(), int(d.Seconds()))}})
			}
		}
		return s.call(t, args, report), nil
	}
	return nil, &rpcError{-32601, "method not found: " + m.Method}
}

// names gives the agent names of the tools.
func (s Server) names() []string {
	var out []string
	for _, t := range s.Tools.In(resolve.PlaceTool) {
		out = append(out, t.AgentName())
	}
	return out
}

// call runs a tools/call: it checks the arguments, sends the request as the agent and gives the answer (M3 to M5).
func (s Server) call(t resolve.Tool, given map[string]any, report func(time.Duration)) map[string]any {
	s, given, in, err := s.above(t, given)
	if err != nil {
		return result(cli.RefusedLine(err), true)
	}
	args, fixes, err := Args(t, given)
	if err != nil {
		return result(cli.RefusedLine(err), true)
	}
	var lines []string
	if in != "" {
		lines = append(lines, in)
	}
	for _, f := range fixes { // the corrections come first in the text (C43 use 9, F33)
		lines = append(lines, f.Line())
	}
	maps.Copy(args, t.Fixed)
	if here := s.Here[t.Request]; here != nil {
		var out strings.Builder
		var a cli.Answer
		if err := resolve.Progress(s.Clock, report, func() error {
			return caught(func() error { a = here(args, cli.Term{Out: &out}); return nil })
		}); err != nil {
			return result(cli.RefusedLine(err), true)
		}
		a.Write(t.AgentName(), &out, &out)
		return result(strings.Join(append(lines, strings.TrimSuffix(out.String(), "\n")), "\n"), a.Kind != cli.Done)
	}
	if t.Request == "" {
		return result(cli.NotBuiltLine(t), true)
	}
	if s.Used != nil {
		s.Used(t.Name)
	}
	if s.Hub == nil {
		return result(cli.RefusedLine(msg.Refuse(errid.HubNone, "no hub in this run",
			"the tool "+t.AgentName()+" asks the hub of the machine",
			"start se mcp from the se binary, which starts the hub")), true)
	}
	p, err := s.Hub.Port(Instance)
	if err != nil {
		return result(cli.RefusedLine(err), true)
	}
	var ms []msg.Message
	err = resolve.Progress(s.Clock, report, func() (err error) {
		ms, err = p.Call(t.Request, &msg.Request{Kind: t.Request, Args: args, Actor: "agent", Session: s.Session})
		return err
	})
	if err != nil {
		return result(cli.RefusedLine(err), true)
	}
	refused := false
	ms, more := cli.Fold(ms)
	for _, m := range ms {
		if v, ok := m.(*msg.Verdict); ok && cli.Warning(v) != "" { // the call went through: the text says why to take care (PS3.6 V2)
			lines = append(lines, cli.Warning(v))
			continue
		}
		if v, ok := m.(*msg.Verdict); ok && !v.Allow {
			refused = true
			lines = append(lines, cli.VerdictLine(v))
			continue
		}
		if txt := cli.Show(m); txt != "" {
			lines = append(lines, txt)
		}
	}
	if more != "" {
		lines = append(lines, more)
	}
	return result(strings.Join(lines, "\n"), refused)
}

// result is the result of a tools/call: the text, and whether it is a tool error (MCP: a refusal or a failure of
// the tool is a result with isError, not a protocol error).
func result(text string, isError bool) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isError}
}

// Description gives the MCP description of a tool: its purpose, its help, and what it does for the agent.
func Description(t resolve.Tool) string {
	parts := []string{t.Purpose + "."}
	if t.Help != "" {
		parts = append(parts, t.Help)
	}
	if s := t.Places[resolve.PlaceTool]; s != "" {
		parts = append(parts, "For the agent: "+s+".")
	}
	return strings.Join(parts, " ")
}

// key gives the args key of an input: its name with _ for - (RG1.2 L4).
func key(in resolve.Input) string { return strings.ReplaceAll(in.Name, "-", "_") }

// jsonTypes give the JSON schema type of each input type; any has none.
func jsonTypes() map[string]string {
	return map[string]string{"text": "string", "int": "integer", "number": "number", "bool": "boolean", "list": "array"}
}

// Schema gives the MCP input schema of a tool, generated from its inputs (M2): one property per input, by its args
// key, with its type, its values, its default and its help.
func Schema(t resolve.Tool) map[string]any {
	props := map[string]any{}
	var required []string
	for _, in := range t.Inputs {
		p := map[string]any{"description": in.Help}
		if typ, ok := jsonTypes()[in.Type]; ok {
			p["type"] = typ
		}
		if in.Type == "list" {
			p["items"] = map[string]any{"type": "string"}
		}
		if len(in.Values) > 0 {
			p["enum"] = slices.Clone(in.Values)
		}
		if in.Default != nil {
			p["default"] = in.Default
		}
		props[key(in)] = p
		if in.Required {
			required = append(required, key(in))
		}
	}
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

// Args checks the arguments of a call against the tool's inputs and gives the request's args: an unknown name, a
// wrong type, a value not among the input's values and a missing required input are refused (Q5); a default fills
// an input not given (M3). An argument name or a value of an input with values that has one certain reading is
// corrected, and the corrections come back (RG1.4); two readings are refused, naming both.
func Args(t resolve.Tool, given map[string]any) (map[string]any, []resolve.Correction, error) {
	bad := func(cause string) error {
		return msg.Refuse(errid.McpArgsInvalid, cause, "the arguments of the input schema of "+t.AgentName(),
			"call "+t.AgentName()+" with the arguments its schema lists")
	}
	byKey := map[string]resolve.Input{}
	for _, in := range t.Inputs {
		byKey[key(in)] = in
	}
	names := slices.Sorted(maps.Keys(given))
	keys := slices.Sorted(maps.Keys(byKey))
	args := map[string]any{}
	var fixes []resolve.Correction
	for _, k := range names {
		v := given[k]
		in, ok := byKey[k]
		if !ok {
			found := resolve.Readings(k, keys)
			if len(found) > 1 {
				return nil, nil, bad(k + " " + resolve.Ambiguous(found) + "; write it in full")
			}
			if in, ok = byKey[first(found)]; !ok {
				return nil, nil, bad(t.AgentName() + " has no input " + k)
			}
			if _, twice := given[key(in)]; twice {
				return nil, nil, bad(k + " and " + key(in) + " are the same input")
			}
			fixes = append(fixes, resolve.Correction{From: k, To: key(in)})
		}
		if s, ok := v.(string); ok && in.Type == "text" && len(in.Values) > 0 {
			switch found := resolve.Readings(s, in.Values); {
			case len(found) > 1:
				return nil, nil, bad(fmt.Sprintf("%s %q %s; write it in full", key(in), s, resolve.Ambiguous(found)))
			case len(found) == 1 && found[0] != s:
				fixes = append(fixes, resolve.Correction{Input: key(in), From: s, To: found[0]})
				v = found[0]
			}
		}
		v, err := value(in, v)
		if err != nil {
			return nil, nil, bad(key(in) + " " + err.Error())
		}
		args[key(in)] = v
	}
	for _, in := range t.Inputs {
		_, ok := args[key(in)]
		switch {
		case !ok && in.Default != nil:
			args[key(in)] = in.Default
		case !ok && in.Required:
			return nil, nil, bad(t.AgentName() + " needs " + key(in))
		}
	}
	return args, fixes, nil
}

// first gives the first word, or "".
func first(words []string) string {
	if len(words) == 0 {
		return ""
	}
	return words[0]
}

// value checks one argument against its input's type and values.
func value(in resolve.Input, v any) (any, error) {
	switch in.Type {
	case "text":
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("takes a text, not %v", v)
		}
		if len(in.Values) > 0 && !slices.Contains(in.Values, s) {
			return nil, fmt.Errorf("takes one of %s, not %q", strings.Join(in.Values, ", "), s)
		}
		return s, nil
	case "int":
		n, ok := v.(float64)
		if !ok || n != math.Trunc(n) {
			return nil, fmt.Errorf("takes a whole number, not %v", v)
		}
		return int(n), nil
	case "number":
		n, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("takes a number, not %v", v)
		}
		return n, nil
	case "bool":
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("takes true or false, not %v", v)
		}
		return b, nil
	case "list":
		l, ok := v.([]any)
		if ok {
			for _, x := range l {
				if _, ok = x.(string); !ok {
					break
				}
			}
		}
		if !ok {
			return nil, fmt.Errorf("takes a list of texts, not %v", v)
		}
		return l, nil
	}
	return v, nil
}
