// se:template se/go-package 1.0.0

package delivery_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The field report's draft and its check against the template, each test ported from
// tests/test_work_ticket_issues.py's test of the Python original of the same name.

// test_field_report_draft_writes_the_template_between_its_markers_and_files_no_issue: the draft
// writes the template with the work issue, branch, tested commit, release kind, user requirement
// and discovery index filled in; filled in, it passes, and GitHub is only read.
func TestFieldReportDraftWritesTheTemplateBetweenItsMarkersAndFilesNoIssue(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	write(t, filepath.Join(f.root, ".se", "work", "discovery.json"), `{"root": ".se/work/probe"}`+"\n")
	report := filepath.Join(f.root, "report.md")
	if code, out, errs := f.draft(report); code != 0 || out != "Drafted "+report+"\n" {
		t.Fatalf("draft exits %d: %q %s", code, out, errs)
	}
	draft := read(t, report)
	for _, want := range []string{"**Work issue:** #5  **Branch:** `feature/example-20261104`",
		"**Tested against `main`:** `" + f.short("main") + "`", "**Release kind:** minor — <reason>",
		"## User requirement (quoted back)\n\n> make it \"work\", please\n", "## Not delivered", "## Retro"} {
		if !strings.Contains(draft, want) {
			t.Errorf("the draft lacks %q:\n%s", want, draft)
		}
	}
	if !strings.HasPrefix(draft, frBegin+"\n") || !strings.HasSuffix(strings.TrimRight(draft, "\n"), frEnd) || strings.Contains(draft, "Pull request:") {
		t.Errorf("the draft is not the report between its markers:\n%s", draft)
	}
	delivered, _, _ := strings.Cut(strings.SplitN(draft, "## Delivered", 2)[1], "## Not delivered")
	if !strings.Contains(delivered, "[Discovery evidence index](.se/work/probe/evidence.md)") {
		t.Errorf("Delivered lacks the discovery index: %s", delivered)
	}
	retro := strings.SplitN(draft, "## Retro", 2)[1]
	for _, item := range standingFields(t) {
		if item.InBody() && !strings.Contains(retro, "### "+item.Heading+"\n") {
			t.Errorf("the Retro lacks %q", item.Heading)
		}
	}
	write(t, report, strings.Replace(fillEvidenceRows(t, draft), "**Result:** complete | partial", "**Result:** complete", 1))
	if code, out, errs := f.check(report); code != 0 || !strings.Contains(out, "Field report report.md follows the template") {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
	for _, p := range f.runs.ran(gh("api")) {
		if p.Argv[3] != "GET" {
			t.Errorf("the check writes GitHub: %v", p.Argv)
		}
	}
}

// test_field_report_draft_and_check_support_an_authorized_fix_without_an_issue.
func TestFieldReportDraftAndCheckSupportAnAuthorizedFixWithoutAnIssue(t *testing.T) {
	f := worker(t, "")
	report := filepath.Join(f.root, "report.md")
	if code, _, errs := f.draft(report, "--authorized-fix"); code != 0 {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
	draft := read(t, report)
	if !strings.Contains(draft, "**Work issue:** none, authorized fix") {
		t.Fatalf("no authorized fix:\n%s", draft)
	}
	write(t, report, strings.Replace(strings.Replace(fillEvidenceRows(t, draft), "**Result:** complete | partial", "**Result:** complete", 1),
		"## Not delivered\n\n", "## Not delivered\n\nNone.\n", 1))
	code, out, errs := f.check(report)
	if code != 0 || !strings.Contains(out, "declares an authorized fix without a work issue") {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
	if calls := f.runs.ran(gh()); len(calls) != 0 {
		t.Errorf("GitHub was asked: %v", calls)
	}
}

// test_an_authorized_fix_without_an_issue_cannot_leave_partial_work.
func TestAnAuthorizedFixWithoutAnIssueCannotLeavePartialWork(t *testing.T) {
	for _, c := range []struct{ result, notDelivered string }{{"partial", "None."}, {"complete", "Requirement 2 remains."}} {
		f := worker(t, "")
		report := filepath.Join(f.root, "report.md")
		if code, _, errs := f.draft(report, "--authorized-fix"); code != 0 {
			t.Fatalf("draft exits %d: %s", code, errs)
		}
		draft := strings.Replace(fillEvidenceRows(t, read(t, report)), "## Not delivered\n\n", "## Not delivered\n\nNone.\n", 1)
		draft = strings.Replace(draft, "**Result:** complete | partial", "**Result:** "+c.result, 1)
		write(t, report, strings.Replace(draft, "## Not delivered\n\nNone.", "## Not delivered\n\n"+c.notDelivered, 1))
		if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, "must be complete and have `None` under `## Not delivered`") {
			t.Errorf("%s: check exits %d: %s", c.result, code, errs)
		}
	}
}

// test_a_field_report_that_leaves_a_standing_question_out_is_refused.
func TestAFieldReportThatLeavesAStandingQuestionOutIsRefused(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	question := standingFields(t)[4].Heading
	complete := completeReport(t)
	leftOut := strings.Replace(complete, "### "+question+"\n\nNone.\n", "", 1)
	if leftOut == complete {
		t.Fatalf("question %q not answered None.", question)
	}
	report := filepath.Join(f.root, "report.md")
	write(t, report, leftOut)
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, `section "## Retro": `+question+" is missing") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	write(t, report, complete)
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_draft_names_the_configured_integration_branch_and_its_commit.
func TestFieldReportDraftNamesTheConfiguredIntegrationBranchAndItsCommit(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	f := newFixture(t, "")
	f.git("checkout", "-q", "-b", "next")
	f.commit(map[string]string{"se.toml": identityToml + "integration_branch = \"next\"\n"}, "next")
	commit := f.short("HEAD")
	f.git("checkout", "-q", "-b", frBranch)
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	if code, _, errs := f.draft(report); code != 0 {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
	if !strings.Contains(read(t, report), "**Tested against `next`:** `"+commit+"`") {
		t.Fatalf("the draft names no next commit:\n%s", read(t, report))
	}
}

// test_field_report_draft_uses_the_se_template_when_project_has_none.
func TestFieldReportDraftUsesTheSeTemplateWhenProjectHasNone(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.intake(issue)
	if _, err := os.Stat(filepath.Join(f.root, ".github", "pull_request_template.md")); err == nil {
		t.Fatal("the project has a template of its own")
	}
	report := filepath.Join(f.root, "report.md")
	if code, _, errs := f.draft(report); code != 0 {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
	if draft := read(t, report); !strings.Contains(draft, frBegin) || !strings.Contains(draft, "## Delivered") {
		t.Fatalf("not SE's template:\n%s", draft)
	}
}

// test_field_report_refuses_unfilled_or_unmarked_reports.
func TestFieldReportRefusesUnfilledOrUnmarkedReports(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, frBegin+"\n**Work issue:** #<n>  **Branch:** `<branch>` `<integration branch>` `<commit>`\n"+frEnd+"\n")
	code, _, errs := f.check(report)
	for _, want := range []string{"unfilled placeholder #<n>", "unfilled placeholder <branch>", "unfilled placeholder <commit>", "unfilled placeholder <integration branch>"} {
		if code != 1 || !strings.Contains(errs, want) {
			t.Errorf("check exits %d without %q: %s", code, want, errs)
		}
	}
	write(t, report, strings.Replace(completeReport(t), frBegin, "", 1))
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, "Field report report.md holds no field report: the report goes between the lines "+frBegin+" and "+frEnd) {
		t.Errorf("check exits %d: %s", code, errs)
	}
	f.git("checkout", "-q", "main")
	if code, _, errs := f.draft(filepath.Join(f.root, "other.md")); code != 1 || !strings.Contains(errs, "does not match the work issue's claimed branch") {
		t.Errorf("draft on main exits %d: %s", code, errs)
	}
}

// test_field_report_refuses_a_placeholder_added_to_its_template: the header's placeholders are
// the template's, so one added there is refused unfilled (SE's checkout here a copy whose template
// adds one).
func TestFieldReportRefusesAPlaceholderAddedToItsTemplate(t *testing.T) {
	f := worker(t, "")
	se := t.TempDir()
	text := read(t, filepath.Join(seRoot(t), ".github", "pull_request_template.md"))
	write(t, filepath.Join(se, ".github", "pull_request_template.md"), strings.Replace(text, "**Result:**", "**Reviewed on:** <date>  **Result:**", 1))
	entries, err := os.ReadDir(filepath.Join(seRoot(t), "templates"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			write(t, filepath.Join(se, "templates", e.Name()), read(t, filepath.Join(seRoot(t), "templates", e.Name())))
		}
	}
	t.Setenv("SE_ROOT", se)
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, frBegin+"\n**Work issue:** #5  **Reviewed on:** <date>  **Result:** complete\n\n## Delivered\n\n"+
		"| Work issue item | Result | Commits | Evidence |\n|---|---|---|---|\n"+frEvidence+"\n"+frEnd+"\n")
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, "unfilled placeholder <date>") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_may_mention_placeholders_below_its_header.
func TestFieldReportMayMentionPlaceholdersBelowItsHeader(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, strings.Replace(completeReport(t), "## Spec gaps\n\nNone.", "## Spec gaps\n\nThe draft fills `#<n>`, `<branch>` and `<commit>`.", 1))
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// draftComplete drafts the worker's field report and fills it in, as a worker completes it.
func draftComplete(t *testing.T, f *fixture) string {
	t.Helper()
	report := filepath.Join(f.root, ".se", "work", "field-report.md")
	if code, _, errs := f.draft(report); code != 0 {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
	write(t, report, strings.Replace(fillEvidenceRows(t, read(t, report)), "**Result:** complete | partial", "**Result:** complete", 1))
	return report
}

// test_field_report_requires_an_exact_result_header.
func TestFieldReportRequiresAnExactResultHeader(t *testing.T) {
	for _, c := range []struct {
		result   string
		accepted bool
	}{{"complete", true}, {"partial", true}, {"complete | partial", false}, {"unknown", false}} {
		f := worker(t, "")
		issue := &fakeIssue{body: frBody}
		f.answering(issue)
		f.intake(issue)
		report := draftComplete(t, f)
		write(t, report, strings.Replace(read(t, report), "**Result:** complete", "**Result:** "+c.result, 1))
		code, _, errs := f.check(report)
		if c.accepted && code != 0 || !c.accepted && (code != 1 || !strings.Contains(errs, "header (above the first section): Result must be exactly complete or partial")) {
			t.Errorf("%q: check exits %d: %s", c.result, code, errs)
		}
	}
}

// test_field_report_refuses_missing_or_empty_evidence.
func TestFieldReportRefusesMissingOrEmptyEvidence(t *testing.T) {
	for _, c := range []struct{ row, replacement, named string }{
		{frRow2, "", "Requirement 2"},
		{"| Acceptance 2 | complete | `abc1234` | `test`: passed |", "| Acceptance 2 | complete | `abc1234` | |", "Acceptance 2"},
	} {
		f := worker(t, "")
		issue := &fakeIssue{body: frBody}
		f.answering(issue)
		f.intake(issue)
		report := filepath.Join(f.root, "report.md")
		if code, _, errs := f.draft(report); code != 0 {
			t.Fatalf("draft exits %d: %s", code, errs)
		}
		write(t, report, strings.Replace(fillEvidenceRows(t, read(t, report)), c.row, c.replacement, 1))
		if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, c.named) {
			t.Errorf("%s: check exits %d: %s", c.named, code, errs)
		}
	}
}

// test_field_report_accepts_not_delivered_requirement.
func TestFieldReportAcceptsNotDeliveredRequirement(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	if code, _, errs := f.draft(report); code != 0 {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
	text := strings.Replace(fillEvidenceRows(t, read(t, report)), "**Result:** complete | partial", "**Result:** partial", 1)
	text = strings.Replace(strings.Replace(text, frRow2, "", 1), "## Not delivered\n\n", "## Not delivered\n\nRequirement 2 was narrowed.\n", 1)
	write(t, report, text)
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_validates_against_the_template_without_github: each departure from the
// template is named, with the template's line, and GitHub is only read.
func TestFieldReportCheckValidatesAgainstTheTemplateWithoutGithub(t *testing.T) {
	table := "| Work issue item | Result | Commits | Evidence |\n|---|---|---|---|\n" + frEvidence
	decisions := "| Decision | Alternatives | Rationale | Confidence |\n|---|---|---|---|"
	twoColumns := "| Work issue item | Evidence |\n|---|---|\n"
	for _, item := range []string{"Requirement 1", "Requirement 2", "Acceptance 1", "Acceptance 2"} {
		twoColumns += "| " + item + " | `test`: passed |\n"
	}
	cases := []struct{ id, old, new, message string }{
		{"complete", "", "", ""},
		{"no-result", "  **Result:** complete", "", `header (above the first section): missing "**Result:**"; the template's line: **Work issue:** #<n>  **Branch:** ` + "`<branch>`" + `  **Result:** complete | partial`},
		{"no-tested-against", "**Tested against `main`:** `abc1234`\n", "", `header (above the first section): missing "**Tested against ` + "`<integration branch>`" + `:**"`},
		{"two-column-table", table, strings.TrimSuffix(twoColumns, "\n"), `section "## Delivered": table header | Work issue item | Evidence | does not match the template's | Work issue item | Result | Commits | Evidence |`},
		{"short-row", "| Acceptance 2 | complete | `abc1234` | `test`: passed |", "| Acceptance 2 | `test`: passed |", `section "## Delivered": table row | Acceptance 2 | ` + "`test`" + `: passed | has 2 columns; the template's table has 4`},
		{"escaped-pipe", "`test`: passed |", "`a \\| b`: passed |", ""},
		{"no-review-responses", "## Review responses\n\nNone\n\n", "", `missing section "## Review responses"; the template has the heading "## Review responses"`},
		{"no-groupings", "**Commit groupings:** None", "", `section "## Delivered": missing "**Commit groupings:**"; the template's line: **Commit groupings:** None`},
		{"decisions-none", decisions, "None", ""},
		{"decisions-prose", decisions, "Chose A.", `section "## Decisions": missing its table; the template's header row: | Decision | Alternatives | Rationale | Confidence |`},
		{"placeholder", "**Branch:** `feature/example-20261104`", "**Branch:** `<branch>`", "header (above the first section): unfilled placeholder <branch>"},
		{"no-evidence", frRow2, "", "missing evidence for: Requirement 2"},
	}
	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			f := worker(t, "")
			issue := &fakeIssue{body: frBody}
			f.answering(issue)
			f.intake(issue)
			report := filepath.Join(f.root, "report.md")
			text := completeReport(t)
			if c.old != "" {
				text = strings.ReplaceAll(text, c.old, c.new)
			}
			write(t, report, text)
			code, out, errs := f.check(report)
			for _, p := range f.runs.ran(gh("api")) {
				if p.Argv[3] != "GET" {
					t.Errorf("the check writes GitHub: %v", p.Argv)
				}
			}
			if c.message == "" {
				if code != 0 || !strings.Contains(out, "Field report report.md follows the template") {
					t.Fatalf("check exits %d: %s%s", code, out, errs)
				}
				return
			}
			if code != 1 || !strings.Contains(errs, "Field report report.md does not follow the template") ||
				!strings.Contains(errs, "the se checkout's .github/pull_request_template.md:") || !strings.Contains(errs, c.message) ||
				strings.Contains(errs, seRoot(t)) {
				t.Fatalf("check exits %d, not naming %q: %s", code, c.message, errs)
			}
		})
	}
}

// test_field_report_check_takes_the_issue_body_from_a_file_or_refuses_without_one.
func TestFieldReportCheckTakesTheIssueBodyFromAFileOrRefusesWithoutOne(t *testing.T) {
	f := worker(t, "")
	report := filepath.Join(f.root, "report.md")
	write(t, report, strings.Replace(completeReport(t), frRow2, "", 1))
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, "run intake, or save the work issue's body to a file and pass --issue-body") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	issue := filepath.Join(f.root, "issue.md")
	write(t, issue, frBody)
	if code, _, errs := f.check(report, "--issue-body", issue); code != 1 || !strings.Contains(errs, "missing evidence for: Requirement 2") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	write(t, issue, strings.Replace(frBody, "2. Issue tooling in `scripts/work_tickets.py`.\n", "", 1))
	if code, _, errs := f.check(report, "--issue-body", issue); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_counts_requirements_under_changes_after_filing.
func TestFieldReportCheckCountsRequirementsUnderChangesAfterFiling(t *testing.T) {
	var requirements strings.Builder
	for n := 2; n < 6; n++ {
		requirements.WriteString(strings.ReplaceAll("N. Requirement text N.\n", "N", string(rune('0'+n))))
	}
	body := strings.Replace(strings.Replace(frBody, "2. Issue tooling in `scripts/work_tickets.py`.\n", requirements.String(), 1),
		"## Acceptance", "## Changes after filing\n\n6. Added after filing.\n\n## Acceptance", 1)
	row := "| Requirement 1 | complete | `abc1234` | `test`: passed |\n"
	for _, c := range []struct {
		rows    int
		refused bool
	}{{5, true}, {6, false}} {
		f := worker(t, "")
		issue, report := filepath.Join(f.root, "issue.md"), filepath.Join(f.root, "report.md")
		write(t, issue, body)
		var rows strings.Builder
		for n := 1; n <= c.rows; n++ {
			rows.WriteString(strings.Replace(row, "Requirement 1", "Requirement "+string(rune('0'+n)), 1))
		}
		write(t, report, strings.Replace(completeReport(t), row+frRow2, rows.String(), 1))
		code, _, errs := f.check(report, "--issue-body", issue)
		if c.refused && (code != 1 || !strings.Contains(errs, `missing evidence for: Requirement 6 (under "Changes after filing")`)) || !c.refused && code != 0 {
			t.Errorf("%d rows: check exits %d: %s", c.rows, code, errs)
		}
	}
}

// test_field_report_check_records_the_branch_tip_of_its_worktree.
func TestFieldReportCheckRecordsTheBranchTipOfItsWorktree(t *testing.T) {
	f := worker(t, "")
	tip := f.git("rev-parse", "HEAD")
	dir := t.TempDir()
	report, issue := filepath.Join(dir, "report.md"), filepath.Join(dir, "issue.md")
	write(t, report, strings.Replace(completeReport(t), "**Branch tip:** `abc1234`", "**Branch tip:** `<tip>`", 1))
	write(t, issue, frBody)
	if code, _, errs := f.run("field-report", "--check", report, "--issue-body", issue); code != 1 ||
		!strings.Contains(errs, "Branch tip must be the branch's commit; field-report --check --worktree <worktree> fills it from the branch") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	if code, _, errs := f.check(report, "--issue-body", issue); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	if !strings.Contains(read(t, report), "**Branch tip:** `"+tip+"`\n") {
		t.Fatalf("no tip %s:\n%s", tip, read(t, report))
	}
}

// test_field_report_check_takes_a_stale_re_integration_kind_line_as_no_statement.
func TestFieldReportCheckTakesAStaleReIntegrationKindLineAsNoStatement(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	dir := t.TempDir()
	report, issue := filepath.Join(dir, "report.md"), filepath.Join(dir, "issue.md")
	write(t, report, strings.Replace(completeReport(t), "**Branch tip:** `abc1234`", "**Branch tip:** `abc1234`  **Re-integration kind:** large", 1))
	write(t, issue, frBody)
	if code, _, errs := run(t, "field-report", "--check", report, "--issue-body", issue); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_needs_no_worktree_and_names_the_option_where_it_needs_one.
func TestFieldReportCheckNeedsNoWorktreeAndNamesTheOptionWhereItNeedsOne(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	dir := t.TempDir()
	report, issue := filepath.Join(dir, "report.md"), filepath.Join(dir, "issue.md")
	write(t, report, completeReport(t))
	write(t, issue, frBody)
	if code, out, errs := run(t, "field-report", "--check", report, "--issue-body", issue); code != 0 || !strings.Contains(out, "Field report report.md follows the template") {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
	if code, _, errs := run(t, "field-report", "--check", report); code != 1 || !strings.Contains(errs, "pass --issue-body <file>, or --worktree <worktree> to read intake's snapshot") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	if code, _, errs := run(t, "field-report", "--draft", report); code != 1 || !strings.Contains(errs, "field-report --draft needs --worktree <worktree>") {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
}

// test_field_report_check_enforces_the_routed_requirements_and_acceptance: an outside issue's
// requirements and acceptance routed under its Routing section are the work issue's too.
func TestFieldReportCheckEnforcesTheRoutedRequirementsAndAcceptance(t *testing.T) {
	body := "## Goal\n\nProposal: Make the example work!\n\n## Routing\n\n### Requirements\n\n1. `make install-tools`: installs every tool.\n" +
		"2. Issue tooling in `scripts/work_tickets.py`.\n3. A routed requirement.\n\n### Acceptance\n\n- [ ] Setup reports every tool.\n- [ ] Tooling has tests.\n"
	withRow3 := strings.Replace(frEvidence, "| Acceptance 1", "| Requirement 3 | complete | `abc1234` | `test`: passed |\n| Acceptance 1", 1)
	for _, rows := range []string{frEvidence, withRow3} {
		f := worker(t, "")
		issue, report := filepath.Join(f.root, "issue.md"), filepath.Join(f.root, "report.md")
		write(t, issue, body)
		write(t, report, strings.Replace(completeReport(t), frEvidence, rows, 1))
		code, _, errs := f.check(report, "--issue-body", issue)
		if rows == frEvidence && (code != 1 || !strings.Contains(errs, `missing evidence for: Requirement 3 (under "Routing")`)) || rows != frEvidence && code != 0 {
			t.Errorf("check exits %d: %s", code, errs)
		}
		write(t, report, strings.Replace(strings.Replace(completeReport(t), frEvidence, rows, 1), "| Acceptance 2 | complete | `abc1234` | `test`: passed |\n", "", 1))
		if code, _, errs := f.check(report, "--issue-body", issue); code != 1 || !strings.Contains(errs, "Acceptance 2") {
			t.Errorf("without Acceptance 2, check exits %d: %s", code, errs)
		}
	}
}

// test_field_report_check_refuses_a_release_kind_it_cannot_release.
func TestFieldReportCheckRefusesAReleaseKindItCannotRelease(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	removed := "## Removed behaviour, deleted or weakened tests, and authored prose\n\n"
	for _, c := range []struct{ old, new, refusal string }{
		{"**Release kind:** minor — adds an example command", "", `missing "**Release kind:**"`},
		{"**Release kind:** minor", "**Release kind:** huge", "Release kind 'huge' must be one of patch, minor, major"},
		{removed + "None", removed + "- **Breaking:** removed the --all option",
			"Release kind is minor, but section \"## Removed behaviour, deleted or weakened tests, and authored prose\" lists a breaking change, which is major: - **Breaking:** removed the --all option"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "se.toml"), "[project]\nversion = \"1.2.3\"\n")
		t.Chdir(dir)
		report, issue := filepath.Join(dir, "report.md"), filepath.Join(dir, "issue.md")
		write(t, report, strings.Replace(completeReport(t), c.old, c.new, 1))
		write(t, issue, frBody)
		if code, _, errs := run(t, "field-report", "--check", report, "--issue-body", issue); code != 1 || !strings.Contains(errs, c.refusal) {
			t.Errorf("check exits %d, not naming %q: %s", code, c.refusal, errs)
		}
	}
}

// test_field_report_check_accepts_a_breaking_minor_only_below_1_0: without a worktree, as CI runs
// it, the check reads project.version from the working directory's se.toml.
func TestFieldReportCheckAcceptsABreakingMinorOnlyBelow10(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	removed := "## Removed behaviour, deleted or weakened tests, and authored prose\n\nNone"
	for _, c := range []struct {
		version string
		code    int
	}{{"0.3.1", 0}, {"2.3.1", 1}} {
		dir := t.TempDir()
		report, issue := filepath.Join(dir, "report.md"), filepath.Join(dir, "issue.md")
		write(t, report, strings.Replace(completeReport(t), removed, strings.Replace(removed, "None", "- **Breaking:** removed the --all option", 1), 1))
		write(t, issue, frBody)
		write(t, filepath.Join(dir, "se.toml"), "[project]\nversion = \""+c.version+"\"\n")
		t.Chdir(dir)
		code, _, errs := run(t, "field-report", "--check", report, "--issue-body", issue)
		if code != c.code || strings.Contains(errs, "lists a breaking change, which is major") != (c.code == 1) {
			t.Errorf("%s: check exits %d: %s", c.version, code, errs)
		}
	}
}

// test_field_report_check_appends_the_guard_s_environment_line (tests/test_component_versions.py):
// --component-kinds-to appends the report's Component kinds as the release guard reads them.
func TestFieldReportCheckAppendsTheGuardSEnvironmentLine(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	dir := t.TempDir()
	body, issue, environment := filepath.Join(dir, "body.md"), filepath.Join(dir, "issue.md"), filepath.Join(dir, "github-env")
	write(t, body, strings.Replace(completeReport(t), "**Release kind:**", "**Component kinds:** se minor\n**Release kind:**", 1))
	write(t, issue, frBody)
	write(t, environment, "EARLIER=1\n")
	code, out, errs := run(t, "field-report", "--check", body, "--issue-body", issue, "--component-kinds-to", environment)
	if code != 0 || read(t, environment) != "EARLIER=1\nSE_COMPONENT_KINDS=se=minor\n" ||
		!strings.Contains(out, "Component kinds for the release guard: SE_COMPONENT_KINDS=se=minor") {
		t.Fatalf("check exits %d: %s%s; %q", code, out, errs, read(t, environment))
	}
}

// test_fleet_issues_carry_the_marker_and_the_field_report_is_no_issue: a report checked in the
// worker's checkout has only its Branch tip filled in.
func TestFleetIssuesCarryTheMarkerAndTheFieldReportIsNoIssue(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	byHand := filepath.Join(f.root, "by-hand.md")
	write(t, byHand, completeReport(t))
	code, out, errs := f.check(byHand)
	want := strings.Replace(completeReport(t), "**Branch tip:** `abc1234`", "**Branch tip:** `"+f.git("rev-parse", "HEAD")+"`", 1)
	if code != 0 || read(t, byHand) != want || strings.Contains(out, "marker") {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
}

// test_a_group_command_is_recorded_by_its_words_and_its_exit_code (tests/test_work_tickets.py)
// checked a missing file: it is refused with exit code 1, naming the file.
func TestAMissingFieldReportIsRefused(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.md")
	if code, _, errs := run(t, "field-report", "--check", missing); code != 1 || !strings.Contains(errs, "Cannot read field report "+missing) {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// The flags argparse refused: exactly one of --draft and --check, and the comment count with the
// newest comment only.
func TestFieldReportRefusesItsFlagsAsArgparseDid(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	report := filepath.Join(t.TempDir(), "report.md")
	if code, _, errs := run(t, "field-report"); code != 2 || !strings.Contains(errs, "one of the arguments --draft --check is required") {
		t.Errorf("no mode exits %d: %s", code, errs)
	}
	if code, _, _ := run(t, "field-report", "--draft", report, "--check", report); code != 2 {
		t.Errorf("both modes exit %d", code)
	}
	if code, _, errs := run(t, "field-report", "--check", report, "--comment-count", "1"); code != 1 || !strings.Contains(errs, "--comment-count and --newest-comment go together") {
		t.Errorf("a count alone exits %d: %s", code, errs)
	}
	if code, _, _ := run(t, "field-report", "--check", report, "--comment-count", "x", "--newest-comment", ""); code != 2 {
		t.Errorf("a count that is no number exits %d", code)
	}
}

// tests/test_work_publication.py's test_a_batch_boxs_second_issue_is_delivered_from_the_boxs_one_branch,
// its draft half (push and the publication guard stay Python's): a box claims each issue of its
// batch for its one branch, so the second issue, its title another, passes the draft's branch check
// there; a branch no claim names is refused (deliver checks the branch the same way).
func TestABatchBoxsSecondIssueIsDraftedOnTheBoxsOneBranch(t *testing.T) {
	f := worker(t, "")
	claim := "Started: worker session on branch `" + frBranch + "` at `" + strings.Repeat("0", 40) + "`"
	issue := &fakeIssue{body: frBody, title: "second-issue-of-the-batch",
		comments: []map[string]any{{"body": claim, "created_at": "2026-11-04T09:00:00Z"}}}
	f.answering(issue)
	f.intake(issue)
	if code, _, errs := f.draft(filepath.Join(f.root, "report.md")); code != 0 {
		t.Fatalf("the box's second issue is refused on the box's branch (exit %d): %s", code, errs)
	}
	f.git("checkout", "-q", "-b", "unclaimed-branch")
	if code, _, errs := f.draft(filepath.Join(f.root, "other.md")); code != 1 ||
		!strings.Contains(errs, "does not match the work issue's claimed branch '"+frBranch+"'") {
		t.Fatalf("an unclaimed branch exits %d: %s", code, errs)
	}
}
