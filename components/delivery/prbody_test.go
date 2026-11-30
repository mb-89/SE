// se:template se/go-package 1.0.0

package delivery_test

import (
	"path/filepath"
	"strings"
	"testing"

	"se/components/delivery"
)

const (
	prURL  = "https://git.example/owner/repo/issues/5"
	prBody = "## Goal\n\nMake the example work.\n\n## Requirements\n\n1. `make install-tools`: installs every tool.\n\n" +
		"## Acceptance\n\n- [ ] Setup reports every tool.\n- [ ] Tooling has tests.\n\n## Verification\n\n```sh\nuv run pytest\n```\n"
	prReport = "<!-- se:field-report -->\n**Work issue:** #5  **Branch:** `feature/example`  **Result:** complete\n" +
		"**Tested against `main`:** `abc1234`\n\n## Delivered\n\n| Work issue item | Result | Commits | Evidence |\n|---|---|---|---|\n" +
		"| Requirement 1 | complete | `abc1234` | `test`: passed |\n\n## Not delivered\n\nNone\n\n## Spec gaps\n\nNone.\n<!-- se:field-report:end -->\n"
)

var prPostMergeBody = strings.Replace(prBody, "- [ ] Tooling has tests.", "- [ ] CI is green on main after the merge.", 1)

func partial(report, left string) string {
	return strings.Replace(strings.Replace(report, "**Result:** complete", "**Result:** partial", 1),
		"## Not delivered\n\nNone", "## Not delivered\n\n"+left, 1)
}

// tests/test_work_ticket_issues.py's test_pr_body_prints_the_template_deliver_writes: `Fixes`
// before the merge, `Refs` where the acceptance is seen after it, then the report between its
// markers without the template's comments; a file without the markers is refused.
func TestPrBodyPrintsTheTemplateDeliverWrites(t *testing.T) {
	for _, c := range []struct{ body, keyword string }{{prBody, "Fixes"}, {prPostMergeBody, "Refs"}} {
		dir := t.TempDir()
		issue, report := filepath.Join(dir, "issue.md"), filepath.Join(dir, "report.md")
		write(t, issue, c.body)
		write(t, report, strings.Replace(prReport, "## Spec gaps", "<!-- a template comment -->\n## Spec gaps", 1))
		code, out, errs := run(t, "pr-body", "--worktree", dir, "--issue-body", issue, "--issue-url", prURL, "--field-report", report)
		if code != 0 || out != c.keyword+" "+prURL+"\n\n"+prReport {
			t.Fatalf("pr-body exits %d: %q%s", code, out, errs)
		}
		write(t, report, "no markers\n")
		if code, _, errs := run(t, "pr-body", "--worktree", dir, "--issue-body", issue, "--issue-url", prURL, "--field-report", report); code != 1 || !strings.Contains(errs, "holds no field report") {
			t.Fatalf("a report without markers exits %d: %s", code, errs)
		}
	}
}

// tests/test_work_ticket_issues.py's test_pr_body_names_a_partial_with_fixes_the_same_on_every_delivery
// and test_a_workers_own_split_is_a_partial_like_any_other_and_its_description_says_fixes: the
// closing word is derived, never typed; a partial's description closes the work issue on each
// delivery, a worker's own split included; only acceptance seen after the merge writes `Refs`.
func TestAPartialSaysFixesOnEveryDeliveryAndOnlyPostMergeAcceptanceSaysRefs(t *testing.T) {
	issue := &delivery.WorkIssue{URL: prURL, Body: prBody}
	homed := partial(prReport, "- **R2:** blocked by kern's release, home #12.")
	split := partial(prReport, "Result partial for #5 overall; this is piece 1 of 3.\n\n- **Piece 2:** the same pattern.\n- **Piece 3, kern:** a Go door.")
	for _, report := range []string{homed, split, prReport} {
		first, err := delivery.PullRequestBody(issue, report)
		again, _ := delivery.PullRequestBody(issue, report)
		if err != nil || !strings.HasPrefix(first, "Fixes "+prURL+"\n") || again != first {
			t.Fatalf("the description of %q starts %q (%v)", report, first, err)
		}
	}
	if body, _ := delivery.PullRequestBody(&delivery.WorkIssue{URL: prURL, Body: prPostMergeBody}, split); !strings.HasPrefix(body, "Refs "+prURL+"\n") {
		t.Fatalf("post-merge acceptance writes %q", body)
	}
	if got := delivery.PostMergeAcceptance(strings.Replace(prBody, "Tooling has tests.", "The release-kind line is stated.", 1)); len(got) != 0 {
		t.Fatalf("a `release-` compound is post-merge: %q", got)
	}
	if got := delivery.PostMergeAcceptance(strings.Replace(prBody, "Tooling has tests.", "It is released.", 1)); len(got) != 1 {
		t.Fatalf("a release is not post-merge: %q", got)
	}
}

// Without a work issue the description states the authorized fix the report declares, and a
// report naming an issue is refused; the issue's URL and body go together.
func TestAnAuthorizedFixStatesItselfAndTheIssuesArgumentsGoTogether(t *testing.T) {
	fix := strings.Replace(prReport, "**Work issue:** #5", "**Work issue:** none, authorized fix", 1)
	if body, err := delivery.PullRequestBody(nil, fix); err != nil || !strings.HasPrefix(body, "Work issue: none, authorized fix\n\n<!-- se:field-report -->") {
		t.Fatalf("an authorized fix writes %q (%v)", body, err)
	}
	if _, err := delivery.PullRequestBody(nil, prReport); err == nil || err.Error() != "An issue-free delivery must say `Work issue: none, authorized fix`" {
		t.Fatalf("an issue-free delivery naming #5 answers %v", err)
	}
	dir := t.TempDir()
	report := filepath.Join(dir, "report.md")
	write(t, report, prReport)
	for args, want := range map[string]string{
		"--issue-body " + report: "pr-body: --issue-body requires --issue-url",
		"--issue-url " + prURL:   "pr-body: --issue-url requires --issue-body",
		"--issue-url https://git.example/o/r/pull/5 --issue-body " + report: `does not end in /issues/<n>`,
	} {
		words := append([]string{"pr-body", "--worktree", dir, "--field-report", report}, strings.Fields(args)...)
		if code, _, errs := run(t, words...); code != 1 || !strings.Contains(errs, want) {
			t.Fatalf("pr-body %s exits %d: %s", args, code, errs)
		}
	}
	if code, _, _ := run(t, "pr-body", "--worktree", dir); code != 2 {
		t.Fatalf("pr-body without --field-report exits %d, want the usage error's 2", code)
	}
}
