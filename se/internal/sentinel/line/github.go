package line

import (
	"strings"

	"se/internal/msg/toolwords"
)

// This file knows what a tool of a GitHub server does by the act in its own name. Each harness names a server as it likes
// (github, plugin_github_github, a UUID), so a rule never names a server. A tool that writes stands for the command that
// does the same: every rule then meets it as it meets that command, with the same words.

// GitHub gives the command that the tool of an MCP server stands for; args are what the hook read of its input, as name=value.
// The words are nil for a tool that no rule has to meet, and known is false for one that nobody has looked at.
func GitHub(tool string, args []string) (words []string, known bool) {
	i := strings.LastIndex(tool, "__")
	if !strings.HasPrefix(tool, "mcp__") || i <= len("mcp__") {
		return nil, false
	}
	arg := func(name string) string {
		for _, a := range args {
			if v, ok := strings.CutPrefix(a, name+"="); ok {
				return v
			}
		}
		return ""
	}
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
		return nil, toolwords.Known(name)
	}
}

// Repository gives the repository that a tool of GitHub works on, as OWNER/REPO; "" where its input does not name both.
func Repository(args []string) string {
	of := func(name string) string {
		for _, a := range args {
			if v, ok := strings.CutPrefix(a, name+"="); ok {
				return v
			}
		}
		return ""
	}
	if of("owner") == "" || of("repo") == "" {
		return ""
	}
	return of("owner") + "/" + of("repo")
}
