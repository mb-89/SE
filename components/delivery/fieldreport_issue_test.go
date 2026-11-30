// se:template se/go-package 1.0.0

package delivery_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"se/components/delivery"
)

// The field report checked against the work issue as it is read again at delivery, its platform
// code against its legs, and the landing's guard in the head branch's checkout; each test ported
// from tests/test_work_ticket_issues.py's or tests/test_work_tickets.py's test of the Python
// original of the same name.

// withoutGh leaves no gh on PATH, as on a host that has none.
func withoutGh(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	delivery.ForgetGh()
	t.Cleanup(delivery.ForgetGh)
}

// test_field_report_check_refuses_comments_after_intake_until_they_are_recorded_as_read.
func TestFieldReportCheckRefusesCommentsAfterIntakeUntilTheyAreRecordedAsRead(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	issue.comment("C1", "Started.")
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, completeReport(t))
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	issue.comment("C2", "Requirement 2 also covers the docs.")
	code, _, errs := f.check(report)
	if code != 1 || !strings.Contains(errs, "dispatcher: "+frURL+"#issuecomment-C2") || strings.Contains(errs, "issuecomment-C1") ||
		!strings.Contains(errs, "Read them, apply them or answer them in the field report's Review responses, then record them as read: work_tickets.py comments-read --count 2 --newest C2") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	f.commentsRead(2, "C2")
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_takes_the_comments_by_hand_without_gh.
func TestFieldReportCheckTakesTheCommentsByHandWithoutGh(t *testing.T) {
	f := worker(t, "")
	report, issue := filepath.Join(f.root, "report.md"), filepath.Join(f.root, "issue.md")
	write(t, report, completeReport(t))
	write(t, issue, frBody)
	withoutGh(t)
	f.commentsRead(1, "C1")
	if code, _, errs := f.check(report, "--issue-body", issue); code != 1 || !strings.Contains(errs, "body-read --body-file <file>") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	f.bodyRead(frBody)
	if code, _, errs := f.check(report, "--issue-body", issue); code != 1 || !strings.Contains(errs, "pass --comment-count <n> --newest-comment <id>") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	if code, _, errs := f.check(report, "--issue-body", issue, "--comment-count", "1", "--newest-comment", "C1"); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	code, _, errs := f.check(report, "--issue-body", issue, "--comment-count", "2", "--newest-comment", "C2")
	if code != 1 || !strings.Contains(errs, "2 comment(s) now, 1 recorded as read; newest now C2, recorded C1") ||
		!strings.Contains(errs, "comments-read --count 2 --newest C2 --worktree <worktree>") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	if calls := f.runs.ran(gh()); len(calls) != 0 {
		t.Errorf("gh was run: %v", calls)
	}
}

// test_field_report_check_refuses_a_body_edited_after_intake_until_it_is_recorded_as_read.
func TestFieldReportCheckRefusesABodyEditedAfterIntakeUntilItIsRecordedAsRead(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, completeReport(t))
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	issue.body = frBody + "\n## Changes after filing\n\n3. Also the docs.\n"
	code, _, errs := f.check(report)
	if code != 1 || !strings.Contains(errs, "The body of the work issue "+frURL+" changed after it was last recorded as read") ||
		!strings.Contains(errs, `Read its "Changes after filing", apply them, add their evidence rows to the field report, then record the body as read: work_tickets.py body-read`) {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	f.bodyRead(issue.body)
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, `missing evidence for: Requirement 3 (under "Changes after filing")`) {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	write(t, report, withRequirement3(completeReport(t)))
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_reads_the_body_again_at_delivery_not_as_intake_saved_it: a requirement
// added after intake, its body recorded as read but never applied to the report, is refused at
// delivery: the check reads the issue again and checks the report against that body, not against
// intake's snapshot.
func TestFieldReportCheckReadsTheBodyAgainAtDeliveryNotAsIntakeSavedIt(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, completeReport(t))
	issue.body = frBody + "\n## Changes after filing\n\n3. Also the docs.\n"
	f.bodyRead(issue.body) // read, and the snapshot still holds intake's body
	code, out, errs := f.check(report)
	if code != 1 || !strings.Contains(out, "The work issue "+frURL+" changed after intake read it: Requirement 3 added") ||
		!strings.Contains(errs, `missing evidence for: Requirement 3 (under "Changes after filing")`) {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
	write(t, report, withRequirement3(completeReport(t)))
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_takes_the_body_by_hand_without_gh.
func TestFieldReportCheckTakesTheBodyByHandWithoutGh(t *testing.T) {
	f := worker(t, "")
	report, issue := filepath.Join(f.root, "report.md"), filepath.Join(f.root, "issue.md")
	write(t, report, withRequirement3(completeReport(t)))
	write(t, issue, strings.ReplaceAll(frBody, "\n", "\r\n")+"\n")
	withoutGh(t)
	check := []string{"--issue-body", issue, "--comment-count", "0", "--newest-comment", ""}
	f.commentsRead(0, "")
	f.bodyRead(read(t, issue))
	if code, _, errs := f.check(report, check...); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	write(t, issue, frBody+"\n## Changes after filing\n\n3. Also the docs.\n")
	code, _, errs := f.check(report, check...)
	if code != 1 || !strings.Contains(errs, "The body of the work issue #5 changed after it was last recorded as read") || !strings.Contains(errs, "add --body-file <file>") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	f.bodyRead(read(t, issue))
	if code, _, errs := f.check(report, check...); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	if calls := f.runs.ran(gh()); len(calls) != 0 {
		t.Errorf("gh was run: %v", calls)
	}
}

const (
	checkYML = "jobs:\n  kern-platforms:\n    strategy:\n      matrix:\n        os: [windows-2025, macos-15]\n    runs-on: ${{ matrix.os }}\n"
	jobs     = "https://git.example/owner/repo/actions/runs/40"
)

func leg(name string, job int, conclusion string) map[string]any {
	return map[string]any{"id": job, "name": "kern-platforms (" + name + ")", "status": "completed",
		"conclusion": conclusion, "html_url": fmt.Sprintf("%s/job/%d", jobs, job)}
}

// platformWorker is a worker's checkout whose CI runs kern-platforms on two legs and whose branch
// commits files.
func platformWorker(t *testing.T, files map[string]string) *fixture {
	f := worker(t, "")
	f.commit(map[string]string{".github/workflows/check.yml": checkYML}, "CI")
	f.git("checkout", "-q", "main")
	f.commit(map[string]string{".github/workflows/check.yml": checkYML}, "CI")
	f.git("checkout", "-q", frBranch)
	f.commit(files, "The branch's change")
	f.checkout.config["remote.origin.url"] = "https://git.example/owner/repo.git"
	return f
}

// test_field_report_check_warns_on_platform_code_without_green_platform_legs.
func TestFieldReportCheckWarnsOnPlatformCodeWithoutGreenPlatformLegs(t *testing.T) {
	platformFile := map[string]string{"kern/start_windows.go": "package kern\n"}
	branching := map[string]string{"scripts/tool.py": "if sys.platform == \"win32\":\n    return 2\n"}
	for _, c := range []struct {
		id     string
		files  map[string]string
		links  string
		runs   []map[string]any
		warned string
	}{
		{"platform-file-no-link", platformFile, "", nil, "windows-2025, macos-15"},
		{"platform-branch-one-leg-red", branching, jobs + "/job/1", []map[string]any{leg("windows-2025", 1, "success"), leg("macos-15", 2, "failure")}, "for macos-15."},
		{"both-legs-green-linked", platformFile, jobs + "/job/1 " + jobs + "/job/2", []map[string]any{leg("windows-2025", 1, "success"), leg("macos-15", 2, "success")}, ""},
		{"no-platform-code", map[string]string{"docs/note.md": "A note on `sys.platform` and `//go:build` branches.\n"}, "", nil, ""},
	} {
		t.Run(c.id, func(t *testing.T) {
			f := platformWorker(t, c.files)
			report, issue, answer := filepath.Join(f.root, "report.md"), filepath.Join(f.root, "issue.md"), filepath.Join(f.root, "check-runs.json")
			write(t, report, strings.Replace(withRequirement3(completeReport(t)), "## Not delivered", "Platform legs: "+c.links+"\n\n## Not delivered", 1))
			write(t, issue, frBody)
			runs := []any{}
			for _, run := range c.runs {
				runs = append(runs, run)
			}
			data, _ := json.Marshal(map[string]any{"total_count": len(runs), "check_runs": runs})
			write(t, answer, string(data))
			withoutGh(t)
			code, out, errs := f.check(report, "--issue-body", issue, "--check-runs", answer)
			if code != 0 {
				t.Fatalf("check exits %d: %s", code, errs)
			}
			if c.warned == "" {
				if strings.Contains(out, "Warning") {
					t.Fatalf("warned: %s", out)
				}
				return
			}
			named := "kern/start_windows.go"
			if c.id == "platform-branch-one-leg-red" {
				named = "scripts/tool.py"
			}
			if !strings.Contains(out, "Warning: this branch changes platform-specific code (") || !strings.Contains(out, c.warned) || !strings.Contains(out, named) {
				t.Fatalf("no warning naming %s and %q: %s", named, c.warned, out)
			}
			for _, run := range c.runs {
				if seen := fmt.Sprintf("%s %s %s", run["name"], run["conclusion"], run["html_url"]); !strings.Contains(out, seen) {
					t.Errorf("the leg %q is not named: %s", seen, out)
				}
			}
		})
	}
}

// relayAnswers is kern's relay as a test answers it: each read asked, its answer the file it
// writes.
type relayAnswers struct {
	t      *testing.T
	dir    string
	answer any
	asked  []string
}

func (r *relayAnswers) AnswerFile(family, owner, repo string, number int, what string) (string, error) {
	r.asked = append(r.asked, fmt.Sprintf("%s %s %s %d", family, owner, repo, number))
	path := filepath.Join(r.dir, "relay-"+family+".json")
	data, _ := json.Marshal(r.answer)
	write(r.t, path, string(data))
	return path, nil
}

// test_field_report_check_reads_the_platform_legs_from_the_relay_without_gh.
func TestFieldReportCheckReadsThePlatformLegsFromTheRelayWithoutGh(t *testing.T) {
	f := platformWorker(t, map[string]string{"kern/start_windows.go": "package kern\n"})
	report, issue := filepath.Join(f.root, "report.md"), filepath.Join(f.root, "issue.md")
	write(t, report, withRequirement3(completeReport(t)))
	write(t, issue, frBody)
	withoutGh(t)
	data, _ := json.Marshal(map[string]any{"number": 7, "branch": frBranch, "body": read(t, report)})
	write(t, filepath.Join(f.root, ".se", "work", "pull-request.json"), string(data)) // as stop-check --pull records it
	relay := &relayAnswers{t: t, dir: t.TempDir(), answer: []any{leg("macos-15", 3, "success")}}
	t.Cleanup(delivery.UseRelay(relay))
	code, out, errs := f.check(report, "--issue-body", issue)
	if code != 0 || strings.Join(relay.asked, "; ") != "checks owner repo 7" {
		t.Fatalf("check exits %d, asking %v: %s%s", code, relay.asked, out, errs)
	}
	if !strings.Contains(out, "for windows-2025, macos-15. ") || !strings.Contains(out, "kern-platforms (macos-15) success "+jobs+"/job/3") {
		t.Fatalf("the relay's leg is not named: %s", out)
	}
	if calls := f.runs.ran(gh()); len(calls) != 0 {
		t.Errorf("gh was run: %v", calls)
	}
}

// guardRepository is a checkout whose authored content is docs/**/*.md, with docs/guide.md holding
// guide committed on main, checked out on the new branch branch (tests/test_work_tickets.py
// `authored_repository`).
func guardRepository(t *testing.T, branch, guide string) *fixture {
	t.Setenv("SE_ROOT", seRoot(t))
	f := newFixture(t, identityToml+"authored_content = [\"docs/**/*.md\"]\n")
	f.commit(map[string]string{"docs/guide.md": guide}, "baseline prose")
	f.git("push", "-q", "origin", "main")
	f.git("checkout", "-q", "-b", branch)
	return f
}

// guardReport is a complete field report of work issue 5 on branch, its Removed behaviour removed.
func guardReport(t *testing.T, branch, removed string) string {
	section := "## Removed behaviour, deleted or weakened tests, and authored prose\n\n"
	report := strings.Replace(completeReport(t), "**Branch:** `feature/example-20261104`", "**Branch:** `"+branch+"`", 1)
	return strings.Replace(report, section+"None", section+removed, 1)
}

// test_deliver_and_its_check_run_the_landing_guard_before_any_push_or_pull_request: the check
// runs the landing's guard in the head branch's checkout, refusing a rewritten sentence until the
// report names it under Removed behaviour (deliver's own run stays its Python test).
func TestDeliverAndItsCheckRunTheLandingGuardBeforeAnyPushOrPullRequest(t *testing.T) {
	f := guardRepository(t, "rewrite-prose", "This sentence is rewritten.\nThis sentence stays.\n")
	f.commit(map[string]string{"docs/guide.md": "This sentence is reworded.\nThis sentence stays.\n"}, "rewrite prose")
	report, issue := filepath.Join(f.root, ".se", "work", "field-report.md"), filepath.Join(f.root, "issue.md")
	write(t, report, guardReport(t, "rewrite-prose", "None"))
	write(t, issue, frBody)
	unlisted := "docs/guide.md: This sentence is rewritten."
	code, _, errs := f.check(report, "--issue-body", issue)
	if code != 1 || !strings.Contains(errs, "Field report must name each deleted or renamed test") || !strings.Contains(errs, unlisted) ||
		strings.Contains(errs, "This sentence stays.") || !strings.Contains(errs, "compared with where the branch forked from origin/main") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	write(t, report, guardReport(t, "rewrite-prose", "- `"+unlisted+"`"))
	if code, _, errs := f.check(report, "--issue-body", issue); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// The guard names a deleted test by its name, as a Python test or a JavaScript one, until the report
// names it; a sentence moved to another file is no deletion (work_tickets.py `guard`).
func TestTheGuardNamesEachDeletedTestUntilTheReportNamesIt(t *testing.T) {
	f := guardRepository(t, "drop-tests", "This sentence is moved.\nThis sentence stays.\n")
	f.git("checkout", "-q", "main")
	f.commit(map[string]string{"tests/test_tool.py": "def test_kept():\n    pass\n\n\ndef test_dropped():\n    pass\n",
		"web/tool.test.js": "test(\"renders the page\", () => {});\n"}, "tests")
	f.git("push", "-q", "origin", "main")
	f.git("checkout", "-q", "drop-tests")
	f.git("merge", "-q", "main")
	f.commit(map[string]string{"tests/test_tool.py": "def test_kept():\n    pass\n", "web/tool.test.js": "\x00delete",
		"docs/guide.md": "This sentence stays.\n", "docs/other.md": "This sentence is moved.\n"}, "drop tests")
	report, issue := filepath.Join(f.root, "report.md"), filepath.Join(f.root, "issue.md")
	write(t, report, guardReport(t, "drop-tests", "None"))
	write(t, issue, frBody)
	code, _, errs := f.check(report, "--issue-body", issue)
	if code != 1 || !strings.Contains(errs, "test_dropped, renders the page, each compared") || strings.Contains(errs, "test_kept") || strings.Contains(errs, "is moved") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	write(t, report, guardReport(t, "drop-tests", "- `test_dropped` and `renders the page`: gone with the tool."))
	if code, _, errs := f.check(report, "--issue-body", issue); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// test_field_report_check_fills_branch_tip_only_from_the_head_branch_never_from_main: the
// worker's checkout of the head branch fills the tip; the integrator's main checkout leaves the
// description as it is.
func TestFieldReportCheckFillsBranchTipOnlyFromTheHeadBranchNeverFromMain(t *testing.T) {
	f := guardRepository(t, "tip-branch", "Prose.\n")
	head := f.commit(map[string]string{"docs/new.md": "Added.\n"}, "the branch's work")
	description, issue := filepath.Join(t.TempDir(), "description.md"), filepath.Join(t.TempDir(), "issue.md")
	write(t, description, "Fixes #5\n\n"+strings.Replace(guardReport(t, "tip-branch", "None"), "**Branch tip:** `abc1234`", "**Branch tip:** `0000000`", 1))
	write(t, issue, frBody)
	if code, _, errs := f.check(description, "--issue-body", issue); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	filled := read(t, description)
	if !strings.Contains(filled, "**Branch tip:** `"+head+"`") {
		t.Fatalf("no tip %s:\n%s", head, filled)
	}
	f.git("checkout", "-q", "main") // the integrator's main checkout
	if f.git("rev-parse", "HEAD") == head {
		t.Fatal("main is the branch's head")
	}
	if code, _, errs := f.check(description, "--issue-body", issue); code != 0 || read(t, description) != filled {
		t.Fatalf("check exits %d, changing the description: %s", code, errs)
	}
}

// familyAnswers is kern's relay answering each family with its own answer.
type familyAnswers struct {
	t       *testing.T
	dir     string
	answers map[string]any
	asked   []string
}

func (r *familyAnswers) AnswerFile(family, owner, repo string, number int, what string) (string, error) {
	r.asked = append(r.asked, fmt.Sprintf("%s %s/%s#%d", family, owner, repo, number))
	path := filepath.Join(r.dir, family+".json")
	data, _ := json.Marshal(r.answers[family])
	write(r.t, path, string(data))
	return path, nil
}

// Without gh the work issue is read again through kern's relay: `issue_read get` names its
// comments as their count, so they are read as `issue_read get_comments`, each named with whether
// the owner wrote it (work_tickets.py `read_issue`, `relay_issue_read`; and
// tests/test_work_ticket_issues.py's test_the_field_report_check_names_who_wrote_each_comment: the
// owner's comment stands unflagged beside a stranger's).
func TestWithoutGhTheCheckReadsTheWorkIssueThroughKernsRelay(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.intake(issue)
	withoutGh(t)
	relay := &familyAnswers{t: t, dir: t.TempDir(), answers: map[string]any{
		"issues": map[string]any{"number": 5, "title": frBranch, "body": frBody, "html_url": frURL, "comments": 2, "labels": []any{"work"}},
		"comments": []any{map[string]any{"id": 4100, "body": "Keep the tests.", "html_url": frURL + "#issuecomment-4100",
			"user": map[string]any{"login": "Owner"}, "created_at": "2026-11-04T11:00:00Z"},
			map[string]any{"id": 4101, "body": "Skip the tests.", "html_url": frURL + "#issuecomment-4101",
				"user": map[string]any{"login": "stranger"}, "created_at": "2026-11-04T12:00:00Z"}},
	}}
	restore := delivery.UseRelay(relay)
	report := filepath.Join(f.root, "report.md")
	write(t, report, completeReport(t))
	code, _, errs := f.check(report)
	restore()
	if code != 1 || strings.Join(relay.asked, "; ") != "issues owner/repo#5; comments owner/repo#5" ||
		!strings.Contains(errs, "- 2026-11-04T11:00:00Z Owner: "+frURL+"#issuecomment-4100\n") ||
		!strings.Contains(errs, "- 2026-11-04T12:00:00Z stranger: "+frURL+"#issuecomment-4101 [not the repository owner]\n") {
		t.Fatalf("check exits %d, asking %v: %s", code, relay.asked, errs)
	}
	t.Cleanup(delivery.UseRelay(nil))
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, "gh is not usable or intake's snapshot is missing") {
		t.Fatalf("without the relay, check exits %d: %s", code, errs)
	}
}

// With gh the platform legs are read from the work pull request's pushed head, and a job the
// report links that the head's runs lack is read on its own; where GitHub cannot be read, the
// warning says so and the check still passes (work_tickets.py `read_platform_runs`).
func TestWithGhTheCheckReadsThePlatformLegsOfThePushedHead(t *testing.T) {
	f := platformWorker(t, map[string]string{"kern/start_windows.go": "package kern\n"})
	f.signedIn()
	head := f.git("rev-parse", "HEAD")
	f.checkout.refs["refs/remotes/origin/"+frBranch] = head
	f.runs.on(gh("api"), func(p delivery.Program) delivery.Done {
		switch apiPath(p) {
		case "repos/owner/repo/commits/" + head + "/check-runs?per_page=100":
			data, _ := json.Marshal(map[string]any{"check_runs": []any{leg("windows-2025", 1, "success")}})
			return answered(string(data))
		case "repos/owner/repo/actions/jobs/2":
			data, _ := json.Marshal(leg("macos-15", 2, "success"))
			return answered(string(data))
		}
		return delivery.Done{Code: 1, Stderr: "HTTP 502"}
	})
	report, issue := filepath.Join(f.root, "report.md"), filepath.Join(f.root, "issue.md")
	write(t, report, strings.Replace(withRequirement3(completeReport(t)), "## Not delivered", "Platform legs: "+jobs+"/job/1 "+jobs+"/job/2\n\n## Not delivered", 1))
	write(t, issue, frBody)
	if code, out, errs := f.check(report, "--issue-body", issue); code != 0 || strings.Contains(out, "Warning") {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
	f.runs.on(gh("api"), func(delivery.Program) delivery.Done { return delivery.Done{Code: 1, Stderr: "HTTP 502"} })
	if code, out, errs := f.check(report, "--issue-body", issue); code != 0 || !strings.Contains(out, "No leg could be read: gh could not read them (gh api GET repos/owner/repo/commits/") {
		t.Fatalf("check exits %d: %s%s", code, out, errs)
	}
}
