package chatwords

// Plugin is the name of SE's plugin: Claude Code shows the skills as /se:<word>, the agent as se:se and the MCP server as
// plugin:se:se.
const Plugin = "se"

// Agent gives the name of SE's agent in the harness h: Claude Code names an agent of a plugin <plugin>:<agent>.
func Agent(h string) string {
	if h == "claude" {
		return Plugin + ":se"
	}
	return "se"
}
