// se:template se/go-package 1.0.0

package delivery_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/components/clock"
	"kern/v4/components/github"
	"kern/v4/components/github/githubtest"
	"kern/v4/git"
	kernhost "kern/v4/host"
	"kern/v4/index"
	"kern/v4/mcp"
	"se/components/delivery"
	publiccheck "se/components/public-check"
	"se/components/template"
)

// deliver, each test ported from the test of its Python original of the same name in
// tests/test_work_ticket_issues.py, tests/test_work_tickets.py or tests/test_work_publication.py:
// a worker's checkout on the git sim, its origin reached by its host's URL, gh answering its work
// issue and its pull requests, and the programs deliver runs faked: `work_tickets.py sync` merges
// origin's main through the git sim, `work_tickets.py push` pushes the branch, the suite and the
// public check record their verdicts.

// fakePulls are the pull requests of one repository as the core that serves the checkout writes
// them for deliver, its templates component's fill with --repo: #7, once opened, in its state.
type fakePulls struct {
	mu     sync.Mutex
	slug   string           // the repository the fill writes to
	state  string           // #7's state, "" while there is none
	inputs []map[string]any // each write's head, base, title and body
	calls  []string         // "POST repos/<slug>/pulls", or "PATCH repos/<slug>/pulls/<n>"
	argv   [][]string       // each call's arguments
}

func (p *fakePulls) written(method string) []map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []map[string]any
	for i, call := range p.calls {
		if strings.HasPrefix(call, method+" ") {
			out = append(out, p.inputs[i])
		}
	}
	return out
}

// last is the body of the newest write.
func (p *fakePulls) last(t *testing.T) string {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := len(p.inputs) - 1; i >= 0; i-- {
		if p.inputs[i] != nil {
			return p.inputs[i]["body"].(string)
		}
	}
	t.Fatal("no pull request was written")
	return ""
}

// argAfter is the argument after flag in argv, "" without it.
func argAfter(argv []string, flag string) string {
	for i, a := range argv {
		if a == flag && i+1 < len(argv) {
			return argv[i+1]
		}
	}
	return ""
}

// Call answers deliver's call of the core's `templates fill --repo` as the fill writes: with
// --head it updates #7 where it is open, else the pull request --pull names, else opens #7; its
// answer is the fill's.
func (p *fakePulls) Call(_ context.Context, command string, args []string) (kernhost.CallAnswer, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if command != "templates fill" || argAfter(args, "--repo") != p.slug {
		return kernhost.CallAnswer{Error: fmt.Sprintf("the core was asked %s %v", command, args)}, nil
	}
	body, err := os.ReadFile(argAfter(args, "--body-file"))
	if err != nil {
		return kernhost.CallAnswer{}, err
	}
	p.argv = append(p.argv, args)
	p.inputs = append(p.inputs, map[string]any{"head": argAfter(args, "--head"), "base": argAfter(args, "--base"),
		"title": argAfter(args, "--title"), "body": string(body)})
	number, what := argAfter(args, "--pull"), "updated"
	if p.state == "open" {
		number = "7"
	}
	if number == "" {
		number, what, p.state = "7", "opened", "open"
		p.calls = append(p.calls, "POST repos/"+p.slug+"/pulls")
	} else {
		p.calls = append(p.calls, "PATCH repos/"+p.slug+"/pulls/"+number)
	}
	return kernhost.CallAnswer{Text: fmt.Sprintf("passes\n%s %s#%s: https://git.example/%s/pull/%s\n", what, p.slug, number, p.slug, number)}, nil
}

// pulling makes p the pull requests of slug, written through the core that serves the checkout.
func (f *fixture) pulling(p *fakePulls, slug string) {
	p.slug = slug
	f.t.Cleanup(delivery.UseCore(p))
}

// syncing answers `work_tickets.py sync` as it merges: origin's main fetched and merged through the
// git sim, else the local main without origin.
func (f *fixture) syncing() {
	f.runs.on(seScript("work_tickets.py", "sync"), func(delivery.Program) delivery.Done {
		ctx, ref := context.Background(), "origin/main"
		if _, err := git.Run(ctx, f.root, "remote", "get-url", "origin"); err != nil {
			ref = "main"
		} else if _, err := git.Run(ctx, f.root, "fetch", "origin"); err != nil {
			return delivery.Done{Code: 1, Stderr: "error: Cannot fetch origin: " + err.Error() + "\n"}
		}
		if out, err := git.Run(ctx, f.root, "merge", "--no-edit", ref); err != nil {
			return delivery.Done{Code: 1, Stderr: "error: Cannot merge " + ref + " due to a merge conflict or merge failure: " + out + "\n"}
		}
		return delivery.Done{Stdout: "Merged main " + f.short(ref) + "\n"}
	})
}

// pushing answers `work_tickets.py push <branch>` as it pushes, through the git sim: each commit
// pushed, in order.
func (f *fixture) pushing() *[]string {
	pushed := &[]string{}
	f.runs.on(seScript("work_tickets.py", "push"), func(p delivery.Program) delivery.Done {
		branch := argAfter(p.Argv, "push")
		if _, err := git.Run(context.Background(), f.root, "push", "-u", "origin", branch); err != nil {
			return delivery.Done{Code: 1, Stderr: "error: " + err.Error() + "\n"}
		}
		*pushed = append(*pushed, f.git("rev-parse", branch))
		return delivery.Done{}
	})
	return pushed
}

// accepting makes every tree acceptable: the suite and the public check, which deliver runs on a
// tree without their verdicts, pass and record them.
func (f *fixture) accepting() {
	f.runs.on(seScript("work_tickets.py", "suite"), func(delivery.Program) delivery.Done {
		f.record(delivery.SuiteVerdict, "HEAD", true)
		return delivery.Done{}
	})
	f.t.Cleanup(delivery.CheckPublic(func(*publiccheck.Options, io.Writer) int {
		f.record(delivery.PublicCheckVerdict, "HEAD", true)
		return 0
	}))
}

// hosted makes origin reached by url, as a host's URL reaches its repository.
func (f *fixture) hosted(url string) {
	f.sim.alias(url, f.origin)
	f.checkout.config["remote.origin.url"] = url
}

// delivering readies f to deliver: origin on git.example, its programs faked, its pull requests
// answered by the returned fake, and the field report at .se/work/field-report.md.
func (f *fixture) delivering(report string) (*fakePulls, *[]string) {
	f.hosted("https://git.example/owner/repo.git")
	pulls := &fakePulls{}
	f.pulling(pulls, "owner/repo")
	f.syncing()
	f.accepting()
	f.runs.on(seScript("work_tickets.py", "major-guide-gate"), func(delivery.Program) delivery.Done {
		return delivery.Done{Stdout: "major-guide gate: passed\n"}
	})
	if report != "" {
		write(f.t, f.reportFile(), report)
	}
	return pulls, f.pushing()
}

func (f *fixture) reportFile() string { return filepath.Join(f.root, ".se", "work", "field-report.md") }

// deliver runs `se delivery deliver` in the worker's checkout, with args.
func (f *fixture) deliver(args ...string) (int, string, string) {
	f.t.Helper()
	return f.run(append([]string{"deliver", "--worktree", f.root}, args...)...)
}

// intaken is a worker's checkout on frBranch with intake's records of issue, gh answering it, ready
// to deliver report.
func intaken(t *testing.T, issue *fakeIssue, report string) (*fixture, *fakePulls, *[]string) {
	f := worker(t, "")
	f.answering(issue)
	f.intake(issue)
	pulls, pushed := f.delivering(report)
	return f, pulls, pushed
}

// authorizedFix is report as an authorized fix's, without a work issue.
func authorizedFix(report string) string {
	return strings.Replace(report, "**Work issue:** #5", "**Work issue:** none, authorized fix", 1)
}

// noWrites fails the test where a pull request was written or a commit pushed.
func noWrites(t *testing.T, pulls *fakePulls, pushed *[]string) {
	t.Helper()
	if len(pulls.written("POST"))+len(pulls.written("PATCH")) > 0 || len(*pushed) > 0 {
		t.Errorf("delivered: pull requests %v, pushed %v", pulls.calls, *pushed)
	}
}

// issueWrites are the gh calls that wrote an issue.
func (f *fixture) issueWrites() []delivery.Program {
	return f.runs.ran(func(p delivery.Program) bool {
		return gh("api")(p) && strings.Contains(apiPath(p), "/issues") && argAfter(p.Argv, "-X") != "GET"
	})
}

const changedBody = frBody + "\n## Changes after filing\n\n3. Also the docs.\n"

// test_deliver_checks_the_report_against_the_body_read_at_delivery.
func TestDeliverChecksTheReportAgainstTheBodyReadAtDelivery(t *testing.T) {
	issue := &fakeIssue{body: frBody}
	f, pulls, pushed := intaken(t, issue, completeReport(t))
	issue.body = changedBody
	f.bodyRead(issue.body)
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, "missing evidence for: Requirement 3") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
}

// test_deliver_refuses_a_body_edited_after_intake_before_pushing.
func TestDeliverRefusesABodyEditedAfterIntakeBeforePushing(t *testing.T) {
	issue := &fakeIssue{body: frBody}
	f, pulls, pushed := intaken(t, issue, completeReport(t))
	issue.body = changedBody
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, "changed after it was last recorded as read") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
}

// test_deliver_refuses_comments_after_intake_before_pushing.
func TestDeliverRefusesCommentsAfterIntakeBeforePushing(t *testing.T) {
	issue := &fakeIssue{body: frBody}
	f, pulls, pushed := intaken(t, issue, completeReport(t))
	issue.comment("C1", "Change of plan.")
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, frURL+"#issuecomment-C1") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
}

// test_deliver_is_idempotent_and_prints_configured_notification.
func TestDeliverIsIdempotentAndPrintsConfiguredNotification(t *testing.T) {
	for _, labels := range [][]any{{"work"}, {"work", "discovery"}} {
		t.Run(labels[len(labels)-1].(string), func(t *testing.T) {
			issue := &fakeIssue{body: frBody, labels: labels}
			f, pulls, pushed := intaken(t, issue, completeReport(t))
			write(t, delivery.LocalConfigPath(), "integrator_session = \"ahp-session:/integrator\"\n")
			code, out, errs := f.deliver()
			if code != 0 || !strings.Contains(out, "Notify ahp-session:/integrator: field report in PR #7 for "+frBranch+"\n") ||
				!strings.Contains(out, "Accepted: HEAD carries the verdicts the integration branch main needs\n") {
				t.Fatalf("deliver exits %d: %s%s", code, out, errs)
			}
			head := f.git("rev-parse", "HEAD")
			if !reflect.DeepEqual(*pushed, []string{head}) || len(pulls.written("POST")) != 1 || len(f.issueWrites()) != 0 {
				t.Fatalf("pushed %v, pull requests %v, issue writes %v", *pushed, pulls.calls, f.issueWrites())
			}
			description := pulls.last(t)
			inner := strings.ReplaceAll(strings.ReplaceAll(description, frBegin, ""), frEnd, "")
			if !strings.HasPrefix(description, "Fixes "+frURL+"\n\n"+frBegin+"\n**Work issue:** #5") || !strings.HasSuffix(description, frEnd+"\n") ||
				strings.Contains(inner, "<!--") || strings.Contains(description, "\n\n\n") || !strings.Contains(description, "**Branch tip:** `"+head+"`") {
				t.Fatalf("the description:\n%s", description)
			}
			code, out, errs = f.deliver("--integrator-session", "ahp-session:/other")
			if code != 0 || !strings.Contains(out, "Notify ahp-session:/other: field report in PR #7") {
				t.Fatalf("deliver again exits %d: %s%s", code, out, errs)
			}
			edits := pulls.written("PATCH")
			if len(pulls.written("POST")) != 1 || len(edits) != 1 || pulls.calls[len(pulls.calls)-1] != "PATCH repos/owner/repo/pulls/7" ||
				edits[0]["body"] != description || edits[0]["title"] != frBranch || len(f.issueWrites()) != 0 {
				t.Fatalf("pull requests %v", pulls.calls)
			}
		})
	}
}

// test_deliver_writes_fixes_for_a_partial_on_every_delivery_and_warns_of_a_piece_naming_no_issue:
// deliver derives the closing word: a partial whose pieces left have their homes lands complete,
// so its description says `Fixes`, and a redelivery writes the same; a piece naming no issue is
// warned about, as the landing refuses it, and still delivered.
func TestDeliverWritesFixesForAPartialOnEveryDeliveryAndWarnsOfAPieceNamingNoIssue(t *testing.T) {
	report := strings.Replace(strings.Replace(completeReport(t), "**Result:** complete", "**Result:** partial", 1),
		"## Not delivered\n\n", "## Not delivered\n\n- **R2:** blocked by kern's release; its home is #12.\n\n", 1)
	f, pulls, _ := intaken(t, &fakeIssue{body: frBody}, report)
	code, out, errs := f.deliver()
	if code != 0 || strings.Contains(out, "warning: deliver: the landing refuses") {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	description := pulls.last(t)
	if !strings.HasPrefix(description, "Fixes "+frURL+"\n") || !strings.Contains(description, "**Result:** partial") {
		t.Fatalf("the description:\n%s", description)
	}
	if code, out, errs := f.deliver(); code != 0 || len(pulls.written("PATCH")) != 1 || pulls.last(t) != description {
		t.Fatalf("deliver again exits %d: %s%s", code, out, errs)
	}
	write(t, f.reportFile(), strings.Replace(read(t, f.reportFile()), "its home is #12.\n", "its home is #12.\n- **R3:** left.\n", 1))
	code, out, errs = f.deliver()
	if code != 0 || !strings.Contains(out, "warning: deliver: the landing refuses this partial delivery until each piece left has its home") ||
		!strings.Contains(out, "these name no issue: R3.") {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if body := pulls.last(t); !strings.HasPrefix(body, "Fixes "+frURL+"\n") || !strings.Contains(body, "- **R3:** left.") {
		t.Fatalf("the description:\n%s", body)
	}
}

// test_deliver_records_the_tip_it_delivers: deliver records the delivered tip in the checkout,
// which the pre-push hook's guard reads (docs/fleet.md "Late push", verified_test.go).
func TestDeliverRecordsTheTipItDelivers(t *testing.T) {
	f, _, _ := intaken(t, &fakeIssue{body: frBody}, completeReport(t))
	work := filepath.Join(f.root, ".se", "work")
	if delivery.LoadDelivered(work) != nil {
		t.Fatal("a tip is recorded before deliver")
	}
	if code, out, errs := f.deliver(); code != 0 {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if got := delivery.LoadDelivered(work); got == nil || *got != (delivery.Delivered{Branch: frBranch, Tip: f.git("rev-parse", "HEAD")}) {
		t.Fatalf("recorded %+v", got)
	}
}

// test_a_deliver_that_fails_after_recording_puts_the_record_back.
func TestADeliverThatFailsAfterRecordingPutsTheRecordBack(t *testing.T) {
	f, _, _ := intaken(t, &fakeIssue{body: frBody}, completeReport(t))
	f.runs.on(seScript("work_tickets.py", "push"), func(delivery.Program) delivery.Done {
		return delivery.Done{Code: 1, Stderr: "error: push refused\n"}
	})
	code, _, errs := f.deliver()
	if code != 1 || strings.Count(errs, "error: ") != 1 || !strings.Contains(errs, "error: push refused\n") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	if got := delivery.LoadDelivered(filepath.Join(f.root, ".se", "work")); got != nil {
		t.Fatalf("recorded %+v", got)
	}
}

// test_deliver_uses_only_an_open_pull_request.
func TestDeliverUsesOnlyAnOpenPullRequest(t *testing.T) {
	for _, c := range []struct {
		state   string
		creates bool
	}{{"open", false}, {"merged", true}, {"closed", true}, {"", true}} {
		t.Run("state "+c.state, func(t *testing.T) {
			f, pulls, _ := intaken(t, &fakeIssue{body: frBody}, completeReport(t))
			pulls.state = c.state
			if code, out, errs := f.deliver(); code != 0 {
				t.Fatalf("deliver exits %d: %s%s", code, out, errs)
			}
			if created := len(pulls.written("POST")) == 1; created != c.creates {
				t.Fatalf("pull requests %v", pulls.calls)
			}
		})
	}
}

// test_deliver_writes_the_report_into_the_pull_request_on_origin_and_files_no_issue: the work
// issue lives on the tracker, the pull request goes to origin's source repository.
func TestDeliverWritesTheReportIntoThePullRequestOnOriginAndFilesNoIssue(t *testing.T) {
	for _, branch := range []string{frBranch, "example-work"} {
		t.Run(branch, func(t *testing.T) {
			t.Setenv("SE_ROOT", seRoot(t))
			f := newFixture(t, "")
			f.git("checkout", "-q", "-b", branch)
			f.commit(map[string]string{"work.txt": "work"}, "Work")
			issue := &fakeIssue{body: frBody, title: branch, labels: []any{"work", "repo:source"}}
			if !strings.Contains(branch, "/") { // the kind of work is the Package kind's, not the name's
				issue.body = strings.TrimRight(frBody, "\n") + "\n\n## Package kind\n\nfeat, small.\n"
			}
			f.answering(issue)
			f.intake(issue)
			pulls, _ := f.delivering("")
			f.hosted("https://source.example/owner/source.git")
			f.pulling(pulls, "owner/source")
			if code, _, errs := f.draft(f.reportFile()); code != 0 {
				t.Fatalf("draft exits %d: %s", code, errs)
			}
			write(t, f.reportFile(), strings.Replace(fillEvidenceRows(t, read(t, f.reportFile())), "**Result:** complete | partial", "**Result:** complete", 1))
			if code, out, errs := f.deliver(); code != 0 {
				t.Fatalf("deliver exits %d: %s%s", code, out, errs)
			}
			created := pulls.written("POST")
			if len(created) != 1 || created[0]["head"] != branch || created[0]["title"] != branch || argAfter(pulls.argv[len(pulls.argv)-1], "--repo") != "owner/source" {
				t.Fatalf("pull requests %v %v", pulls.calls, created)
			}
			if body := pulls.last(t); !strings.Contains(body, frBegin) || !strings.Contains(body, "**Release kind:** minor") {
				t.Fatalf("the description:\n%s", body)
			}
			if writes := f.issueWrites(); len(writes) != 0 {
				t.Fatalf("issue writes %v", writes)
			}
		})
	}
}

// test_deliver_publishes_an_authorized_fix_without_a_work_issue.
func TestDeliverPublishesAnAuthorizedFixWithoutAWorkIssue(t *testing.T) {
	f := worker(t, "")
	f.signedIn()
	pulls, pushed := f.delivering(authorizedFix(completeReport(t)))
	code, out, errs := f.deliver()
	if code != 0 || !strings.Contains(out, "field report in PR #7") {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if !reflect.DeepEqual(*pushed, []string{f.git("rev-parse", frBranch)}) || !strings.HasPrefix(pulls.last(t), "Work issue: none, authorized fix\n\n"+frBegin) {
		t.Fatalf("pushed %v, the description:\n%s", *pushed, pulls.last(t))
	}
	if issues := f.runs.ran(func(p delivery.Program) bool { return gh("api")(p) && strings.Contains(apiPath(p), "/issues") }); len(issues) != 0 {
		t.Fatalf("issue calls %v", issues)
	}
}

// test_deliver_without_origin_refuses_naming_the_remedy.
func TestDeliverWithoutOriginRefusesNamingTheRemedy(t *testing.T) {
	f, pulls, pushed := intaken(t, &fakeIssue{body: frBody}, completeReport(t))
	delete(f.checkout.config, "remote.origin.url")
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, "has no origin remote") || !strings.Contains(errs, "git remote add origin <url>") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
	if len(pulls.calls) != 0 {
		t.Fatalf("pull requests %v", pulls.calls)
	}
}

// test_deliver_refuses_report_without_evidence.
func TestDeliverRefusesReportWithoutEvidence(t *testing.T) {
	f, pulls, pushed := intaken(t, &fakeIssue{body: frBody}, "")
	if code, _, errs := f.draft(f.reportFile()); code != 0 {
		t.Fatalf("draft exits %d: %s", code, errs)
	}
	write(t, f.reportFile(), strings.Replace(read(t, f.reportFile()), "**Result:** complete | partial", "**Result:** complete", 1))
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, "missing evidence for: Requirement 1") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
}

// test_deliver_refuses_a_report_with_an_invalid_result.
func TestDeliverRefusesAReportWithAnInvalidResult(t *testing.T) {
	f, pulls, pushed := intaken(t, &fakeIssue{body: frBody}, strings.Replace(completeReport(t), "**Result:** complete", "**Result:** complete | partial", 1))
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, "header (above the first section): Result must be exactly complete or partial") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
}

// test_deliver_names_the_issue_with_a_closing_keyword_only_for_pre_merge_acceptance.
func TestDeliverNamesTheIssueWithAClosingKeywordOnlyForPreMergeAcceptance(t *testing.T) {
	postMerge := strings.Replace(frBody, "- [ ] Tooling has tests.", "- [ ] CI is green on main after the merge.", 1)
	for _, c := range []struct{ id, body, keyword string }{{"pre-merge", frBody, "Fixes"}, {"post-merge", postMerge, "Refs"}} {
		t.Run(c.id, func(t *testing.T) {
			f, pulls, _ := intaken(t, &fakeIssue{body: c.body}, completeReport(t))
			if code, out, errs := f.deliver(); code != 0 {
				t.Fatalf("deliver exits %d: %s%s", code, out, errs)
			}
			created := pulls.written("POST")
			if len(created) != 1 {
				t.Fatalf("pull requests %v", pulls.calls)
			}
			body := created[0]["body"].(string)
			if !strings.HasPrefix(body, c.keyword+" "+frURL+"\n") || strings.Contains(body, "Fixes") != (c.keyword == "Fixes") {
				t.Fatalf("the description:\n%s", body)
			}
		})
	}
}

// platformDeliverer is a worker ready to deliver whose CI runs kern-platforms on two legs and whose
// branch changes platform code.
func platformDeliverer(t *testing.T) (*fixture, *fakePulls) {
	f := platformWorker(t, map[string]string{"kern/start_windows.go": "package kern\n"})
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	pulls, _ := f.delivering(completeReport(t))
	return f, pulls
}

// test_deliver_warns_on_platform_code_without_green_legs_and_still_delivers.
func TestDeliverWarnsOnPlatformCodeWithoutGreenLegsAndStillDelivers(t *testing.T) {
	f, pulls := platformDeliverer(t)
	head := f.git("rev-parse", "HEAD")
	f.runs.on(func(p delivery.Program) bool { return gh("api")(p) && strings.Contains(apiPath(p), "/check-runs") },
		func(p delivery.Program) delivery.Done {
			if apiPath(p) != "repos/owner/repo/commits/"+head+"/check-runs?per_page=100" { // the pushed head's
				t.Errorf("read %s", apiPath(p))
			}
			data, _ := json.Marshal(map[string]any{"check_runs": []any{leg("windows-2025", 1, "failure"), map[string]any{"name": "check", "conclusion": nil}}})
			return answered(string(data))
		})
	code, out, errs := f.deliver()
	if code != 0 || !strings.Contains(out, "links no green kern-platforms job for windows-2025, macos-15") ||
		!strings.Contains(out, "kern-platforms (windows-2025) failure "+jobs+"/job/1") {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if len(pulls.written("POST")) != 1 { // delivered all the same
		t.Fatalf("pull requests %v", pulls.calls)
	}
}

// test_deliver_warns_without_blocking_where_github_cannot_be_read.
func TestDeliverWarnsWithoutBlockingWhereGithubCannotBeRead(t *testing.T) {
	f, pulls := platformDeliverer(t)
	f.runs.on(func(p delivery.Program) bool { return gh("api")(p) && strings.Contains(apiPath(p), "/check-runs") },
		func(delivery.Program) delivery.Done { return delivery.Done{Code: 1, Stderr: "HTTP 502"} })
	code, out, errs := f.deliver()
	if code != 0 || !strings.Contains(out, "No leg could be read: gh could not read them (gh api GET repos/owner/repo/commits/") || !strings.Contains(out, "HTTP 502") {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if len(pulls.written("POST")) != 1 {
		t.Fatalf("pull requests %v", pulls.calls)
	}
}

// test_deliver_never_exits_non_zero_without_a_message: a step that stops saying nothing is named.
func TestDeliverNeverExitsNonZeroWithoutAMessage(t *testing.T) {
	f, _, _ := intaken(t, &fakeIssue{body: frBody}, completeReport(t))
	f.runs.on(seScript("work_tickets.py", "sync"), func(delivery.Program) delivery.Done { return delivery.Done{Code: 3} })
	if code, _, errs := f.deliver(); code != 3 || !strings.Contains(errs, "error: work_tickets.py sync stopped with exit code 3 and no message") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	f, _, _ = intaken(t, &fakeIssue{body: frBody}, completeReport(t))
	f.runs.on(seScript("work_tickets.py", "push"), func(delivery.Program) delivery.Done { return delivery.Done{Code: 3} })
	if code, _, errs := f.deliver(); code != 3 || !strings.Contains(errs, "error: work_tickets.py push stopped with exit code 3 and no message") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
}

// landing commits files on origin's main from another clone, as another worker's landing does.
func (f *fixture) landing(files map[string]string) string {
	f.t.Helper()
	other := f.sim.clone(f.origin, filepath.Join(f.t.TempDir(), "landed"))
	other.config["user.name"], other.config["user.email"] = "alice", "alice@example.com"
	head := f.sim.commitFiles(other, "another landing", files)
	if _, err := git.Run(context.Background(), other.dir, "push", "-q", "origin", "main"); err != nil {
		f.t.Fatal(err)
	}
	return head
}

// behindMain is a checkout on branch behind-main that rewrote the first line of docs/guide.md,
// its field report, an authorized fix's, naming it removed, ready to deliver.
func behindMain(t *testing.T) (*fixture, *fakePulls, *[]string) {
	f := guardRepository(t, "behind-main", "First line.\nMiddle line.\nLast line.\n")
	f.commit(map[string]string{"docs/guide.md": "First, reworded.\nMiddle line.\nLast line.\n"}, "branch change")
	f.signedIn()
	pulls, pushed := f.delivering(authorizedFix(guardReport(t, "behind-main", "- `docs/guide.md: First line.`")))
	return f, pulls, pushed
}

// test_deliver_merges_current_main_first_so_a_stale_branch_passes_the_guard: main has since
// landed a sentence the stale branch would delete.
func TestDeliverMergesCurrentMainFirstSoAStaleBranchPassesTheGuard(t *testing.T) {
	f, _, pushed := behindMain(t)
	landed := f.landing(map[string]string{"docs/other.md": "Another landing's sentence.\n"})
	code, out, errs := f.deliver()
	if code != 0 || !strings.Contains(out, "Merged origin/main (") || len(*pushed) != 1 {
		t.Fatalf("deliver exits %d, pushing %v: %s%s", code, *pushed, out, errs)
	}
	if _, err := git.Run(context.Background(), f.root, "merge-base", "--is-ancestor", landed, (*pushed)[0]); err != nil {
		t.Fatalf("the push %s holds no %s", (*pushed)[0], landed)
	}
}

// test_deliver_stops_on_a_conflicting_merge_naming_its_files.
func TestDeliverStopsOnAConflictingMergeNamingItsFiles(t *testing.T) {
	f, pulls, pushed := behindMain(t)
	f.landing(map[string]string{"docs/guide.md": "First, as main landed it.\nMiddle line.\nLast line.\n"})
	tip := f.git("rev-parse", "HEAD")
	code, _, errs := f.deliver()
	if code != 1 || !strings.Contains(errs, "docs/guide.md") || !strings.Contains(errs, "work_tickets.py sync") || strings.Contains(errs, "Cannot merge") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
	if f.git("rev-parse", "HEAD") != tip || f.git("status", "--porcelain", "--untracked-files=no") != "" || f.git("diff", "--name-only", "--diff-filter=U") != "" {
		t.Fatal("the branch is not as it was")
	}
}

// test_deliver_and_its_check_run_the_landing_guard_before_any_push_or_pull_request, deliver's
// half (TestDeliverAndItsCheckRunTheLandingGuardBeforeAnyPushOrPullRequest holds the check's).
func TestDeliverRunsTheLandingGuardBeforeAnyPushOrPullRequest(t *testing.T) {
	f := guardRepository(t, "rewrite-prose", "This sentence is rewritten.\nThis sentence stays.\n")
	f.commit(map[string]string{"docs/guide.md": "This sentence is reworded.\nThis sentence stays.\n"}, "rewrite prose")
	f.signedIn()
	pulls, pushed := f.delivering(authorizedFix(guardReport(t, "rewrite-prose", "None")))
	unlisted := "docs/guide.md: This sentence is rewritten."
	code, _, errs := f.deliver()
	if code != 1 || !strings.Contains(errs, "Field report must name each deleted or renamed test") || !strings.Contains(errs, unlisted) ||
		strings.Contains(errs, "This sentence stays.") || !strings.Contains(errs, "compared with where the branch forked from origin/main") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
	write(t, f.reportFile(), authorizedFix(guardReport(t, "rewrite-prose", "- `"+unlisted+"`")))
	if code, out, errs := f.deliver(); code != 0 || len(*pushed) != 1 || !strings.Contains(pulls.last(t), unlisted) {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
}

// test_deliver_refuses_a_removal_from_ses_surface_not_deprecated_first_before_any_push: the
// API-surface proof runs in deliver, as in CI's check job, through scripts/api_surface.py.
func TestDeliverRefusesARemovalFromSesSurfaceNotDeprecatedFirstBeforeAnyPush(t *testing.T) {
	f, pulls, pushed := behindMain(t)
	f.commit(map[string]string{"docs/api-surface.toml": "[\"tool.py\"]\n"}, "the surface")
	removal := "tool.py --quiet: removed without being marked deprecated first; keep it, its help starting with \"Deprecated\", for one release before it goes"
	f.runs.on(seScript("api_surface.py", ""), func(p delivery.Program) delivery.Done {
		if argAfter(p.Argv, "--root") != f.root || argAfter(p.Argv, "--base") != "origin/main" || argAfter(p.Argv, "check") != "--base" ||
			!strings.Contains(read(t, argAfter(p.Argv, "--report")), "**Branch:** `behind-main`") {
			t.Errorf("api_surface.py %v", p.Argv)
		}
		return delivery.Done{Code: 1, Stderr: "api_surface: " + removal + "\n"}
	})
	code, _, errs := f.deliver()
	if code != 1 || !strings.Contains(errs, "the API-surface proof") || !strings.Contains(errs, "nothing was pushed") || !strings.Contains(errs, removal) {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
}

// ghless is a branch ready to deliver where gh is not usable (Claude's cloud): its git side real,
// its pull requests only the core's; a gh call fails the test.
func ghless(t *testing.T) (*fixture, *fakePulls, *[]string) {
	f, pulls, pushed := behindMain(t)
	withoutGh(t)
	f.runs.on(gh(), func(p delivery.Program) delivery.Done {
		t.Errorf("gh was run: %v", p.Argv)
		return delivery.Done{Code: 1}
	})
	return f, pulls, pushed
}

// Where no kern core serves the checkout and none comes up, deliver refuses before it pushes: it
// writes its pull request through kern's GitHub component alone, and keeps nothing.
func TestDeliverWithoutAKernCoreRefusesBeforeItPushes(t *testing.T) {
	f, pulls, pushed := ghless(t)
	t.Cleanup(delivery.UseRealCore())
	t.Cleanup(delivery.StartCoreWith(func(string) error { return fmt.Errorf("no binary to serve") }))
	code, _, errs := f.deliver()
	if code != 1 || !strings.Contains(errs, "nothing was pushed") || !strings.Contains(errs, "no kern core serves") || !strings.Contains(errs, "none started there") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
	if _, err := os.Stat(filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord)); err == nil {
		t.Fatal("a pull request is kept")
	}
}

// A branch that goes on to its box's next work issue opens another pull request: the one recorded
// is another work issue's, and a pull request the list holds open from the branch wins over none.
func TestDeliverForAnotherWorkIssueOfTheBranchOpensAnotherPullRequest(t *testing.T) {
	f, pulls, _ := ghless(t)
	if code, out, errs := f.deliver(); code != 0 {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if got := argAfter(pulls.argv[0], "--pull"); got != "" {
		t.Fatalf("the first delivery names pull request %q", got)
	}
	record := filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord)
	if code, out, errs := f.deliver(); code != 0 || argAfter(pulls.argv[1], "--pull") != "7" {
		t.Fatalf("deliver again exits %d, asked %v: %s%s", code, pulls.argv[1], out, errs)
	}
	write(t, record, strings.Replace(read(t, record), "**Work issue:** none, authorized fix", "**Work issue:** #41", 1))
	pulls.state = "merged"
	if code, out, errs := f.deliver(); code != 0 || argAfter(pulls.argv[2], "--pull") != "" || len(pulls.written("POST")) != 2 {
		t.Fatalf("a delivery after another work issue's exits %d, asked %v, wrote %v: %s%s", code, pulls.argv[2], pulls.calls, out, errs)
	}
}

// coreOnSEsWiring is a real core on SE's wiring of its Go components that write a pull request,
// kern's GitHub component on backend: on the token, reaching githubtest's REST server srv; on the
// relay, answered by session (sessionAnswering). It is the core deliver writes through, as `se`
// serves it.
func coreOnSEsWiring(t *testing.T, backend string, srv *githubtest.Server) (mcp.Host, *github.GitHub) {
	return coreOnSEsWiringAt(t, t.TempDir(), backend, srv)
}

// coreOnSEsWiringAt is coreOnSEsWiring serving the checkout at root.
func coreOnSEsWiringAt(t *testing.T, root, backend string, srv *githubtest.Server) (mcp.Host, *github.GitHub) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(seRoot(t), "wiring.toml"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := index.ParseWiring(data)
	if err != nil {
		t.Fatal(err)
	}
	kept := map[string]bool{"clock": true, "github": true, "template": true, "templates": true}
	var instances []index.Instance
	for _, in := range w.Instances {
		if !kept[in.Name] {
			continue
		}
		switch in.Name {
		case "github":
			in.Config = map[string]index.ConfigValue{"backend": {Value: backend}, "api": {Value: srv.URL}, "refresh": {Value: "0s"}, "step-wait": {Value: "10s"}}
		case "template", "templates":
			in.Config = map[string]index.ConfigValue{"root": {Value: seRoot(t)}}
		}
		instances = append(instances, in)
	}
	var wires []index.Wire
	for _, wire := range w.Wires {
		if instance, _, _ := strings.Cut(wire.Port, "."); kept[instance] {
			wires = append(wires, wire)
		}
	}
	w.Instances, w.Wires, w.Hooks = instances, wires, nil
	options := github.Options{Proxy: func(*http.Request) (*url.URL, error) { return nil, nil }, Clock: kernhost.Wall{}}
	if backend == github.Token {
		options.Token = func() (string, error) { return "test-token", nil }
	}
	g := github.New(options)
	c, err := kernhost.Serve(kernhost.Options{Root: root, Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, template.Component, template.TemplatesComponent}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	standing, _ := c.Standing()
	return mcp.Host{Root: standing.Root}, g
}

var waitingCall = regexp.MustCompile(`(?m)^\d+\. (\S+) (\{.*\})$`)

// sessionAnswering is the session's side of kern's relay while the test runs: each GitHub tool
// call the component's outbox waits for, answered by a PostToolUse hook to core as GitHub's MCP
// server answers it (githubtest.Session): an empty list, the pull request NewPull opened, the one
// updated. It answers the input of each write it was asked.
func sessionAnswering(t *testing.T, core mcp.Host, g *github.GitHub) *[]map[string]any {
	t.Helper()
	asked := &[]map[string]any{}
	var mu sync.Mutex
	done := make(chan struct{})
	stopped := make(chan struct{})
	t.Cleanup(func() { close(done); <-stopped })
	go func() {
		defer close(stopped)
		answered := map[string]bool{}
		for {
			select {
			case <-done:
				return
			case <-time.After(5 * time.Millisecond):
			}
			waiting := waitingCall.FindAllStringSubmatch(g.Outbox(), -1)
			standing := map[string]bool{}
			for _, m := range waiting {
				standing[m[0]] = true
			}
			for call := range answered { // a call that left the outbox may be asked again
				if !standing[call] {
					delete(answered, call)
				}
			}
			for _, m := range waiting {
				if answered[m[0]] {
					continue
				}
				answered[m[0]] = true
				var input map[string]any
				if json.Unmarshal([]byte(m[2]), &input) != nil {
					continue
				}
				var answer any = []any{}
				switch m[1] {
				case "create_pull_request", "update_pull_request":
					number := input["pullNumber"]
					if number == nil {
						number = githubtest.NewPull
					}
					answer = map[string]any{"id": "4003", "url": fmt.Sprintf("https://github.com/owner/repo/pull/%v", number)}
					mu.Lock()
					*asked = append(*asked, map[string]any{"tool": m[1], "input": input})
					mu.Unlock()
				}
				text, _ := json.Marshal(answer)
				use, _ := json.Marshal(map[string]any{"hook_event_name": "PostToolUse", "tool_name": "mcp__github__" + m[1], "tool_input": input,
					"tool_response": []any{map[string]any{"type": "text", "text": string(text)}}})
				if _, err := kernhost.Post(kernhost.Wall{}, core.Root, "PostToolUse", use, 10*time.Second); err != nil {
					t.Errorf("the session's answer to %s: %v", m[1], err)
				}
			}
		}
	}()
	return asked
}

// Where no kern core serves the checkout, as in a session whose start did not load kern, deliver
// starts it, as `se start` does, and holds a lease while it writes, returned once the pull request
// is written: no gh, and no core before the delivery.
func TestDeliverStartsTheCoreWhereNoneRunsAndHoldsALeaseWhileItWrites(t *testing.T) {
	f, _, pushed := ghless(t)
	t.Cleanup(delivery.UseRealCore())
	srv := githubtest.NewServer(t)
	var started []string
	var core mcp.Host
	t.Cleanup(delivery.StartCoreWith(func(root string) error {
		started = append(started, root)
		core, _ = coreOnSEsWiringAt(t, root, github.Token, srv)
		return nil
	}))
	if code, out, errs := f.deliver(); code != 0 || !strings.Contains(out, fmt.Sprintf("field report in PR #%d for behind-main", githubtest.NewPull)) {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if root, _ := filepath.EvalSymlinks(f.root); len(started) != 1 || started[0] != root && started[0] != f.root {
		t.Fatalf("deliver started cores in %v, and wants one in %s", started, f.root)
	}
	if posted := srv.Posted(); len(posted) != 1 || !strings.HasPrefix(posted[0], "/repos/owner/repo/pulls ") || len(*pushed) != 1 {
		t.Fatalf("GitHub was sent %v, pushed %v", posted, *pushed)
	}
	status, err := core.Status()
	if err != nil || len(status.Health.Sessions) != 0 {
		t.Fatalf("after the delivery the core holds the leases %v (%v), and wants deliver's returned", status.Health.Sessions, err)
	}
	if code, _, errs := f.deliver(); code != 0 || len(started) != 1 {
		t.Fatalf("deliver again exits %d and started %v, and wants the running core used: %s", code, started, errs)
	}
}

// Without gh, deliver opens its pull request through kern's GitHub component, its field report the
// filled field-report template the pull verbs accept, then updates it on a second delivery: the
// real core on SE's wiring, on the token backend against githubtest's REST server and on the relay
// backend answered by the session's tool calls. A description the template refuses opens no pull
// request.
func TestDeliverOpensThenUpdatesItsPullRequestThroughKernsGitHubComponent(t *testing.T) {
	for _, backend := range []string{github.Token, github.Relay} {
		t.Run(backend, func(t *testing.T) {
			f, _, pushed := ghless(t)
			srv := githubtest.NewServer(t)
			core, g := coreOnSEsWiring(t, backend, srv)
			t.Cleanup(delivery.UseCore(core))
			var session *[]map[string]any
			if backend == github.Relay {
				session = sessionAnswering(t, core, g)
			}
			for range 2 {
				if code, out, errs := f.deliver(); code != 0 || !strings.Contains(out, fmt.Sprintf("field report in PR #%d for behind-main", githubtest.NewPull)) {
					t.Fatalf("deliver exits %d: %s%s", code, out, errs)
				}
			}
			var opened, updated map[string]any
			posted := srv.Posted()
			if backend == github.Token {
				if len(posted) != 2 || !strings.HasPrefix(posted[0], "/repos/owner/repo/pulls ") || !strings.HasPrefix(posted[1], fmt.Sprintf("PATCH /repos/owner/repo/pulls/%d ", githubtest.NewPull)) {
					t.Fatalf("GitHub was sent %v, and wants the pull request opened, then updated", posted)
				}
				for i, into := range []*map[string]any{&opened, &updated} {
					if err := json.Unmarshal([]byte(posted[i][strings.Index(posted[i], "{"):]), into); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				if len(posted) != 0 || len(*session) != 2 || (*session)[0]["tool"] != "create_pull_request" || (*session)[1]["tool"] != "update_pull_request" {
					t.Fatalf("REST was sent %v and the session asked %v, and wants the session to open, then update the pull request", posted, *session)
				}
				opened, updated = (*session)[0]["input"].(map[string]any), (*session)[1]["input"].(map[string]any)
				if updated["pullNumber"] != float64(githubtest.NewPull) || opened["owner"] != "owner" || opened["repo"] != "repo" {
					t.Fatalf("the session opened %v and updated %v", opened, updated)
				}
			}
			description := read(t, filepath.Join(f.root, ".se", "work", "pull-request-description.md"))
			if opened["head"] != "behind-main" || opened["base"] != "main" || opened["title"] != "behind-main" || !strings.Contains(opened["body"].(string), frBegin) ||
				updated["body"] != description || updated["title"] != "behind-main" || len(*pushed) != 2 {
				t.Fatalf("opened %v, updated %v, pushed %v", opened, updated, *pushed)
			}
			var kept map[string]any
			if err := json.Unmarshal([]byte(read(t, filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord))), &kept); err != nil {
				t.Fatal(err)
			}
			if kept["number"] != float64(githubtest.NewPull) || kept["branch"] != "behind-main" || kept["body"] != description {
				t.Fatalf("kept %v", kept)
			}

			refused := filepath.Join(t.TempDir(), "refused.md")
			write(t, refused, strings.Replace(description, "**Result:** complete", "**Result:** done", 1))
			answer, err := core.Call(context.Background(), "templates fill", []string{"--filing", "field-report", "--body-file", refused,
				"--title", "behind-main", "--input-text", "", "--worktree", f.root, "--repo", "owner/repo", "--head", "behind-main", "--base", "main"})
			if err != nil || !strings.HasPrefix(answer.Text, "refused: ") || !strings.Contains(answer.Text, "Result must be exactly complete or partial") {
				t.Fatalf("a description the field report template refuses answers %+v, %v", answer, err)
			}
			if again := srv.Posted(); len(again) != len(posted) || session != nil && len(*session) != 2 {
				t.Fatalf("a refused description sent GitHub %v, the session %v", again[len(posted):], *session)
			}
		})
	}
}

// test_deliver_opens_no_pull_request_where_the_push_is_refused: deliver's pull request goes to
// origin too, so the refused push (a work issue for another repository, tests/test_work_publication.py)
// stops it before gh writes.
func TestDeliverOpensNoPullRequestWhereThePushIsRefused(t *testing.T) {
	f, pulls, _ := intaken(t, &fakeIssue{body: frBody}, completeReport(t))
	refusal := "error: push: origin is the repository origin, but work issue #5 is for elsewhere; nothing was pushed to origin\n"
	f.runs.on(seScript("work_tickets.py", "push"), func(delivery.Program) delivery.Done { return delivery.Done{Code: 1, Stderr: refusal} })
	if code, _, errs := f.deliver(); code != 1 || !strings.Contains(errs, "is for elsewhere; nothing was pushed") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	if len(pulls.calls) != 0 {
		t.Fatalf("pull requests %v", pulls.calls)
	}
}

// test_the_drafts_release_kind_comes_from_package_kind_where_the_name_has_no_type.
func TestTheDraftsReleaseKindComesFromPackageKindWhereTheNameHasNoType(t *testing.T) {
	version := &[3]int{1, 2, 3}
	for _, c := range []struct{ branch, kind, expected string }{
		{"feat/old-20261116", "Standard, small.", "minor"},
		{"fix/old-20261116", "Standard (minor: a new option).", "patch"}, // the old name's prefix
		{"short-name", "Standard (minor: a new option).", "minor"},
		{"short-name", "fix, small.", "patch"},
		{"short-name", "test", "patch"},
		{"short-name", "Standard, small.", ""},
		{"short-name", "breaking: removes an option", "major"},
	} {
		body := "## Goal\n\nG.\n\n## Package kind\n\n" + c.kind + "\n"
		if got := delivery.DefaultReleaseKind(c.branch, body, version); got != c.expected {
			t.Errorf("%s, %q: %q, not %q", c.branch, c.kind, got, c.expected)
		}
	}
}

// test_the_platform_scripts_are_those_kern_platforms_runs.
func TestThePlatformScriptsAreThoseKernPlatformsRuns(t *testing.T) {
	workflow := read(t, filepath.Join(seRoot(t), ".github", "workflows", "check.yml"))
	if legs := delivery.PlatformLegs(seRoot(t)); !reflect.DeepEqual(legs, []string{"windows-2025"}) {
		t.Fatalf("legs %v", legs)
	}
	for _, path := range delivery.PlatformScripts() {
		if _, err := os.Stat(filepath.Join(seRoot(t), filepath.FromSlash(path))); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		if !strings.HasPrefix(path, "scripts/") && !strings.Contains(workflow, path) {
			t.Errorf("kern-platforms does not run %s", path)
		}
	}
}

// test_a_beat_is_no_change_to_the_issue_for_the_field_report_check.
func TestABeatIsNoChangeToTheIssueForTheFieldReportCheck(t *testing.T) {
	f := worker(t, "")
	issue := &fakeIssue{body: frBody}
	f.answering(issue)
	f.intake(issue)
	report := filepath.Join(f.root, "report.md")
	write(t, report, completeReport(t))
	issue.body = "<!-- se:beat 2026-11-23T08:30Z -->\n" + frBody
	if code, _, errs := f.check(report); code != 0 {
		t.Fatalf("check exits %d: %s", code, errs)
	}
	issue.body += "Edited.\n"
	if code, _, errs := f.check(report); code != 1 || !strings.Contains(errs, "changed after it was last recorded as read") {
		t.Fatalf("check exits %d: %s", code, errs)
	}
}

// tests/test_work_ticket_issues.py's test_deliver_runs_the_major_guide_gate_on_the_merged_tree_before_it_pushes,
// its deliver half (the gate's four cases stay Python's, the one owner of the rule,
// tests/test_work_ticket_issues.py test_the_major_guide_gate_refuses_what_the_landing_would):
// deliver asks work_tickets.py major-guide-gate with the report's Release kind on the merged tree,
// and its refusal stops the delivery before any push or pull request.
func TestDeliverRunsTheMajorGuideGateOnTheMergedTreeBeforeItPushes(t *testing.T) {
	report := strings.Replace(completeReport(t), "**Release kind:** minor", "**Release kind:** major", 1)
	f, pulls, pushed := intaken(t, &fakeIssue{body: frBody}, report)
	refusal := "error: Cannot deliver a major release kind: docs/upgrading.md has no section `## repo 15` for this " +
		"breaking release: add it, then deliver again; nothing was pushed\n"
	var asked []string
	f.runs.on(seScript("work_tickets.py", "major-guide-gate"), func(p delivery.Program) delivery.Done {
		asked = p.Argv
		return delivery.Done{Code: 1, Stderr: refusal}
	})
	code, _, errs := f.deliver()
	if code != 1 || !strings.Contains(errs, strings.TrimPrefix(strings.TrimSpace(refusal), "error: ")) {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	if argAfter(asked, "--release-kind") != "major" || argAfter(asked, "--worktree") != f.root ||
		argAfter(asked, "--step") != "deliver" || argAfter(asked, "--left") != "nothing was pushed" {
		t.Fatalf("the gate was asked %q", asked)
	}
	if len(*pushed) != 0 || len(pulls.calls) != 0 {
		t.Fatalf("a refused gate pushed %v and asked for pull requests %v", *pushed, pulls.calls)
	}
}
