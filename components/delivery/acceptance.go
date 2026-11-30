// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"kern/v4/git"
	publiccheck "se/components/public-check"
)

// The one acceptance (work model "One acceptance"): whether a commit's tree is acceptable on the
// integration branch. Each check needs a passing verdict recorded on exactly its tree: the suite
// (`work_tickets.py suite`: se.toml `[tests] checks`, the complete suite and the suites beside it)
// and the public check unless se.toml turns it off. `deliver`, every `push`, the pre-push hook
// (`verified`), `integrate` and CI's `check` job (`accept`) ask it; nothing else decides it.

// The checks whose verdicts acceptance reads, as scripts/verdicts.py records them.
const (
	SuiteVerdict       = "suite"
	PublicCheckVerdict = "public-check"
	verdictStore       = "se-verdicts"
)

// commitOf is the commit name names in root; refused where it names none.
func commitOf(ctx context.Context, root, name string) (string, error) {
	out, err := git.Run(ctx, root, "rev-parse", "--verify", "--quiet", name+"^{commit}")
	if err != nil || strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("git rev-parse --verify --quiet %s^{commit} failed in %s: %s", name, root, gitDetail(err))
	}
	return strings.TrimSpace(out), nil
}

// treeOf is the tree of commit in root.
func treeOf(ctx context.Context, root, commit string) (string, error) {
	out, err := git.Run(ctx, root, "rev-parse", "--verify", "--quiet", commit+"^{tree}")
	if err != nil || strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("git rev-parse --verify --quiet %s^{tree} failed in %s: %s", commit, root, gitDetail(err))
	}
	return strings.TrimSpace(out), nil
}

// gitDetail is what a git error said, or that it said nothing.
func gitDetail(err error) string {
	if err == nil {
		return "no output"
	}
	return failureDetail(err)
}

// verdictPath is where check's verdict on tree is recorded: the repository's common git
// directory, so every worktree of it shares the verdicts.
func verdictPath(ctx context.Context, root, check, tree string) (string, error) {
	common, err := git.Run(ctx, root, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("git rev-parse --git-common-dir failed in %s: %s", root, gitDetail(err))
	}
	dir := strings.TrimSpace(common)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return filepath.Join(dir, verdictStore, check, tree+".json"), nil
}

// verdictRefusal is why commit may not be pushed for check, "" where a passing verdict is on its
// tree (verdicts.py `refusal`).
func verdictRefusal(ctx context.Context, root, check, commit, remedy string) (string, error) {
	tree, err := treeOf(ctx, root, commit)
	if err != nil {
		return "", err
	}
	path, err := verdictPath(ctx, root, check, tree)
	if err != nil {
		return "", err
	}
	state := "no verdict is recorded"
	if data, err := os.ReadFile(path); err == nil {
		var found map[string]any
		if json.Unmarshal(data, &found) == nil {
			if found["passed"] == true {
				return "", nil
			}
			state = "its recorded verdict is a failure"
		}
	}
	return fmt.Sprintf("%s: %s for commit %s (tree %s); nothing is pushed without a passing %s on exactly that tree. Remedy: %s",
		check, state, short(commit), short(tree), check, remedy), nil
}

// PublicCheckEnabled is se.toml `project.public_check`: whether pushes need se's check; on unless
// set false.
func PublicCheckEnabled(root string) (bool, error) {
	project, err := seTable(root, "project")
	if err != nil {
		return false, err
	}
	value, has := project["public_check"]
	if !has {
		return true, nil
	}
	on, ok := value.(bool)
	if !ok {
		return false, refuse("project.public_check in %s must be true or false; fix it", filepath.Join(root, "se.toml"))
	}
	return on, nil
}

// Acceptance is the one decision whether commit's tree is acceptable on the integration branch:
// why not, one line per check, or none.
func Acceptance(ctx context.Context, root, commit string) ([]string, error) {
	sha, err := commitOf(ctx, root, commit)
	if err != nil {
		return []string{fmt.Sprintf("cannot read the verdicts of %s: %v", commit, err)}, nil
	}
	checks := [][2]string{{SuiteVerdict, fmt.Sprintf("check out %s clean and run work_tickets.py suite --worktree <checkout> until it passes (deliver runs it), then push again; there is no other way past", short(sha))}}
	public, err := PublicCheckEnabled(root)
	if err != nil {
		return nil, err
	}
	if public {
		checks = append(checks, [2]string{PublicCheckVerdict, fmt.Sprintf("run se public-check --repo <checkout> --rev %s until it passes (deliver runs it), then push again", short(sha))})
	}
	var refusals []string
	for _, check := range checks {
		why, err := verdictRefusal(ctx, root, check[0], sha, check[1])
		if err != nil {
			return []string{fmt.Sprintf("cannot read the verdicts of %s: %v", sha, err)}, nil
		}
		if why != "" {
			refusals = append(refusals, why)
		}
	}
	return refusals, nil
}

// misses says whether acceptance's refusals name check.
func misses(refusals []string, check string) bool {
	for _, r := range refusals {
		if strings.HasPrefix(r, check+":") {
			return true
		}
	}
	return false
}

// refusePush is the refusal of a push of commit whose tree is not acceptable.
func refusePush(root, commit string, refusals []string) error {
	branch, err := IntegrationBranch(root)
	if err != nil {
		return err
	}
	lines := make([]string, len(refusals))
	for i, r := range refusals {
		lines[i] = "  " + r
	}
	return refuse("Refusing to push %s: its tree is not acceptable on the integration branch %s; nothing was pushed:\n%s",
		commit, branch, strings.Join(lines, "\n"))
}

// GuardPushedTree refuses a push of commit whose tree is not acceptable.
func GuardPushedTree(ctx context.Context, root, commit string) error {
	refusals, err := Acceptance(ctx, root, commit)
	if err != nil {
		return err
	}
	if len(refusals) > 0 {
		return refusePush(root, commit, refusals)
	}
	return nil
}

// RunAcceptance runs each check acceptance misses on HEAD, so its verdict is recorded on HEAD's
// tree, then refuses what still fails: `deliver` runs it after merging the newest integration
// branch, whose merge makes a tree no check has seen yet. A check that passed on exactly this tree
// runs no second time. The suite is `work_tickets.py suite`, SE's Python, and the public check the
// Go component's (`se public-check --rev`, components/public-check), run in this process; each
// records its verdict, and their output is the command's.
func RunAcceptance(ctx context.Context, root string, out *Feedback, stdout, stderr io.Writer) error {
	head, err := commitOf(ctx, root, "HEAD")
	if err != nil {
		return refuse("%v", err)
	}
	missing, err := Acceptance(ctx, root, head)
	if err != nil {
		return err
	}
	if misses(missing, SuiteVerdict) {
		out.Phase("acceptance: the suite on " + short(head))
		done := runProgram(ctx, Program{Argv: script("work_tickets.py", "suite", "--worktree", root), Dir: root, Stdout: stdout, Stderr: stderr})
		if done.Err != nil {
			return refuse("acceptance: work_tickets.py suite did not start: %v", done.Err)
		}
	}
	if misses(missing, PublicCheckVerdict) {
		out.Phase("acceptance: the public check on " + short(head))
		publicCheck(&publiccheck.Options{Repo: root, SE: SE(), Rev: head}, stdout)
	}
	return GuardPushedTree(ctx, root, head)
}

// publicCheck runs the public check as `se public-check` does, its exit code; a test replaces it.
var publicCheck = publiccheck.Main

func init() {
	add("accept", command{
		usage: "--worktree WORKTREE [--rev REV] [--run | --json]",
		doc: "say whether a commit's tree is acceptable on the integration branch, the one decision deliver, push, the pre-push hook, integrate and " +
			`CI's check job read (work model "One acceptance"): exit code 0 with one line, 1 naming each verdict it misses and its remedy`,
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, true)
			fs.String("rev", "HEAD", "the commit judged (default HEAD)")
			fs.Bool("run", false, "first run each check whose verdict it misses on HEAD, as deliver does")
			fs.Bool("json", false, `print {"refusals": [...]}, each verdict the tree misses with its remedy (none where it is accepted), exit code 0: integrate's and release's read`)
		},
		run: runAccept,
	})
	add("guard-push", command{
		usage: "--worktree WORKTREE [--integration] COMMIT",
		doc: "refuse a push of COMMIT whose tree is not acceptable on the integration branch, as push, integrate and release guard their pushes; " +
			"with --integration, a push of the integration branch itself, where a landing without CI lets the integrator's status stand in, " +
			"the line naming it printed: exit code 0, else 1 naming each verdict it misses",
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, true)
			fs.Bool("integration", false, "the push is of the integration branch itself")
		},
		run: runGuardPush,
	})
	add("delivered-tip", command{
		usage: "--worktree WORKTREE (--branch BRANCH --tip TIP | --restore JSON)",
		doc: "record TIP as the delivered commit of BRANCH, the record a later push of the branch is judged by (docs/fleet.md \"Late push\"), " +
			"printing the record it replaced as JSON (null for none); --restore puts a printed record back",
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, true)
			fs.String("branch", "", "the delivered branch")
			fs.String("tip", "", "its delivered commit")
			fs.String("restore", "", "a record delivered-tip printed, to put back")
		},
		run: runDeliveredTip,
	})
}

func runGuardPush(ctx context.Context, c *call) error {
	root, err := c.root("guard-push")
	if err != nil {
		return err
	}
	if c.fs.NArg() != 1 {
		return usage(c, "guard-push: the following arguments are required: COMMIT")
	}
	commit := c.fs.Arg(0)
	if !c.boolean("integration") {
		return GuardPushedTree(ctx, root, commit)
	}
	line, err := GuardIntegrationPush(ctx, root, commit, NewFeedback(c.stderr))
	if err == nil && line != "" {
		fmt.Fprintln(c.stdout, line)
	}
	return err
}

func runDeliveredTip(_ context.Context, c *call) error {
	root, err := c.root("delivered-tip")
	if err != nil {
		return err
	}
	work := filepath.Join(root, ".se", "work")
	if c.set("restore") {
		var before *Delivered
		if err := json.Unmarshal([]byte(c.str("restore")), &before); err != nil {
			return refuse("delivered-tip: --restore %q is no record delivered-tip printed: %v", c.str("restore"), err)
		}
		return RestoreDelivered(work, before)
	}
	if c.str("branch") == "" || c.str("tip") == "" {
		return usage(c, "delivered-tip: the following arguments are required: --branch and --tip, or --restore")
	}
	before, err := RecordDelivered(work, c.str("branch"), c.str("tip"))
	if err != nil {
		return err
	}
	data, _ := json.Marshal(before)
	fmt.Fprintln(c.stdout, string(data))
	return nil
}

func runAccept(ctx context.Context, c *call) error {
	root, err := c.root("accept")
	if err != nil {
		return err
	}
	rev := c.str("rev")
	branch, err := IntegrationBranch(root)
	if err != nil {
		return err
	}
	if c.boolean("run") {
		if rev != "HEAD" {
			return refuse("accept: --run runs the checks on the checkout, so it judges HEAD; drop --rev or check that commit out")
		}
		if err := RunAcceptance(ctx, root, NewFeedback(c.stderr), c.stdout, c.stderr); err != nil {
			return err
		}
	} else {
		refusals, err := Acceptance(ctx, root, rev)
		if err != nil {
			return err
		}
		if c.boolean("json") {
			data, _ := json.Marshal(map[string][]string{"refusals": append([]string{}, refusals...)})
			fmt.Fprintln(c.stdout, string(data))
			return nil
		}
		if len(refusals) > 0 {
			lines := make([]string, len(refusals))
			for i, r := range refusals {
				lines[i] = "  " + r
			}
			return refuse("Not accepted: %s's tree is not acceptable on the integration branch %s:\n%s", rev, branch, strings.Join(lines, "\n"))
		}
	}
	fmt.Fprintf(c.stdout, "Accepted: %s carries the verdicts the integration branch %s needs\n", rev, branch)
	return nil
}
