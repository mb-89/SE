package app

import (
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/mcp"
	"se/internal/msg"
	"se/internal/state"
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
	line, err := commandLine(x)
	if err != nil {
		return cli.Fail(errid.ResolveManifest, err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)")
	}
	s := mcp.Server{Tools: line.Tools, Here: here(x, "mcp"), First: looks(x), Hub: x.Hub, Clock: x.Clock,
		Session: x.Harness.Starter(x.Env), Version: state.Version, Of: hubOf(x)}
	if err := s.Serve(t.In, t.Out); err != nil {
		return cli.Fail(errid.McpFailed, err.Error(), "restart the MCP server")
	}
	return cli.Result("")
}

// hubOf gives the hub of the project that a request on the settings is for. A session in a folder above projects has no
// project of its own: with one project there it is that one, and with several the agent names it by the folder in which
// it runs the command.
func hubOf(x sio.IO) func(request string) (sio.Hub, error) {
	at := map[string]sio.Hub{}
	return func(request string) (sio.Hub, error) {
		if !strings.HasPrefix(request, "cfg/") || x.At == nil || x.Files == nil || state.InRepo(x.VCS) {
			return x.Hub, nil
		}
		var ps []string // the SE projects; one that se-flow manages alone has no settings of SE
		for _, c := range projectsBelow(x.Files) {
			if c.SE {
				ps = append(ps, c.Name)
			}
		}
		if len(ps) == 0 {
			return x.Hub, nil
		}
		if len(ps) > 1 {
			return nil, msg.Refuse(errid.SettingsNoProject, "this folder is above several SE projects: "+strings.Join(ps, ", "),
				"a setting is one of a project", "run it in the folder of the one that is meant: cd "+ps[0]+" && se "+strings.ReplaceAll(request, "/", " ")+" ...")
		}
		if at[ps[0]] == nil {
			at[ps[0]] = x.At(x.Path(ps[0])).Hub
		}
		return at[ps[0]], nil
	}
}
