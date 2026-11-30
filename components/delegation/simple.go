package delegation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

// The commands that read or mark an issue with no template of their own: paused, comments-read,
// body-read, mark, escalate, block and backlog list.

// Labels the commands write.
const (
	PauseLabel       = "pause"
	BacklogLabel     = "backlogged"
	PersonLabel      = "se-person"
	OffTemplateLabel = "off-template"
	InProgressLabel  = "in-progress"
	DiscoveryLabel   = "discovery"
	FleetMarker      = "<!-- se:fleet -->"
	HandledMarker    = "<!-- se:handled -->"
)

// WorkLabels are the labels every work issue is filed with, before its repository's.
var WorkLabels = []string{"work", "ready"}

// labelDescriptions are the descriptions a label is created with.
var labelDescriptions = map[string]string{
	"work":           "A work issue: one package for one worker",
	"ready":          "Checked by SE and may be worked",
	BacklogLabel:     "A far-out idea for the person; not work until SE re-files it",
	OffTemplateLabel: "Filed with --hold off its template; fix the text on the issue, then work_tickets.py unhold <issue>",
}

func init() {
	handlers["paused"] = runPaused
	handlers["comments-read"] = runCommentsRead
	handlers["body-read"] = runBodyRead
	handlers["mark"] = runMark
	handlers["escalate"] = runEscalate
	handlers["block"] = runBlock
	handlers["backlog list"] = runBacklogList
}

// query is a query string in its keys' order, as Python's urlencode writes it.
func query(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, url.QueryEscape(pairs[i])+"="+url.QueryEscape(pairs[i+1]))
	}
	return strings.Join(parts, "&")
}

// issueList is the open issues of g's repository in state with every label, up to limit, the pull
// requests the REST API lists with them left out; with search, GitHub's issue search.
func (g gitHub) issueList(state string, labels []string, limit int, search string) ([]*Obj, error) {
	if search != "" {
		terms := []string{"repo:" + g.repo.Slug(), "is:issue"}
		if state != "all" {
			terms = append(terms, "state:"+state)
		}
		for _, l := range labels {
			terms = append(terms, `label:"`+l+`"`)
		}
		terms = append(terms, search)
		return g.pages("search/issues?"+query("q", strings.Join(terms, " ")), limit, nil, "items", true)
	}
	pairs := []string{"state", state}
	if len(labels) > 0 {
		pairs = append(pairs, "labels", strings.Join(labels, ","))
	}
	return g.pages("issues?"+query(pairs...), limit, func(o *Obj) bool { return !o.Has("pull_request") }, "", false)
}

// pausePlan is the plan of the pause search with the host's GitHub tools.
func pauseStep(r Repo) Step {
	return Step{Tool: "list_issues", Arguments: with(ownerRepo(r), "state", "OPEN", "labels", []any{PauseLabel}, "perPage", 20),
		Note: "An issue listed means the fleet is paused: stop here, run no later step and start, land or route nothing; the owner resumes it by closing that issue"}
}

// pauseIssues are the open issues labelled pause: the owner's switch.
func pauseIssues(g gitHub) ([]*Obj, error) { return g.issueList("open", []string{PauseLabel}, 20, "") }

func pauseNames(found []*Obj) string {
	var names []string
	for _, i := range found {
		names = append(names, fmt.Sprintf("#%d %s %s", Int(i.Get("number")), Str(i.Get("title")), webURL(i)))
	}
	return strings.Join(names, ", ")
}

// refuseWhilePaused refuses command while found holds a pause issue.
func refuseWhilePaused(command string, found []*Obj) error {
	if len(found) == 0 {
		return nil
	}
	return refuse("work_tickets.py %s: the fleet is paused by the open %s issue %s; %s starts, lands and routes nothing while it is open. The owner resumes the fleet by closing it (work model, Pause)",
		command, PauseLabel, pauseNames(found), command)
}

func runPaused(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if handOff(env.Door) {
		fmt.Fprintln(env.Stdout, Plan{"paused? " + PauseLabel + " issues of " + string(repo), []Step{pauseStep(repo)}, "no issue listed: not paused"}.Text())
		return 2, nil
	}
	found, err := pauseIssues(gitHub{env.Door, repo, ctx})
	if err != nil {
		return 0, err
	}
	if len(found) > 0 {
		fmt.Fprintf(env.Stdout, "Paused by %s: nothing starts, lands or is routed until the owner closes it\n", pauseNames(found))
		return 1, nil
	}
	fmt.Fprintf(env.Stdout, "Not paused: no open issue labelled %s in %s\n", PauseLabel, repo)
	return 0, nil
}

// The queue's records beside the tickets, under <root>/.se/work.
const (
	issueSnapshot = "issue.json"
	commentsRead  = "comments-read.json"
	bodyRead      = "body-read.json"
	rereadRecord  = "reread-before-hold.json"
)

// WorkRecords are the records that make a checkout's queue one for a work issue: intake's
// snapshot, and what the worker recorded as read of it without gh (work_tickets.py
// `has_work_issue`).
var WorkRecords = []string{issueSnapshot, commentsRead, bodyRead}

// records is the folder of the queue's records, made where it is missing.
func records(root string) (string, error) {
	folder := filepath.Join(root, ".se", "work")
	return folder, os.MkdirAll(folder, 0o755)
}

func writeRecord(root, name, text string) error {
	folder, err := records(root)
	if err != nil {
		return err
	}
	path := filepath.Join(folder, name)
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return refuse("Symbolic links are not allowed in the queue: %s", path)
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// recordCommentsRead records the work issue's comments as read: their count and the newest one's id.
func recordCommentsRead(root string, count int, newest string) error {
	if count < 0 || (newest != "") != (count != 0) {
		return refuse("comments-read: --count must be 0 with an empty --newest, or positive with the newest comment's id; got --count %d --newest %s", count, pyRepr(newest))
	}
	return writeRecord(root, commentsRead, Dumps(O("count", count, "newest", newest), false)+"\n")
}

var beatPattern = regexp.MustCompile(`(?m)^<!-- se:beat ([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z) -->[ \t]*(?:\r?\n|\z)`)

// withoutBeat is body without its beat line, so a beat is never a change to it.
func withoutBeat(body string) string { return beatPattern.ReplaceAllString(body, "") }

// BodyHash is what a read of the work issue's body records: the hash of its text, line endings,
// surrounding whitespace and the beat line aside.
func BodyHash(body string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(withoutBeat(crlf(body)))))
	return hex.EncodeToString(sum[:])
}

func recordBodyRead(root, body string) error {
	return writeRecord(root, bodyRead, Dumps(O("sha256", BodyHash(body)), false)+"\n")
}

func runCommentsRead(_ context.Context, env Env, a Args) (int, error) {
	if err := recordCommentsRead(env.Root, a.Int("count"), a.Str("newest")); err != nil {
		return 0, err
	}
	newest := a.Str("newest")
	if newest == "" {
		newest = "none"
	}
	fmt.Fprintf(env.Stdout, "Recorded %d comment(s) as read, newest %s\n", a.Int("count"), newest)
	return 0, nil
}

// readFile is the UTF-8 text of path as Python's read_text reads it, its line ends made "\n"; the
// refusal names it as what, with Python's words for the error (work_tickets.py read_file).
func readFile(path, what string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", refuse("Cannot read %s %s: %s", what, path, pyOSError(err, path))
	}
	return universal(string(data)), nil
}

// readTextFile is readFile stripped, refused where it is empty.
func readTextFile(path, what string) (string, error) {
	text, err := readFile(path, what)
	if err != nil {
		return "", err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return "", refuse("The %s %s is empty", what, path)
	}
	return text, nil
}

// universal is text with Python's universal newlines: "\r\n" and "\r" read as "\n".
func universal(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

// pyOSError is how Python's OSError names err for path.
func pyOSError(err error, path string) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "[Errno 2] No such file or directory: " + pyRepr(path)
	case errors.Is(err, fs.ErrPermission):
		return "[Errno 13] Permission denied: " + pyRepr(path)
	case errors.Is(err, syscall.ENOTDIR):
		return "[Errno 20] Not a directory: " + pyRepr(path)
	}
	if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
		return "[Errno 21] Is a directory: " + pyRepr(path)
	}
	return err.Error()
}

// issueBodyText is the work issue's body from file: the body itself, or the issue as a GitHub tool,
// the REST API or gh answered it, saved as JSON.
func issueBodyText(path string) (string, error) {
	text, err := readFile(path, "work issue body")
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(strings.TrimLeft(text, " \t\r\n"), "{") {
		v, err := Loads(text)
		if err != nil {
			return text, nil
		}
		if o, ok := v.(*Obj); ok {
			if body, ok := o.Get("body").(string); ok {
				return crlf(body), nil
			}
		}
	}
	return text, nil
}

// loadSnapshot is intake's snapshot of the work issue, nil where there is none.
func loadSnapshot(root string) (*Obj, error) {
	path := filepath.Join(root, ".se", "work", issueSnapshot)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	v, err := Loads(string(data))
	o, ok := v.(*Obj)
	if err != nil || !ok {
		return nil, refuse("Cannot read the work issue snapshot %s: %v", path, err)
	}
	return o, nil
}

// LoadSnapshot is intake's snapshot of the work issue in the checkout root, nil where there is none
// (work_tickets.py `load_snapshot`).
func LoadSnapshot(root string) (*Obj, error) { return loadSnapshot(root) }

// RequiredSnapshot is LoadSnapshot, refused where intake recorded none (work_tickets.py
// `required_snapshot`).
func RequiredSnapshot(root string) (*Obj, error) { return requiredSnapshot(root) }

func requiredSnapshot(root string) (*Obj, error) {
	snapshot, err := loadSnapshot(root)
	if err == nil && snapshot == nil {
		err = refuse("No work issue recorded; run intake --issue N or refresh --issue N first")
	}
	return snapshot, err
}

func runBodyRead(ctx context.Context, env Env, a Args) (int, error) {
	var body string
	if a.Given("body-file") {
		text, err := issueBodyText(a.Str("body-file"))
		if err != nil {
			return 0, err
		}
		body = text
	} else {
		snapshot, err := requiredSnapshot(env.Root)
		if err != nil {
			return 0, err
		}
		issue, err := fetchIssue(gitHub{env.Door, Repo(Str(snapshot.Get("repo"))), ctx}, Int(snapshot.Get("number")), false)
		if err != nil {
			return 0, err
		}
		body = issue.Body
	}
	if err := recordBodyRead(env.Root, body); err != nil {
		return 0, err
	}
	fmt.Fprintln(env.Stdout, "Recorded the work issue's body as read")
	return 0, nil
}

// FetchIssue is work issue number of repo through door, gh's REST path (fetchIssue); with
// associations each comment keeps its author's association (work_tickets.py `fetch_issue`).
func FetchIssue(ctx context.Context, door Door, repo string, number int, associations bool) (Issue, error) {
	return fetchIssue(gitHub{door, Repo(repo), ctx}, number, associations)
}

// fetchIssue is the work issue through gh's REST path: the issue, then its comments where it counts
// any, every page of them.
func fetchIssue(g gitHub, number int, associations bool) (Issue, error) {
	item, err := g.obj("issues/" + itoa(number))
	if err != nil {
		return Issue{}, err
	}
	comments := []*Obj{}
	if count := Int(item.Get("comments")); count > 0 {
		comments, err = g.pages("issues/"+itoa(number)+"/comments", count, nil, "", false)
		if err != nil {
			return Issue{}, err
		}
	}
	return IssueOf(item, comments, associations)
}

// ensureLabels are labels as the repository spells them, after one listing: GitHub compares label
// names without case, so one that differs only in case is that one; each other is created.
func ensureLabels(g gitHub, labels []string) ([]string, error) {
	existing, err := g.pages("labels", 500, nil, "", false)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, l := range existing {
		name := Str(l.Get("name"))
		names[strings.ToLower(name)] = name
	}
	var out []string
	for _, label := range labels {
		key := strings.ToLower(label)
		if _, ok := names[key]; !ok {
			if _, err := g.write("POST", "labels", O("name", label, "color", "c5def5", "description", labelDescriptions[label])); err != nil {
				return nil, err
			}
			names[key] = label
		}
		out = append(out, names[key])
	}
	return out, nil
}

func runMark(ctx context.Context, env Env, a Args) (int, error) {
	failure, why := a.Str("failure"), a.Str("why")
	if err := checkFailureMark(failure); err != nil {
		return 0, err
	}
	if strings.TrimSpace(why) == "" {
		return 0, refuse("The mark needs its reason: the failing run or the stopped session")
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	g := gitHub{env.Door, repo, ctx}
	labels, err := ensureLabels(g, []string{failure})
	if err != nil {
		return 0, err
	}
	number := a.Int("issue")
	if err := g.comment(number, "Marked "+labels[0]+": "+strings.TrimSpace(why)+"\n"); err != nil {
		return 0, err
	}
	if err := g.editLabels(number, []string{labels[0]}, nil); err != nil {
		return 0, err
	}
	fmt.Fprintf(env.Stdout, "Marked #%d %s: the retro counts it as a failure\n", number, labels[0])
	return 0, nil
}

// escalationQuestion is an escalation comment's one-line question: its first line that holds words,
// without a heading's `#`s.
func escalationQuestion(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "#"))
		}
	}
	return ""
}

func runEscalate(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	text, err := readFile(a.Str("file"), "escalation")
	if err != nil {
		return 0, err
	}
	question := strings.TrimSpace(text)
	if question == "" {
		return 0, refuse("The escalation needs a question")
	}
	decides := a.Str("decides")
	if decides == "" {
		decides = "person"
	}
	if decides != "person" && decides != "se" {
		return 0, usageError{fmt.Sprintf("issues escalate: error: argument --decides: invalid choice: %s (choose from 'person', 'se')", pyRepr(decides))}
	}
	number := a.Int("issue")
	options := []any{}
	for _, o := range a.All("option") {
		options = append(options, O("option", o))
	}
	message, err := interfaceMessage(env.SE, "escalation", O("issue", itoa(number), "question", escalationQuestion(question),
		"options", options, "recommendation", a.Str("recommend"), "decides", decides))
	if err != nil {
		return 0, err
	}
	g := gitHub{env.Door, repo, ctx}
	if err := g.comment(number, question+"\n"); err != nil {
		return 0, err
	}
	if err := g.editLabels(number, []string{"escalated"}, nil); err != nil {
		return 0, err
	}
	fmt.Fprintf(env.Stdout, "Escalated #%d\nSend SE: %s\n", number, message)
	return 0, nil
}

func runBlock(ctx context.Context, env Env, a Args) (int, error) {
	number, err := positiveInt(a.Pos("issue"), "issue")
	if err != nil {
		return 0, err
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	blocker := a.Int("by")
	if err := block(ctx, env.Door, repo, number, blocker); err != nil {
		return 0, err
	}
	fmt.Fprintf(env.Stdout, "Blocked #%d by #%d\n", number, blocker)
	return 0, nil
}

func positiveInt(value, name string) (int, error) {
	if !isNumber(value) {
		return 0, usageError{fmt.Sprintf("argument %s: invalid int value: %s", name, pyRepr(value))}
	}
	return Int(value), nil
}

var blockedBySection = regexp.MustCompile(`(?ms)^## Blocked by\s*\n.*?(?:^## |\z)`)

// block links issue number of repo to its native blocker and names it in the body's Blocked by.
func block(ctx context.Context, door Door, repo Repo, number, blocker int) error {
	issue, err := fetchIssue(gitHub{door, repo, ctx}, number, false)
	if err != nil {
		return err
	}
	target := gitHub{door, Repo(issue.Repo), ctx}
	found, err := target.obj("issues/" + itoa(blocker))
	if err != nil {
		return err
	}
	id := Int(found.Get("id"))
	if id == 0 {
		return refuse("Cannot determine the internal id of blocker #%d", blocker)
	}
	if _, err := target.write("POST", "issues/"+itoa(number)+"/dependencies/blocked_by", O("issue_id", id)); err != nil {
		return err
	}
	body := blockedBody(issue.Body, blocker)
	_, err = target.write("PATCH", "issues/"+itoa(number), O("body", body))
	return err
}

// blockedBody is body with blocker named in its Blocked by, added where it is missing.
func blockedBody(body string, blocker int) string {
	blocked := section(markdownSections(body), "blocked by")
	var entries []string
	for _, line := range strings.Split(blocked, "\n") {
		// A section that reads "None" names no blocker: the blocker's line replaces it (SE#1869).
		if trimmed := strings.TrimSpace(line); trimmed != "" && strings.ToLower(strings.TrimRight(trimmed, ".")) != "none" {
			entries = append(entries, line)
		}
	}
	reference := "#" + itoa(blocker)
	if !contains(entries, reference) {
		entries = append(entries, reference)
	}
	replacement := "## Blocked by\n\n" + strings.TrimRightFunc(strings.Join(entries, "\n"), isSpace) + "\n"
	if loc := blockedBySection.FindStringIndex(body); loc != nil {
		end := loc[1]
		if strings.HasSuffix(body[loc[0]:end], "## ") {
			end -= 3
		}
		return body[:loc[0]] + replacement + "\n" + body[end:]
	}
	return strings.TrimRightFunc(body, isSpace) + "\n\n" + replacement
}

func runBacklogList(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	search := ""
	if a.Str("search") != "" {
		search = a.Str("search") + " in:title,body"
	}
	found, err := gitHub{env.Door, repo, ctx}.issueList("open", []string{BacklogLabel}, 200, search)
	if err != nil {
		return 0, err
	}
	if len(found) == 0 {
		fmt.Fprintln(env.Stdout, "No backlog issues.")
		return 0, nil
	}
	fmt.Fprintf(env.Stdout, "Backlog issues (%d):\n", len(found))
	for _, i := range found {
		fmt.Fprintf(env.Stdout, "  #%d %s %s\n", Int(i.Get("number")), Str(i.Get("title")), webURL(i))
	}
	return 0, nil
}
