package shell

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// oneIssue is the API path or the address of one issue; its number may be a variable of the line.
	oneIssue = regexp.MustCompile(`^(?:https?://[^/]+/(?:api/v3/)?)?/?repos/.+/issues/[^/?]+/?$`)
	// issueTool is a tool of an MCP server that writes an issue: issue_write, update_issue, close_issue.
	issueTool = regexp.MustCompile(`^mcp__.+__.*(?:issue.*(?:write|update|edit|close|state|status)|(?:write|update|edit|close|set).*issue)`)
	// inWord is an option written in one word with its value: --field=state=closed, -fstate=closed, -d@body.json.
	inWord = regexp.MustCompile(`^(?:--[a-z-]+=|-[a-zA-Z])`)
	// closedState is the state closed in a JSON body; a text inside the body has escaped quotes, so it does not match.
	closedState = regexp.MustCompile(`"state"\s*:\s*"closed"`)
)

// Closes says whether the simple command w of the line closes an issue on GitHub by hand (F64): gh issue close, or a
// write of the state closed to the path of the issue through gh api or curl, or a tool of an MCP server that writes an
// issue with such a state (its action holds the state). It judges what it can see, as cardWrite
// does: a field, a JSON body in the line, and a body file that it can read.
func (r Rules) Closes(w []string, line string) bool {
	if len(w) > 0 && issueTool.MatchString(w[0]) {
		return strings.Contains(w[0], "close") || slices.ContainsFunc(w[1:], func(a string) bool {
			return slices.Contains([]string{"state=closed", "status=done", "status=not planned", "status=duplicate"}, strings.ToLower(a))
		})
	}
	if len(w) < 3 {
		return false
	}
	switch prog := Program(w[0]); {
	case prog == "gh" && w[1] == "issue":
		return issueCommand(w[2:]) == "close"
	case prog == "gh" && w[1] == "api", prog == "curl":
		return slices.ContainsFunc(w, oneIssue.MatchString) && r.closedBody(w, line)
	}
	return false
}

// issueCommand gives the command of gh issue: the first word that is no option and no value of --repo.
func issueCommand(w []string) string {
	for i := 0; i < len(w); i++ {
		if !strings.HasPrefix(w[i], "-") {
			return w[i]
		}
		if w[i] == "-R" || w[i] == "--repo" {
			i++
		}
	}
	return ""
}

// closedBody says whether a word of the command gives the state closed: as a field, as JSON, or in a body file.
func (r Rules) closedBody(w []string, line string) bool {
	for i, x := range w {
		v := strings.TrimPrefix(x, inWord.FindString(x))
		file, isFile := strings.CutPrefix(v, "@")
		if strings.HasPrefix(x, "--input=") || w[max(i-1, 0)] == "--input" {
			file, isFile = v, true
		}
		switch {
		case v == "state=closed", strings.HasPrefix(strings.TrimSpace(v), "{") && closedState.MatchString(v):
			return true
		case isFile && file == "-":
			if closedState.MatchString(line) {
				return true
			}
		case isFile && r.Read != nil:
			if b, err := r.Read(file); err == nil && closedState.Match(b) {
				return true
			}
		}
	}
	return false
}
