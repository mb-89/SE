package line

import (
	"slices"
	"strings"

	"se/internal/vc"
)

// This file knows what a tool of a GitHub server does by the act in its own name. Each harness names a server as it likes
// (github, plugin_github_github, a UUID), so a rule never names a server. A tool that writes stands for the command that
// does the same: every rule then meets it as it meets that command, with the same words.

// free are the tools that write on GitHub where no rule meets the command that does the same: each was looked at.
// The state that an issue tool closes with is read apart (shell.Closes).
const free = `actions_run_trigger add_comment_to_pending_review add_issue_comment add_pull_request_review_comment
	add_reply_to_pull_request_comment add_sub_issue assign_copilot_to_issue cancel_workflow_run create_branch create_gist
	create_pull_request_review create_release create_repository delete_gist
	delete_pending_pull_request_review delete_repository delete_workflow_run_logs disable_pr_auto_merge
	disable_pull_request_auto_merge dismiss_notification fork_repository label_write manage_notification_subscription
	manage_repository_notification_subscription mark_all_notifications_read projects_write pull_request_review_write
	remove_sub_issue reprioritize_sub_issue request_copilot_review request_pull_request_reviewers rerun_failed_jobs
	rerun_workflow_run resolve_review_thread run_secret_scanning run_workflow star_repository sub_issue_write
	submit_pending_pull_request_review unresolve_review_thread unstar_repository update_gist update_issue update_issue_comment
	update_issue_status update_pull_request update_pull_request_branch`

// GitHub gives the command that the tool of an MCP server stands for; args are what the hook read of its input, as name=value.
// The words are nil for a tool that no rule has to meet, and known is false for one that nobody has looked at.
func GitHub(tool string, args []string) (words []string, known bool) {
	i := strings.LastIndex(tool, "__")
	if !strings.HasPrefix(tool, "mcp__") || i <= len("mcp__") {
		return nil, false
	}
	arg := func(name string) string { return argOf(args, name) }
	push := func(ref string) []string { return []string{"git", "push", "origin", "HEAD:" + ref} }
	switch name := tool[i+2:]; name {
	case "merge_pull_request":
		return []string{"gh", "pr", "merge"}, true
	case "enable_pr_auto_merge", "enable_pull_request_auto_merge", "enable_auto_merge":
		return []string{"gh", "pr", "merge", "--auto"}, true
	case "create_issue":
		return []string{"gh", "issue", "create"}, true
	case "issue_write":
		if arg("method") == "create" {
			return []string{"gh", "issue", "create"}, true
		}
		return nil, true // the state that it closes with is read apart
	case "create_pull_request":
		return []string{"gh", "pr", "create"}, true
	case "push_files", "create_or_update_file":
		if b := arg("branch"); b != "" {
			return push(b), true
		}
		return append(push("main"), "HEAD:master"), true // GitHub then takes the default branch
	case "delete_file": // a server for other files has one too, with no branch
		if b := arg("branch"); b != "" {
			return push(b), true
		}
		return nil, true
	case "update_ref", "create_ref", "delete_ref", "update_reference", "create_reference", "delete_reference":
		if r := arg("ref"); r != "" {
			return push("refs/" + strings.TrimPrefix(r, "refs/")), true
		}
		return nil, true
	default:
		for _, f := range strings.Fields(free) {
			if f == name {
				return nil, true
			}
		}
		return nil, reads(name)
	}
}

// Repository gives the repository that a tool of GitHub works on, as OWNER/REPO; "" where its input does not name both.
func Repository(args []string) string {
	owner, repo := argOf(args, "owner"), argOf(args, "repo")
	if owner == "" || repo == "" {
		return ""
	}
	return owner + "/" + repo
}

func argOf(args []string, name string) string {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, name+"="); ok {
			return v
		}
	}
	return ""
}

// recordArg names the record of SE that a text of a tool call holds. The door gives it in place of the text (RecordOf).
const recordArg = "record="

// RecordOf gives the argument that says which record of SE the texts of a tool call hold, or "". The texts themselves stay out of the
// action, which the log holds.
func RecordOf(texts ...string) string {
	if n := vc.RecordIn(strings.Join(texts, "\n")); n != "" {
		return recordArg + n
	}
	return ""
}

// intoCommit are the tools whose texts go into the message of a commit: their own, or that of the merge of a pull request.
const intoCommit = "merge_pull_request create_pull_request update_pull_request push_files create_or_update_file delete_file"

// Posted gives the name of the record of SE that the tool of a GitHub server writes into the message of a commit, or "".
func Posted(tool string, args []string) string {
	i := strings.LastIndex(tool, "__")
	if _, known := GitHub(tool, args); !known || !slices.Contains(strings.Fields(intoCommit), tool[i+2:]) {
		return ""
	}
	for _, a := range args {
		if n, ok := strings.CutPrefix(a, recordArg); ok {
			return n
		}
	}
	return ""
}

// reads says whether the name of a tool is that of one that only reads.
func reads(name string) bool {
	for _, p := range []string{"get_", "list_", "search_"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return strings.HasSuffix(name, "_read") || strings.HasSuffix(name, "_get") || strings.HasSuffix(name, "_list")
}
