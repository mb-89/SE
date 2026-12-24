// Package toolwords names the tools of an agent that write texts to another computer, and carries their texts in an action. It stands apart
// from the private check, for who makes or reads an action needs no list of private data.
package toolwords

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// TextMark begins an argument of an action that is a text of a tool: "text body=...". The log does not keep it.
const TextMark = "text "

// writers gives the tools of GitHub's own server that send a text. A harness can name that server by a UUID, so its name
// alone does not say what it is.
func writers() []string {
	return []string{"add_comment_to_pending_review", "add_issue_comment", "add_reply_to_pull_request_comment", "create_branch",
		"create_gist", "create_issue", "create_or_update_file", "create_pull_request", "create_repository", "issue_write",
		"merge_pull_request", "pull_request_review_write", "push_files", "update_gist", "update_issue", "update_issue_comment",
		"update_pull_request"}
}

// SendsTexts says whether the tool writes texts to another computer: a tool of a server for GitHub or for se-flow.
func SendsTexts(tool string) bool {
	server, name, ok := strings.Cut(strings.TrimPrefix(tool, "mcp__"), "__")
	return ok && strings.HasPrefix(tool, "mcp__") &&
		(server == "flow" || strings.Contains(strings.ToLower(server), "github") || slices.Contains(writers(), name))
}

// Texts gives the input of a tool that sends texts as arguments of its action, sorted by name: "text <name>=<value>".
func Texts(input json.RawMessage) []string {
	var v any
	if json.Unmarshal(input, &v) != nil {
		return nil
	}
	var out []string
	var walk func(name string, v any)
	walk = func(name string, v any) {
		switch x := v.(type) {
		case string:
			out = append(out, TextMark+name+"="+x)
		case []any:
			for i, e := range x {
				walk(fmt.Sprintf("%s.%d", name, i), e)
			}
		case map[string]any:
			for k, e := range x {
				walk(strings.TrimPrefix(name+"."+k, "."), e)
			}
		}
	}
	walk("", v)
	slices.Sort(out)
	return out
}
