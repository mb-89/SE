// se:template se/go-package 1.0.0

package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"kern/v4/git"
	"se/components/delegation"
	"se/components/template"
)

// deliver: a worker's branch to its pull request (work_tickets.py `deliver`). It merges current main
// (`work_tickets.py sync`, a process), checks the field report against it (field-report's check,
// the landing's guard among it), warns where platform code lacks its legs or a piece left names no
// home, runs the API-surface proof (scripts/api_surface.py, a process) and the issue rule on the
// description it is about to post, runs the one acceptance on the merge (RunAcceptance), then pushes
// (`work_tickets.py push`, a process) and opens or updates the pull request whose description
// carries the report, the delivered tip recorded around that step (latepush.go). It files no issue,
// and prints `Notify <integrator session>: <delivery-notice>`.

func init() {
	add("deliver", command{
		usage: "--worktree WORKTREE [--integrator-session INTEGRATOR_SESSION]",
		doc: "sync, check the field report, push, and create or update the pull request whose description carries it; " +
			"files no issue. It never exits non-zero without a message",
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, true)
			fs.String("integrator-session", "", "integrator session; default: integrator_session in ~/.se/local.toml to notify")
		},
		run: runDeliver,
	})
}

func runDeliver(ctx context.Context, c *call) error {
	root, err := c.root("deliver")
	if err != nil {
		return err
	}
	snapshot, err := delegation.LoadSnapshot(root)
	if err != nil {
		return err
	}
	repo := RemoteRepo(ctx, root, "origin")
	if snapshot != nil {
		repo = delegation.Str(snapshot.Get("repo"))
	}
	session, err := configValue("integrator_session", repo, c.str("integrator-session"))
	if err != nil {
		return err
	}
	pr, err := deliver(ctx, c, root)
	if err != nil {
		return err
	}
	notice, err := deliveryNotice(pr, currentBranch(ctx, root))
	if err != nil {
		return err
	}
	if session == "" {
		session = "<integrator session>"
	}
	fmt.Fprintf(c.stdout, "Notify %s: %s\n", session, notice)
	return nil
}

// deliveryNotice is the message of SE's interface template delivery-notice for pull request pr
// of branch, written through the template engine (work_tickets.py `interface_message`).
func deliveryNotice(pr int, branch string) (string, error) {
	catalog, err := template.LoadFolder(filepath.Join(SE(), template.TemplatesFolder), template.SERepository)
	if err != nil {
		return "", refuse("%v", err)
	}
	t, ok := catalog["delivery-notice"]
	if !ok {
		return "", refuse("templates: no template delivery-notice in %s", filepath.Join(SE(), template.TemplatesFolder))
	}
	var values template.Object
	values.Set("pr", strconv.Itoa(pr))
	values.Set("branch", branch)
	text, err := template.RenderFields(t, values)
	if err != nil {
		return "", refuse("%v", err)
	}
	return strings.TrimRight(text, "\n"), nil
}

// deliver merges current main, checks the field report against it, runs the checks acceptance misses
// on the merge, pushes, and opens or updates the pull request whose description carries the report:
// its number. No issue is filed; without an issue snapshot the report must declare an authorized
// fix (work_tickets.py `deliver`).
func deliver(ctx context.Context, c *call, root string) (int, error) {
	out := NewFeedback(c.stderr)
	snapshot, err := delegation.LoadSnapshot(root)
	if err != nil {
		return 0, err
	}
	file := filepath.Join(root, ".se", "work", "field-report.md")
	var body *string
	var branch string
	if snapshot == nil {
		if branch = currentBranch(ctx, root); branch == "" {
			return 0, refuse("deliver: an authorized fix needs a named delivery branch")
		}
		if !isFile(file) {
			return 0, refuse("deliver: no work issue is recorded; first run field-report --draft --authorized-fix, complete the report and check it")
		}
	} else {
		read, err := checkIssueRead(ctx, ghDoor(root, out), root, nil, nil, delegation.Str(snapshot.Get("url")))
		if err != nil {
			return 0, err
		}
		if err := bodyAtDelivery(c, root, read); err != nil {
			return 0, err
		}
		body = &read
		if branch, err = deliveryBranch(ctx, root, snapshot); err != nil {
			return 0, err
		}
	}
	if err := mergeCurrentMain(ctx, c, root, branch); err != nil {
		return 0, err
	}
	if _, err := os.Stat(file); snapshot != nil && err != nil {
		if err := draftFieldReport(ctx, root, file, "", false); err != nil {
			return 0, err
		}
	}
	report, err := checkedReport(ctx, root, file, body)
	if err != nil {
		return 0, err
	}
	authorized, problem := template.ReportIssue(report)
	if problem != "" {
		return 0, refuse("%s", problem)
	}
	number := 0
	if snapshot != nil {
		number = delegation.Int(snapshot.Get("number"))
		if authorized || template.ReportIssueNumber(report) != number {
			return 0, fieldReportError(filepath.Base(file), []string{fmt.Sprintf("does not identify work issue #%d", number)})
		}
	} else if !authorized {
		return 0, fieldReportError(filepath.Base(file), []string{"does not declare an authorized fix without a work issue"})
	}
	if named := reportBranch.FindStringSubmatch(report); named == nil || named[1] != branch {
		said := "(none)"
		if named != nil {
			said = named[1]
		}
		return 0, fieldReportError(filepath.Base(file), []string{fmt.Sprintf("names branch %s, not %s", pyRepr(said), pyRepr(branch))})
	}
	if warning := platformWarning(ctx, out, root, report, ""); warning != "" {
		fmt.Fprintln(c.stdout, warning)
	}
	if warning := homelessWarning(report); warning != "" {
		fmt.Fprintln(c.stdout, warning)
	}
	remote := RemoteRepo(ctx, root, "origin")
	if remote == "" {
		return 0, refuse("deliver: %s has no origin remote to push %s to and open its pull request on; add it with git remote add origin <url>", root, branch)
	}
	base, err := integrationRef(ctx, root)
	if err != nil {
		return 0, err
	}
	out.Phase("the API-surface proof")
	if err := surfaceProof(ctx, root, report, base, "nothing was pushed"); err != nil {
		return 0, err
	}
	var issue *WorkIssue
	if snapshot != nil {
		issue = &WorkIssue{URL: delegation.Str(snapshot.Get("url")), Body: delegation.Str(snapshot.Get("body"))}
		out.Phase("the issue rule on the description")
		description, err := PullRequestBody(issue, report)
		if err != nil {
			return 0, err
		}
		tracker := delegation.Str(snapshot.Get("repo"))
		if tracker == "" {
			tracker = remote
		}
		labels, read := snapshotLabels(snapshot)
		if _, err := issueRuleVerdict(ctx, description, "the description deliver posts", tracker, &number,
			delegation.Str(snapshot.Get("state")), labels, read, "nothing was pushed"); err != nil {
			return 0, err
		}
	}
	door, err := deliveryDoor(ctx, out, root, remote)
	if err != nil {
		return 0, err
	}
	if err := RunAcceptance(ctx, root, out, c.stdout, c.stderr); err != nil {
		fmt.Fprintf(c.stderr, "error: %s\n", strings.TrimSpace(err.Error()))
		return 0, refuse("the one acceptance refused HEAD (se delivery accept --run; its reasons above); nothing was pushed")
	}
	integration, err := IntegrationBranch(root)
	if err != nil {
		return 0, err
	}
	fmt.Fprintf(c.stdout, "Accepted: HEAD carries the verdicts the integration branch %s needs\n", integration)
	description, err := PullRequestBody(issue, report)
	if err != nil {
		return 0, err
	}
	// Its own push is no late one: the tip it delivers is recorded first, and put back where the
	// delivery fails.
	work := filepath.Join(root, ".se", "work")
	tip := branchTip(ctx, root)
	var before *Delivered
	if tip != "" {
		if before, err = RecordDelivered(work, branch, tip); err != nil {
			return 0, err
		}
	}
	pr, err := deliveredPullRequest(ctx, c, out, root, remote, branch, description, door)
	if err != nil {
		if tip != "" {
			_ = RestoreDelivered(work, before)
		}
		return 0, err
	}
	return pr, nil
}

// snapshotLabels are the labels intake's snapshot holds, as the issue rule reads them, and whether
// it holds any list (work_tickets.py `issue_rule`'s `labels`).
func snapshotLabels(snapshot *delegation.Obj) ([]any, bool) {
	if !snapshot.Has("labels") || snapshot.Get("labels") == nil {
		return nil, false
	}
	var labels []any
	if json.Unmarshal([]byte(delegation.Dumps(snapshot.Get("labels"), false)), &labels) != nil {
		return nil, false
	}
	return labels, true
}

// deliveryBranch is the branch checked out in root, refused where it is not the work issue's
// claimed branch, else its title (work_tickets.py `delivery_branch`).
func deliveryBranch(ctx context.Context, root string, snapshot *delegation.Obj) (string, error) {
	issue := delegation.IssueFromRecord(snapshot)
	claimed, err := delegation.ClaimedBranch(SE(), issue.Comments)
	if err != nil {
		return "", err
	}
	if claimed == "" {
		claimed = issue.Title
	}
	branch := currentBranch(ctx, root)
	if branch != claimed {
		return "", refuse("Branch %s does not match the work issue's claimed branch %s", pyRepr(branch), pyRepr(claimed))
	}
	return branch, nil
}

// mergeCurrentMain is deliver's start: the newest integration branch merged into branch
// (`work_tickets.py sync`), so the checks that follow, the landing's guard among them, and the
// delivery itself are against current main. A conflict aborts the merge, leaves the branch as it was
// and names its files (work_tickets.py `merge_current_main`).
func mergeCurrentMain(ctx context.Context, c *call, root, branch string) error {
	before := branchTip(ctx, root)
	var said bytes.Buffer
	held := &heldErrors{w: c.stderr}
	done := runProgram(ctx, Program{Argv: script("work_tickets.py", "sync", "--worktree", root), Dir: root, Stdout: &said, Stderr: held})
	if done.Err != nil {
		return refuse("deliver: work_tickets.py sync did not start: %v", done.Err)
	}
	ref, err := integrationRef(ctx, root)
	if err != nil {
		return err
	}
	if done.Code != 0 {
		listed, _ := git.Run(ctx, root, "diff", "--name-only", "--diff-filter=U")
		conflicted := strings.Fields(listed)
		if len(conflicted) == 0 {
			held.flush()
			fmt.Fprint(c.stdout, said.String())
			return stopped(c, "sync", done.Code, held.said)
		}
		_, _ = git.Run(ctx, root, "merge", "--abort")
		return refuse("deliver: merging %s into %s conflicts in %s; nothing was pushed. Run work_tickets.py sync, resolve those files, commit the merge, rerun the focused tests and deliver again",
			ref, branch, strings.Join(conflicted, ", "))
	}
	held.flush()
	commit := ""
	for _, line := range strings.Split(strings.TrimRight(said.String(), "\n"), "\n") {
		if words := strings.Fields(line); len(words) == 3 && words[0] == "Merged" {
			commit = words[2]
		} else if line != "" {
			fmt.Fprintln(c.stdout, line)
		}
	}
	if branchTip(ctx, root) != before {
		fmt.Fprintf(c.stdout, "Merged %s (%s) into %s; checking against it\n", ref, commit, branch)
	}
	return nil
}

// heldErrors passes a program's stderr through line by line, holding back its `error: ` lines
// unless passing: a sync whose merge conflicts is reported by its files alone, as deliver names
// them. said notes whether the program wrote anything there.
type heldErrors struct {
	mu      sync.Mutex
	w       io.Writer
	passing bool
	said    bool
	partial []byte
	errors  []byte
}

// stopped is the end of a delivery whose step `work_tickets.py <step>` failed with code: what it
// said is its reason; where it said nothing, deliver names it, as it never exits non-zero without
// a message.
func stopped(c *call, step string, code int, said bool) error {
	if !said {
		fmt.Fprintf(c.stderr, "error: work_tickets.py %s stopped with exit code %d and no message\n", step, code)
	}
	return errExit(code)
}

func (h *heldErrors) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.said = h.said || len(p) > 0
	h.partial = append(h.partial, p...)
	for {
		i := bytes.IndexByte(h.partial, '\n')
		if i < 0 {
			return len(p), nil
		}
		line := h.partial[:i+1]
		if !h.passing && bytes.HasPrefix(line, []byte("error: ")) {
			h.errors = append(h.errors, line...)
		} else if _, err := h.w.Write(line); err != nil {
			return len(p), err
		}
		h.partial = append([]byte(nil), h.partial[i+1:]...)
	}
}

// flush writes what was held back.
func (h *heldErrors) flush() {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, _ = h.w.Write(append(h.errors, h.partial...))
	h.errors, h.partial = nil, nil
}

// surfaceSpec is SE's surface file (scripts/api_surface.py SURFACE), which a project has not.
const surfaceSpec = "docs/api-surface.toml"

// surfaceProof is CI's API-surface proof (scripts/api_surface.py `check --base`, docs/modules.md
// "SE's own surface") on the tree at root against base, the integration branch, with the field
// report: deliver runs it before its suite, so a removal not deprecated first is refused before CI
// sees it. None runs where the checkout holds no surface file, as a project's does not; a refusal
// names each removal and done (work_tickets.py `surface_proof`).
func surfaceProof(ctx context.Context, root, report, base, done string) error {
	if !isFile(filepath.Join(root, filepath.FromSlash(surfaceSpec))) {
		return nil
	}
	dir, err := os.MkdirTemp("", "se-surface-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "report.md")
	if err := os.WriteFile(file, []byte(report), 0o644); err != nil {
		return err
	}
	ran := runProgram(ctx, Program{Argv: script("api_surface.py", "--root", root, "check", "--base", base, "--report", file), Dir: root})
	var said []string
	for _, line := range strings.Split(strings.TrimSpace(ran.Stderr), "\n") {
		if line = strings.TrimSpace(strings.TrimPrefix(line, "api_surface: ")); line != "" {
			said = append(said, line)
		}
	}
	switch {
	case ran.Err == nil && ran.Code == 0:
		return nil
	case ran.Err == nil && ran.Code == 1 && len(said) > 0:
		return refuse("the API-surface proof (api_surface.py, docs/modules.md \"SE's own surface\") refuses: %s; %s", strings.Join(said, "; "), done)
	case len(said) > 0:
		return refuse("the API-surface proof: %s; %s", strings.Join(said, "; "), done)
	default:
		return refuse("the API-surface proof: %s; %s", ran.detail(), done)
	}
}

// The pieces a partial field report left (the work model's "Every piece is the worker's"): each
// must have its home before the landing, which then closes the issue (work_tickets.py HOME_RULE).
const (
	nothingLeftNamed = "nothing named under Not delivered"
	homeRule         = "a piece left is homed only by an open issue that holds its work and is natively " +
		"linked as blocked by an open issue outside the worker's batch; the work issue, an " +
		"issue it blocks, its parent, an issue its body names and a closed issue are no " +
		"home, and splitting the work for size or convenience blocks nothing (the work " +
		"model's \"Every piece is the worker's\")"
)

var (
	reportResult = regexp.MustCompile(`\*\*Result:\*\*\s*(complete|partial)\s*(?:\n|$)`)
	topBullet    = regexp.MustCompile(`^[-*] (.*)$`)
	boldLead     = regexp.MustCompile(`^\*\*(.+?)\*\*`)
	issueHome    = regexp.MustCompile(`(?:^|[\s(])#(\d+)\b|/issues/(\d+)\b`)
)

// lines is text split at its line ends, as Python's splitlines splits a report.
func lines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// partialLeft is what a partial field report left undone: one item per top-level bullet of its
// "Not delivered" (its bold lead without a trailing `:` or `.`, else its first line), else that
// section's first paragraph on one line, else nothingLeftNamed; none for a complete report
// (work_tickets.py `partial_left`).
func partialLeft(report string) []string {
	if m := reportResult.FindStringSubmatch(report); m == nil || m[1] != "partial" {
		return nil
	}
	left := delegation.BodySection(report, "not delivered")
	var items []string
	for _, line := range lines(left) {
		bullet := topBullet.FindStringSubmatch(strings.TrimRight(line, " \t\r\n"))
		if bullet == nil {
			continue
		}
		text := strings.TrimSpace(bullet[1])
		if lead := boldLead.FindStringSubmatch(text); lead != nil {
			text = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(lead[1]), ":."))
		}
		items = append(items, text)
	}
	if len(items) > 0 {
		return items
	}
	paragraph := ""
	if strings.TrimSpace(left) != "" {
		first, _, _ := strings.Cut(left, "\n\n")
		paragraph = strings.Join(strings.Fields(first), " ")
	}
	if paragraph == "" || strings.EqualFold(strings.TrimRight(paragraph, "."), "none") {
		return []string{nothingLeftNamed}
	}
	return []string{paragraph}
}

// piece is one piece a partial report left: its name and its whole text.
type piece struct{ name, text string }

// leftPieces are the pieces a partial field report left (partialLeft), each with its whole text:
// its top-level bullet of "Not delivered" and the lines under it, else the section's first
// paragraph (work_tickets.py `left_pieces`).
func leftPieces(report string) []piece {
	names := partialLeft(report)
	if len(names) == 0 || len(names) == 1 && names[0] == nothingLeftNamed {
		out := make([]piece, len(names))
		for i, name := range names {
			out[i] = piece{name: name}
		}
		return out
	}
	left := delegation.BodySection(report, "not delivered")
	var texts []string
	for _, line := range lines(left) {
		if topBullet.MatchString(strings.TrimRight(line, " \t\r\n")) {
			texts = append(texts, line)
		} else if len(texts) > 0 {
			texts[len(texts)-1] += "\n" + line
		}
	}
	if len(texts) == 0 {
		texts = []string{left}
	}
	var out []piece
	for i, name := range names {
		if i < len(texts) {
			out = append(out, piece{name, texts[i]})
		}
	}
	return out
}

// namesIssue says whether text names an issue, as `#<n>` or an `/issues/<n>` link
// (work_tickets.py `named_issues`).
func namesIssue(text string) bool { return issueHome.MatchString(text) }

// homelessWarning is deliver's warning for a partial report whose pieces left name no issue: its
// description still says `Fixes` (PullRequestBody), and the landing refuses it until each piece has
// its home (homeRule); "" where every piece names one or nothing is left (work_tickets.py
// `homeless_warning`).
func homelessWarning(report string) string {
	var names []string
	for _, p := range leftPieces(report) {
		if !namesIssue(p.text) {
			names = append(names, p.name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "warning: deliver: the landing refuses this partial delivery until each piece left has its home, as " + homeRule +
		"; these name no issue: " + strings.Join(names, "; ") + ". Deliver the piece yourself, or name its outside blocker under Not delivered for SE to file"
}

// Step asks the session one GitHub tool call through kern's relay, the tool's bare name and its
// input, and answers the tool's answer (kern's github component, its verb step).
type Step func(ctx context.Context, tool string, input map[string]any, note string) (any, error)

// stepFor is the GitHub step of the call deliver runs in, nil outside one. kern lets a command's
// process ask its core for names, hooks and commands, never a component's verb, and the github
// component's step is a verb, which only a component's request port reaches: a call routed to this
// process (scripts/go_door.py `route`) has none, so deliver without gh refuses before it pushes
// (deliveryDoor). A test sets it.
var stepFor = func(context.Context, string) Step { return nil }

// relayDoor writes the pull request through kern's relay: each call one GitHub step, the tool and
// input the session runs (work_tickets.py `RelayDoor`).
type relayDoor struct {
	root, owner, repo string
	step              Step
	out               *Feedback
}

// ask asks one step, announced first as work_tickets.py `RelayDoor.ask` announces it.
func (d *relayDoor) ask(ctx context.Context, tool string, input map[string]any) (any, error) {
	where := ""
	if n, ok := input["pullNumber"]; ok {
		where = fmt.Sprintf(" #%v", n)
	}
	d.out.Progress("GitHub step through kern's relay: " + tool + where + "; run it with the input kern's hook tells, or that `uv run --no-project python " +
		filepath.ToSlash(filepath.Join(SE(), "scripts", "se_relay.py")) + " next --root " + d.root + "` prints")
	asked := map[string]any{"owner": d.owner, "repo": d.repo}
	for k, v := range input {
		asked[k] = v
	}
	return d.step(ctx, tool, asked, "")
}

// openPull is the number of the open pull request from head into base, 0 for none.
func (d *relayDoor) openPull(ctx context.Context, head, base string) (int, error) {
	data, err := d.ask(ctx, "list_pull_requests", map[string]any{"state": "open", "head": d.owner + ":" + head, "base": base})
	if err != nil {
		return 0, err
	}
	found := toolItems(data, "pull_requests")
	if len(found) == 0 {
		return 0, nil
	}
	return pullNumber(found[0])
}

// createPull opens the pull request: its number.
func (d *relayDoor) createPull(ctx context.Context, head, base, title, body string) (int, error) {
	data, err := d.ask(ctx, "create_pull_request", map[string]any{"head": head, "base": base, "title": title, "body": body})
	if err != nil {
		return 0, err
	}
	answer, _ := data.(map[string]any)
	return pullNumber(answer)
}

// updatePull writes title and body to pull request number.
func (d *relayDoor) updatePull(ctx context.Context, number int, title, body string) error {
	_, err := d.ask(ctx, "update_pull_request", map[string]any{"pullNumber": number, "title": title, "body": body})
	return err
}

var pullLink = regexp.MustCompile(`/pulls?/(\d+)(?:$|[/#?])`)

// pullNumber is the number a pull request's answer names: its `number`, else the last segment of
// its `html_url` or `url` after /pull/ (work_tickets.py `tool_number`).
func pullNumber(answer map[string]any) (int, error) {
	if n, err := strconv.Atoi(text(answer["number"])); err == nil {
		return n, nil
	}
	for _, field := range []string{"html_url", "url"} {
		if m := pullLink.FindStringSubmatch(text(answer[field])); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n, nil
		}
	}
	shown := text(answer)
	if len(shown) > 200 {
		shown = shown[:200]
	}
	return 0, refuse("The GitHub tool's answer names no pull number: %s", shown)
}

// deliveryDoor is where deliver writes its pull request: nil through gh; where gh is not usable,
// kern's relay, where the call runs through it. Refused before anything is pushed where neither
// reaches GitHub (work_tickets.py `delivery_door`).
func deliveryDoor(ctx context.Context, out *Feedback, root, remote string) (*relayDoor, error) {
	if GhUsable(ctx, out) {
		return nil, nil
	}
	step := stepFor(ctx, root)
	if step == nil {
		return nil, refuse("deliver: gh is not usable and this call does not run through kern's GitHub relay, so it cannot open the pull request; nothing was pushed. Deliver by hand as the se checkout's %s says", WithoutGH)
	}
	owner, repo, _ := strings.Cut(slug(remote), "/")
	return &relayDoor{root: root, owner: owner, repo: repo, step: step, out: out}, nil
}

// deliveredPullRequest pushes branch (`work_tickets.py push`) and opens or updates its pull request
// with body: its number. Through gh's REST API, or through kern's relay door, the pull request then
// kept for the Stop hook as `stop-check --pull` keeps it (work_tickets.py `delivered_pull_request`).
func deliveredPullRequest(ctx context.Context, c *call, out *Feedback, root, remote, branch, body string, door *relayDoor) (int, error) {
	errs := &heldErrors{w: c.stderr, passing: true}
	pushed := runProgram(ctx, Program{Argv: script("work_tickets.py", "push", branch, "--worktree", root), Dir: root, Stdout: c.stdout, Stderr: errs})
	errs.flush()
	if pushed.Err != nil {
		return 0, refuse("deliver: work_tickets.py push did not start: %v", pushed.Err)
	}
	if pushed.Code != 0 {
		return 0, stopped(c, "push", pushed.Code, errs.said)
	}
	integration, err := IntegrationBranch(root)
	if err != nil {
		return 0, err
	}
	if door != nil {
		number, err := door.openPull(ctx, branch, integration)
		if err != nil {
			return 0, err
		}
		if number != 0 {
			err = door.updatePull(ctx, number, branch, body)
		} else {
			number, err = door.createPull(ctx, branch, integration, branch, body)
		}
		if err != nil {
			return 0, err
		}
		return number, keepDeliveredPull(ctx, root, number, body)
	}
	gh := GitHub{Root: root, Repo: remote}
	owner, _, _ := strings.Cut(slug(remote), "/")
	query := url.Values{"state": {"open"}, "base": {integration}, "head": {owner + ":" + branch}, "per_page": {"100"}}
	listed, err := gh.API(ctx, out, "GET", "pulls?"+query.Encode(), nil)
	if err != nil {
		return 0, err
	}
	if open := toolItems(listed, "pull_requests"); len(open) > 0 {
		number, err := pullNumber(open[0])
		if err != nil {
			return 0, err
		}
		_, err = gh.API(ctx, out, "PATCH", fmt.Sprintf("pulls/%d", number), map[string]any{"title": branch, "body": body})
		return number, err
	}
	created, err := gh.API(ctx, out, "POST", "pulls", map[string]any{"title": branch, "head": branch, "base": integration, "body": body})
	if err != nil {
		return 0, err
	}
	answer, _ := created.(map[string]any)
	number, err := pullNumber(answer)
	if err != nil {
		return 0, refuse("Pull request creation did not return a pull request URL")
	}
	return number, nil
}

// DeliveredPullRecord is the Stop hook's answer file without gh in the checkout's ticket folder: the
// pull request of the branch and its description (work_tickets.py DELIVERED_PULL).
const DeliveredPullRecord = "pull-request.json"

// keepDeliveredPull keeps pull request number of the current branch with its description body, the
// Stop hook's answer file without gh, and the delivered tip its Branch tip names
// (work_tickets.py `keep_delivered_pull`).
func keepDeliveredPull(ctx context.Context, root string, number int, body string) error {
	work := filepath.Join(root, ".se", "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}
	branch := currentBranch(ctx, root)
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(struct {
		Number int    `json:"number"`
		Branch string `json:"branch"`
		Body   string `json:"body"`
	}{number, branch, body}); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(work, DeliveredPullRecord), b.Bytes(), 0o644); err != nil {
		return err
	}
	tip := template.BranchTip(body)
	if tip == "" {
		tip = branchTip(ctx, root)
	}
	if tip == "" {
		return nil
	}
	_, err := RecordDelivered(work, branch, tip)
	return err
}
