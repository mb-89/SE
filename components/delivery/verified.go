// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"kern/v4/git"
	"se/components/delegation"
)

// The pre-push hook's guard (`verified`) and the acceptance's own command (`accept`).

// work is the checkout's ticket folder, `.se/work`.
func work(root string) string { return filepath.Join(root, ".se", "work") }

// IntegratedAt is the remote integration branch (`<remote>/<integration branch>`) that already
// holds commit, "" where none does: a branch pushed there, a claim, publishes no commit that did
// not pass its landing's acceptance.
func IntegratedAt(ctx context.Context, root, commit string) (string, error) {
	branch, err := IntegrationBranch(root)
	if err != nil {
		return "", err
	}
	remotes, err := git.Run(ctx, root, "remote")
	if err != nil {
		return "", nil
	}
	for _, remote := range strings.Fields(remotes) {
		if _, err := git.Run(ctx, root, "merge-base", "--is-ancestor", commit, "refs/remotes/"+remote+"/"+branch); err == nil {
			return remote + "/" + branch, nil
		}
	}
	return "", nil
}

// landingWithoutCI says whether a landing from rev (the integration branch it starts from) lands on
// the integrator's status, not CI's check (docs/tests.md "Landing without CI"): se.toml at rev sets
// `[tests] ci = false`, which forces it, or this session's recorded CI probe found that no runner
// takes the repository's jobs (recordedProbe; the pre-push gate reads the record only, as
// scripts/work_tickets.py `landing_without_ci(probe=False)` does). A malformed `[tests]` setting
// says no: the local verdicts decide.
func landingWithoutCI(ctx context.Context, root, rev string) bool {
	tests := map[string]any{}
	if text, err := git.Run(ctx, root, "show", rev+":se.toml"); err == nil {
		doc := map[string]any{}
		if toml.Unmarshal([]byte(text), &doc) != nil {
			return false
		}
		if table, ok := doc["tests"].(map[string]any); ok {
			tests = table
		}
	}
	if integrator, has := tests["integrator"]; has {
		if name, ok := integrator.(string); !ok || strings.TrimSpace(name) == "" {
			return false
		}
	}
	if ci, has := tests["ci"]; has {
		on, ok := ci.(bool)
		if !ok {
			return false
		}
		if !on {
			return true
		}
	}
	found, ok := recordedProbe(root)
	return ok && !found
}

// probeRecord is where scripts/ci_trust.py records this session's CI probe (`PROBE_RECORD`), and
// sessionVariables name the session it was recorded in (`SESSION_VARIABLES`).
var (
	probeRecord      = filepath.Join(".se", ".runtime", "ci-probe.json")
	sessionVariables = []string{"SE_SESSION", "CLAUDE_CODE_SESSION_ID"}
)

// recordedProbe is this session's recorded CI probe: whether cloud CI runs, and whether the record
// says so at all (ci_trust.py `read_record`): none where no record is this session's, where no
// session is known, or where the probe decided nothing.
func recordedProbe(root string) (ci bool, decided bool) {
	session := ""
	for _, name := range sessionVariables {
		if value := os.Getenv(name); value != "" {
			session = value
			break
		}
	}
	if session == "" {
		return false, false
	}
	data, err := os.ReadFile(filepath.Join(root, probeRecord))
	if err != nil {
		return false, false
	}
	var record struct {
		CI      any    `json:"ci"`
		Session string `json:"session"`
	}
	if json.Unmarshal(data, &record) != nil || record.Session != session {
		return false, false
	}
	ci, decided = record.CI.(bool)
	return ci, decided
}

// GuardIntegrationPush is GuardPushedTree for a push of the integration branch itself. Where a
// landing from the commit's first parent lands without CI (landingWithoutCI), the integrator's
// status, accepted on the commit or on the head of the pull request that landed it, stands in for
// missing local verdicts: the line naming it. "" where the local verdicts passed; with CI no
// status is read.
func GuardIntegrationPush(ctx context.Context, root, commit string, out *Feedback) (string, error) {
	refusals, err := Acceptance(ctx, root, commit)
	if err != nil || len(refusals) == 0 {
		return "", err
	}
	if !landingWithoutCI(ctx, root, commit+"^") {
		return "", refusePush(root, commit, refusals)
	}
	why, err := statusOnPushed(ctx, root, commit, out)
	if err != nil {
		return "", refusePush(root, commit, append(refusals, err.Error()))
	}
	return fmt.Sprintf("Verified: %s carries %s", short(commit), why), nil
}

// statusOnPushed is why the integrator's status accepts commit for the integration branch: its
// own, or that of the head of the pull request that landed it, for exactly its tree and suite
// hash. The statuses are GitHub's, read through gh; the judgment is scripts/ci_trust.py's, which
// also writes them at a landing without CI.
func statusOnPushed(ctx context.Context, root, commit string, out *Feedback) (string, error) {
	remote := RemoteRepo(ctx, root, "origin")
	if remote == "" || !GhUsable(ctx, out) {
		return "", fmt.Errorf("the integrator's status se integrator verdict could not be read: gh is not signed in or origin is missing")
	}
	sha, err := commitOf(ctx, root, commit)
	if err != nil {
		return "", err
	}
	door := GitHub{Root: root, Repo: remote}
	merged, err := door.MergedHeads(ctx, out, sha)
	if err != nil {
		return "", err
	}
	heads := map[string][]any{}
	var order []string
	for _, head := range append([]string{sha}, merged...) {
		if _, seen := heads[head]; seen {
			continue
		}
		statuses, err := door.Statuses(ctx, out, head)
		if err != nil {
			return "", err
		}
		heads[head], order = statuses, append(order, head)
	}
	// JSON keeps no order of an object's keys, so the heads go as ordered pairs.
	var stdin strings.Builder
	stdin.WriteString("{")
	for i, head := range order {
		key, _ := json.Marshal(head)
		value, _ := json.Marshal(heads[head])
		if i > 0 {
			stdin.WriteString(",")
		}
		stdin.Write(key)
		stdin.WriteString(":")
		stdin.Write(value)
	}
	stdin.WriteString("}")
	owner, _, _ := strings.Cut(slug(remote), "/")
	done := runProgram(ctx, Program{Argv: script("ci_trust.py", "accepts", "--worktree", root, "--commit", sha, "--owner", owner),
		Dir: root, Stdin: []byte(stdin.String())})
	if done.Code != 0 {
		return "", fmt.Errorf("ci_trust.py accepts: %s", done.detail())
	}
	var judged struct {
		Accepted bool   `json:"accepted"`
		Why      string `json:"why"`
	}
	if err := json.Unmarshal([]byte(done.Stdout), &judged); err != nil {
		return "", fmt.Errorf("ci_trust.py accepts answered no JSON: %v", err)
	}
	if !judged.Accepted {
		return "", fmt.Errorf("%s", judged.Why)
	}
	return judged.Why, nil
}

func init() {
	add("verified", command{
		usage: "[--worktree WORKTREE] remote_ref commit",
		doc: "the pre-push hook's guard: require landing acceptance for the integration and landing branches, and the public check for work branches. " +
			"A push of the delivered work branch at another " +
			`commit than its delivered tip prints the late-push line, or with se.toml [deliver] late_push = "refuse" is refused (docs/fleet.md "Late push")`,
		flags: func(fs *flag.FlagSet) { worktreeFlag(fs, false) },
		run:   runVerified,
	})
}

func runVerified(ctx context.Context, c *call) error {
	root, err := c.root("verified")
	if err != nil {
		return err
	}
	if c.fs.NArg() != 2 {
		return usage(c, "verified: the arguments are remote_ref and commit")
	}
	remoteRef, commit := c.fs.Arg(0), c.fs.Arg(1)
	out := NewFeedback(c.stderr)
	named := commit
	if sha, err := git.Run(ctx, root, "rev-parse", "--verify", "--quiet", commit+"^{commit}"); err == nil && strings.TrimSpace(sha) != "" {
		named = strings.TrimSpace(sha)
	}
	mode, err := LateMode(root)
	if err != nil {
		return err
	}
	if said := LatePush(LoadDelivered(work(root)), remoteRef, named, mode); said != nil {
		if said.Refuse {
			return refuse("%s", strings.TrimPrefix(said.Line, "error: "))
		}
		fmt.Fprintln(c.stderr, said.Line)
	}
	branch, err := IntegrationBranch(root)
	if err != nil {
		return err
	}
	switch {
	case remoteRef == "refs/heads/"+branch:
		accepted, err := GuardIntegrationPush(ctx, root, commit, out)
		if err != nil {
			return err
		}
		if accepted == "" {
			accepted = fmt.Sprintf("Verified: %s carries the verdicts the integration branch needs", short(commit))
		}
		fmt.Fprintln(c.stdout, accepted)
	case strings.HasPrefix(remoteRef, "refs/heads/"):
		held, err := IntegratedAt(ctx, root, commit)
		if err != nil {
			return err
		}
		if held != "" {
			fmt.Fprintf(c.stdout, "Verified: %s is on %s, a claim's branch publishing no commit of its own\n", short(commit), held)
			return nil
		}
		guard := GuardPublication
		if strings.HasPrefix(remoteRef, "refs/heads/"+delegation.LandingPrefix) {
			guard = GuardPushedTree
		}
		if err := guard(ctx, root, commit); err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "Verified: %s passes its push checks\n", short(commit))
	}
	return nil
}
