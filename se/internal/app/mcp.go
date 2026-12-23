package app

import (
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/mcp"
)

// serveMCP is `se mcp` (C28 use 3): the agent tools of the manifests as an MCP server on stdin and stdout (RG1.3).
// se mcp is the server, not a tool. The harness starts it, so the session is the one its environment names. It answers
// no request itself: the daemon's parts do (answers.go), once for every open session.
func serveMCP(x sio.IO, args []string, t cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse(errid.CliUsage, "se mcp takes no arguments", "se mcp, started by the harness as an MCP server")
	}
	if t.In == nil {
		return cli.Result("")
	}
	if s := x.Env[harness.SessionVar]; s != "" && x.Harness.Caller(x.Env).Chat == "" { // the harness names its session
		x.Env = harness.WithChat(x.Env, s) // so a push or a retro of the agent reads the settings of its chat
	}
	line, err := commandLine(x, true)
	if err != nil {
		return cli.Fail(errid.ResolveManifest, err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)")
	}
	s := mcp.Server{Tools: line.Tools, Here: here(x, "mcp"), Used: func(name string) { Used(x, "mcp", name) }, Hub: x.Hub, Clock: x.Clock,
		Session: x.Harness.Starter(x.Env), Version: releases.This()}
	if err := s.Serve(t.In, t.Out); err != nil {
		return cli.Fail(errid.McpFailed, err.Error(), "restart the MCP server")
	}
	return cli.Result("")
}
