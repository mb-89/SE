package delegation

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// claim: claim a ready issue for a session-tool start, its branch pushed at the newest main as the
// claim and its Started comment posted; and what start shares with it: the claim itself, the
// delivered pull requests a start waits behind and this checkout's record of its own claims.

func init() { startHandlers["claim"] = runClaim }

// claimsFolder holds .se/claims/<issue>: what this checkout's claim claimed.
var claimsFolder = filepath.Join(".se", "claims")

func claimRecordPath(root string, number int) string {
	return filepath.Join(root, claimsFolder, itoa(number))
}

// claimedBranchHere is the branch this checkout's claim recorded for work issue number, the one
// place a start here takes its branch from; "" where no claim is recorded.
func claimedBranchHere(root string, number int) string {
	data, err := os.ReadFile(claimRecordPath(root, number))
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(data))
	if len(fields) < 2 {
		return ""
	}
	return fields[1]
}

// startBranch is the branch a start of work issue number takes: the one this checkout's claim
// recorded, else the issue's title, as claim names it by default.
func startBranch(root string, number int, issue *Obj) string {
	if branch := claimedBranchHere(root, number); branch != "" {
		return branch
	}
	return Str(issue.Get("title"))
}

// newestIntegrationCommit is the integration branch's newest commit on origin, fetched.
func (env Env) newestIntegrationCommit(ctx context.Context) (string, error) {
	if fetched := env.git(ctx, env.Root, "fetch", "origin"); fetched.code != 0 {
		return "", refuse("git fetch failed: %s", fetched.detail())
	}
	base, err := integrationBranch(env.Root)
	if err != nil {
		return "", err
	}
	out, err := env.checkedGit(ctx, env.Root, "rev-parse", "origin/"+base+"^{commit}")
	return strings.TrimSpace(out), err
}

// pushedAs is whether `git push --porcelain` reports ref with flag (`*` new, ` ` fast-forward).
func pushedAs(porcelain, ref, flag string) bool {
	for _, line := range strings.Split(porcelain, "\n") {
		if !strings.HasPrefix(line, flag+"\t") {
			continue
		}
		if parts := strings.Split(line, "\t"); len(parts) > 1 && strings.HasSuffix(parts[1], ":"+ref) {
			return true
		}
	}
	return false
}

// startedComment is the Started comment of a worker on branch from integration commit commit, its
// claim (templates/started-comment.md).
func (env Env) startedComment(branch, commit string) (string, error) {
	text, err := interfaceMessage(env.SE, "started-comment", O("branch", branch, "commit", commit))
	return text + "\n", err
}

// claimIssue claims work issue number for a worker on branch from integration commit commit: the
// branch is the claim, created on the issue's remote with a push that holds only while it does not
// exist there, so of two starts the host lets the first create it. With reuse, an unused claim there
// is moved to commit with a lease on its tip instead. Then its Started comment is posted where gh is
// usable; without, it is the session's to post. The remote, and the comment's id ("" where the
// session posts it, posted false).
func (env Env) claimIssue(ctx context.Context, number int, repo Repo, branch, commit string, reuse bool) (remote, comment string, posted bool, err error) {
	remote = env.issueRemote(ctx, repo)
	ref := "refs/heads/" + branch
	pushed := env.git(ctx, env.Root, "push", "--porcelain", "--force-with-lease="+ref+":", remote, commit+":"+ref)
	if !(pushed.code == 0 && pushedAs(pushed.out, ref, "*")) {
		listed := env.git(ctx, env.Root, "ls-remote", remote, ref)
		if listed.code != 0 || strings.TrimSpace(listed.out) == "" {
			return "", "", false, refuse("Issue #%d is not startable: its branch %s could not be created on %s: %s; nothing was changed", number, branch, remote, pushed.detail())
		}
		unused := ""
		if reuse {
			unused = env.unusedClaim(ctx, repo, branch)
		}
		moved := false
		if unused != "" && env.mergedInto(ctx, remote, unused, commit) {
			again := env.git(ctx, env.Root, "push", "--porcelain", "--force-with-lease="+ref+":"+unused, remote, commit+":"+ref)
			moved = again.code == 0 && pushedAs(again.out, ref, " ")
		}
		if !moved {
			return "", "", false, refuse("Issue #%d is not startable: its branch %s exists on %s, so another start holds its claim; nothing was changed", number, branch, remote)
		}
	}
	if handOff(env.Door) {
		return remote, "", false, nil
	}
	body, err := env.startedComment(branch, commit)
	if err != nil {
		return "", "", false, err
	}
	answer, err := gitHub{env.Door, repo, ctx}.write("POST", "issues/"+itoa(number)+"/comments", O("body", body))
	if err != nil {
		return "", "", false, err
	}
	if o, ok := answer.(*Obj); ok && truthy(o.Get("id")) {
		return remote, Str(o.Get("id")), true, nil
	}
	return remote, "", true, nil
}

// recordClaimHere records that this checkout's claim claimed work issue number: its remote, branch,
// the integration commit it claimed from and its Started comment's id (`-` where the session posts
// it), which this checkout's start takes as its own claim.
func recordClaimHere(root string, number int, remote, branch, commit, comment string) error {
	path := claimRecordPath(root, number)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if comment == "" {
		comment = "-"
	}
	return os.WriteFile(path, []byte(remote+"\n"+branch+"\n"+commit+"\n"+comment+"\n"), 0o644)
}

// claimStep is the claim's Started comment as the session's step where gh cannot post it.
func (env Env) claimStep(repo Repo, number int, branch, commit string) (Step, error) {
	body, err := env.startedComment(branch, commit)
	return Step{Tool: "add_issue_comment", Arguments: with(ownerRepo(repo), "issue_number", number, "body", body),
		Note: "the claim's comment, followed by the host's footer where it requires one on every comment; the branch " + branch + ", pushed, holds the claim"}, err
}

// deliveredIn are the delivered pull requests among pulls: those whose description carries a
// complete field report, as the field report check judges it (the gate's `delivered`).
func (env Env) deliveredIn(ctx context.Context, pulls []*Obj) ([]*Obj, error) {
	if len(pulls) == 0 {
		return nil, nil
	}
	request := []any{}
	for _, p := range pulls {
		body := ""
		if truthy(p.Get("body")) {
			body = Str(p.Get("body"))
		}
		request = append(request, O("number", Int(p.Get("number")), "body", body))
	}
	answer, err := env.gate().Ask(ctx, "delivered", O("worktree", env.Root, "pulls", request))
	if err != nil {
		return nil, err
	}
	numbers := map[int]bool{}
	list, _ := answer.Get("delivered").([]any)
	for _, n := range list {
		numbers[Int(n)] = true
	}
	var delivered []*Obj
	for _, p := range pulls {
		if numbers[Int(p.Get("number"))] {
			delivered = append(delivered, p)
		}
	}
	return delivered, nil
}

// pullRepo is the repository of the checkout's pull requests: origin's, else repo.
func (env Env) pullRepo(ctx context.Context, repo Repo) Repo {
	if origin := RemoteRepo(ctx, env.Root); origin != "" {
		return Repo(origin)
	}
	return repo
}

// deliveredPullRequests are the open pull requests to the integration branch that carry a complete
// field report, as gh lists them: number, title, url and body.
func (env Env) deliveredPullRequests(ctx context.Context, repo Repo) ([]*Obj, error) {
	base, err := integrationBranch(env.Root)
	if err != nil {
		return nil, err
	}
	g := gitHub{env.Door, env.pullRepo(ctx, repo), ctx}
	found, err := g.pages("pulls?"+query("state", "open", "base", base), 200, nil, "", false)
	if err != nil {
		return nil, err
	}
	var pulls []*Obj
	for _, p := range found {
		body := ""
		if truthy(p.Get("body")) {
			body = Str(p.Get("body"))
		}
		pulls = append(pulls, O("number", p.Get("number"), "title", Str(p.Get("title")), "url", Str(p.Get("html_url")), "body", body))
	}
	return env.deliveredIn(ctx, pulls)
}

// deliveredStep is the read of the open pull requests to the integration branch for the session's
// GitHub tools.
func (env Env) deliveredStep(ctx context.Context, repo Repo) (Step, error) {
	base, err := integrationBranch(env.Root)
	if err != nil {
		return Step{}, err
	}
	limit, err := queueLimit(env.Root)
	if err != nil {
		return Step{}, err
	}
	return Step{Tool: "list_pull_requests", Arguments: with(ownerRepo(env.pullRepo(ctx, repo)), "state", "open", "base", base, "perPage", 100),
		Note: fmt.Sprintf("a pull request is delivered where its description carries a complete field report: save the description to a file and run work_tickets.py field-report --check <file> on it; more than %d delivered ([workers] queue_limit in se.toml): start no worker", limit)}, nil
}

// deliveredCount is how many delivered pull requests wait, for a start or claim: read with gh, else
// from file, the GitHub tools' list_pull_requests answer saved unchanged. Not read is no empty queue
// (rule gen-003).
func (env Env) deliveredCount(ctx context.Context, repo Repo, file, command string) (int, error) {
	if !handOff(env.Door) {
		found, err := env.deliveredPullRequests(ctx, repo)
		return len(found), err
	}
	step, err := env.deliveredStep(ctx, repo)
	if err != nil {
		return 0, err
	}
	if file == "" {
		limit, err := queueLimit(env.Root)
		if err != nil {
			return 0, err
		}
		return 0, refuse("%s: no worker starts while more than %d delivered pull requests wait ([workers] queue_limit in se.toml), so %s counts them: list them with your GitHub tools (%s, %s), save the answer unchanged and pass --delivered <file> (%s)",
			command, limit, command, step.Tool, Dumps(step.Arguments, false), WithoutGh)
	}
	answer, err := jsonAnswer(file, "delivered pull requests")
	if err != nil {
		return 0, err
	}
	found, err := env.deliveredIn(ctx, toolItems(answer, "pull_requests"))
	return len(found), err
}

// refuseLongQueue refuses to start or claim work issue number while more delivered pull requests
// wait for the integrator than the queue limit.
func refuseLongQueue(root string, number, delivered int) error {
	limit, err := queueLimit(root)
	if err != nil {
		return err
	}
	if delivered > limit {
		return refuse("Issue #%d is not startable: %d delivered pull requests wait for the integrator, more than the queue limit of %d ([workers] queue_limit in se.toml); start it once the integrator has landed %d",
			number, delivered, limit, delivered-limit)
	}
	return nil
}

// claimedIssue is work issue number as claim reads it, for its branch (its title) and its labels:
// read with gh, else from file, the GitHub tools' issue_read answer.
func (env Env) claimedIssue(ctx context.Context, number int, repo Repo, file string) (*Obj, error) {
	var issue *Obj
	if !handOff(env.Door) {
		read, err := fetchIssue(gitHub{env.Door, repo, ctx}, number, false)
		if err != nil {
			return nil, err
		}
		issue = read.Record()
	} else if file != "" {
		var err error
		if issue, err = issueAnswer(file); err != nil {
			return nil, err
		}
	} else {
		return nil, refuse("claim: gh is not usable, so it cannot read #%d: save your GitHub tools' issue_read (method get) answer of it to a file and pass --issue-body <file> (%s)", number, WithoutGh)
	}
	if (truthy(issue.Get("number")) && Int(issue.Get("number")) != number) || !truthy(issue.Get("title")) {
		return nil, refuse("claim: the issue read is not #%d: give issue_read's answer of it", number)
	}
	return issue, nil
}

func runClaim(ctx context.Context, env Env, a Args) (int, error) {
	number, err := positiveIssue(a.Pos("issue"))
	if err != nil {
		return 0, err
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	issue, err := env.claimedIssue(ctx, number, repo, a.Str("issue-body"))
	if err != nil {
		return 0, err
	}
	delivered, err := env.deliveredCount(ctx, repo, a.Str("delivered"), "claim")
	if err != nil {
		return 0, err
	}
	if err := refuseLongQueue(env.Root, number, delivered); err != nil {
		return 0, err
	}
	branch := a.Str("branch") // the branch the worker's session works on; the claim is the one place it is named
	if branch == "" {
		branch = Str(issue.Get("title"))
	}
	commit, err := env.newestIntegrationCommit(ctx)
	if err != nil {
		return 0, err
	}
	remote, comment, posted, err := env.claimIssue(ctx, number, repo, branch, commit, !hasLabel(issue, []string{InProgressLabel}))
	if err != nil {
		return 0, err
	}
	if err := recordClaimHere(env.Root, number, remote, branch, commit, comment); err != nil {
		return 0, err
	}
	if !posted {
		step, err := env.claimStep(repo, number, branch, commit)
		if err != nil {
			return 0, err
		}
		fmt.Fprintln(env.Stdout, Plan{Title: fmt.Sprintf("claim #%d", number), Steps: []Step{step}, Then: fmt.Sprintf("#%d is claimed by its branch", number)}.Text())
	}
	fmt.Fprintf(env.Stdout, "Claimed #%d: branch %s from %s, pushed to %s as its claim; the worker's session starts on it, and start #%d here takes this claim\n",
		number, branch, commit[:min(12, len(commit))], remote, number)
	return 0, nil
}

// positiveIssue is an issue number as argparse's int took it.
func positiveIssue(text string) (int, error) {
	if !isNumber(text) {
		return 0, refuse("argument issue: invalid int value: %s", pyRepr(text))
	}
	return Int(text), nil
}
