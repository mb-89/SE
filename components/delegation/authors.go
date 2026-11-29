// Package delegation is SE's issues group in Go, ported from scripts/work_tickets.py
// (components/ports.toml names what it retires): the commands a role reads and files work issues
// with, `se issues <command>` (verb.go): intake, refresh, comments-read, body-read, escalate, mark,
// file, file-drafts, route, backlog file and list, block, stamp, unhold and paused. Beside them the
// pure rules they share: who wrote a comment (authors.go, the port of comment_authors.py), the kinds
// of issue (kinds.go, issue_kinds.py) and outside text as data (outside.go, outside_text.py).
//
// GitHub is reached over its REST API alone, through `gh api` (github.go), as work_tickets.py's
// REST path did through gh_rest.py; where gh is not usable a command reads the files the session's
// GitHub tools' answers were saved to and prints the writes as a plan for those tools (plan.go).
package delegation

import "strings"

// NotOwner is the mark of a comment the repository's owner account did not write.
const NotOwner = "not the repository owner"

// Owner is the owner account of repo, `[HOST/]OWNER/NAME`; "" where it names none.
func Owner(repo string) string {
	var parts []string
	for _, part := range strings.Split(repo, "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2]
}

// ByOwner is whether author's login is the owner account of repo; logins compare without case, as
// GitHub's do.
func ByOwner(author, repo string) bool {
	account := Owner(repo)
	return author != "" && account != "" && strings.EqualFold(author, account)
}

// Mark is what a line naming a comment ends with: ` [not the repository owner]` where the comment is
// known not to be the owner's (byOwner false), else nothing, so the owner's comments, and one recorded
// before the flag existed (byOwner nil), print as before.
func Mark(byOwner *bool) string {
	if byOwner != nil && !*byOwner {
		return " [" + NotOwner + "]"
	}
	return ""
}
