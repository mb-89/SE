// Package toolwords names the tools of an agent that write texts to another computer, and carries their texts in an action. The hook
// puts them there, and the sentinel reads them.
package toolwords

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// TextMark begins an argument of an Action that is a text of a tool: "text body=...". The log does not keep it.
const TextMark = "text "

// writers are the tools of GitHub's own server that write there: each was looked at. A harness can name that server by a UUID, so its
// name alone does not say what it is. The sentinel says which of them stand for a command (line.GitHub).
const writers = `actions_run_trigger add_comment_to_pending_review add_issue_comment add_pull_request_review_comment
	add_reply_to_pull_request_comment add_sub_issue assign_copilot_to_issue cancel_workflow_run create_branch create_gist
	create_issue create_or_update_file create_pull_request create_pull_request_review create_ref create_reference
	create_release create_repository delete_file delete_gist delete_pending_pull_request_review delete_ref
	delete_reference delete_repository delete_workflow_run_logs disable_pr_auto_merge disable_pull_request_auto_merge
	dismiss_notification enable_auto_merge enable_pr_auto_merge enable_pull_request_auto_merge fork_repository issue_write
	label_write manage_notification_subscription manage_repository_notification_subscription mark_all_notifications_read
	merge_pull_request projects_write pull_request_review_write push_files remove_sub_issue reprioritize_sub_issue
	request_copilot_review request_pull_request_reviewers rerun_failed_jobs rerun_workflow_run resolve_review_thread
	run_secret_scanning run_workflow star_repository sub_issue_write submit_pending_pull_request_review
	unresolve_review_thread unstar_repository update_gist update_issue update_issue_comment update_issue_status
	update_pull_request update_pull_request_branch update_ref update_reference`

// writes says whether the name is that of a tool that writes on GitHub.
func writes(name string) bool { return slices.Contains(strings.Fields(writers), name) }

// Known says whether somebody has looked at the tool of a server for GitHub with the name: it writes there, or it only reads.
func Known(name string) bool {
	return writes(name) || slices.ContainsFunc([]string{"get_", "list_", "search_"}, func(p string) bool { return strings.HasPrefix(name, p) }) ||
		slices.ContainsFunc([]string{"_read", "_get", "_list"}, func(p string) bool { return strings.HasSuffix(name, p) })
}

// SendsTexts says whether the tool writes texts to another computer: a tool of a server for GitHub or for se-flow. args are what the
// hook read of its input, as name=value.
func SendsTexts(tool string, args []string) bool {
	server, _, ok := strings.Cut(strings.TrimPrefix(tool, "mcp__"), "__")
	if !ok || !strings.HasPrefix(tool, "mcp__") {
		return false
	}
	name := tool[strings.LastIndex(tool, "__")+2:]
	names := func(k string) bool {
		return slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, k+"=") })
	}
	switch {
	case server == "flow" || strings.Contains(strings.ToLower(server), "github"):
		return true
	case name == "delete_file" && !(names("owner") && names("repo")): // a server for other files has one too
		return false
	}
	return writes(name)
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
