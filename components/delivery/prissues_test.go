// se:template se/go-package 1.0.0

package delivery_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"se/components/delivery"
)

// CI's issue rule, `se delivery pr-issues`: a pull request into main names an open work issue, run
// as the job runs it, against a fake GitHub REST API, answered in-process, that checks the Actions
// token.

const (
	prRepo     = "carol/SE"
	prToken    = "actions-token"
	prAPI      = "https://api.example"
	prIssueURL = "https://github.com/" + prRepo + "/issues"
	prPullURL  = "https://github.com/" + prRepo + "/pull"
	// windows-parity: the REST path of an issue, no file path
	prIssues = "/repos/" + prRepo + "/issues/"
)

// fakeGitHub answers GET /repos/<repo>/issues/<n> from items; it refuses a request without the
// token.
type fakeGitHub struct {
	items    map[int]map[string]any
	requests []string
	failures []int // the statuses of the next requests, before any answer
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	f := &fakeGitHub{items: map[int]map[string]any{}}
	t.Cleanup(delivery.AnswerREST(f.get))
	return f
}

func (f *fakeGitHub) get(_ context.Context, address, token string) (int, []byte, error) {
	path := strings.TrimPrefix(address, prAPI)
	f.requests = append(f.requests, path)
	if len(f.failures) > 0 {
		status := f.failures[0]
		f.failures = f.failures[1:]
		return status, nil, nil
	}
	if token != prToken {
		return 401, nil, nil
	}
	prefix := prIssues
	number, err := strconv.Atoi(strings.TrimPrefix(path, prefix))
	item, ok := f.items[number]
	if !strings.HasPrefix(path, prefix) || err != nil || !ok {
		return 404, nil, nil
	}
	data, _ := json.Marshal(item)
	return 200, data, nil
}

func labelList(labels ...string) []any {
	out := []any{}
	for _, l := range labels {
		out = append(out, map[string]any{"name": l})
	}
	return out
}

func (f *fakeGitHub) issue(number int, state string, labels ...string) {
	f.items[number] = map[string]any{"number": number, "state": state, "labels": labelList(labels...)}
}

func (f *fakeGitHub) pull(number int, body string) {
	f.items[number] = map[string]any{"number": number, "state": "open", "labels": []any{}, "body": body,
		"pull_request": map[string]any{"url": fmt.Sprintf("%s/%d", prPullURL, number)}}
}

// prRun is one pull request event as the job's step hands it: its fields beside the description.
type prRun struct {
	base, author, head, token, gate string
	labels                          []string
}

// judge runs the job's step on a pull request of body into dir's integration branch: the event
// file, the token and the repository as Actions passes them. Its exit code and stdout.
func judge(t *testing.T, dir, body string, r prRun) (int, string) {
	t.Helper()
	if r.base == "" {
		r.base = "main"
	}
	if r.author == "" {
		r.author = "alice"
	}
	if r.head == "" {
		r.head = "topic"
	}
	if r.token == "" {
		r.token = prToken
	}
	event, _ := json.Marshal(map[string]any{
		"pull_request": map[string]any{"number": 900, "body": body, "base": map[string]any{"ref": r.base},
			"head": map[string]any{"ref": r.head}, "user": map[string]any{"login": r.author},
			"labels": labelList(r.labels...)},
		"repository": map[string]any{"full_name": prRepo, "owner": map[string]any{"login": "carol"}},
	})
	file := filepath.Join(t.TempDir(), "event.json")
	write(t, file, string(event))
	t.Setenv("GITHUB_EVENT_PATH", file)
	t.Setenv("GITHUB_TOKEN", r.token)
	t.Setenv("GITHUB_REPOSITORY", prRepo)
	t.Setenv("GITHUB_API_URL", prAPI)
	args := []string{"pr-issues", "--repo", dir}
	if r.gate != "" {
		args = append(args, r.gate)
	}
	code, out, _ := run(t, args...)
	return code, out
}

func contains(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
}

func requested(t *testing.T, f *fakeGitHub, want ...string) {
	t.Helper()
	if len(want) == 0 {
		want = nil
	}
	if !reflect.DeepEqual(f.requests, want) {
		t.Errorf("requests %q, want %q", f.requests, want)
	}
}

func authorizedFixBody() string {
	report := delivery.FieldReportBegin + "\n" +
		"**Work issue:** none, authorized fix  **Branch:** `fix/example`  **Result:** complete\n" +
		delivery.FieldReportEnd
	return "Work issue: none, authorized fix\n\n" + report
}

// workIssueOf runs the field-report step's question on a description: its exit code and stdout.
func workIssueOf(t *testing.T, body string) (int, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "body.md")
	write(t, file, body)
	code, out, _ := run(t, "pr-issues", "--work-issue", file, "--repository", prRepo)
	return code, out
}

func TestAPullRequestNamingNoIssueIsRefusedWithTheRemedy(t *testing.T) {
	gh := newFakeGitHub(t)
	code, out := judge(t, t.TempDir(), "Some work done outside the issue system.", prRun{})
	if code != 1 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "::error::pr-issues: pull request #900 names no open issue of carol/SE labelled work", "Refs <issue url>")
	requested(t, gh, prIssues+"900") // read once as it is now, not found
}

func TestAnExplicitAuthorizedFixPassesWithoutReadingAnIssue(t *testing.T) {
	gh := newFakeGitHub(t)
	code, out := judge(t, t.TempDir(), authorizedFixBody(), prRun{})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Work issue: none, authorized fix")
	requested(t, gh)
}

func TestAnAuthorizedFixDeclarationDoesNotHideAnIssueReference(t *testing.T) {
	body := authorizedFixBody() + "\nRefs #8\n"
	if delivery.AuthorizedFix(body, prRepo, "") {
		t.Error("a reference beside the declaration authorizes no fix")
	}
	if code, out := workIssueOf(t, body); code != 1 || out != "" {
		t.Errorf("answers %d %q, want 1 and nothing", code, out)
	}
}

func TestALandingPassesWhenItsWorkPullRequestDeclaresAnAuthorizedFix(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.pull(20, authorizedFixBody())
	code, out := judge(t, t.TempDir(), "Lands "+prPullURL+"/20", prRun{})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Work issue: none, authorized fix")
}

func TestARetroReportPullRequestNeedsItsOpenRetroIssue(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.issue(50, "open", "retro")
	gh.items[50]["title"] = "retro-due-20261125"
	body := "Refs #50\n\n<!-- se:retro-report 50 -->"
	code, out := judge(t, t.TempDir(), body, prRun{})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Retro report #50: open retro issue", "passed")
	if code, _ := judge(t, t.TempDir(), "Refs #50\n\n", prRun{}); code != 1 {
		t.Errorf("without its marker: exit code %d, want 1", code)
	}
	gh.items[50]["state"] = "closed"
	code, out = judge(t, t.TempDir(), body, prRun{})
	if code != 1 {
		t.Errorf("closed: exit code %d, want 1", code)
	}
	contains(t, out, "is closed, does not count")
}

func TestAClosedOrUnlabelledIssueDoesNotCount(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.issue(5, "closed", "work")
	gh.issue(6, "open", "design")
	code, out := judge(t, t.TempDir(), "Fixes "+prIssueURL+"/5\nRefs #6\nCloses #7", prRun{})
	if code != 1 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Fixes #5: is closed, does not count", "Refs #6: is not labelled work, does not count",
		"Closes #7: does not exist, does not count")
}

func TestAnOpenWorkIssuePassesAmongSeveralByNumberOrUrl(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.issue(5, "closed", "work")
	gh.issue(8, "open", "work", "in-progress")
	body := "Refs #5\n\nfixes " + prIssueURL + "/8, and Refs https://github.com/other/repo/issues/9"
	code, out := judge(t, t.TempDir(), body, prRun{})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Fixes #8: open work issue", "passed")
	for _, r := range gh.requests {
		if r == prIssues+"9" {
			t.Error("another repository's issue is read")
		}
	}
}

func TestALandingPassesByTheWorkPullRequestItLands(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.issue(8, "open", "work")
	gh.pull(20, "Refs "+prIssueURL+"/8\n\n"+delivery.FieldReportBegin)
	body := "Lands " + prPullURL + "/20, whose description is the field report.\n\n<!-- se:field-report-in 20 -->\n"
	code, out := judge(t, t.TempDir(), body, prRun{})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Lands #20: pull request, its description:", "Refs #8: open work issue")
}

func TestALandingWhoseWorkPullRequestNamesNoWorkIssueIsRefused(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.issue(8, "closed", "work")
	gh.pull(20, "Refs "+prIssueURL+"/8")
	gh.pull(21, "Lands #20")
	code, out := judge(t, t.TempDir(), "Lands #21\nRefs #20", prRun{})
	if code != 1 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Lands #20: a landing's landing does not count", "Refs #20: is a pull request, does not count")
}

func TestTheOwnersHousekeepingPullRequestIsExemptAndNoOneElses(t *testing.T) {
	newFakeGitHub(t)
	dir := t.TempDir()
	code, out := judge(t, dir, "Tidy up.", prRun{author: "carol", labels: []string{"housekeeping"}})
	if code != 0 || strings.TrimSpace(out) != "pr-issues: pull request #900 is the owner's housekeeping: exempt" {
		t.Errorf("the owner's: %d %q", code, out)
	}
	if code, _ := judge(t, dir, "Tidy up.", prRun{author: "alice", labels: []string{"housekeeping"}}); code != 1 {
		t.Errorf("another's: exit code %d, want 1", code)
	}
	if code, _ := judge(t, dir, "Tidy up.", prRun{author: "carol"}); code != 1 {
		t.Errorf("the owner's without the label: exit code %d, want 1", code)
	}
}

// docs/settings.md "Project settings": `work_tickets.py release` lands `land/release-v<version>`,
// which names no work issue.
func TestTheOwnersReleaseLandingIsExemptAndNoOneElsesNorAnotherBranch(t *testing.T) {
	gh := newFakeGitHub(t)
	dir := t.TempDir()
	code, out := judge(t, dir, "Release v1.2.4", prRun{author: "carol", head: "land/release-v1.2.4"})
	if code != 0 || strings.TrimSpace(out) != "pr-issues: pull request #900 is the owner's release landing land/release-v1.2.4: exempt" {
		t.Errorf("the owner's: %d %q", code, out)
	}
	requested(t, gh)
	if code, _ := judge(t, dir, "Release v1.2.4", prRun{author: "alice", head: "land/release-v1.2.4"}); code != 1 {
		t.Errorf("another's: exit code %d, want 1", code)
	}
	for _, head := range []string{"land/release-v1.2", "land/release-v1.2.4-x", "land/topic", "release-v1.2.4"} {
		if code, _ := judge(t, dir, "Release v1.2.4", prRun{author: "carol", head: head}); code != 1 {
			t.Errorf("%s: exit code %d, want 1", head, code)
		}
	}
}

func TestAPullRequestIntoAnotherBranchIsNotChecked(t *testing.T) {
	newFakeGitHub(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "se.toml"), "[project]\nintegration_branch = \"next\"\n")
	if code, _ := judge(t, dir, "Anything.", prRun{base: "next"}); code != 1 {
		t.Errorf("into next: exit code %d, want 1", code)
	}
	code, out := judge(t, dir, "Anything.", prRun{base: "main"})
	if code != 0 {
		t.Errorf("into main: exit code %d, want 0", code)
	}
	contains(t, out, "targets main, not next: not checked")
}

func TestARefusedTokenIsASetupErrorNotAVerdict(t *testing.T) {
	newFakeGitHub(t)
	code, out := judge(t, t.TempDir(), "Refs #8", prRun{token: "wrong"})
	if code != 2 {
		t.Errorf("exit code %d, want 2", code)
	}
	contains(t, out, "::error::pr-issues: GET issue #8: HTTP 401")
}

func TestASingleServerErrorIsReadAgainOnceAndTheRuleJudges(t *testing.T) {
	var waited []int
	t.Cleanup(delivery.NoWait(&waited))
	gh := newFakeGitHub(t)
	gh.issue(8, "open", "work")
	gh.failures = []int{502}
	code, out := judge(t, t.TempDir(), "Refs #8", prRun{})
	if code != 0 || len(gh.requests) != 2 {
		t.Errorf("exit code %d after %d requests, want 0 after 2:\n%s", code, len(gh.requests), out)
	}
	contains(t, out, "::warning::pr-issues: GET issue #8: HTTP 502; reading it once more")
	if !reflect.DeepEqual(waited, []int{delivery.RetrySeconds}) {
		t.Errorf("waited %v, want once %d s", waited, delivery.RetrySeconds)
	}
}

func TestASecondServerErrorFailsTheCheckAsASetupError(t *testing.T) {
	var waited []int
	t.Cleanup(delivery.NoWait(&waited))
	gh := newFakeGitHub(t)
	gh.issue(8, "open", "work")
	gh.failures = []int{503, 502}
	code, out := judge(t, t.TempDir(), "Refs #8", prRun{})
	if code != 2 || len(gh.requests) != 2 {
		t.Errorf("exit code %d after %d requests, want 2 after 2:\n%s", code, len(gh.requests), out)
	}
	contains(t, out, "::error::pr-issues: GET issue #8: HTTP 502")
}

// repoFile is a file of SE's checkout, which holds this package under components/delivery.
func repoFile(t *testing.T, parts ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// step is the workflow step named name, up to the next step or comment of its job.
func step(t *testing.T, workflow, name string) string {
	t.Helper()
	at := strings.Index(workflow, "      - name: "+name)
	if at < 0 {
		t.Fatalf("no step %q", name)
	}
	return regexp.MustCompile(`\n      [-#]`).Split(workflow[at:], 2)[0]
}

const issueStep = "The pull request names an open work issue"

func TestTheCheckJobRunsTheRuleOnPullRequestsWithTheActionsToken(t *testing.T) {
	workflow := repoFile(t, ".github", "workflows", "check.yml")
	s := step(t, workflow, issueStep)
	contains(t, s, "if: github.event_name == 'pull_request'", "GITHUB_TOKEN: ${{ github.token }}")
	if !strings.HasSuffix(strings.TrimRight(s, "\n "), `run: $HOME/.se/bin/se delivery pr-issues`) {
		t.Errorf("the step does not run the se binary's rule:\n%s", s)
	}
	contains(t, workflow, "issues: read")
	if built := strings.Index(workflow, "- name: Build the se binary the commit gate runs"); built < 0 || built > strings.Index(workflow, "- name: "+issueStep) {
		t.Error("the se binary is built after the step that runs it")
	}
}

// The workflow's field-report step (scripts/ci_steps.py field-report) asks the command for the
// work issue: an authorized fix answers `none`, so it fetches no issue body and hands the check no
// --issue-body (tests/test_public_check.py holds the step's side).
func TestTheFieldReportJobSkipsIssueBodyFetchForTheAuthorizedFixSentinel(t *testing.T) {
	body := "Work issue: none, authorized fix\n\n" + delivery.FieldReportBegin +
		"\n**Work issue:** none, authorized fix  **Branch:** fix\n" + delivery.FieldReportEnd + "\n"
	if !delivery.AuthorizedFix(body, prRepo, "") {
		t.Fatal("the sentinel body the step sends authorizes no fix")
	}
	if code, out := workIssueOf(t, body); code != 0 || out != "none\n" {
		t.Errorf("answers %d %q, want 0 and none", code, out)
	}
}

func TestOneParserNamesTheWorkIssueForBothChecks(t *testing.T) {
	for firstLine, number := range map[string]int{
		"Refs #627":                                     627,
		"Refs " + prIssueURL + "/627":                   627,
		"Fixes " + prIssueURL + "/627":                  627,
		"Closes #627":                                   627,
		"Lands " + prPullURL + "/628":                   628,
		"Refs https://github.com/other/repo/issues/627": 0,
		"Work on it\nRefs #627":                         0, // only the first line names the work issue
	} {
		got, ok := delivery.WorkIssueNumber(firstLine, prRepo)
		if got != number || ok != (number != 0) {
			t.Errorf("%q names %d, %v; want %d", firstLine, got, ok, number)
		}
		code, out := workIssueOf(t, firstLine+"\n\n"+delivery.FieldReportBegin+"\n")
		wantCode, wantOut := 1, ""
		if number != 0 {
			wantCode, wantOut = 0, strconv.Itoa(number)
		}
		if code != wantCode || strings.TrimSpace(out) != wantOut {
			t.Errorf("%q answers %d %q; want %d %q", firstLine, code, out, wantCode, wantOut)
		}
	}
}

func TestFieldReportStepReturnsTheAuthorizedFixSentinel(t *testing.T) {
	if code, out := workIssueOf(t, authorizedFixBody()); code != 0 || strings.TrimSpace(out) != "none" {
		t.Errorf("answers %d %q, want 0 and none", code, out)
	}
}

func TestPrIssuesTakesTheShortAndTheFullFormOfItsOwnRepositoryOnly(t *testing.T) {
	for body, passed := range map[string]bool{
		"Refs #8":                   true,
		"Refs " + prIssueURL + "/8": true,
		"Refs https://github.com/other/repo/issues/8": false,
	} {
		gh := newFakeGitHub(t)
		gh.issue(8, "open", "work")
		want := 1
		if passed {
			want = 0
		}
		if code, out := judge(t, t.TempDir(), body, prRun{}); code != want {
			t.Errorf("%q: exit code %d, want %d:\n%s", body, code, want, out)
		}
	}
}

func TestAPullRequestCreatedWithItsLabelPassesOnItsOpenedEvent(t *testing.T) {
	// gh pr create --label opens the pull request, then labels it: the opened event has no label.
	gh := newFakeGitHub(t)
	gh.items[900] = map[string]any{"number": 900, "state": "open", "body": "Tidy the docs.",
		"labels": labelList("housekeeping"), "pull_request": map[string]any{"url": prPullURL + "/900"}}
	code, out := judge(t, t.TempDir(), "Tidy the docs.", prRun{author: "carol"})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "as it is now", "is the owner's housekeeping: exempt")
}

func TestAPullRequestWhoseDescriptionNamesItsIssueAfterOpeningPasses(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.issue(5, "open", "work")
	gh.items[900] = map[string]any{"number": 900, "state": "open", "body": "Refs " + prIssueURL + "/5",
		"labels": []any{}, "pull_request": map[string]any{"url": prPullURL + "/900"}}
	code, out := judge(t, t.TempDir(), "", prRun{})
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	contains(t, out, "Refs #5: open work issue")
}

// CI's release-kind gate (pr-issues --release-kind): every pull request into the integration
// branch states its kind, whichever way it is merged.

const kindGate = "--release-kind"

func TestAPullRequestStatingNoKindIsRefusedNamingTheLineToAdd(t *testing.T) {
	for name, r := range map[string]prRun{
		"anyone":                  {author: "alice"},
		"the-owners-housekeeping": {author: "carol", labels: []string{"housekeeping"}},
	} {
		t.Run(name, func(t *testing.T) {
			gh := newFakeGitHub(t)
			r.gate = kindGate
			// A quick fix's description, merged by GitHub's own squash.
			body := "Integrate fix/retro-doc-size-exemption: retro reports are exempt from the size cap.\n"
			code, out := judge(t, t.TempDir(), body, r)
			if code != 1 {
				t.Fatalf("exit code %d:\n%s", code, out)
			}
			contains(t, out, "::error::release-kind: pull request #900 into main states no release kind: add the "+
				"line `Release-kind: major|minor|patch` to the description")
			requested(t, gh, prIssues+"900") // read once as it is now, not found
		})
	}
}

func TestAFieldReportALandingAndAReleaseEachPassByTheKindTheyState(t *testing.T) {
	gh := newFakeGitHub(t)
	bodies := map[string]string{
		"patch": "Refs " + prIssueURL + "/5\n\n" + delivery.FieldReportBegin + "\n**Release kind:** patch — a fix\n",
		// work_tickets.py landing_description and release_description, as they write them
		"minor": "Refs " + prIssueURL + "/5\n\nLands " + prPullURL + "/7, whose description is the field report.\n\n" +
			"<!-- se:field-report-in 7 -->\n\nRelease-kind: minor\n",
		"major": "Release v2.0.0: `work_tickets.py release` raises the version by the highest Release-kind recorded " +
			"since the last release, as SE asked (docs/settings.md \"Project settings\").\n\nIntegrated since the last " +
			"release:\n\n- feat/x: major\n\nRelease-kind: major\n",
	}
	for kind, body := range bodies {
		code, out := judge(t, t.TempDir(), body, prRun{gate: kindGate})
		if code != 0 || !strings.Contains(out, "release-kind: pull request #900 into main states "+kind) {
			t.Errorf("%s: exit code %d:\n%s", kind, code, out)
		}
	}
	requested(t, gh) // the event's description states it: nothing is read
}

func TestTwoKindsAnUnknownOneOrOneInACommentIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ body, said string }{
		"two":          {"Release-kind: minor\n\nRelease-kind: patch\n", "states 'minor', 'patch'"},
		"unknown":      {"Release-kind: huge\n", "states 'huge'"},
		"in-a-comment": {"<!-- **Release kind:** patch|minor|major — <reason> -->\n", "states no release kind"},
	} {
		t.Run(name, func(t *testing.T) {
			newFakeGitHub(t)
			code, out := judge(t, t.TempDir(), c.body, prRun{gate: kindGate})
			if code != 1 {
				t.Errorf("exit code %d, want 1", code)
			}
			contains(t, out, "into main "+c.said+": add the line")
		})
	}
}

func TestAKindStatedAfterOpeningPassesAndAnotherBranchIsNotChecked(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.items[900] = map[string]any{"number": 900, "state": "open", "body": "Tidy.\n\nRelease-kind: patch\n",
		"labels": []any{}, "pull_request": map[string]any{"url": prPullURL + "/900"}}
	code, out := judge(t, t.TempDir(), "Tidy.", prRun{gate: kindGate})
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	contains(t, out, "as it is now", "states patch")
	code, out = judge(t, t.TempDir(), "Tidy.", prRun{base: "next", gate: kindGate})
	if code != 0 {
		t.Errorf("into next: exit code %d, want 0", code)
	}
	contains(t, out, "targets next, not main: not checked")
}

func TestTheCheckJobCallsTheReleaseKindActionAndItRunsTheGate(t *testing.T) {
	workflow := repoFile(t, ".github", "workflows", "check.yml")
	s := step(t, workflow, "The pull request states its release kind")
	contains(t, s, "if: github.event_name == 'pull_request'", "uses: ./.github/actions/release-kind",
		"se: ~/.se/bin/se")
	action := repoFile(t, ".github", "actions", "release-kind", "action.yml")
	contains(t, action, `"$se" delivery pr-issues --release-kind --repo "$WORKTREE"`,
		`bash "$GITHUB_ACTION_PATH/../../../scripts/bootstrap.sh" --release-binary`,
		"GITHUB_TOKEN: ${{ inputs.token }}", "default: ${{ github.token }}", "SE_BINARY: ${{ inputs.se }}")
}

func TestReferencesOnAnotherHostNameItsIssueUrls(t *testing.T) {
	// integrate runs the rule on a work pull request of any host: the issue's URL there counts.
	body := "Refs https://git.example/owner/tracker/issues/5\n\nFixes https://github.com/owner/tracker/issues/6"
	if got := delivery.References(body, "owner/tracker", "git.example"); !reflect.DeepEqual(got, []delivery.Reference{{"refs", 5}}) {
		t.Errorf("on git.example: %v", got)
	}
	if got := delivery.References(body, "owner/tracker", ""); !reflect.DeepEqual(got, []delivery.Reference{{"fixes", 6}}) {
		t.Errorf("on github.com: %v", got)
	}
}

// The work issue is read as the one parser reads it: a keyword in any case, then #<n> or the
// repository's issue or pull request URL, each a word of its own, as Python's Unicode \b reads a
// word (moved here from components/render/timeline, which reads the work issue through it).
func TestTheWorkIssueIsTheFirstReferenceOfTheFirstLine(t *testing.T) {
	for body, want := range map[string]int{
		"Refs #12\n":                            12,
		"FIXES https://github.com/O/A/pull/7 x": 7,
		"Lands\t#3 and Refs #4":                 3,
		"Refs #4x":                              0,
		"éRefs #4":                              0,
		"Refs #4é":                              0,
		"(Closes #5)":                           5,
		"Refs https://github.com/o/other/issues/9": 0,
		"\nRefs #6": 0,
		"Refs #٣":   3,
		"Refs #8":   8,
	} {
		got, ok := delivery.WorkIssueNumber(body, "o/a")
		if got != want || ok != (want != 0) {
			t.Errorf("%q answers %d, %v; want %d", body, got, ok, want)
		}
	}
	got := delivery.References("Refs #1, refs #1, Closes #2", "o/a", "")
	if !reflect.DeepEqual(got, []delivery.Reference{{"refs", 1}, {"closes", 2}}) {
		t.Errorf("references %v", got)
	}
}

// deliver and integrate run the issue rule on a description whose work issue they read already
// (`se delivery issue-rule`): its state and labels as read, a missing label list passing as not
// read; a description that names it not, or names another issue, is refused naming the remedy and
// what was left undone.
func TestTheIssueRuleJudgesADescriptionByItsWorkIssueAsRead(t *testing.T) {
	body := filepath.Join(t.TempDir(), "body.md")
	tracker := "git.example/owner/tracker"
	for _, c := range []struct {
		name, description string
		args              []string
		code              int
		said              string
	}{
		{"read", "Fixes https://git.example/owner/tracker/issues/5\n", []string{"--work-number", "5", "--labels", `[{"name": "Work"}]`}, 0, "passed\n"},
		{"labels-not-read", "Refs #5\n", []string{"--work-number", "5"}, 0, "passed (its labels not read)\n"},
		{"authorized-fix", authorizedFixBody(), nil, 0, "passed (authorized fix)\n"},
		{"closed", "Refs #5\n", []string{"--work-number", "5", "--state", "CLOSED"}, 1,
			"error: the description deliver posts fails the issue rule, which deliver and integrate run for the project's CI " +
				"(se delivery pr-issues):  Refs #5: is closed, does not count; " + delivery.IssueRemedy + "; nothing was pushed\n"},
		{"another-issue", "Refs #6\n", []string{"--work-number", "5", "--labels", "[]"}, 1, "Refs #6: does not exist, does not count"},
		{"none", "Some work.\n", []string{"--work-number", "5"}, 1, "(se delivery pr-issues): it names no issue; "},
		{"unlabelled", "Refs #5\n", []string{"--work-number", "5", "--labels", `[{"name": "design"}]`}, 1, "is not labelled work"},
	} {
		t.Run(c.name, func(t *testing.T) {
			write(t, body, c.description)
			args := append([]string{"issue-rule", "--body-file", body, "--tracker", tracker,
				"--what", "the description deliver posts", "--done", "nothing was pushed"}, c.args...)
			code, out, errs := run(t, args...)
			said := out
			if c.code != 0 {
				said = errs
			}
			if code != c.code || !strings.Contains(said, c.said) {
				t.Errorf("answers %d, %q %q; want %d and %q", code, out, errs, c.code, c.said)
			}
		})
	}
}
