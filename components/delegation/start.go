package delegation

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/components/fleet"
)

// start: start a ready work issue, claimed by its branch, with its worktree at the newest main and
// labelled in-progress, its first beat set; locally, or for a cloud worker. Without gh, the label
// change and the Started comment are steps for the session's GitHub tools (work_tickets.py start).

func init() { startHandlers["start"] = runStart }

// beatFormat writes a beat line's time, to the minute, in UTC.
const beatTimeFormat = "2006-01-02T15:04Z"

// beatLine is the beat marker line of at.
func beatLine(at time.Time) string { return "<!-- se:beat " + at.UTC().Format(beatTimeFormat) + " -->" }

// openingMarker is a marker line that opens a body (`<!-- se:fleet -->`, `<!-- se:form work -->`).
var openingMarker = regexp.MustCompile(`^<!-- se:[^\n]*? -->[ \t]*\r?$`)

// splitKeep is Python's str.splitlines(keepends=True).
func splitKeep(text string) []string {
	var lines []string
	start := 0
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\x85', ' ', ' ':
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
		default:
			continue
		}
		lines = append(lines, string(runes[start:i+1]))
		start = i + 1
	}
	if start < len(runes) {
		lines = append(lines, string(runes[start:]))
	}
	return lines
}

// withBeat is body with its beat line set to at: in place where it has one, else after the marker
// lines that open it, else first.
func withBeat(body string, at time.Time) string {
	line := beatLine(at) + "\n"
	if loc := beatPattern.FindStringIndex(body); loc != nil {
		return body[:loc[0]] + line + body[loc[1]:]
	}
	lines := splitKeep(body)
	index := 0
	for index < len(lines) && openingMarker.MatchString(strings.TrimRight(lines[index], "\n")) {
		index++
	}
	if index > 0 && !strings.HasSuffix(lines[index-1], "\n") {
		lines[index-1] += "\n"
	}
	return strings.Join(lines[:index], "") + line + strings.Join(lines[index:], "")
}

// setBeat sets the beat line of issue number to now: its body read, then written with the change.
func (env Env) setBeat(g gitHub, number int) error {
	found, err := g.obj("issues/" + itoa(number))
	if err != nil {
		return err
	}
	body := "" // the REST API's null body reads as gh's ""
	if truthy(found.Get("body")) {
		body = Str(found.Get("body"))
	}
	if changed := withBeat(body, env.Now()); changed != body {
		_, err = g.write("PATCH", "issues/"+itoa(number), O("body", changed))
	}
	return err
}

// markInProgress moves issue number from ready to in-progress, assigning it where assignee is set,
// as gh's issue edit does over REST: the labels read, the assignee added, the labels written.
func (env Env) markInProgress(g gitHub, number int, assignee string) error {
	have, err := g.labels(number)
	if err != nil {
		return err
	}
	if assignee != "" {
		if _, err := g.write("POST", "issues/"+itoa(number)+"/assignees", O("assignees", []any{assignee})); err != nil {
			return err
		}
	}
	list := []any{}
	held := map[string]bool{}
	for _, name := range have {
		held[name] = true
		if name != "ready" {
			list = append(list, name)
		}
	}
	if !held[InProgressLabel] {
		list = append(list, InProgressLabel)
	}
	_, err = g.write("PATCH", "issues/"+itoa(number), O("labels", list))
	return err
}

// ownClaim is this checkout's own claim of work issue number, which start takes instead of claiming
// again: where claim recorded it here for branch on the issue's remote and that branch there still
// holds the claimed commit. Its remote and the commit it claimed from; ok false otherwise.
func (env Env) ownClaim(ctx context.Context, number int, repo Repo, branch string) (remote, commit string, ok bool) {
	data, err := os.ReadFile(claimRecordPath(env.Root, number))
	if err != nil {
		return "", "", false
	}
	fields := strings.Fields(string(data))
	if len(fields) != 4 || fields[1] != branch || fields[0] != env.issueRemote(ctx, repo) {
		return "", "", false
	}
	if env.git(ctx, env.Root, "fetch", fields[0], "refs/heads/"+branch).code != 0 {
		return "", "", false
	}
	if env.git(ctx, env.Root, "merge-base", "--is-ancestor", fields[2], "FETCH_HEAD").code != 0 {
		return "", "", false
	}
	return fields[0], fields[2], true
}

func claimedHere(root string, number int) bool {
	info, err := os.Stat(claimRecordPath(root, number))
	return err == nil && info.Mode().IsRegular()
}

func forgetClaim(root string, number int) { _ = os.Remove(claimRecordPath(root, number)) }

// takeClaim claims work issue number for start, reusing an unused claim, or takes this checkout's
// own claim of it: the remote, the commit the worker starts from, and whether its Started comment
// is still the session's to post.
func (env Env) takeClaim(ctx context.Context, number int, repo Repo, branch, commit string) (string, string, bool, error) {
	if remote, claimed, ok := env.ownClaim(ctx, number, repo, branch); ok {
		return remote, claimed, false, nil
	}
	remote, _, posted, err := env.claimIssue(ctx, number, repo, branch, commit, true)
	return remote, commit, !posted, err
}

// branchWorktree is the linked worktree of the checkout's repository that has branch checked out,
// "" where none has.
func (env Env) branchWorktree(ctx context.Context, branch string) (string, error) {
	listed := env.git(ctx, env.Root, "worktree", "list", "--porcelain")
	if listed.code != 0 {
		return "", refuse("Cannot list worktrees: %s", listed.detail())
	}
	worktree := ""
	for _, line := range strings.Split(listed.out, "\n") {
		if rest, ok := strings.CutPrefix(line, "worktree "); ok {
			worktree = rest
		} else if line == "branch refs/heads/"+branch && worktree != "" {
			return resolvedPath(worktree), nil
		}
	}
	return "", nil
}

// resolvedPath is Python's Path.resolve(strict=False): absolute, its links followed as far as they
// exist.
func resolvedPath(path string) string {
	if strings.HasPrefix(path, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			path = home + path[1:]
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	parent := filepath.Dir(abs)
	if parent == abs {
		return abs
	}
	return filepath.Join(resolvedPath(parent), filepath.Base(abs))
}

// currentBranch is the branch checked out in dir, "" without one.
func (env Env) currentBranch(ctx context.Context, dir string) string {
	r := env.gitIn(ctx, dir, ownGitEnvironment, "branch", "--show-current")
	if r.code != 0 {
		return ""
	}
	return strings.TrimSpace(r.out)
}

// checkoutKeys are the keys a machine's local.toml names a checkout by: origin's URL, the folder's
// name and the repository's.
func (env Env) checkoutKeys(ctx context.Context) []string {
	keys := []string{filepath.Base(env.Root), RepositoryName(ctx, env.Root)}
	if url := originURL(ctx, env.Root); url != "" {
		keys = append([]string{url}, keys...)
	}
	return keys
}

// configuredWorktreeRoot is the folder worktrees go in: the one named, else the one local.toml's
// [worktree_roots] names for the checkout, "" without one.
func (env Env) configuredWorktreeRoot(ctx context.Context, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	config, err := LocalConfig()
	if err != nil {
		return "", err
	}
	roots, ok := config["worktree_roots"].(map[string]any)
	if !ok {
		return "", nil
	}
	for _, key := range env.checkoutKeys(ctx) {
		if value, ok := roots[key].(string); ok && value != "" {
			return value, nil
		}
	}
	return "", nil
}

// defaultWorktreeRoot is `<main checkout>.worktrees` beside the project's main checkout
// (mainCheckout), wherever the command runs: a scratch clone or a linked worktree starts its
// workers' worktrees there too.
func (env Env) defaultWorktreeRoot(ctx context.Context) (string, error) {
	main, err := env.mainCheckout(ctx)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(main), filepath.Base(main)+".worktrees"), nil
}

// mainCheckout is the project's main checkout on this machine: the one ~/.se/local.toml [paths]
// names for the repository (by its name), else the primary checkout of the root's worktrees, else
// the root.
func (env Env) mainCheckout(ctx context.Context) (string, error) {
	config, err := LocalConfig()
	if err != nil {
		return "", err
	}
	if paths, ok := config["paths"].(map[string]any); ok {
		if named, ok := paths[RepositoryName(ctx, env.Root)].(string); ok && named != "" {
			path := named
			if strings.HasPrefix(path, "~") {
				if home, err := os.UserHomeDir(); err == nil {
					path = home + path[1:]
				}
			}
			if !filepath.IsAbs(path) {
				if home, err := os.UserHomeDir(); err == nil {
					path = filepath.Join(home, ".se", path)
				}
			}
			path = resolvedPath(path)
			if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
				return path, nil
			}
		}
	}
	if listing := env.git(ctx, env.Root, "worktree", "list", "--porcelain"); listing.code == 0 {
		for _, line := range strings.Split(listing.out, "\n") {
			if !strings.HasPrefix(line, "worktree ") {
				continue
			}
			candidate := resolvedPath(strings.TrimPrefix(line, "worktree "))
			if info, err := os.Stat(filepath.Join(candidate, ".git")); err == nil && info.IsDir() {
				return candidate, nil
			}
		}
	}
	return env.Root, nil
}

// sync fetches and merges the integration branch into dir, as work_tickets.py sync does (the gate's
// `sync`, until that command's port).
func (env Env) sync(ctx context.Context, dir string) error {
	_, err := env.gate().Ask(ctx, "sync", O("worktree", dir))
	return err
}

// startWorktree is the worker's worktree of branch once work issue number is claimed: with create,
// the branch and its worktree created here at the newest integration branch, or at the commit this
// checkout's own claim names; without, the one the project's own script created, claimed at its
// commit; synced. The worktree ("" for none), and the commit of the Started comment still the
// session's to post ("" where the claim posted it or an own claim holds the issue).
func (env Env) startWorktree(ctx context.Context, number int, repo Repo, branch, worktreeRoot string, create bool) (string, string, error) {
	_, ownCommit, own := env.ownClaim(ctx, number, repo, branch)
	existing := ""
	if own {
		var err error
		if existing, err = env.branchWorktree(ctx, branch); err != nil {
			return "", "", err
		}
	}
	if own && existing == "" {
		cloud, err := env.inCloud()
		if err != nil {
			return "", "", err
		}
		if cloud || !create {
			fmt.Fprintf(env.Stdout, "#%d is claimed here from %s: no worktree is created here, the worker's session starts on branch %s, which the claim pushed\n", number, ownCommit[:min(12, len(ownCommit))], branch)
			return "", "", nil
		}
	}
	if create {
		if err := env.sync(ctx, env.Root); err != nil {
			return "", "", err
		}
		directory, err := env.configuredWorktreeRoot(ctx, worktreeRoot)
		if err != nil {
			return "", "", err
		}
		folder := resolvedPath(directory)
		if directory == "" {
			if folder, err = env.defaultWorktreeRoot(ctx); err != nil {
				return "", "", err
			}
		}
		path := filepath.Join(folder, strings.ReplaceAll(branch, "/", "-"))
		if existing != "" {
			if err := env.sync(ctx, existing); err != nil {
				return "", "", err
			}
			return existing, "", nil
		}
		if _, err := os.Stat(path); err == nil {
			return "", "", refuse("Worktree path already exists: %s", path)
		}
		// The worktree first, the claim last: a start that cannot make its worker's worktree leaves
		// nothing on origin, no claim and no label (SE#1864).
		commit := ownCommit
		if !own {
			if commit, err = env.newestIntegrationCommit(ctx); err != nil {
				return "", "", err
			}
		}
		_, statErr := os.Stat(folder)
		madeRoot := statErr != nil
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return "", "", refuse("Cannot create worktree root %s: %s; #%d is not claimed and nothing was changed", folder, pyOSError(err, folder), number)
		}
		if added := env.git(ctx, env.Root, "worktree", "add", "-b", branch, path, commit); added.code != 0 {
			if madeRoot {
				os.RemoveAll(folder)
			}
			return "", "", refuse("git worktree failed: %s; #%d is not claimed and nothing was changed", added.detail(), number)
		}
		if own {
			return path, "", nil
		}
		_, _, posted, err := env.claimIssue(ctx, number, repo, branch, commit, true)
		if err != nil {
			env.git(ctx, env.Root, "worktree", "remove", "--force", path)
			env.git(ctx, env.Root, "branch", "-D", branch)
			if madeRoot {
				os.RemoveAll(folder)
			}
			return "", "", err
		}
		if posted {
			return path, "", nil
		}
		return path, commit, nil
	}
	path, err := env.branchWorktree(ctx, branch)
	if err != nil {
		return "", "", err
	}
	if path == "" {
		return "", "", refuse("No worktree exists for branch %s", branch)
	}
	if env.currentBranch(ctx, path) != branch {
		return "", "", refuse("Worktree %s is not on branch %s", path, branch)
	}
	head, err := env.checkedGit(ctx, path, "rev-parse", "HEAD")
	if err != nil {
		return "", "", err
	}
	commit := strings.TrimSpace(head)
	_, _, posted, err := env.claimIssue(ctx, number, repo, branch, commit, true)
	if err != nil {
		return "", "", err
	}
	toPost := ""
	if !posted {
		toPost = commit
	}
	if err := env.sync(ctx, path); err != nil {
		return "", "", err
	}
	return path, toPost, nil
}

// sharedStartRefusal refuses start of an issue on the part of the work in progress.
func sharedStartRefusal(number int, found []shared) error {
	return refuse("Issue #%d is not startable: it touches the same part as the work in progress, %s; send it to that worker, as work on one part goes to one worker (work model, Issues, \"Same part, one issue\"), or start it with --separate \"<why it stands alone>\"",
		number, sharedLines(found))
}

// separateComment records why an issue stands alone although it shares a part.
func separateComment(found []shared, reason string) string {
	return "Stands alone although it touches the same part as " + sharedLines(found) + ": " + reason + "\n"
}

// cloudStart is whether the start is a cloud worker's: on a CI runner or for a named cloud agent.
func (env Env) cloudStart(a Args) bool {
	return strings.ToLower(env.getenv("GITHUB_ACTIONS")) == "true" || a.Given("cloud-agent")
}

// heldClaimIssue is work issue number as start takes it on this checkout's own open claim: the claim
// counts whenever it was made, so the issue need not be labelled ready, only labelled work and none
// of notStartable but in-progress, which an open claim may carry. Nil where this checkout holds no
// open claim of it, and start reads the ready issues.
func (env Env) heldClaimIssue(ctx context.Context, g gitHub, number int, repo Repo) (*candidate, error) {
	branch := claimedBranchHere(env.Root, number)
	if branch == "" {
		return nil, nil
	}
	if _, _, own := env.ownClaim(ctx, number, repo, branch); !own {
		return nil, nil
	}
	read, err := fetchIssue(g, number, false)
	if err != nil {
		return nil, err
	}
	issue := read.Record()
	if !hasLabel(issue, []string{"work"}) || hasLabel(issue, []string{BacklogLabel, FleetLabel, OffTemplateLabel}) {
		return nil, nil
	}
	return &candidate{item: issue}, nil
}

// start starts a startable work issue with gh, locally or with a cloud worker: its worktree, ""
// for a cloud worker.
func (env Env) start(ctx context.Context, number int, repo Repo, a Args) (string, error) {
	g := gitHub{env.Door, repo, ctx}
	found, err := pauseIssues(g)
	if err != nil {
		return "", err
	}
	if err := refuseWhilePaused("start", found); err != nil {
		return "", err
	}
	create := !a.On("no-create")
	issue, err := env.heldClaimIssue(ctx, g, number, repo)
	if err != nil {
		return "", err
	}
	if issue == nil {
		candidates, _, err := env.readyAndClaimed(ctx, repo, false, !create || claimedHere(env.Root, number), true)
		if err != nil {
			return "", err
		}
		for i := range candidates {
			if candidates[i].number() == number {
				issue = &candidates[i]
				break
			}
		}
	}
	if issue == nil {
		return "", refuse("Issue #%d is not startable", number)
	}
	branch := startBranch(env.Root, number, issue.item)
	separate := a.Str("separate")
	if len(issue.shared) > 0 && separate == "" {
		return "", sharedStartRefusal(number, issue.shared)
	}
	delivered, err := env.deliveredPullRequests(ctx, repo)
	if err != nil {
		return "", err
	}
	if err := refuseLongQueue(env.Root, number, len(delivered)); err != nil {
		return "", err
	}
	cloud := env.cloudStart(a)
	inCloud, err := env.inCloud()
	if err != nil {
		return "", err
	}
	counted := inCloud || cloud
	slots, limited, err := env.capacity(ctx, repo, false, &counted)
	if err != nil {
		return "", err
	}
	if limited && slots <= 0 {
		return "", refuse("Issue #%d is not startable: capacity is exhausted, the worker limit or the device's cores and memory are taken", number)
	}
	agent := a.Str("cloud-agent")
	if agent == "" {
		agent = env.getenv("SE_CLOUD_AGENT")
	}
	path := ""
	if cloud {
		if agent == "" {
			return "", refuse("Cloud start requires --cloud-agent or SE_CLOUD_AGENT")
		}
		commit, err := env.newestIntegrationCommit(ctx)
		if err != nil {
			return "", err
		}
		if _, _, _, err := env.takeClaim(ctx, number, repo, branch, commit); err != nil {
			return "", err
		}
	} else {
		if path, _, err = env.startWorktree(ctx, number, repo, branch, a.Str("worktree-root"), create); err != nil {
			return "", err
		}
		agent = ""
	}
	if err := env.markInProgress(g, number, agent); err != nil {
		return "", err
	}
	if err := env.setBeat(g, number); err != nil {
		return "", err
	}
	forgetClaim(env.Root, number)
	if len(issue.shared) > 0 {
		if err := g.comment(number, separateComment(issue.shared, separate)); err != nil {
			return "", err
		}
	}
	return path, nil
}

// runningStep is the read that counts the workers running, for the session's GitHub tools.
func (env Env) runningStep(ctx context.Context, repo Repo) Step {
	label := repositoryLabel(ctx, env.Root)
	return Step{Tool: "list_issues", Arguments: with(ownerRepo(repo), "state", "OPEN", "labels", []any{InProgressLabel, label}, "perPage", 100),
		Note: "each open issue listed with the labels work, in-progress and " + label + " is a worker running"}
}

// runningAnswer is the issues in progress the session saved to file, nil where it names none.
func runningAnswer(file string) (any, error) {
	if file == "" {
		return nil, nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, refuse("start: cannot read the running workers %s: %s", file, pyOSError(err, file))
	}
	v, err := Loads(string(data))
	if err != nil {
		return nil, refuse("start: cannot read the running workers %s: %v", file, err)
	}
	return v, nil
}

// runningIn counts the workers running in a list_issues answer: the open issues labelled work,
// in-progress and the repository's label.
func runningIn(ctx context.Context, root string, answer any) (int, error) {
	issues := answer
	if o, ok := answer.(*Obj); ok {
		issues = o.Get("issues")
	}
	list, ok := issues.([]any)
	if !ok {
		return 0, refuse("start: the running workers read is no list_issues answer")
	}
	label := repositoryLabel(ctx, root)
	n := 0
	for _, v := range list {
		item, ok := v.(*Obj)
		if !ok {
			continue
		}
		state := "open"
		if truthy(item.Get("state")) {
			state = strings.ToLower(Str(item.Get("state")))
		}
		if state == "open" && hasAll(item, "work", InProgressLabel, label) {
			n++
		}
	}
	return n, nil
}

func hasAll(item *Obj, names ...string) bool {
	have := map[string]bool{}
	for _, l := range labelNames(item) {
		have[l] = true
	}
	for _, n := range names {
		if !have[n] {
			return false
		}
	}
	return true
}

// beatStep is the plan step that sets the issue's beat line to now.
func (env Env) beatStep(repo Repo, number int) Step {
	change := "its beat line set to " + beatLine(env.Now())
	return Step{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "update", "issue_number", number,
		"body", "<the issue's body with "+change+">", "labels", "<the issue's labels, as issue_read get reads them>"),
		Note: "issue_read get reads the body and the labels; a beat line takes the place of the one it has, else it goes after the marker lines at its top; issue_write sets the whole body, with the labels unchanged, by which the template gate judges it"}
}

// startHandedOff is start where gh cannot reach GitHub: the issue as the session's GitHub tools
// answered it; held while a blocker holds it; refused where the worker limit is reached or more
// delivered pull requests wait than the queue limit; the worktree as with gh; then the label change
// and the Started comment printed as steps for the session's tools. The worktree ("" for a cloud
// worker), the issue's address and its branch.
func (env Env) startHandedOff(ctx context.Context, number int, repo Repo, a Args) (string, string, string, error) {
	if !a.Given("issue-body") {
		return "", "", "", refuse("start: gh is not usable, so it cannot read #%d: save your GitHub tools' issue_read (method get) answer of it to a file and pass --issue-body <file> (%s)", number, WithoutGh)
	}
	issue, err := issueAnswer(a.Str("issue-body"))
	if err != nil {
		return "", "", "", err
	}
	if Int(issue.Get("number")) != number || !truthy(issue.Get("title")) {
		return "", "", "", refuse("start: the issue read is not #%d: give issue_read's answer of it", number)
	}
	labels := map[string]bool{}
	for _, l := range labelNames(issue) {
		labels[l] = true
	}
	branch := startBranch(env.Root, number, issue)
	_, _, held := env.ownClaim(ctx, number, repo, branch) // an own claim counts, ready or not
	if !labels["work"] || (!held && !labels["ready"]) {
		named := "nothing"
		if len(labels) > 0 {
			named = strings.Join(sortedKeys(labels), ", ")
		}
		return "", "", "", refuse("Issue #%d is not startable: it is labelled %s, not work and ready", number, named)
	}
	var off []string
	blocks := false
	for _, l := range notStartable {
		if labels[l] {
			off = append(off, l)
			blocks = blocks || !(held && l == InProgressLabel)
		}
	}
	if blocks {
		set := map[string]bool{}
		for _, l := range off {
			set[l] = true
		}
		return "", "", "", refuse("Issue #%d is not startable: it is labelled %s", number, strings.Join(sortedKeys(set), ", "))
	}
	if err := refuseHeldStart(number, issue, a.Str("blockers")); err != nil {
		return "", "", "", err
	}
	delivered, err := env.deliveredCount(ctx, repo, a.Str("delivered"), "start")
	if err != nil {
		return "", "", "", err
	}
	if err := refuseLongQueue(env.Root, number, delivered); err != nil {
		return "", "", "", err
	}
	cloud := env.cloudStart(a)
	inCloud, err := env.inCloud()
	if err != nil {
		return "", "", "", err
	}
	read, err := env.refuseFullStart(ctx, number, repo, inCloud || cloud, a.Str("running"))
	if err != nil {
		return "", "", "", err
	}
	unchecked, err := env.refuseSharedStart(ctx, number, issue, repo, a.Str("running"), a.Str("separate"), read)
	if err != nil {
		return "", "", "", err
	}
	agent := a.Str("cloud-agent")
	if agent == "" {
		agent = env.getenv("SE_CLOUD_AGENT")
	}
	if cloud && agent == "" {
		return "", "", "", refuse("Cloud start requires --cloud-agent or SE_CLOUD_AGENT")
	}
	path, claimAt := "", ""
	if cloud {
		commit, err := env.newestIntegrationCommit(ctx)
		if err != nil {
			return "", "", "", err
		}
		_, claimed, post, err := env.takeClaim(ctx, number, repo, branch, commit)
		if err != nil {
			return "", "", "", err
		}
		if post {
			claimAt = claimed
		}
	} else {
		if path, claimAt, err = env.startWorktree(ctx, number, repo, branch, a.Str("worktree-root"), !a.On("no-create")); err != nil {
			return "", "", "", err
		}
	}
	steps := []Step{pauseStep(repo)}
	if claimAt != "" {
		step, err := env.claimStep(repo, number, branch, claimAt)
		if err != nil {
			return "", "", "", err
		}
		steps = append(steps, step)
	}
	steps = append(steps, labelStep(repo, number, "ready", false), labelStep(repo, number, InProgressLabel, true), env.beatStep(repo, number))
	if cloud {
		steps = append(steps, Step{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "update", "issue_number", number, "assignees", []any{agent})})
	}
	fmt.Fprintln(env.Stdout, Plan{Title: fmt.Sprintf("start #%d", number), Steps: steps, Then: fmt.Sprintf("#%d is started: claimed by its branch, in-progress", number)}.Text())
	if unchecked != "" {
		fmt.Fprintln(env.Stdout, unchecked)
	}
	forgetClaim(env.Root, number)
	url := webURL(issue)
	if url == "" {
		url = repo.IssueURL(number)
	}
	return path, url, branch, nil
}

// refuseHeldStart refuses start without gh while the issue is held: by a native link its answer
// counts, or by an issue its Blocked by names that is open, closed as not planned, or whose state
// is not known, the states from the blockers file.
func refuseHeldStart(number int, issue *Obj, blockersFile string) error {
	if summary, ok := issue.Get("issue_dependencies_summary").(*Obj); ok {
		if linked := Int(summary.Get("blocked_by")); linked > 0 {
			return refuse("Issue #%d is not startable: %d issue(s) linked as blocking it are still open", number, linked)
		}
	}
	body := Str(issue.Get("body"))
	if len(fleet.Blockers(body)) == 0 {
		return nil
	}
	states := map[int]*blockerState{}
	if blockersFile != "" {
		data, err := jsonAnswer(blockersFile, "blockers")
		if err != nil {
			return err
		}
		items := data
		if o, ok := data.(*Obj); ok {
			items = o.Get("issues")
			if !o.Has("issues") {
				items = []any{}
			}
		}
		list, ok := items.([]any)
		if !ok {
			return refuse("Expected a JSON list of issues")
		}
		for _, v := range list {
			if o, ok := v.(*Obj); ok && o.Has("number") {
				s := stateOf(o)
				states[Int(o.Get("number"))] = &s
			}
		}
	}
	holding := holdingBlockers(body, states)
	if len(holding) == 0 {
		return nil
	}
	var unread []string
	for _, h := range holding {
		if h.why == "not read" {
			unread = append(unread, "#"+itoa(h.number))
		}
	}
	remedy := ""
	if len(unread) > 0 {
		remedy = "; read " + strings.Join(unread, ", ") + " with your GitHub tools (issue_read, method get), save the answers unchanged as one JSON list and pass --blockers <file> (" + WithoutGh + ")"
	}
	return refuse("Issue #%d is not startable: its Blocked by holds it: %s%s", number, heldBy(holding), remedy)
}

// refuseFullStart refuses start without gh where the worker limit is reached, the workers running
// from the running file; it reads nothing where no limit holds. What it read, nil where nothing.
func (env Env) refuseFullStart(ctx context.Context, number int, repo Repo, cloud bool, file string) (any, error) {
	limit, limited, err := workerLimit(env.Root, cloud)
	if err != nil || !limited {
		return nil, err
	}
	step := env.runningStep(ctx, repo)
	answer, err := runningAnswer(file)
	if err != nil {
		return nil, err
	}
	if answer == nil {
		return nil, refuse("start: at most %d workers run at once ([workers] in se.toml), so start counts those running: list them with your GitHub tools (%s, %s), save the answer unchanged and pass --running <file> (%s)",
			limit, step.Tool, Dumps(step.Arguments, false), WithoutGh)
	}
	running, err := runningIn(ctx, env.Root, answer)
	if err != nil {
		return nil, err
	}
	if running >= limit {
		return nil, refuse("Issue #%d is not startable: %d workers run, the worker limit is %d ([workers] in se.toml); start it when one finishes", number, running, limit)
	}
	return answer, nil
}

// refuseSharedStart refuses, without gh, an issue on a part an issue in progress touches unless
// separate gives why it stands alone, which the session then records; read is the issues in
// progress where the worker limit read them. Without them it gives the line that names the read.
func (env Env) refuseSharedStart(ctx context.Context, number int, issue *Obj, repo Repo, file, separate string, read any) (string, error) {
	answer := read
	if answer == nil {
		var err error
		if answer, err = runningAnswer(file); err != nil {
			return "", err
		}
	}
	if answer == nil {
		step := env.runningStep(ctx, repo)
		return fmt.Sprintf("Before the steps above, list the issues in progress with your GitHub tools (%s, %s); where one touches a path #%d's Design owner names, send the work to its worker instead (work model, Issues, \"Same part, one issue\"); pass --running <file> to check it here (%s)",
			step.Tool, Dumps(step.Arguments, false), number, WithoutGh), nil
	}
	issues := answer
	if o, ok := answer.(*Obj); ok {
		issues = o.Get("issues")
	}
	var active []*Obj
	if list, ok := issues.([]any); ok {
		for _, v := range list {
			if o, ok := v.(*Obj); ok {
				active = append(active, o)
			}
		}
	}
	found := sharedParts(Str(issue.Get("body")), active, number)
	if len(found) > 0 && separate == "" {
		return "", sharedStartRefusal(number, found)
	}
	if len(found) > 0 {
		fmt.Fprintf(env.Stdout, "Comment on #%d (add_issue_comment): %s\n", number, strings.TrimSpace(separateComment(found, separate)))
	}
	return "", nil
}

// workerTitle is the title of a worker's session for project and its ticket name topic
// (work_tickets.py session_title, its worker case).
func workerTitle(project, topic, number string) (string, error) {
	if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(number) {
		return "", refuse("session-title: a worker needs its issue or pull request number: give --number with a positive integer (work model, Visible sessions)")
	}
	if project == "" {
		return "", refuse("session-title: a worker's title names its project: give the repository's name as GitHub spells it, such as `SE` or `obs` (work model, Visible sessions)")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9._-]+$`).MatchString(project) {
		return "", refuse("session-title: %s is not a repository's name: give the name without its owner, such as `SE` or `obs` (work model, Visible sessions)", pyRepr(project))
	}
	refusal := nameRefusal(topic)
	if refusal == "" && topic != strings.TrimFunc(topic, pySpace) {
		refusal = pyRepr(topic) + " has surrounding spaces; drop them"
	}
	if refusal != "" {
		return "", refuse("session-title: a worker's topic is its ticket name, and %s", refusal)
	}
	return "SE/" + project + "/worker/" + number + "/" + topic, nil
}

func runStart(ctx context.Context, env Env, a Args) (int, error) {
	if a.Given("scope") {
		scope, _ := issueScope(a.Str("scope")) // the parser refused one that is no scope
		issue, _ := strconv.Atoi(strings.TrimSpace(a.Pos("issue")))
		if !slices.Contains(scope, issue) {
			named := make([]string, len(scope))
			for i, n := range scope {
				named[i] = "#" + itoa(n)
			}
			return 0, refuse("Issue #%d is outside the scope %s; start only the issues the integrator was given, or ask SE to widen its scope; nothing was changed", issue, strings.Join(named, ", "))
		}
	}
	number, err := positiveIssue(a.Pos("issue"))
	if err != nil {
		return 0, err
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	var path, url, branch string
	sent := true
	if handOff(env.Door) {
		if path, url, branch, err = env.startHandedOff(ctx, number, repo, a); err != nil {
			return 0, err
		}
		sent = false
	} else {
		if path, err = env.start(ctx, number, repo, a); err != nil {
			return 0, err
		}
		if path != "" {
			issue, err := fetchIssue(gitHub{env.Door, repo, ctx}, number, false)
			if err != nil {
				return 0, err
			}
			url, branch = issue.URL, issue.Title
		}
	}
	if path != "" {
		title, err := workerTitle(repo.Name(), branch, itoa(number))
		if err != nil {
			return 0, err
		}
		fmt.Fprintf(env.Stdout, "Launch worker: agent=worker issue=%s worktree=%s title=%s\n", url, path, title)
	}
	if sent {
		fmt.Fprintf(env.Stdout, "Started #%d\n", number)
	} else {
		fmt.Fprintf(env.Stdout, "Started #%d here; run the GitHub steps above to label it and post its Started comment\n", number)
	}
	return 0, nil
}
