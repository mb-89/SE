package private

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// This file names the tools of an agent that write texts to another computer, and carries their texts in an action.

// TextMark begins an argument of an action that is a text of a tool: "text body=...". The log does not keep it.
const TextMark = "text "

// writers gives the tools of the server of GitHub that send a text. A harness can name that server by any word, so each counts by
// its own name.
func writers() []string {
	return []string{"add_comment_to_pending_review", "add_issue_comment", "add_pull_request_review_comment", "add_reply_to_pull_request_comment",
		"create_branch", "create_gist", "create_issue", "create_or_update_file", "create_pull_request", "create_pull_request_review",
		"create_release", "create_repository", "issue_write", "label_write", "merge_pull_request", "projects_write",
		"pull_request_review_write", "push_files", "sub_issue_write", "submit_pending_pull_request_review", "update_gist",
		"update_issue", "update_issue_comment", "update_pull_request"}
}

// SendsTexts says whether the tool, called with the input, writes texts to another computer: a tool of a server for GitHub or for
// se-flow, or one that has the name of a writer of GitHub.
func SendsTexts(tool string, input json.RawMessage) bool {
	rest, mcp := strings.CutPrefix(tool, "mcp__")
	server, _, ok := strings.Cut(rest, "__")
	if !mcp || !ok {
		return false
	}
	name := tool[strings.LastIndex(tool, "__")+2:]
	if strings.Contains(strings.ToLower(server), "flow") || strings.Contains(strings.ToLower(server), "github") {
		return !reads.MatchString(name)
	}
	if name == "delete_file" { // a server for other files has one too
		var in struct{ Repo string }
		return json.Unmarshal(input, &in) == nil && in.Repo != ""
	}
	return slices.Contains(writers(), name)
}

// reads matches the name of a tool that only reads.
var reads = regexp.MustCompile(`^(?:get|list|search|read)_|_read$`)

// Carries says whether an action holds the texts of such a tool.
func Carries(tool string, args []string) bool {
	return SendsTexts(tool, nil) || slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, TextMark) })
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
