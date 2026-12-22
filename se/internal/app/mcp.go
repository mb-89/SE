package app

import (
	"slices"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/mcp"
	"se/internal/state"
)

// serveMCP is `se mcp` (C28 use 3): the agent tools of the manifests as an MCP server on stdin and stdout (RG1.3).
// se mcp is the server, not a tool. The harness starts it, so the session is the chat its environment names.
func serveMCP(x sio.IO, args []string, t cli.Term) cli.Answer {
	return mcpWith(x, args, t, realPlanHost)
}

// mcpWith is serveMCP with the forge door of plan/publish given.
func mcpWith(x sio.IO, args []string, t cli.Term, host planHost) cli.Answer {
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
	answered, stop, err := serveWork(x, host)
	if err != nil {
		return cli.Fail(err.Error(), "restart the MCP server; if it fails again, check that the hub runs")
	}
	defer stop()
	cockpit, stopCockpit, err := serveCockpit(x)
	if err != nil {
		return cli.Fail(err.Error(), "restart the MCP server; if it fails again, check that the hub runs")
	}
	defer stopCockpit()
	made, stopNew, err := serveNew(x)
	if err != nil {
		return cli.Fail(err.Error(), "restart the MCP server; if it fails again, check that the hub runs")
	}
	defer stopNew()
	helps, stopHelp, err := serveHelp(x)
	if err != nil {
		return cli.Fail(err.Error(), "restart the MCP server; if it fails again, check that the hub runs")
	}
	defer stopHelp()
	answered = slices.Concat(answered, made, cockpit, helps, documentRequests(x), idRequests(x), settingRequests(x))
	s := mcp.Server{Tools: line.Tools, Answered: answeredBy(answered), Hub: x.Hub, Clock: x.Clock, Session: x.Harness.Caller(x.Env).Chat,
		Version: state.Version}
	if err := s.Serve(t.In, t.Out); err != nil {
		return cli.Fail(err.Error(), "restart the MCP server")
	}
	return cli.Result("")
}
