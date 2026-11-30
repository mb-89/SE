// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"

	"se/components/delegation"
	"se/components/template"
)

// The pull request description deliver writes (`pr-body`): `Fixes <issue>`, also for a partial
// report, whose every piece left has its home or the landing refuses it, so a landing always
// closes its work issue; `Refs <issue>` only where the issue's acceptance is seen after the merge,
// so a merge on GitHub, outside `integrate`, does not close what waits for it. Then the field
// report between its markers, without the template's comments. An authorized fix has no work issue
// and states that explicitly as its first line.

const (
	reportBegin = "<!-- se:field-report -->"
	reportEnd   = "<!-- se:field-report:end -->"
)

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	blankRuns   = regexp.MustCompile(`\n{3,}`)
	issueURL    = regexp.MustCompile(`/issues/(\d+)/?$`)
	// postMerge is work_tickets.py POST_MERGE_PATTERN but its `\breleased?\b(?!-)`, which RE2 has
	// no lookahead for (released, below).
	postMerge = regexp.MustCompile(`(?i)\bafter (?:the |a |its )?(?:merge|integration)\b|\bpost-merge\b|` +
		`\b(?:CI|workflows?|jobs?|pipelines?|builds?|check runs?)\b[^.;]*?\bon (?:main|the integration branch)\b|` +
		`\bdeploy(?:ed|ment|s)?\b`)
	release = regexp.MustCompile(`(?i)\breleased?\b`)
)

// released says whether line names a release that is no compound's first word (`released?` not
// followed by `-`).
func released(line string) bool {
	for _, at := range release.FindAllStringIndex(line, -1) {
		if at[1] >= len(line) || line[at[1]] != '-' {
			return true
		}
	}
	return false
}

// PostMergeAcceptance are the work issue's acceptance lines that can only be seen after the merge.
func PostMergeAcceptance(body string) []string {
	var lines []string
	for _, line := range strings.Split(delegation.IssueSection(body, "acceptance"), "\n") {
		if postMerge.MatchString(line) || released(line) {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

// MarkedReport is report without its template comments, between the markers, as a description
// carries it.
func MarkedReport(report string) string {
	cleaned := strings.TrimSpace(blankRuns.ReplaceAllString(htmlComment.ReplaceAllString(report, ""), "\n\n"))
	return reportBegin + "\n" + cleaned + "\n" + reportEnd + "\n"
}

// WorkIssue is the work issue a description names: its URL and body; nil for an authorized fix.
type WorkIssue struct {
	URL  string
	Body string
}

// PullRequestBody is the pull request description for the field report report of issue (nil for
// an authorized fix).
func PullRequestBody(issue *WorkIssue, report string) (string, error) {
	if issue == nil {
		authorized, problem := template.ReportIssue(report)
		if problem != "" {
			return "", refuse("%s", problem)
		}
		if !authorized {
			return "", refuse("An issue-free delivery must say `Work issue: none, authorized fix`")
		}
		return "Work issue: none, authorized fix\n\n" + MarkedReport(report), nil
	}
	keyword := "Fixes"
	if len(PostMergeAcceptance(issue.Body)) > 0 {
		keyword = "Refs"
	}
	return keyword + " " + issue.URL + "\n\n" + MarkedReport(report), nil
}

// readFile is the UTF-8 text of path; the refusal names it as what.
func readFile(path, what string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", refuse("Cannot read %s %s: %v", what, path, err)
	}
	return string(data), nil
}

func init() {
	add("pr-body", command{
		usage: "[--worktree WORKTREE] [--issue-body ISSUE_BODY] [--issue-url ISSUE_URL] --field-report FILE",
		doc: "print the pull request description deliver writes: Fixes <issue>, a partial report's too, as each piece it left has " +
			"its home or the landing refuses it; Refs <issue> only where its acceptance is seen after the merge; then the field " +
			"report between its markers; without a work issue, the report states `Work issue: none, authorized fix`",
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, false)
			fs.String("issue-body", "", "the work issue's body; required with --issue-url")
			fs.String("issue-url", "", "the work issue's URL, ending in /issues/<n>")
			fs.String("field-report", "", "the checked field report: the pull request description, or a file holding the report between its markers")
		},
		run: runPrBody,
	})
}

func runPrBody(_ context.Context, c *call) error {
	if c.str("field-report") == "" {
		return usage(c, "pr-body: the following arguments are required: --field-report")
	}
	if _, err := worktree(c.str("worktree")); err != nil {
		return err
	}
	var issue *WorkIssue
	if url := c.str("issue-url"); url == "" {
		if c.set("issue-body") {
			return refuse("pr-body: --issue-body requires --issue-url")
		}
	} else {
		if issueURL.FindStringSubmatch(url) == nil {
			return refuse("pr-body: --issue-url %q does not end in /issues/<n>", url)
		}
		if !c.set("issue-body") {
			return refuse("pr-body: --issue-url requires --issue-body")
		}
		body, err := delegation.IssueBodyText(c.str("issue-body"))
		if err != nil {
			return err
		}
		issue = &WorkIssue{URL: url, Body: body}
	}
	text, err := readFile(c.str("field-report"), "field report")
	if err != nil {
		return err
	}
	report, err := template.ReportIn(text, c.str("field-report"))
	if err != nil {
		return err
	}
	description, err := PullRequestBody(issue, report)
	if err != nil {
		return err
	}
	fmt.Fprint(c.stdout, description)
	return nil
}
