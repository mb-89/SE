// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"kern/v4/git"
	"se/components/delegation"
	publiccheck "se/components/public-check"
)

// Landing acceptance requires the selected suite and the public check on exactly the tree.
// Work-branch publication requires the public check; it is not acceptance for landing.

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

// gitDetail is what a git error said, or that it said nothing.
func gitDetail(err error) string {
	if err == nil {
		return "no output"
	}
	return failureDetail(err)
}

// The local caches of resolved versions (docs/modules.md "The lock"): se.lock's components,
// uv.lock's Python packages (verdicts.py COMPONENT_CACHE, PYTHON_CACHE).
const (
	componentCache = "se.lock"
	pythonCache    = "uv.lock"
)

// ResolvedVersions are the versions root's caches resolved, `component <name>` from se.lock and
// `python <name>` from uv.lock, each its version; empty where neither exists; an unreadable cache
// is refused, naming it (verdicts.py `resolved_versions`). The suite's verdict is keyed by them too.
func ResolvedVersions(root string) (map[string]string, error) {
	found := map[string]string{}
	for _, cache := range [][2]string{{componentCache, "component"}, {pythonCache, "python"}} {
		path := filepath.Join(root, cache[0])
		doc, exists, err := readTOML(path)
		if !exists {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: unreadable (%v); remove it and run the suite again", path, err)
		}
		add := func(name, version any) {
			n, _ := name.(string)
			if v := versionText(version); n != "" && v != "" {
				found[cache[1]+" "+n] = v
			}
		}
		if cache[1] == "component" {
			components, _ := doc["components"].(map[string]any)
			for name, entry := range components {
				if e, ok := entry.(map[string]any); ok {
					add(name, e["version"])
				}
			}
			continue
		}
		packages, _ := doc["package"].([]any)
		for _, entry := range packages {
			if e, ok := entry.(map[string]any); ok {
				add(e["name"], e["version"])
			}
		}
	}
	return found, nil
}

// versionText is a cache's version as Python's str() writes it; "" for none.
func versionText(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(v)
	}
}

// verdictKey is a verdict's file name without .json: the tree, and the digest of the resolved
// versions where there are any, as json.dumps(resolved, sort_keys=True) writes them (verdicts.py `key`).
func verdictKey(tree string, resolved map[string]string) string {
	if len(resolved) == 0 {
		return tree
	}
	names := make([]string, 0, len(resolved))
	for name := range resolved {
		names = append(names, name)
	}
	sort.Strings(names)
	ordered := delegation.O()
	for _, name := range names {
		ordered.Set(name, resolved[name])
	}
	sum := sha256.Sum256([]byte(pyDumps(ordered, false)))
	return tree + "-" + hex.EncodeToString(sum[:])[:16]
}

// verdictRefusal is why commit may not be pushed for check, "" where a passing verdict is on its
// tree (verdicts.py `refusal`).
func verdictRefusal(dir, check, commit, tree, remedy string, resolved map[string]string) (string, error) {
	path := filepath.Join(dir, verdictStore, check, verdictKey(tree, resolved)+".json")
	state := "no verdict is recorded"
	if data, err := os.ReadFile(path); err == nil {
		var found map[string]any
		if json.Unmarshal(data, &found) == nil {
			if found["passed"] == true {
				return "", nil
			}
			state = "its recorded verdict is a failure"
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	versions := ""
	if len(resolved) > 0 {
		versions = " with the versions the local caches resolve now"
	}
	return fmt.Sprintf("%s: %s for commit %s (tree %s)%s; nothing is pushed without a passing %s on exactly that tree. Remedy: %s",
		check, state, short(commit), short(tree), versions, check, remedy), nil
}

// verdictInputs reads the commit, its tree and the shared verdict store in one Git call.
func verdictInputs(ctx context.Context, root, commit string) (sha, tree, dir string, err error) {
	if strings.HasPrefix(commit, "-") {
		return "", "", "", fmt.Errorf("invalid commit %q", commit)
	}
	out, err := git.Run(ctx, root, "rev-parse", "--git-common-dir", commit+"^{commit}", commit+"^{tree}")
	if err != nil {
		return "", "", "", fmt.Errorf("git rev-parse failed in %s: %s", root, gitDetail(err))
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || strings.TrimSpace(lines[0]) == "" || strings.TrimSpace(lines[1]) == "" || strings.TrimSpace(lines[2]) == "" {
		return "", "", "", fmt.Errorf("git rev-parse returned incomplete verdict inputs in %s", root)
	}
	for _, line := range lines[1:] {
		id := strings.TrimSpace(line)
		if len(id) != 40 && len(id) != 64 {
			return "", "", "", fmt.Errorf("git rev-parse returned an invalid object ID in %s", root)
		}
		if _, err := hex.DecodeString(id); err != nil {
			return "", "", "", fmt.Errorf("git rev-parse returned an invalid object ID in %s", root)
		}
	}
	dir = strings.TrimSpace(lines[0])
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return strings.TrimSpace(lines[1]), strings.TrimSpace(lines[2]), dir, nil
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
	return acceptance(ctx, root, commit, true)
}

// Publication checks a work branch before it opens a pull request; landing checks the suite.
func Publication(ctx context.Context, root, commit string) ([]string, error) {
	return acceptance(ctx, root, commit, false)
}

func acceptance(ctx context.Context, root, commit string, suiteRequired bool) ([]string, error) {
	sha, tree, dir, err := verdictInputs(ctx, root, commit)
	if err != nil {
		return []string{fmt.Sprintf("cannot read the verdicts of %s: %v", commit, err)}, nil
	}
	var checks [][2]string
	if suiteRequired {
		checks = append(checks, [2]string{SuiteVerdict, fmt.Sprintf("docs/tests.md \"Selected runs\": check out %s clean and run %s, then push again", short(sha), SuiteCommand(root))})
	}
	public, err := PublicCheckEnabled(root)
	if err != nil {
		return nil, err
	}
	if public {
		checks = append(checks, [2]string{PublicCheckVerdict, fmt.Sprintf("run se public-check --repo <checkout> --rev %s until it passes (deliver runs it where it misses), then push again", short(sha))})
	}
	var resolved map[string]string
	if suiteRequired {
		resolved, err = ResolvedVersions(root)
		if err != nil {
			return []string{fmt.Sprintf("cannot read the verdicts of %s: %v", sha, err)}, nil
		}
		if line := leaseLineForTree(ctx, root, tree); line != "" {
			fmt.Fprintf(leaseLog, "%s: the suite takes the owner's lease; the public check does not\n", line)
			checks = checks[1:]
		}
	}
	var refusals []string
	for _, check := range checks {
		versions := map[string]string(nil)
		if check[0] == SuiteVerdict {
			versions = resolved // the suite's verdict alone is keyed by the versions it resolved
		}
		why, err := verdictRefusal(dir, check[0], sha, tree, check[1], versions)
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

// SuiteCommand is the one command that records the suite's verdict on the checkout at root.
func SuiteCommand(root string) string {
	quote := func(path string) string {
		if runtime.GOOS == "windows" {
			return `"` + path + `"`
		}
		return "'" + strings.ReplaceAll(path, "'", `'"'"'`) + "'"
	}
	return "uv run --no-project python " + quote(filepath.Join(SE(), "scripts", "work_tickets.py")) +
		" suite --worktree " + quote(root)
}

// RequireSuiteVerdict refuses at once where HEAD's tree carries no passing suite verdict: deliver
// never runs the suite, so a push takes seconds, and its refusal names the one command to run.
func RequireSuiteVerdict(ctx context.Context, root string) error {
	refusals, err := Acceptance(ctx, root, "HEAD")
	if err != nil {
		return err
	}
	for _, r := range refusals {
		if strings.HasPrefix(r, SuiteVerdict+":") || strings.HasPrefix(r, "cannot read the verdicts") {
			return refuse("deliver runs no suite, and HEAD has no passing suite verdict on its exact tree; nothing was pushed:\n  %s\n"+
				"Run %s (it shows each piece as it ends), then deliver again", r, SuiteCommand(root))
		}
	}
	return nil
}

// requireSuite is deliver's suite check, RequireSuiteVerdict; a test replaces it.
var requireSuite = RequireSuiteVerdict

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

// GuardPublication checks the public check without treating publication as landing acceptance.
func GuardPublication(ctx context.Context, root, commit string) error {
	refusals, err := Publication(ctx, root, commit)
	if err != nil {
		return err
	}
	if len(refusals) > 0 {
		return refuse("publication of %s is refused; nothing was pushed:\n  %s",
			commit, strings.Join(refusals, "\n  "))
	}
	return nil
}

// RunAcceptance runs each check acceptance misses on HEAD, so its verdict is recorded on HEAD's
// tree, then refuses what still fails. A check that passed on exactly this tree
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
	if err := runDeliveryAcceptance(ctx, root, out, stdout); err != nil {
		return err
	}
	return GuardPushedTree(ctx, root, head)
}

// runDeliveryAcceptance can run the public check but never starts the suite.
func runDeliveryAcceptance(ctx context.Context, root string, out *Feedback, stdout io.Writer) error {
	head, err := commitOf(ctx, root, "HEAD")
	if err != nil {
		return refuse("%v", err)
	}
	missing, err := Publication(ctx, root, head)
	if err != nil {
		return err
	}
	for _, line := range missing {
		if strings.HasPrefix(line, "cannot read the verdicts") {
			return refuse("deliver cannot check publication; nothing was pushed:\n  %s", line)
		}
	}
	if misses(missing, PublicCheckVerdict) {
		out.Phase("publication: the public check on " + short(head))
		publicCheck(&publiccheck.Options{Repo: root, SE: SE(), Rev: head}, stdout)
	}
	return GuardPublication(ctx, root, head)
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
			fs.Bool("run", false, "first run each check whose verdict it misses on HEAD; deliver runs only the public check")
			fs.Bool("json", false, `print {"refusals": [...]}, each verdict the tree misses with its remedy (none where it is accepted), exit code 0: integrate's and release's read`)
		},
		run: runAccept,
	})
	add("guard-push", command{
		usage: "--worktree WORKTREE [--integration | --publication] COMMIT",
		doc: "refuse a push of COMMIT whose tree is not acceptable on the integration branch, as push, integrate and release guard their pushes; " +
			"with --integration, a push of the integration branch itself, where a landing without CI lets the integrator's status stand in, " +
			"the line naming it printed; with --publication check only the public check for a work branch: " +
			"exit code 0, else 1 naming each verdict it misses",
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, true)
			fs.Bool("integration", false, "the push is of the integration branch itself")
			fs.Bool("publication", false, "the push opens or updates a work pull request")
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
	if c.boolean("publication") {
		if c.boolean("integration") {
			return usage(c, "guard-push: --publication and --integration cannot be combined")
		}
		return GuardPublication(ctx, root, commit)
	}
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
