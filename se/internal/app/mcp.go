package app

import (
	"slices"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/mcp"
	"se/internal/msg"
	"se/internal/state"
)

// projectOf gives the project of a call of the agent in the folder of x, above several: the one called name, else the one
// that pick gives. open keeps those that a call opened: each has one hub for the session.
func projectOf(x sio.IO, name string, open map[string]mcp.Project) (mcp.Project, error) {
	all, why := sio.ProjectsBelow(x.Files), "" // read at each call: the agent can make a project
	is := func(c sio.Checkout) bool { return c.Name == name }
	if name == "" {
		name, why = pick(x, all)
	}
	if len(all) == 0 {
		return mcp.Project{}, msg.Refuse(errid.CliProjectWhich, "this folder has no project any more", "", "make one: se new <name>")
	}
	if !slices.ContainsFunc(all, is) {
		return mcp.Project{}, msg.Refuse(errid.CliProjectWhich, "this folder has the projects "+sio.Names(all)+", and the tool is for one of them", "",
			"call the tool again with project: "+all[0].Name+", or the name of the one you mean")
	}
	p, ok := open[name]
	if !ok {
		y := x.At(x.Path(name))
		y.Env = x.Env
		p = mcp.Project{Name: name, Here: here(y, "mcp"), Hub: y.Hub}
		open[name] = p
	}
	p.Why = why
	return p, nil
}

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
	line, err := commandLine(x)
	if err != nil {
		return cli.Fail(errid.ResolveManifest, err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)")
	}
	s := mcp.Server{Tools: line.Tools, Here: here(x, "mcp"), Hub: x.Hub, Clock: x.Clock,
		Session: x.Harness.Starter(x.Env), Version: releases.This()}
	if x.At != nil && x.Files != nil && !state.InRepo(x.VCS) {
		open := map[string]mcp.Project{}
		defer func() {
			for _, p := range open {
				if p.Hub != nil {
					p.Hub.Close()
				}
			}
		}()
		if slices.ContainsFunc(sio.ProjectsBelow(x.Files), func(c sio.Checkout) bool { return c.SE }) {
			s.Project = func(name string) (mcp.Project, error) { return projectOf(x, name, open) }
		}
	}
	if err := s.Serve(t.In, t.Out); err != nil {
		return cli.Fail(errid.McpFailed, err.Error(), "restart the MCP server")
	}
	return cli.Result("")
}
