package app

import (
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/gate/behind"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness/chatwords"
	"se/internal/io/releases"
	"se/internal/mcp"
	"se/internal/msg"
	"se/internal/state"
)

// projectOf gives the project of a call of the agent for the command words, in the folder of x above several: the one called
// name, as the call or the hook says, else the one that cli.ActOf gives with no memory of the session. open keeps those that a
// call opened: each has one hub for the session.
func projectOf(x sio.IO, ts Tests, name string, words []string, open map[string]mcp.Project) (mcp.Project, error) {
	if name != "" {
		words = slices.Concat([]string{cli.InOption, name}, words)
	}
	act := cli.ActOf(words, x.Dir, sio.ProjectsBelow(x.Files), "", files.Same) // read at each call: the agent can make a project
	switch {
	case act.Ask || len(act.Projects) > 1:
		return mcp.Project{}, msg.Refuse(errid.CliProjectWhich, "this folder has the projects "+strings.Join(act.Projects, ", ")+", and the tool is for one of them", "",
			"call the tool again with project: "+act.Projects[0]+", or the name of the one you mean")
	case len(act.Projects) == 0:
		return mcp.Project{}, nil
	}
	name = act.Projects[0]
	p, ok := open[name]
	if !ok {
		y := x.At(x.Path(name))
		y.Env = x.Env
		p = mcp.Project{Name: name, Here: here(y, ts, "mcp"), Hub: y.Hub}
		open[name] = p
	}
	p.Why = act.Why
	return p, nil
}

// serveMCP is `se mcp` (C28 use 3): the agent tools of the manifests as an MCP server on stdin and stdout (RG1.3).
// se mcp is the server, not a tool. The harness starts it, so the session is the one its environment names. It answers
// no request itself: the daemon's parts do (answers.go), once for every open session.
func serveMCP(x sio.IO, ts Tests, args []string, t cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse(errid.CliUsage, "se mcp takes no arguments", "se mcp, started by the harness as an MCP server")
	}
	if t.In == nil {
		return cli.Result("")
	}
	if s := x.Env[chatwords.SessionVar]; s != "" && x.Harness.Caller(x.Env).Chat == "" { // the harness names its session
		x.Env = chatwords.WithChat(x.Env, s) // so a push or a retro of the agent reads the settings of its chat
	} else if s == "" { // the server is never the person's, also where the harness names no session
		x.Env = maps.Clone(x.Env)
		if x.Env == nil {
			x.Env = map[string]string{}
		}
		x.Env[sio.Marks()[1]] = "1"
	}
	line, err := commandLine(x, ts, true)
	if err != nil {
		return cli.Fail(errid.ResolveManifest, err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)")
	}
	s := mcp.Server{Tools: line.Tools, Here: here(x, ts, "mcp"), Used: func(name string) { Used(x, "mcp", name) }, Hub: x.Hub, Clock: x.Clock,
		Session: x.Harness.Starter(x.Env), Version: releases.This()}
	if v, ok := behind.As[interface{ Top() string }](x.VCS, behind.Call{Thing: "vcs", Name: "Top"}); ok && state.InRepo(x.VCS) {
		s.Stands = path.Base(filepath.ToSlash(v.Top()))
	}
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
			s.Project = func(name string, words []string) (mcp.Project, error) { return projectOf(x, ts, name, words, open) }
		}
	}
	if err := s.Serve(t.In, t.Out); err != nil {
		return cli.Fail(errid.McpFailed, err.Error(), "restart the MCP server")
	}
	return cli.Result("")
}
