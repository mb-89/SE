// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"kern/v4/git"
	"se/components/delegation"
	"se/components/hosts"
	"se/components/start"
	"se/components/template"
)

// stop-check: the Stop and SubagentStop hook (docs/fleet.md "Stop hook"). A worker's turn ends only
// with its work issue delivered: in a checkout whose ticket queue is for a work issue, the hook
// refuses the turn's end while the branch has no open pull request whose description carries a
// field report that passes field-report --check at the branch tip (fieldReportProblems, the
// landing's guard), and in any checkout while a changed file a template claims breaks it
// (template.ChangedFiles); at most se.toml `[stop] refusals` times in a row; under Copilot it only
// advises, unless `[copilot] refuse_stop` is true. Everywhere else, for a sub-agent that is no
// worker, and where it cannot judge, it lets the turn end: advice fails open. The Go session hook
// (components/hook) runs it in its own process (StopCheck); `work_tickets.py stop-check` routes to
// `se delivery stop-check`, which kern's delivery component and scripts/se_hook.sh's fallback run.

const (
	// stopRefusalsBuiltIn is `[stop] refusals` where se.toml sets none.
	stopRefusalsBuiltIn = 5
	// stopCountRecord counts the hook's refusals in a row, in the checkout's ticket folder.
	stopCountRecord = "stop-refusals.json"
	// DeliveredPullRecord is the pull request `stop-check --pull` recorded, the hook's answer file
	// without gh (work_tickets.py DELIVERED_PULL, which deliver writes too).
	DeliveredPullRecord = "pull-request.json"
	// workerAgent is the sub-agent whose stop the hook judges.
	workerAgent = "worker"
	// stopGhUnusableFor is how long a stop-check trusts a gh it found unusable, in a process that
	// judges many stops (a pass holds for the process): `gh auth status` costs 0.25 s of each.
	stopGhUnusableFor = 60 * time.Second
	// fieldReportIn is the marker a landing pull request's description names its work pull request
	// by (work_tickets.py FIELD_REPORT_IN).
	fieldReportIn = "<!-- se:field-report-in %d -->"
	stopName      = "stop-check"
)

func init() {
	add("stop-check", command{
		usage: "[--worktree WORKTREE] [--pull NUMBER] [--pr-description FILE] [--hook JSON]",
		doc: "the plugin's Stop and SubagentStop hook: in a checkout whose ticket queue is for a work issue, refuse the turn's end " +
			"while its branch has no open pull request whose description carries a field report that passes field-report --check " +
			"at the branch tip, naming what is missing and the commands; at most [stop] refusals times in a row (se.toml, built in 5); " +
			"under Copilot it only says what is undelivered unless [copilot] refuse_stop is true. It also refuses, in any checkout, " +
			"while a changed file a template claims breaks it (se templates check-files). Anywhere else, for a sub-agent that is no " +
			"worker, and where it cannot judge (no gh and no recorded pull request) it lets the turn end. It reads the hook's JSON on " +
			"stdin and answers the hook's JSON on stdout",
		flags: func(fs *flag.FlagSet) {
			fs.String("worktree", "", "the checkout to judge; default: for a worker sub-agent the checkout its prompt names, else the one whose ticket queue its transcript last touched; else the hook's cwd, else the current directory")
			fs.Int("pull", 0, "without gh: record the pull request your GitHub tools opened, the hook's answer file, then say whether the hook passes; exit code 1 where it would refuse")
			fs.String("pr-description", "", "with --pull: its description as your GitHub tools read it")
			fs.String("hook", "", "the hook's JSON, as kern's core hands it to the command its wiring binds to the event; default: stdin")
		},
		run: runStopCheck,
	})
}

// StopCheck answers one Stop or SubagentStop payload as `se delivery stop-check --hook <payload>`
// does, in this process: what it prints (the hook's JSON and a newline, or nothing) and its exit
// code, its progress and refusals on stderr. The Go session hook calls it where kern answers no
// stop.
func StopCheck(payload []byte, stderr io.Writer) (string, int) {
	var out strings.Builder
	code := Run(stopName, []string{"--hook", string(payload)}, strings.NewReader(""), &out, stderr)
	return out.String(), code
}

func runStopCheck(ctx context.Context, c *call) error {
	root := ""
	if c.set("worktree") {
		r, err := worktree(c.str("worktree"))
		if err != nil {
			return err
		}
		root = r
	}
	out := NewFeedback(c.stderr)
	if c.set("pull") {
		return recordPull(ctx, c, out, root)
	}
	var event *delegation.Obj
	if c.set("hook") {
		event = hookEventOf(c.str("hook"))
	} else {
		event = hookEvent(c.stdin)
	}
	path := root
	if path == "" && eventName(event) == "SubagentStop" && isWorkerAgent(event) {
		path = subagentCheckout(ctx, event)
	}
	if path == "" {
		if cwd, ok := event.Get("cwd").(string); ok && cwd != "" {
			path = cwd
		} else {
			path, _ = os.Getwd()
		}
	}
	verdict, err := stopVerdict(ctx, out, path, event, true)
	if err != nil {
		return err
	}
	if said := verdict.hookOutput(); said != "" {
		fmt.Fprintln(c.stdout, said)
	}
	return nil
}

// recordPull is `stop-check --pull N --pr-description FILE`: it keeps the pull request the
// session's GitHub tools opened and says whether the hook passes, exit code 1 where it would refuse.
func recordPull(ctx context.Context, c *call, out *Feedback, root string) error {
	if !c.set("pr-description") {
		return refuse("stop-check --pull needs --pr-description <file>")
	}
	path := root
	if path == "" {
		path, _ = os.Getwd()
	}
	top := checkoutTop(ctx, path)
	if top == "" {
		return refuse("stop-check --pull: %s is not in a git checkout", path)
	}
	body, err := readFile(c.str("pr-description"), "pull request description")
	if err != nil {
		return err
	}
	number, _ := strconv.Atoi(c.str("pull"))
	if err := keepDeliveredPull(ctx, top, number, body); err != nil {
		return err
	}
	verdict, err := stopVerdict(ctx, out, top, delegation.O(), false)
	if err != nil {
		return err
	}
	if verdict.block != "" {
		fmt.Fprintf(c.stderr, "Recorded pull request #%d; the Stop hook would refuse:\n%s\n", number, verdict.block)
		return errExit(1)
	}
	said := ""
	if verdict.note != "" {
		said = " (" + verdict.note + ")"
	}
	fmt.Fprintf(c.stdout, "Recorded pull request #%d; the Stop hook passes%s\n", number, said)
	return nil
}

// keepDeliveredPull keeps pull request number of the current branch with its description body,
// the hook's answer file without gh, and the delivered tip its Branch tip names, else the branch's
// (work_tickets.py `keep_delivered_pull`).
func keepDeliveredPull(ctx context.Context, root string, number int, body string) error {
	folder := work(root)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	branch := currentBranch(ctx, root)
	record := pyDumps(delegation.O("number", number, "branch", branch, "body", body), true) + "\n"
	if err := os.WriteFile(filepath.Join(folder, DeliveredPullRecord), []byte(record), 0o644); err != nil {
		return err
	}
	tip := template.BranchTip(body)
	if tip == "" {
		tip = branchTip(ctx, root)
	}
	if tip == "" {
		return nil
	}
	_, err := RecordDelivered(folder, branch, tip)
	return err
}

// stopAnswer is what the hook answers: block, the reason the agent reads, or a pass; note says why
// a pass let the turn end where that needs saying.
type stopAnswer struct {
	block, note string
}

// hookOutput is the hook's JSON on stdout: a block with its reason, a pass with its note, or
// nothing, as json.dumps wrote it.
func (a stopAnswer) hookOutput() string {
	if a.block != "" {
		return pyDumps(delegation.O("decision", "block", "reason", a.block), false)
	}
	if a.note != "" {
		return pyDumps(delegation.O("systemMessage", a.note), false)
	}
	return ""
}

// pyDumps is v as Python's json.dumps writes it by default, ensure_ascii included: every character
// beyond ASCII as its \uXXXX escape (a pair of them beyond the BMP), so the session hook's reading
// of a systemMessage (hook.Advice) reads what it read of the Python original.
func pyDumps(v any, indent bool) string {
	text := delegation.Dumps(v, indent)
	var b strings.Builder
	for _, r := range text {
		switch {
		case r < 0x80:
			b.WriteRune(r)
		case r > 0xffff:
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(&b, `\u%04x\u%04x`, high, low)
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
	}
	return b.String()
}

// hookEvent is the hook's JSON on stdin; empty where there is none, stdin a terminal among it.
func hookEvent(in io.Reader) *delegation.Obj {
	if in == nil {
		return delegation.O()
	}
	if f, ok := in.(*os.File); ok {
		if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
			return delegation.O()
		}
	}
	data, err := io.ReadAll(in)
	if err != nil {
		return delegation.O()
	}
	return hookEventOf(string(data))
}

// hookEventOf is the hook's JSON from its text; empty where it is no object.
func hookEventOf(text string) *delegation.Obj {
	if text == "" {
		text = "{}"
	}
	v, err := delegation.Loads(text)
	if o, ok := v.(*delegation.Obj); ok && err == nil {
		return o
	}
	return delegation.O()
}

func eventName(event *delegation.Obj) string {
	name, _ := event.Get("hook_event_name").(string)
	return name
}

// fields are an event's fields by name, as package hosts reads a payload.
func fields(event *delegation.Obj) map[string]any {
	m := map[string]any{}
	for _, k := range event.Keys() {
		m[k] = event.Get(k)
	}
	return m
}

// isWorkerAgent says whether a SubagentStop's sub-agent is a worker (`worker`, `se:worker`); a
// sub-agent the event does not name is not judged.
func isWorkerAgent(event *delegation.Obj) bool {
	agent, ok := event.Get("agent_type").(string)
	if !ok {
		return false
	}
	return agent[strings.LastIndex(agent, ":")+1:] == workerAgent
}

// checkoutTop is the top of the git checkout holding path; "" outside one.
func checkoutTop(ctx context.Context, path string) string {
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return ""
	}
	out, err := git.Run(ctx, path, "rev-parse", "--show-toplevel")
	top := strings.TrimSpace(out)
	if err != nil || top == "" {
		return ""
	}
	return filepath.Clean(filepath.FromSlash(top))
}

// hasWorkIssue says whether the checkout's ticket queue is for a work issue: intake's snapshot,
// or what the worker recorded as read of it without gh (delegation.WorkRecords).
func hasWorkIssue(root string) bool {
	for _, name := range delegation.WorkRecords {
		if isFile(filepath.Join(work(root), name)) {
			return true
		}
	}
	return false
}

// pyNotSpace is the characters Python's `\s` does not match in a character class, beside the ones
// the class names: `\s` there is Unicode's whitespace.
const pyNotSpace = `\s\x0b\x1c-\x1f\x{85}\p{Z}`

// promptPath is a path a worker sub-agent's prompt names (work_tickets.py PROMPT_PATH).
var (
	promptPath    = regexp.MustCompile(`(?:[A-Za-z]:)?[\\/][^` + pyNotSpace + `"'` + "`" + `<>|*?()\[\]{},;]+`)
	worktreeTouch = regexp.MustCompile(`^--worktree[= ]+["']?((?:[A-Za-z]:)?[\\/][^` + pyNotSpace + `"'` + "`" + `<>|*?]+)`)
)

// queueTouches are the checkouts a text touches the ticket queue of, in order, as work_tickets.py
// QUEUE_TOUCH's findall finds them: a path into `<checkout>/.se/work` (no word character, `.` or
// `-` after `work`), or `--worktree <path>`, each the first that matches at its position.
func queueTouches(text string) []string {
	if !strings.Contains(text, ".se") && !strings.Contains(text, "--worktree") {
		return nil
	}
	var found []string
	for i := 0; i < len(text); {
		if group, end, ok := queuePath(text, i); ok {
			found = append(found, group)
			i = max(end, i+1)
			continue
		}
		if strings.HasPrefix(text[i:], "--worktree") {
			if m := worktreeTouch.FindStringSubmatchIndex(text[i:]); m != nil {
				found = append(found, text[i+m[2]:i+m[3]])
				i += max(m[1], 1)
				continue
			}
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
	}
	return found
}

// queuePath is QUEUE_TOUCH's first alternative at byte i: `((?:[A-Za-z]:)?[\\/][^\s"'`<>|*?]*?)`
// then `[\\/]\.se[\\/]work(?![\w.-])`, its group and the end of the match.
func queuePath(text string, i int) (string, int, bool) {
	sep := func(k int) bool { return k < len(text) && (text[k] == '/' || text[k] == '\\') }
	letter := func(k int) bool {
		return k < len(text) && (text[k] >= 'A' && text[k] <= 'Z' || text[k] >= 'a' && text[k] <= 'z')
	}
	for _, drive := range []bool{true, false} {
		p := i
		if drive {
			if !letter(p) || p+1 >= len(text) || text[p+1] != ':' {
				continue
			}
			p += 2
		}
		if !sep(p) {
			continue
		}
		for k := p + 1; ; {
			if sep(k) && strings.HasPrefix(text[k+1:], ".se") && sep(k+4) && strings.HasPrefix(text[k+5:], "work") {
				next, _ := utf8.DecodeRuneInString(text[k+9:])
				if k+9 == len(text) || !(isPyWord(next) || next == '.' || next == '-') {
					return text[i:k], k + 9, true
				}
			}
			if k >= len(text) {
				break
			}
			r, size := utf8.DecodeRuneInString(text[k:])
			if isPySpace(r) || strings.ContainsRune("\"'`<>|*?", r) {
				break
			}
			k += size
		}
	}
	return "", 0, false
}

// transcriptEntries are the entries of a Claude Code transcript (JSON lines); none where it cannot
// be read.
func transcriptEntries(path any) []*delegation.Obj {
	name, ok := path.(string)
	if !ok || name == "" {
		return nil
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	var entries []*delegation.Obj
	for _, line := range pySplitLines(strings.ToValidUTF8(string(data), "�")) {
		if v, err := delegation.Loads(line); err == nil {
			if entry, ok := v.(*delegation.Obj); ok {
				entries = append(entries, entry)
			}
		}
	}
	return entries
}

// textsOf is every string in a JSON value, in order.
func textsOf(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case *delegation.Obj:
		var out []string
		for _, k := range x.Keys() {
			out = append(out, textsOf(x.Get(k))...)
		}
		return out
	case []any:
		var out []string
		for _, item := range x {
			out = append(out, textsOf(item)...)
		}
		return out
	}
	return nil
}

// workCheckout is the checkout holding candidate where its ticket queue is for a work issue.
func workCheckout(ctx context.Context, candidate string) string {
	path := strings.TrimRight(candidate, ".:")
	if path == "" || !filepath.IsAbs(path) {
		return ""
	}
	if top := checkoutTop(ctx, path); top != "" && hasWorkIssue(top) {
		return top
	}
	return ""
}

// subagentCheckout is the checkout a worker sub-agent works in, from the sub-agent itself: a
// checkout its prompt (its transcript's first user entry) names, else the one whose ticket queue
// its transcript last touched; "" where neither names a checkout whose queue is for a work issue.
func subagentCheckout(ctx context.Context, event *delegation.Obj) string {
	entries := transcriptEntries(event.Get("agent_transcript_path"))
	for _, entry := range entries {
		if entry.Get("type") != "user" {
			continue
		}
		for _, text := range textsOf(entry.Get("message")) {
			for _, candidate := range promptPath.FindAllString(text, -1) {
				if found := workCheckout(ctx, candidate); found != "" {
					return found
				}
			}
		}
		break
	}
	for i := len(entries) - 1; i >= 0; i-- {
		texts := textsOf(entries[i].Get("message"))
		for j := len(texts) - 1; j >= 0; j-- {
			touches := queueTouches(texts[j])
			for k := len(touches) - 1; k >= 0; k-- {
				if found := workCheckout(ctx, touches[k]); found != "" {
					return found
				}
			}
		}
	}
	return ""
}

var (
	stopGhMu         sync.Mutex
	stopGhUnusableAt time.Time
	stopClock        = time.Now
)

// stopGhUsable is GhUsable, a refusal held stopGhUnusableFor (a pass holds for the process).
func stopGhUsable(ctx context.Context, out *Feedback) bool {
	stopGhMu.Lock()
	defer stopGhMu.Unlock()
	now := stopClock()
	if !stopGhUnusableAt.IsZero() && now.Sub(stopGhUnusableAt) < stopGhUnusableFor {
		return false
	}
	stopGhUnusableAt = time.Time{}
	forgetGhRefusals()
	if GhUsable(ctx, out) {
		return true
	}
	stopGhUnusableAt = now
	return false
}

// pull is a pull request as the hook reads it: its number, its description, its state (OPEN,
// CLOSED, MERGED) and its head commit.
type pull struct {
	number      int
	body, state string
	head        string
}

// pulls are the pull requests of head to the integration branch in state (open, all), as
// `gh pr list --head <head> --base <branch> --state <state>` lists them, over REST.
func pulls(ctx context.Context, out *Feedback, root, repo, head, state string) ([]pull, error) {
	base, err := IntegrationBranch(root)
	if err != nil {
		return nil, err
	}
	owner, _, _ := strings.Cut(slug(repo), "/")
	query := url.Values{"state": {state}, "base": {base}, "head": {owner + ":" + head}, "per_page": {"100"}}
	v, err := GitHub{Root: root, Repo: repo}.API(ctx, out, "GET", "pulls?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	list, ok := v.([]any)
	if !ok {
		return nil, refuse("GitHub answered no list for pulls of %s", head)
	}
	var found []pull
	for _, item := range list {
		m, _ := item.(map[string]any)
		if m == nil {
			continue
		}
		p := pull{number: int(number(m["number"])), body: text(m["body"]), state: strings.ToUpper(text(m["state"]))}
		if merged := m["merged_at"]; merged != nil && merged != "" {
			p.state = "MERGED"
		}
		if headRef, _ := m["head"].(map[string]any); headRef != nil {
			p.head = text(headRef["sha"])
		}
		found = append(found, p)
	}
	return found, nil
}

// deliveredPull is the branch's open pull request to the integration branch and its description:
// read with gh, or without gh from the answer file `stop-check --pull` keeps; nil where there is
// none. Refused as unjudgeable without gh and without an answer file for the branch.
func deliveredPull(ctx context.Context, out *Feedback, root, branch string) (*pull, error) {
	if stopGhUsable(ctx, out) {
		repo := RemoteRepo(ctx, root, "origin")
		if repo == "" {
			return nil, refuse("%s has no origin remote to look for the pull request on", root)
		}
		open, err := pulls(ctx, out, root, repo, branch, "open")
		if err != nil || len(open) == 0 {
			return nil, err
		}
		return &open[0], nil
	}
	var recorded map[string]any
	if data, err := os.ReadFile(filepath.Join(work(root), DeliveredPullRecord)); err == nil {
		_ = json.Unmarshal(data, &recorded)
	}
	if recorded == nil || recorded["branch"] != branch {
		return nil, refuse("gh is not usable and no pull request is recorded for this branch (stop-check --pull <number> --pr-description <file> records the one your GitHub tools opened)")
	}
	n, ok := recorded["number"].(float64)
	if !ok {
		return nil, refuse("the pull request recorded in %s names no number", filepath.Join(work(root), DeliveredPullRecord))
	}
	return &pull{number: int(n), body: text(recorded["body"])}, nil
}

// landedPull is the branch's pull request to the integration branch that landed, with its head:
// merged itself, or closed by the merged landing pull request of `land/<branch>` whose description
// names it (fieldReportIn); the newest such, nil where none landed or gh is not usable (without gh
// the answer file stays the judge, deliveredPull).
func landedPull(ctx context.Context, out *Feedback, root, branch string) (*pull, error) {
	if !stopGhUsable(ctx, out) {
		return nil, nil
	}
	repo := RemoteRepo(ctx, root, "origin")
	if repo == "" {
		return nil, nil
	}
	all, err := pulls(ctx, out, root, repo, branch, "all")
	if err != nil {
		return nil, err
	}
	var closed []pull
	merged := true
	for _, p := range all {
		if p.state == "MERGED" || p.state == "CLOSED" {
			closed = append(closed, p)
			merged = merged && p.state == "MERGED"
		}
	}
	var landings []string
	if !merged {
		lands, err := pulls(ctx, out, root, repo, delegation.LandingPrefix+branch, "all")
		if err != nil {
			return nil, err
		}
		for _, p := range lands {
			if p.state == "MERGED" {
				landings = append(landings, p.body)
			}
		}
	}
	sort.SliceStable(closed, func(i, j int) bool { return closed[i].number > closed[j].number })
	for _, p := range closed {
		if p.state == "MERGED" {
			return &p, nil
		}
		for _, body := range landings {
			if strings.Contains(body, fmt.Sprintf(fieldReportIn, p.number)) {
				return &p, nil
			}
		}
	}
	return nil, nil
}

// scriptCommand is words as the command line that runs work_tickets.py on the checkout root.
func scriptCommand(root, words string) string {
	script := filepath.Join(SE(), "scripts", "work_tickets.py")
	if abs, err := filepath.Abs(script); err == nil {
		script = abs
	}
	if resolved, err := filepath.EvalSymlinks(script); err == nil {
		script = resolved
	}
	return strings.Join([]string{start.ScriptRun, script, words, "--worktree", root}, " ")
}

// deliveryProblem is what keeps the branch from being delivered, with the commands that deliver
// it; "" where an open pull request carries a field report that passes field-report --check at the
// branch tip, or where none is open and one landed at the branch tip (landedPull): a landed box is
// done.
func deliveryProblem(ctx context.Context, out *Feedback, root, branch string) (string, error) {
	reportFile := filepath.Join(work(root), "field-report.md")
	check := scriptCommand(root, "field-report --check "+reportFile)
	deliverLine := fmt.Sprintf("check it with `%s` and deliver with `%s`; without gh, open or update the pull request with your GitHub tools as %s says and record it with `%s`. A worker that cannot finish delivers what it has, naming the rest under Not delivered",
		check, scriptCommand(root, "deliver"), WithoutGH, scriptCommand(root, "stop-check --pull <number> --pr-description <file>"))
	found, err := deliveredPull(ctx, out, root, branch)
	if err != nil {
		return "", err
	}
	if found == nil {
		landed, err := landedPull(ctx, out, root, branch)
		if err != nil {
			return "", err
		}
		if landed != nil {
			tip := branchTip(ctx, root)
			if tip != "" && sameCommit(landed.head, tip) {
				return "", nil
			}
			return fmt.Sprintf("Pull request #%d of branch %s landed at %s; the branch is at %s, and its commits after it are not delivered. Complete %s, %s.",
				landed.number, branch, short(landed.head), short(tip), reportFile, deliverLine), nil
		}
		base, err := IntegrationBranch(root)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Branch %s has no open pull request to %s: the work issue is not delivered. Complete %s, %s.",
			branch, base, reportFile, deliverLine), nil
	}
	report, err := template.ReportIn(found.body, fmt.Sprintf("Pull request #%d's description", found.number))
	if err != nil {
		return fmt.Sprintf("%s. Complete %s, %s.", err.Error(), reportFile, deliverLine), nil
	}
	snapshot, err := delegation.LoadSnapshot(root)
	if err != nil {
		return "", err
	}
	var issueBody *string
	if snapshot != nil {
		body := delegation.Str(snapshot.Get("body"))
		issueBody = &body
	}
	version, err := projectVersion(root)
	if err != nil {
		return "", err
	}
	problems, err := fieldReportProblems(report, issueBody, version)
	if err != nil {
		return "", err
	}
	tip := branchTip(ctx, root)
	if named := template.BranchTip(report); named == "" || tip == "" || !sameCommit(named, tip) {
		problems = append(problems, fmt.Sprintf("its Branch tip is not the branch's commit %s: a commit after delivery needs the check and the delivery again", short(tip)))
	}
	if len(problems) == 0 {
		if _, err := guard(ctx, root, branch, report); err != nil {
			var r *Refusal
			if !errors.As(err, &r) {
				return "", err
			}
			problems = append(problems, r.Reason)
		}
	}
	if len(problems) == 0 {
		return "", nil
	}
	lines := make([]string, len(problems))
	for i, p := range problems {
		lines[i] = "- " + p
	}
	return fmt.Sprintf("Pull request #%d's field report does not pass field-report --check:\n%s\nFix %s, %s.",
		found.number, strings.Join(lines, "\n"), reportFile, deliverLine), nil
}

// stopRefusals is se.toml `[stop] refusals`: how often in a row the hook refuses; built in 5.
func stopRefusals(root string) (int, error) {
	table, err := seTable(root, "stop")
	if err != nil {
		return 0, err
	}
	value, has := table["refusals"]
	if !has {
		return stopRefusalsBuiltIn, nil
	}
	if n, ok := value.(int64); ok && n > 0 {
		return int(n), nil
	}
	return 0, refuse("stop.refusals in %s must be a positive whole number; fix it or remove it for the built-in %d",
		filepath.Join(root, "se.toml"), stopRefusalsBuiltIn)
}

func stopCountPath(root string) string { return filepath.Join(work(root), stopCountRecord) }

// stopCount is the refusals in a row the checkout's record counts; 0 without a readable one.
func stopCount(root string) int {
	data, err := os.ReadFile(stopCountPath(root))
	if err != nil {
		return 0
	}
	var record map[string]json.RawMessage
	if json.Unmarshal(data, &record) != nil {
		return 0
	}
	n, err := strconv.Atoi(string(record["refused"]))
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// setStopCount records count refusals in a row; 0 removes the record.
func setStopCount(root string, count int) error {
	path := stopCountPath(root)
	if count <= 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(fmt.Sprintf("{\"refused\": %d}\n", count)), 0o644)
}

// copilotAdvises says whether the hook advises rather than refuses: the event is Copilot's
// (hosts.Table.Host) and se.toml `[copilot] refuse_stop` is not true, so no refusal costs the
// person a model turn (start.CopilotGuarded).
func copilotAdvises(root string, event *delegation.Obj) (bool, error) {
	table, err := hosts.Read(filepath.Join(SE(), "scripts", "hosts.sh"))
	if err != nil {
		return false, err
	}
	return table.Host(fields(event)) == "copilot" && start.CopilotGuarded(root, "refuse_stop"), nil
}

// claimedFilesProblem is what the claimed files refuse in the checkout root, as the template engine
// checks the files changed since origin's integration branch (template.ChangedFiles, the lines of
// `se templates check-files --changed origin/<integration branch>`); "" where no template claims a
// path outside .se/, where that ref shares no merge base with HEAD (no such ref yet: a checkout
// with nothing published to compare with, whose pull request CI's check job checks against its
// base), or where every changed claimed file passes.
func claimedFilesProblem(ctx context.Context, root string) (string, error) {
	base, err := IntegrationBranch(root)
	if err != nil {
		return "", err
	}
	answer, err := template.ChangedFiles(ctx, root, "origin/"+base, SE())
	if err != nil {
		return "", err
	}
	if !answer.Carried || answer.Unbased != "" || answer.Code == 0 {
		return "", nil
	}
	return "A changed file a template claims breaks its template; fix every finding:\n" + strings.Join(answer.Lines, "\n"), nil
}

// claimedFiles is the check of the claimed files the hook runs; a test sets it.
var claimedFiles = claimedFilesProblem

// failOpen runs judge, a panic its error: advice fails open, whatever broke.
func failOpen(judge func() error) (err error) {
	defer func() {
		if broke := recover(); broke != nil {
			err = fmt.Errorf("%v", broke)
		}
	}()
	return judge()
}

// joined is the parts that say something, joined by sep.
func joined(sep string, parts ...string) string {
	var said []string
	for _, p := range parts {
		if p != "" {
			said = append(said, p)
		}
	}
	return strings.Join(said, sep)
}

// stopVerdict is the hook's verdict for the checkout holding path: refuse while a worker's work
// issue is not delivered, or while a changed file a template claims breaks it in any checkout it
// judges, at most `[stop] refusals` times in a row; under Copilot only advise (copilotAdvises);
// everywhere else, and where it cannot judge, let the turn end (advice fails open). count false
// judges without counting. An error is one writing the count or reading SE's host table.
func stopVerdict(ctx context.Context, out *Feedback, path string, event *delegation.Obj, count bool) (stopAnswer, error) {
	name := eventName(event)
	if name == "SubagentStop" && !isWorkerAgent(event) {
		return stopAnswer{}, nil
	}
	root := checkoutTop(ctx, path)
	files := ""
	var notes []string
	if root != "" {
		if err := failOpen(func() (err error) { files, err = claimedFiles(ctx, root); return err }); err != nil {
			files = ""
			notes = append(notes, "se Stop hook: cannot check the claimed files, so the turn may end: "+delegation.OneLine(err.Error(), 300))
		}
	}
	problem := ""
	limit := stopRefusalsBuiltIn
	if root == "" || !hasWorkIssue(root) {
		if name == "SubagentStop" {
			notes = append(notes, "se Stop hook: cannot judge the worker sub-agent's delivery, so it may end: neither its prompt nor its transcript names a checkout whose ticket queue is for a work issue, and its working directory "+path+" holds none")
		}
		if files == "" {
			return stopAnswer{note: strings.Join(notes, "; ")}, nil
		}
		cap, err := stopRefusals(root)
		if err != nil {
			return stopAnswer{note: "se Stop hook: cannot judge the claimed files, so the turn may end: " + delegation.OneLine(err.Error(), 300)}, nil
		}
		limit = cap
	} else {
		err := failOpen(func() error {
			if branch := currentBranch(ctx, root); branch != "" {
				base, err := IntegrationBranch(root)
				if err != nil {
					return err
				}
				if branch != base {
					if problem, err = deliveryProblem(ctx, out, root, branch); err != nil {
						return err
					}
				}
			}
			cap, err := stopRefusals(root)
			limit = cap
			return err
		})
		if err != nil {
			if files == "" {
				return stopAnswer{note: "se Stop hook: cannot judge the delivery, so the turn may end: " + delegation.OneLine(err.Error(), 300)}, nil
			}
			problem, limit = "", stopRefusalsBuiltIn
		}
	}
	both := joined("\n\n", problem, files)
	if !count {
		return stopAnswer{block: both}, nil
	}
	if both == "" {
		return stopAnswer{note: strings.Join(notes, "; ")}, setStopCount(root, 0)
	}
	advises, err := copilotAdvises(root, event)
	if err != nil {
		return stopAnswer{}, err
	}
	if advises {
		undelivered := ""
		if problem != "" {
			undelivered = "undelivered: " + problem
		}
		return stopAnswer{note: "se Stop hook, advice only under Copilot ([copilot] refuse_stop = true refuses): " + joined("\n\n", undelivered, files)},
			setStopCount(root, 0)
	}
	refused := stopCount(root) + 1
	if refused > limit {
		how := "with claimed files off their templates"
		if problem != "" {
			how = "undelivered"
		}
		return stopAnswer{note: fmt.Sprintf("se Stop hook: refused %d times in a row; the turn may end %s: %s", limit, how, delegation.OneLine(both, 300))},
			setStopCount(root, 0)
	}
	return stopAnswer{block: fmt.Sprintf("se Stop hook (%d of %d in a row): %s", refused, limit, both)}, setStopCount(root, refused)
}
