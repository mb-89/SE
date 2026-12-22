package shell

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// hubAPI is an address of GitHub's API: a call to it counts against the limit of the account. A git push or a web page does not.
	hubAPI = regexp.MustCompile(`^(?:https?://)?(?:[^/@]+@)?(?:api|uploads)\.github\.com(?:[/:]|$)`)
	// hubTool is a tool of an MCP server that asks GitHub: by the name of the server, or by a name that only GitHub's has.
	hubTool = regexp.MustCompile(`(?i)^mcp__(?:.*github.*__.+|.+__(?:issue_read|issue_write|pull_request_.+|(?:list|search|create|update|merge)_pull_requests?.*))$`)
	// loops is a word that starts a command again and again.
	loops = regexp.MustCompile(`(?:^|[\s;&|({])(?:while|until|for|watch|xargs)\s`)
)

// flowReads are the commands of se-flow that ask GitHub nothing.
func flowReads() []string { return []string{"", "help", "how", "template", "check"} }

// GitHub gives the way by which the simple command w asks GitHub's API: gh, curl, wget, flow (se-flow's tool) or mcp; ""
// when it does not. repeats says that the command asks more than once by itself: all pages of a list, or a watch.
func GitHub(w []string) (way string, repeats bool) {
	if len(w) == 0 {
		return "", false
	}
	arg := func(i int) string {
		if i < len(w) {
			return w[i]
		}
		return ""
	}
	switch prog := Program(w[0]); prog {
	case "gh":
		if slices.Contains([]string{"", "--version", "version", "--help", "help", "config", "alias", "completion", "extension"}, arg(1)) ||
			arg(1) == "auth" && arg(2) == "token" {
			return "", false
		}
		return prog, slices.ContainsFunc(w, func(a string) bool { return a == "--paginate" || a == "--watch" }) || arg(1) == "run" && arg(2) == "watch"
	case "curl", "wget":
		if slices.ContainsFunc(w, hubAPI.MatchString) {
			return prog, false
		}
	case "node":
		if strings.HasSuffix(strings.ReplaceAll(arg(1), `\`, "/"), "flow.html") && !slices.Contains(flowReads(), arg(2)) {
			return "flow", true // one command of the flow reads the whole queue
		}
	default:
		if name, ok := strings.CutPrefix(w[0], "mcp__flow__"); ok {
			return map[bool]string{true: "flow"}[!slices.Contains(flowReads(), name)], !slices.Contains(flowReads(), name)
		}
		if hubTool.MatchString(w[0]) {
			return "mcp", false
		}
	}
	return "", false
}

// Loops says whether the shell line holds a loop, so that a command in it can run more than once: Runs gives it once.
func Loops(line string) bool { return loops.MatchString(line) }
