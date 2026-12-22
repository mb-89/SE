package app

import (
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/mcp"
	"se/internal/state"
)

// serveMCP is `se mcp` (C28 use 3): the agent tools of the manifests as an MCP server on stdin and stdout (RG1.3).
// se mcp is the server, not a tool. The harness starts it, so the session is the one its environment names. It answers
// no request itself: the daemon's parts do (answers.go), once for every open session.
func serveMCP(x sio.IO, args []string, t cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse("se mcp takes no arguments", "se mcp, started by the harness as an MCP server")
	}
	if t.In == nil {
		return cli.Result("")
	}
	line, err := commandLine(x)
	if err != nil {
		return cli.Fail(err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)")
	}
	s := mcp.Server{Tools: line.Tools, Hub: x.Hub, Clock: x.Clock, Session: x.Harness.Starter(x.Env), Version: state.Version}
	if err := s.Serve(t.In, t.Out); err != nil {
		return cli.Fail(err.Error(), "restart the MCP server")
	}
	return cli.Result("")
}
