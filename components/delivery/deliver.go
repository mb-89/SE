// se:template se/go-package 1.0.0

package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"kern/v4/git"
	kernhost "kern/v4/host"
	"kern/v4/mcp"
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
	if err := landingsSE(ctx, c.stderr, root, "deliver"); err != nil {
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

// deliver merges current main, refuses at once where the merged tree has no passing suite verdict
// (it never runs the suite), checks the field report against it, runs the public check where it
// misses, pushes, and opens or updates the pull request whose description carries the report:
// its number. No issue is filed; without an issue snapshot the report must declare an authorized
// fix (work_tickets.py `deliver`).
func deliver(ctx context.Context, c *call, root string) (int, error) {
	out := NewFeedback(c.stderr)
	// A HEAD without a passing suite verdict gains none by merging main: refuse before any read.
	out.Phase("the suite's verdict on HEAD")
	if err := requireSuite(ctx, root); err != nil {
		return 0, err
	}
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
	out.Phase("the suite's verdict on the merged tree")
	if err := requireSuite(ctx, root); err != nil {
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
	out.Phase("the major-guide gate on the merged tree")
	if err := majorGuideGate(ctx, root, template.StatedReleaseKind(report)); err != nil {
		return 0, err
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
	description, err := PullRequestBody(issue, report)
	if err != nil {
		return 0, err
	}
	door, err := deliveryDoor(ctx, root)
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

// majorGuideGate refuses the merged tree at root where its upgrade guide holds a section heading
// twice, or where kind, the report's release kind, is major and the guide holds no section for the
// next release, as the landing refuses it: the gate is work_tickets.py `major_guide_gate`, which
// integrate runs too, asked as a process (`major-guide-gate`), so the rule has one owner.
func majorGuideGate(ctx context.Context, root, kind string) error {
	ran := runProgram(ctx, Program{Argv: script("work_tickets.py", "major-guide-gate", "--worktree", root,
		"--release-kind", kind, "--step", "deliver", "--then", "deliver again", "--left", "nothing was pushed"), Dir: root})
	if ran.Err == nil && ran.Code == 0 {
		return nil
	}
	if said := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ran.Stderr), "error: ")); said != "" && ran.Err == nil {
		return refuse("%s", said)
	}
	return refuse("the major-guide gate: %s; nothing was pushed", ran.detail())
}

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

// Core is the core that serves a checkout, as deliver calls its commands over kern's bus (kern's
// mcp.Core): the one way deliver writes its pull request, through kern's GitHub component.
type Core interface {
	Call(ctx context.Context, command string, args []string) (kernhost.CallAnswer, error)
}

// coreFor is the core that serves root's checkout (kernRoot), started where none runs, as `se
// start` starts it, with the binary deliver runs in: nil where the checkout has none to serve or
// the core does not come up; a test sets it.
var coreFor = func(_ context.Context, root string) Core {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil
	}
	served := kernRoot(abs)
	if served == "" {
		return nil
	}
	if !coreRuns(served) {
		if err := startCore(served); err != nil {
			return nil
		}
		if status, err := kernhost.WaitRunning(kernhost.Wall{}, served, coreStartWait); err != nil || status.State != kernhost.StateRunning {
			return nil
		}
	}
	return mcp.Host{Root: served}
}

// coreRuns says whether a core answers in the checkout at root.
func coreRuns(root string) bool {
	status, err := kernhost.AskStatus(kernhost.Wall{}, root)
	return err == nil && status.State == kernhost.StateRunning
}

// coreStartWait bounds the wait for a core deliver started: its start places SE's components.
const coreStartWait = 60 * time.Second

// startCore starts the core in the checkout at root, detached, as `se start` does: this binary's
// `serve`, the core's own spans, served from SE's folder as its home, so a project that keeps no
// wiring of its own is served SE's; a test sets it.
var startCore = func(root string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	_, err = kernhost.Start(kernhost.Wall{}, root, bin, "--home", SE())
	return err
}

// Leaser is a core that also takes and returns a session's lease (kern's mcp.Core): deliver holds
// one while it writes, so a core no session leases, one it started among them, runs on until the
// write is done.
type Leaser interface {
	Lease(session string, end bool) error
}

// pullWait bounds the call that writes the pull request: beyond the GitHub component's own wait
// for the session's step on the relay (its step-wait, 60 minutes), so the component's refusal
// arrives first.
const pullWait = 65 * time.Minute

// fillCommand is the core's command that writes the pull request's description: the templates
// component's fill (components/template), which fills the field report, asks the template
// component's accept through the GitHub component's pull verbs and writes what it answers.
const fillCommand = "templates fill"

// pullTemplate is the template a delivered pull request's description fills.
const pullTemplate = "field-report"

// pullDoor writes deliver's pull request through the core that serves the checkout: the field
// report as the filled template of pullTemplate, never a title or a body of deliver's own.
type pullDoor struct {
	core Core
	root string
}

// deliveryDoor is where deliver writes its pull request: the core that serves the checkout, started
// where none runs, refused before anything is pushed where none comes up. The core's fill refuses a description the
// field-report template refuses; deliver's own check of the report refuses each such one first.
func deliveryDoor(ctx context.Context, root string) (*pullDoor, error) {
	core := coreFor(ctx, root)
	if core == nil {
		return nil, refuse("deliver: no kern core serves %s and none started there (its log: %s), and deliver opens its pull request only through kern's GitHub component, on every backend; nothing was pushed. Start it (`se start --root %s`) and deliver again", root, kernhost.LogPath(kernRoot(absolute(root))), kernRoot(absolute(root)))
	}
	return &pullDoor{core: core, root: root}, nil
}

var pullWritten = regexp.MustCompile(`(?m)^(?:opened|updated) \S+#(\d+): `)

// write opens the pull request from branch into base with body under the title branch, or updates
// the one open from branch, else pull request number where it is above 0: its number. The core's
// fill lists the open pull requests to find it; number is the one deliver last wrote, which a list
// read before it was opened may lack (on the relay, a list younger than kern's refresh).
func (d *pullDoor) write(ctx context.Context, out *Feedback, remote, branch, base, body string, number int) (int, error) {
	file := filepath.Join(work(d.root), "pull-request-description.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		return 0, err
	}
	args := []string{"--filing", pullTemplate, "--body-file", file, "--title", branch, "--input-text", "", "--worktree", d.root,
		"--repo", slug(remote), "--head", branch, "--base", base}
	if number > 0 {
		args = append(args, "--pull", strconv.Itoa(number))
	}
	out.Progress("the pull request through kern's GitHub component: " + fillCommand + " " + strings.Join(args, " ") +
		"; on the relay backend it waits for the GitHub tool call kern's hook tells")
	if leaser, ok := d.core.(Leaser); ok {
		session := fmt.Sprintf("se-delivery-deliver-%d", os.Getpid())
		if err := leaser.Lease(session, false); err != nil {
			return 0, refuse("deliver: the kern core serving %s took no lease for the write: %v", d.root, err)
		}
		defer func() { _ = leaser.Lease(session, true) }()
	}
	asked, cancel := context.WithTimeout(ctx, pullWait)
	defer cancel()
	answer, err := d.core.Call(asked, fillCommand, args)
	if err == nil && answer.Error != "" {
		err = errors.New(answer.Error)
	}
	if err != nil {
		return 0, refuse("deliver: kern's GitHub component did not write the pull request: %v", err)
	}
	said := strings.Join(append(append([]string{}, answer.Lines...), answer.Text), "\n")
	m := pullWritten.FindStringSubmatch(said)
	if m == nil {
		return 0, refuse("deliver: kern's GitHub component wrote no pull request: %s", strings.TrimSpace(said))
	}
	n, _ := strconv.Atoi(m[1])
	return n, nil
}

// recordedPull is the number of the pull request deliver last wrote for branch (keepDeliveredPull)
// where its description is for the same work issue as body's, 0 otherwise: a branch that goes on to
// its box's next work issue opens another pull request, as a landing squashes the tip it delivered.
func recordedPull(root, branch, body string) int {
	var recorded map[string]any
	data, err := os.ReadFile(filepath.Join(work(root), DeliveredPullRecord))
	if err != nil || json.Unmarshal(data, &recorded) != nil || recorded["branch"] != branch {
		return 0
	}
	if reportIssue(text(recorded["body"])) != reportIssue(body) {
		return 0
	}
	n, _ := recorded["number"].(float64)
	return int(n)
}

// reportIssue is the work issue the field report in a pull request's description names, 0 for none.
func reportIssue(description string) int {
	report, err := template.ReportIn(description, "the pull request description")
	if err != nil {
		return 0
	}
	return template.ReportIssueNumber(report)
}

// deliveredPullRequest pushes branch (`work_tickets.py push`) and opens or updates its pull request
// with body through door: its number, then kept for the Stop hook as `stop-check --pull` keeps it
// (work_tickets.py `delivered_pull_request`).
func deliveredPullRequest(ctx context.Context, c *call, out *Feedback, root, remote, branch, body string, door *pullDoor) (int, error) {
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
	number, err := door.write(ctx, out, remote, branch, integration, body, recordedPull(root, branch, body))
	if err != nil {
		return 0, err
	}
	return number, keepDeliveredPull(ctx, root, number, body)
}

// absolute is path made absolute, path itself where it cannot be.
func absolute(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}
