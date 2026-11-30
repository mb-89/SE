package delegation

import (
	"context"
	"fmt"
	"strings"

	"se/components/template"
)

// unclaim: undo the claims no worker took, such as the claims a landing in the cloud made before it
// started nothing there (work_tickets.py unclaim).

func init() { startHandlers["unclaim"] = runUnclaim }

// unclaimedMark opens unclaim's answer to a Started comment (templates/claim-undone.md).
const unclaimedMark = "Claim undone:"

// ClaimedBranch is the branch the claim of an issue with comments names: its Started comment that
// holds the claim, the oldest after the last `Claim undone:` answer, read as SE's checkout se's
// interface started-comment writes it (templates/started-comment.md); "" where it has none
// (work_tickets.py `claimed_branch`).
func ClaimedBranch(se string, comments []Comment) (string, error) {
	bodies := make([]string, len(comments))
	undone := -1
	for i, c := range comments {
		bodies[i] = strings.TrimLeftFunc(c.Body, isSpace)
		if strings.HasPrefix(bodies[i], unclaimedMark) {
			undone = i
		}
	}
	message := ""
	for _, body := range bodies[undone+1:] {
		if !strings.HasPrefix(body, "Started:") {
			continue
		}
		if message == "" {
			data, err := generatedInterface(se, "started-comment")
			if err != nil {
				return "", err
			}
			message = Str(data.Get("message"))
		}
		for _, line := range splitLines(body) {
			if found := template.FieldsOf(message, line); len(found) > 0 {
				return Str(found.Value("branch")), nil
			}
		}
	}
	return "", nil
}

// unclaim undoes work issue number's claim: its beat line removed, ready set where in-progress is,
// and its last Started comment answered once, each only where it is still to do; refused, changing
// nothing, where its branch on the issue's remote holds a commit beyond the integration branch, a
// worker's. The branch stays, an unused claim start takes. The line naming what it did.
func (env Env) unclaim(ctx context.Context, number int, repo Repo) (string, error) {
	g := gitHub{env.Door, repo, ctx}
	issue, err := fetchIssue(g, number, false)
	if err != nil {
		return "", err
	}
	branch := issue.Title
	remote, tip, newest, err := env.claimTips(ctx, repo, branch)
	if err != nil {
		return "", err
	}
	if tip != "" && tip != newest && !(newest != "" && env.mergedInto(ctx, remote, tip, newest)) {
		base, err := integrationBranch(env.Root)
		if err != nil {
			return "", err
		}
		return "", refuse("unclaim: #%d's branch %s on %s holds commits beyond %s, a worker's; its claim is not undone and nothing was changed", number, branch, remote, base)
	}
	var done []string
	if _, ok := beatOf(issue.Body); ok {
		if _, err := g.write("PATCH", "issues/"+itoa(number), O("body", withoutBeat(issue.Body))); err != nil {
			return "", err
		}
		done = append(done, "beat line removed")
	}
	if issue.LabelSet()[InProgressLabel] {
		if err := g.editLabels(number, []string{"ready"}, []string{InProgressLabel}); err != nil {
			return "", err
		}
		done = append(done, "ready again")
	}
	last := -1
	for i, c := range issue.Comments {
		if strings.HasPrefix(c.Body, "Started:") {
			last = i
		}
	}
	answered := false
	if last >= 0 {
		for _, c := range issue.Comments[last+1:] {
			answered = answered || strings.HasPrefix(c.Body, unclaimedMark)
		}
	}
	if last >= 0 && !answered {
		started := issue.Comments[last].URL
		if started == "" {
			started = "its Started comment"
		}
		message, err := interfaceMessage(env.SE, "claim-undone", O("started", started, "branch", branch))
		if err != nil {
			return "", err
		}
		if err := g.comment(number, message+"\n"); err != nil {
			return "", err
		}
		done = append(done, "Started comment answered")
	}
	what := "nothing left to undo"
	if len(done) > 0 {
		what = strings.Join(done, ", ")
	}
	return fmt.Sprintf("Unclaimed #%d: %s", number, what), nil
}

func runUnclaim(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	refused := false
	for _, number := range a.Ints("issue") { // checked numbers: argparse took each as int
		line, err := env.unclaim(ctx, number, repo)
		if err != nil { // gh's absence too: each issue names it, as work_tickets.py named it
			fmt.Fprintf(env.Stderr, "error: %s\n", strings.TrimSpace(err.Error()))
			refused = true
			continue
		}
		fmt.Fprintln(env.Stdout, line)
	}
	if refused {
		return 1, nil
	}
	return 0, nil
}
