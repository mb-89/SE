// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"se/components/template"
)

// CI's issue rule, `se delivery pr-issues`: a pull request into the integration branch names its
// open work issue, or explicitly declares an authorized fix without one. The rule is the work
// model's (guidance/work/delivery/01-integration-branch.md "Integration branch"); the job `check` of
// .github/workflows/check.yml runs it. It reads the pull request from the Actions event
// (GITHUB_EVENT_PATH) and the issues it names through the REST API (GITHUB_API_URL, default
// https://api.github.com) with the Actions token (GITHUB_TOKEN) for GITHUB_REPOSITORY, so it needs
// no gh sign-in.
//
// A reference is References'. The pull request passes when:
//
//   - one reference names an issue of this repository that is open and labelled `work`; or
//   - its description and field report both say `Work issue: none, authorized fix`; or
//   - a retro report names its open retro issue with `Refs #<n>` and `<!-- se:retro-report <n> -->`; or
//   - one `Lands` reference names a pull request (a landing's work pull request) whose description
//     names such an issue; or
//   - it was opened by the repository owner's account and carries the label `housekeeping`; or
//   - it was opened by the repository owner's account from `land/release-v<version>`, the release
//     landing `work_tickets.py release` opens when SE asks for a release: it does no work, it
//     raises the version by what the landed work recorded.
//
// The event carries the pull request as it was opened; where that refuses, the pull request is
// read again as it is now (the issues API), as `gh pr create --label` sets its labels, and an edit
// its description, after the opened event.
//
// A pull request into another branch is not checked. Exit code 0 passed, 1 refused, 2 setup error
// (no event, no token, the API failing). A single server error (HTTP 5xx) on a read is read again
// once, RetrySeconds later, so one hiccup of GitHub does not fail the required check; a second
// fails it.
//
// `--release-kind` is CI's release-kind gate (the work model's "Release kind"): a pull request into
// the integration branch passes only where its description states its kind, a field report's
// `**Release kind:** <kind>` or a `Release-kind: <kind>` line, as a landing and a release state it,
// read by template.StatedReleaseKind, the reader `release` reads a merge's message by. Nothing is
// exempt, so GitHub's merge button cannot land a pull request that states none. It reads the
// event's description first and, where that states none, the description as it is now, as the
// issue rule does; a refusal names the line to add.
//
// `--work-issue <file>` is the field-report step's question: it prints the number of the issue the
// first line of the description in <file> names (WorkIssueNumber), `none` where it declares an authorized
// fix, and exits 1 where it names neither.
//
// `se delivery issue-rule` is the same rule on a description whose work issue was read already, as
// deliver runs it on the description it is about to post and integrate on the work pull request's.

const (
	workLabel         = "work"
	housekeepingLabel = "housekeeping"
	// RetrySeconds is the wait before the one read again after a server error.
	RetrySeconds = 5
	// IssueRemedy is what a pull request the issue rule refuses does.
	IssueRemedy = "name the work issue in the description's first line, `Refs <issue url>` (work_tickets.py " +
		"pr-body writes it), or declare `Work issue: none, authorized fix` in a field report " +
		"when this is an authorized fix"
	kindRemedy = "add the line `%s` to the description: a worker's field report states it as " +
		"`**Release kind:** <kind> — <reason>` (work_tickets.py field-report --draft), a " +
		"landing and a release as that line (integrate and release write it); there is no " +
		"default (work model, \"Release kind\")"
)

var (
	releaseLanding = regexp.MustCompile(`^land/release-v\d+\.\d+\.\d+$`) // work_tickets.py RELEASE_LANDING
	retroReport    = regexp.MustCompile(`<!-- se:retro-report ([1-9]\d*) -->`)
)

// setupError is a run the rule cannot judge: exit code 2.
type setupError struct{ reason string }

func (e *setupError) Error() string { return e.reason }

func setupFailed(format string, args ...any) error {
	return &setupError{fmt.Sprintf(format, args...)}
}

// RESTGet is one GET of GitHub's REST API with token: the HTTP status and body of its answer; an
// error where GitHub could not be reached.
type RESTGet func(ctx context.Context, address, token string) (status int, body []byte, err error)

// restGet is the one HTTP door of the issue rule; a test answers it in-process.
var restGet RESTGet = httpGet

func httpGet(ctx context.Context, address, token string) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", "se-delivery")
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}
	response, err := client.Do(request)
	if err != nil {
		var failed *url.Error
		if errors.As(err, &failed) {
			err = failed.Err
		}
		return 0, nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	return response.StatusCode, body, err
}

// issueDoor reads an issue or pull request of repository on host by its number: as the issues
// API returns it, nil where it does not exist.
type issueDoor struct {
	repository, host string
	issue            func(ctx context.Context, number int) (map[string]any, error)
}

// restIssues is the door through GitHub's REST API with the Actions token; a warning goes to warn.
func restIssues(base, token, repository string, warn io.Writer) issueDoor {
	base = strings.TrimRight(base, "/")
	read := func(ctx context.Context, number int) (map[string]any, error) {
		for attempt := 1; ; attempt++ {
			status, body, err := restGet(ctx, fmt.Sprintf("%s/repos/%s/issues/%d", base, repository, number), token)
			switch {
			case err != nil:
				return nil, setupFailed("GET issue #%d: %v", number, err)
			case status == 404 || status == 410:
				return nil, nil
			case status >= 500 && attempt == 1:
				fmt.Fprintf(warn, "::warning::pr-issues: GET issue #%d: HTTP %d; reading it once more\n", number, status)
				wait(RetrySeconds * time.Second)
				continue
			case status >= 300:
				return nil, setupFailed("GET issue #%d: HTTP %d", number, status)
			}
			item, err := decodeObject(body)
			if err != nil {
				return nil, setupFailed("GET issue #%d: %v", number, err)
			}
			return item, nil
		}
	}
	return issueDoor{repository: repository, host: "github.com", issue: read}
}

// decodeObject is a JSON object, its numbers kept as written.
func decodeObject(data []byte) (map[string]any, error) {
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()
	var item map[string]any
	if err := decoder.Decode(&item); err != nil {
		return nil, err
	}
	return item, nil
}

// object is v's object, nil for anything else.
func object(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// labelNames are the names of item's labels, lower case.
func labelNames(item map[string]any) map[string]bool {
	names := map[string]bool{}
	list, _ := item["labels"].([]any)
	for _, label := range list {
		switch l := label.(type) {
		case map[string]any:
			names[strings.ToLower(text(l["name"]))] = true
		case string:
			names[strings.ToLower(l)] = true
		}
	}
	return names
}

// issueVerdict is "" where item is an open work issue, else why it does not count.
func issueVerdict(item map[string]any) string {
	switch {
	case item == nil:
		return "does not exist"
	case hasKey(item, "pull_request"):
		return "is a pull request"
	case item["state"] != "open":
		return "is " + pyStr(item["state"])
	case !labelNames(item)[workLabel]:
		return "is not labelled " + workLabel
	}
	return ""
}

func hasKey(m map[string]any, key string) bool {
	_, ok := m[key]
	return ok
}

// isOpenRetro is whether item is an open retro issue eligible for its own report pull request.
func isOpenRetro(item map[string]any) bool {
	if item == nil || item["state"] != "open" {
		return false
	}
	return labelNames(item)["retro"] || strings.HasPrefix(strings.ToLower(text(item["title"])), "retro-")
}

// namesWorkIssue is whether body names an open work issue; with lands, a `Lands` reference to a
// pull request counts where that pull request's description names one. It writes one line per
// reference.
func namesWorkIssue(ctx context.Context, door issueDoor, body string, out *[]string, lands bool) (bool, error) {
	if AuthorizedFix(body, door.repository, door.host) {
		*out = append(*out, "  Work issue: none, authorized fix")
		return true, nil
	}
	passed := false
	marker := retroReport.FindStringSubmatch(body)
	for _, ref := range References(body, door.repository, door.host) {
		item, err := door.issue(ctx, ref.Number)
		if err != nil {
			return false, err
		}
		if ref.Keyword == "lands" && item != nil && hasKey(item, "pull_request") {
			if !lands {
				*out = append(*out, fmt.Sprintf("  Lands #%d: a landing's landing does not count", ref.Number))
				continue
			}
			*out = append(*out, fmt.Sprintf("  Lands #%d: pull request, its description:", ref.Number))
			named, err := namesWorkIssue(ctx, door, text(item["body"]), out, false)
			if err != nil {
				return false, err
			}
			passed = passed || named
			continue
		}
		if ref.Keyword == "refs" && marker != nil && marker[1] == strconv.Itoa(ref.Number) && isOpenRetro(item) {
			*out = append(*out, fmt.Sprintf("  Retro report #%d: open retro issue", ref.Number))
			passed = true
			continue
		}
		why := issueVerdict(item)
		said := "open work issue"
		if why != "" {
			said = why + ", does not count"
		}
		*out = append(*out, fmt.Sprintf("  %s #%d: %s", capitalize(ref.Keyword), ref.Number, said))
		passed = passed || why == ""
	}
	return passed, nil
}

func capitalize(word string) string {
	if word == "" {
		return word
	}
	return strings.ToUpper(word[:1]) + word[1:]
}

// pullOf is the pull request of event, its number (ok where it is an integer), and the line gate
// prints where it targets another branch than branch and is not checked ("" where it targets it).
func pullOf(event map[string]any, branch, gate string) (map[string]any, int, bool, string, error) {
	pull, ok := event["pull_request"].(map[string]any)
	if !ok {
		return nil, 0, false, "", setupFailed("the event carries no pull_request")
	}
	number, isInt := 0, false
	if n, ok := pull["number"].(json.Number); ok {
		if v, err := strconv.Atoi(n.String()); err == nil {
			number, isInt = v, true
		}
	}
	base := text(object(pull["base"])["ref"])
	skipped := ""
	if base != branch {
		skipped = fmt.Sprintf("%s: pull request #%s targets %s, not %s: not checked", gate, pyStr(pull["number"]), base, branch)
	}
	return pull, number, isInt, skipped, nil
}

// issueCheck is the issue rule's verdict on the pull request of event: its exit code and the
// lines to print.
func issueCheck(ctx context.Context, event map[string]any, door issueDoor, branch string) (int, []string, error) {
	pull, number, isInt, skipped, err := pullOf(event, branch, "pr-issues")
	if err != nil || skipped != "" {
		return 0, []string{skipped}, err
	}
	shown := pyStr(pull["number"])
	author := text(object(pull["user"])["login"])
	owner := text(object(object(event["repository"])["owner"])["login"])
	head := text(object(pull["head"])["ref"])
	byOwner := author != "" && strings.EqualFold(author, owner)
	if byOwner && releaseLanding.MatchString(head) {
		return 0, []string{fmt.Sprintf("pr-issues: pull request #%s is the owner's release landing %s: exempt", shown, head)}, nil
	}
	var lines []string
	for _, reading := range []string{"event", "live"} {
		if reading == "live" {
			// The event is the pull request as it was opened: `gh pr create --label` adds its
			// labels, and an edit its body, a moment later. Read it as it is now before refusing.
			if !isInt {
				break
			}
			current, err := door.issue(ctx, number)
			if err != nil {
				return 0, nil, err
			}
			if current == nil {
				break
			}
			now := map[string]any{}
			for k, v := range pull {
				now[k] = v
			}
			now["body"], now["labels"] = current["body"], current["labels"]
			pull = now
			lines = append(lines, fmt.Sprintf("pr-issues: pull request #%s as it is now:", shown))
		}
		if byOwner && labelNames(pull)[housekeepingLabel] {
			return 0, append(lines, fmt.Sprintf("pr-issues: pull request #%s is the owner's %s: exempt", shown, housekeepingLabel)), nil
		}
		lines = append(lines, fmt.Sprintf("pr-issues: pull request #%s into %s names:", shown, branch))
		named, err := namesWorkIssue(ctx, door, text(pull["body"]), &lines, true)
		if err != nil {
			return 0, nil, err
		}
		if named {
			return 0, append(lines, "pr-issues: passed, it names an open work issue or its retro report"), nil
		}
	}
	lines = append(lines, fmt.Sprintf("::error::pr-issues: pull request #%s names no open issue of %s labelled %s "+
		"(Refs|Closes|Fixes #<n> or the issue's URL; a landing: Lands <work pull request>): %s",
		shown, door.repository, workLabel, IssueRemedy))
	return 1, lines, nil
}

// kindCheck is CI's release-kind gate on the pull request of event: its exit code and the lines to
// print.
func kindCheck(ctx context.Context, event map[string]any, door issueDoor, branch string) (int, []string, error) {
	pull, number, isInt, skipped, err := pullOf(event, branch, "release-kind")
	if err != nil || skipped != "" {
		return 0, []string{skipped}, err
	}
	shown := pyStr(pull["number"])
	var lines []string
	body := text(pull["body"])
	kind := template.StatedReleaseKind(body)
	if kind == "" && isInt {
		// The event is the pull request as it was opened; an edit may have stated the kind since.
		current, err := door.issue(ctx, number)
		if err != nil {
			return 0, nil, err
		}
		if current != nil {
			body = text(current["body"])
			kind = template.StatedReleaseKind(body)
			lines = append(lines, fmt.Sprintf("release-kind: pull request #%s as it is now:", shown))
		}
	}
	if kind != "" {
		return 0, append(lines, fmt.Sprintf("release-kind: pull request #%s into %s states %s", shown, branch, kind)), nil
	}
	stated := "states no release kind"
	if kinds := template.StatedReleaseKinds(body); len(kinds) > 0 {
		shownKinds := make([]string, len(kinds))
		for i, k := range kinds {
			shownKinds[i] = pyRepr(k)
		}
		stated = "states " + strings.Join(shownKinds, ", ")
	}
	lines = append(lines, fmt.Sprintf("::error::release-kind: pull request #%s into %s %s: "+kindRemedy,
		shown, branch, stated, template.ReleaseKindLine))
	return 1, lines, nil
}

// prIssues is the command `pr-issues`.
func prIssues(ctx context.Context, c *call) error {
	if c.str("work-issue") != "" {
		return workIssueOf(c)
	}
	code, lines, err := judgePullRequest(ctx, c)
	if err != nil {
		var setup *setupError
		if !errors.As(err, &setup) {
			err = &setupError{err.Error()}
		}
		fmt.Fprintf(c.stdout, "::error::pr-issues: %s\n", err)
		return errExit(2)
	}
	fmt.Fprintln(c.stdout, strings.Join(lines, "\n"))
	if code != 0 {
		return errExit(code)
	}
	return nil
}

// judgePullRequest reads the event, the token and the repository and judges the pull request by
// the issue rule or, with --release-kind, the release-kind gate.
func judgePullRequest(ctx context.Context, c *call) (int, []string, error) {
	var missing []string
	for _, name := range []string{"GITHUB_EVENT_PATH", "GITHUB_TOKEN", "GITHUB_REPOSITORY"} {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return 0, nil, setupFailed("%s not set; the job passes them (.github/workflows/check.yml)", strings.Join(missing, ", "))
	}
	data, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil {
		return 0, nil, err
	}
	event, err := decodeObject(data)
	if err != nil {
		return 0, nil, setupFailed("the event is no JSON object: %v", err)
	}
	base := os.Getenv("GITHUB_API_URL")
	if base == "" {
		base = "https://api.github.com"
	}
	door := restIssues(base, os.Getenv("GITHUB_TOKEN"), os.Getenv("GITHUB_REPOSITORY"), c.stdout)
	branch, err := IntegrationBranch(c.str("repo"))
	if err != nil {
		return 0, nil, err
	}
	if c.boolean("release-kind") {
		return kindCheck(ctx, event, door, branch)
	}
	return issueCheck(ctx, event, door, branch)
}

// workIssueOf answers --work-issue: the number of the issue the description's first line names,
// `none` for an authorized fix, exit code 1 for neither.
func workIssueOf(c *call) error {
	repository := c.str("repository")
	if repository == "" {
		repository = os.Getenv("GITHUB_REPOSITORY")
	}
	if repository == "" {
		fmt.Fprintln(c.stdout, "::error::pr-issues: --work-issue needs --repository or GITHUB_REPOSITORY")
		return errExit(2)
	}
	data, err := os.ReadFile(c.str("work-issue"))
	if err != nil {
		fmt.Fprintf(c.stdout, "::error::pr-issues: %v\n", err)
		return errExit(2)
	}
	body := string(data)
	if number, ok := WorkIssueNumber(body, repository); ok {
		fmt.Fprintln(c.stdout, number)
		return nil
	}
	if !AuthorizedFix(body, repository, "") {
		return errExit(1)
	}
	fmt.Fprintln(c.stdout, "none")
	return nil
}

// issueRule is the command `issue-rule`: the issue rule on the description in --body-file, whose
// work issue (--work-number, --state, --labels) was read already; deliver and integrate run it for
// the project's CI. A missing state is the open one intake took; a missing label list passes as
// not read.
func issueRule(ctx context.Context, c *call) error {
	if c.str("body-file") == "" || c.str("tracker") == "" {
		return usage(c, "issue-rule: the following arguments are required: --body-file, --tracker")
	}
	data, err := os.ReadFile(c.str("body-file"))
	if err != nil {
		return err
	}
	work, hasWork := 0, c.str("work-number") != ""
	if hasWork {
		if work, err = strconv.Atoi(c.str("work-number")); err != nil {
			return usage(c, "issue-rule: --work-number must be a number, not %q", c.str("work-number"))
		}
	}
	var labels []any
	read := c.set("labels")
	if read {
		if err := json.Unmarshal([]byte(c.str("labels")), &labels); err != nil {
			return usage(c, "issue-rule: --labels must be a JSON list: %v", err)
		}
	}
	var number *int
	if hasWork {
		number = &work
	}
	verdict, err := issueRuleVerdict(ctx, string(data), c.str("what"), c.str("tracker"), number, c.str("state"), labels, read, c.str("done"))
	if err != nil {
		return err
	}
	fmt.Fprintln(c.stdout, verdict)
	return nil
}

// issueRuleVerdict is the issue rule on the description body (what names it in the refusal), whose
// work issue number on tracker (nil for an authorized fix) was read already: its state ("" the open
// one intake took) and, where read, its labels. `deliver` runs it on the description it is about to
// post, integrate (through `issue-rule`) on the work pull request's. The verdict, or a refusal
// naming the remedy and done (work_tickets.py `issue_rule`).
func issueRuleVerdict(ctx context.Context, body, what, tracker string, work *int, state string, labels []any, read bool, done string) (string, error) {
	state = strings.ToLower(state)
	if state == "" {
		state = "open"
	}
	where := host(tracker)
	if where == "" {
		where = "github.com"
	}
	known := func(_ context.Context, wanted int) (map[string]any, error) {
		if work == nil || wanted != *work {
			return nil, nil
		}
		item := map[string]any{"state": state, "labels": []any{map[string]any{"name": workLabel}}}
		if read {
			item["labels"] = labels
		}
		return item, nil
	}
	var lines []string
	named, err := namesWorkIssue(ctx, issueDoor{repository: slug(tracker), host: where, issue: known}, body, &lines, false)
	if err != nil {
		return "", err
	}
	if named {
		switch {
		case work == nil:
			return "passed (authorized fix)", nil
		case read:
			return "passed", nil
		default:
			return "passed (its labels not read)", nil
		}
	}
	said := strings.Join(lines, " ")
	if said == "" {
		said = " it names no issue"
	}
	return "", refuse("%s fails the issue rule, which deliver and integrate run for the project's CI (se delivery pr-issues):%s; %s; %s",
		what, said, IssueRemedy, done)
}

func init() {
	add("pr-issues", command{
		usage: "[--repo DIR] [--work-issue FILE] [--repository OWNER/REPO] [--release-kind]",
		doc: "CI's issue rule: a pull request into the integration branch names its open work issue, or explicitly " +
			"declares an authorized fix without one; with --release-kind CI's release-kind gate. It reads the Actions " +
			"event (GITHUB_EVENT_PATH) and the issues through the REST API with GITHUB_TOKEN; exit code 0 passed, " +
			"1 refused, 2 setup error",
		says: "se delivery pr-issues",
		flags: func(fs *flag.FlagSet) {
			fs.String("repo", ".", "the checkout whose se.toml names the integration branch")
			fs.String("work-issue", "", "only print the number of the issue the first line of the pull request "+
				"description in FILE names (none for an authorized fix); exit code 1 where it names neither")
			fs.String("repository", "", "with --work-issue: the repository; default GITHUB_REPOSITORY")
			fs.Bool("release-kind", false, "CI's release-kind gate instead of the issue rule: refuse a pull request "+
				"into the integration branch whose description states no release kind")
		},
		run: prIssues,
	})
	add("issue-rule", command{
		usage: "--body-file FILE --tracker [HOST/]OWNER/REPO [--work-number N] [--state STATE] [--labels JSON] [--what TEXT] [--done TEXT]",
		doc: "the issue rule on a description whose work issue was read already, as deliver and integrate run it: " +
			"`passed`, `passed (authorized fix)` or `passed (its labels not read)`, else refused naming the remedy",
		says: "se delivery issue-rule",
		flags: func(fs *flag.FlagSet) {
			fs.String("body-file", "", "the description")
			fs.String("tracker", "", "[HOST/]OWNER/REPO of the work issue")
			fs.String("work-number", "", "the work issue's number; none for an authorized fix")
			fs.String("state", "open", "the work issue's state as it was read")
			fs.String("labels", "", "the work issue's labels as it was read, a JSON list; none: not read")
			fs.String("what", "the description", "what the refusal names the description")
			fs.String("done", "nothing was done", "what the refusal says was left undone")
		},
		run: issueRule,
	})
}
