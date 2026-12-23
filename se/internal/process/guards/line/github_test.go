package line

import (
	"strings"
	"testing"
)

// tools are the tools of GitHub's own server and of the server of a cloud session, as they name them.
const tools = `actions_get actions_list actions_run_trigger add_comment_to_pending_review add_issue_comment add_pull_request_review_comment
	add_reply_to_pull_request_comment add_sub_issue assign_copilot_to_issue cancel_workflow_run create_branch create_gist create_issue
	create_or_update_file create_pull_request create_pull_request_review create_repository delete_file
	delete_pending_pull_request_review delete_repository delete_workflow_run_logs disable_pr_auto_merge dismiss_notification
	enable_pr_auto_merge fork_repository get_code_scanning_alert get_commit get_file_contents get_job_logs get_label
	get_latest_release get_me get_release_by_tag get_tag get_team_members get_teams issue_read issue_write label_write list_branches
	list_code_scanning_alerts list_commits list_dependabot_alerts list_discussions list_gists list_issue_fields list_issue_types
	list_issues list_label list_notifications list_pull_requests list_releases list_repository_collaborators
	list_secret_scanning_alerts list_starred_repositories list_tags manage_notification_subscription
	manage_repository_notification_subscription mark_all_notifications_read merge_pull_request projects_get projects_list
	projects_write pull_request_read pull_request_review_write push_files remove_sub_issue reprioritize_sub_issue
	request_copilot_review rerun_failed_jobs rerun_workflow_run resolve_review_thread run_secret_scanning run_workflow search_code
	search_commits search_issues search_orgs search_pull_requests search_repositories search_users star_repository sub_issue_write
	submit_pending_pull_request_review unresolve_review_thread unstar_repository update_gist update_issue update_issue_comment
	update_issue_status update_pull_request update_pull_request_branch`

// A tool of a GitHub server that writes and that nobody has looked at fails here: say in github.go which command it stands for,
// or that no rule has to meet it.
func TestEachToolOfGitHubIsLookedAt(t *testing.T) {
	for _, name := range strings.Fields(tools) {
		if _, known := GitHub("mcp__github__"+name, nil); !known {
			t.Errorf("nobody has looked at %s", name)
		}
	}
	for _, name := range []string{"overwrite_everything", "merge_all"} {
		if _, known := GitHub("mcp__github__"+name, nil); known {
			t.Errorf("%s counts as looked at", name)
		}
	}
}

// A tool stands for the same command under each name of its server.
func TestAToolStandsForItsCommand(t *testing.T) {
	for _, server := range []string{"github", "b6be2f0a-1533-41f3-8991-00692028c4db", "plugin_github_github", "claude_ai_GitHub", "a__b"} {
		for call, want := range map[string]string{
			"merge_pull_request": "gh pr merge", "enable_pr_auto_merge": "gh pr merge --auto",
			"push_files branch=main": "git push origin HEAD:main", "create_or_update_file branch=work/12": "git push origin HEAD:work/12",
			"create_or_update_file": "git push origin HEAD:main HEAD:master", "delete_file branch=main": "git push origin HEAD:main", "delete_file": "",
			"update_ref ref=heads/main": "git push origin HEAD:refs/heads/main", "create_ref ref=refs/tags/v1": "git push origin HEAD:refs/tags/v1",
			"get_file_contents ref=main": "", "add_issue_comment": "",
		} {
			f := strings.Fields(call)
			if got, _ := GitHub("mcp__"+server+"__"+f[0], f[1:]); strings.Join(got, " ") != want {
				t.Errorf("%s of %s: %q, want %q", call, server, got, want)
			}
		}
	}
	for _, tool := range []string{"Bash", "merge_pull_request", "mcp__merge_pull_request", "mcp____merge_pull_request"} {
		if got, _ := GitHub(tool, nil); got != nil {
			t.Errorf("%s: %q", tool, got)
		}
	}
}
