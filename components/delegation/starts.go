package delegation

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"kern/v4/cli"
	"kern/v4/git"
)

// The starts in Go, `se starts <command>`: start, claim, unclaim, ready, capacity, dispatch,
// turn-start and message write, the commands that start a worker on a work issue and read what may
// start. work_tickets.py keeps each as a route here (`starts_command`), so every prose caller's
// words still answer; its queue and a landing's next start ask them too. Their GitHub goes over
// REST through the Door, their git through kern's git door, and what Go has no port of yet
// (the checkout's sync, the field report check, the fleet's reads) through the gate.

// startSpecs declares each start's arguments as work_tickets.py's parser declared them.
var startSpecs = map[string]spec{
	"start": {[]string{"worktree:s!", "repo:s", "worktree-root:s", "no-create:b", "cloud-agent:s", "scope:c", "issue-body:s", "blockers:s", "running:s", "delivered:s"},
		[]string{"issue"}, "--worktree WORKTREE [--repo REPO] [--worktree-root WORKTREE_ROOT] [--no-create] [--cloud-agent CLOUD_AGENT] [--scope N[,N...]] [--issue-body FILE] [--blockers FILE] [--running FILE] [--delivered FILE] issue"},
	"box start": {[]string{"worktree:s!", "repo:s", "part:a", "box:s", "report-to:s", "worktree-root:s", "no-create:b", "cloud-agent:s"}, nil,
		"--worktree WORKTREE [--repo REPO] [--part PART]... [--box BRANCH] [--report-to SESSION] [--worktree-root WORKTREE_ROOT] [--no-create] [--cloud-agent CLOUD_AGENT]"},
	"box end":       {[]string{"worktree:s!", "repo:s", "box:s!"}, nil, "--worktree WORKTREE [--repo REPO] --box BRANCH"},
	"box sweep":     {[]string{"worktree:s!", "repo:s"}, nil, "--worktree WORKTREE [--repo REPO]"},
	"pull":          {[]string{"worktree:s", "repo:s", "box:s!", "json:b"}, nil, "[--worktree WORKTREE] [--repo REPO] --box BRANCH [--json]"},
	"claim":         {[]string{"worktree:s!", "repo:s", "issue-body:s", "branch:s", "delivered:s"}, []string{"issue"}, "--worktree WORKTREE [--repo REPO] [--issue-body FILE] [--branch NAME] [--delivered FILE] issue"},
	"unclaim":       {[]string{"worktree:s!", "repo:s"}, []string{"issue..."}, "--worktree WORKTREE [--repo REPO] issue [issue ...]"},
	"ready":         {[]string{"worktree:s", "repo:s", "all-repos:b", "claimed:s", "json:b"}, nil, "[--worktree WORKTREE] [--repo REPO] [--all-repos] [--claimed FILE] [--json]"},
	"capacity":      {[]string{"worktree:s", "repo:s", "all-repos:b", "json:b"}, nil, "[--worktree WORKTREE] [--repo REPO] [--all-repos] [--json]"},
	"dispatch":      {[]string{"worktree:s", "repo:s", "fire:b", "dry-run:b"}, nil, "[--worktree WORKTREE] [--repo REPO] [--fire | --dry-run]"},
	"turn-start":    {[]string{"worktree:s", "repo:s", "all-repos:b"}, nil, "[--worktree WORKTREE] [--repo REPO] [--all-repos]"},
	"queue-plan":    {[]string{"worktree:s", "repo:s", "all-repos:b"}, nil, "[--worktree WORKTREE] [--repo REPO] [--all-repos]"},
	"message write": {[]string{"fields-json:s", "fields:s"}, []string{"template"}, "template (--fields-json FIELDS_JSON | --fields FIELDS)"},
}

// StartCommands are the starts in the order the help lists them.
var StartCommands = []string{"start", "claim", "unclaim", "ready", "capacity", "dispatch", "turn-start", "queue-plan", "message write", "box start", "box end", "box sweep", "pull"}

// startHandlers run each start once its arguments parsed.
var startHandlers = map[string]func(ctx context.Context, env Env, a Args) (int, error){}

// RunStart runs one start with its arguments, as Run runs an issues command.
func RunStart(ctx context.Context, env Env, command string, words []string) int {
	a, err := parseIn("starts", startSpecs, StartCommands, command, words)
	if err != nil {
		fmt.Fprintln(env.Stderr, err)
		return 2
	}
	return runParsed(ctx, env, a, startHandlers[command], !strings.HasSuffix(startSpecs[command].flags[0], "!"))
}

// StartsVerb is the command line's door: `se starts <command> [arguments]`.
var StartsVerb = cli.Verb{
	Name:  "starts",
	Args:  "<command> [arguments]: " + strings.Join(StartCommands, ", "),
	Doc:   "start workers and read what may start: start, claim, unclaim, ready, capacity, dispatch, turn-start and message write (work_tickets.py's starts route here)",
	Lead:  true,
	Flags: declareStartWords,
	Exit:  "0 done, 1 refused or failed (turn-start: paused), 2 a usage error (turn-start: printed the plans)",
	Run:   runStartsVerb,
}

func declareStartWords(fs *flag.FlagSet) {
	seen := map[string]bool{"se": true}
	fs.Var(spoken{"se", &heard, false}, "se", "SE's checkout, whose templates and scripts the commands read")
	for _, command := range StartCommands {
		for _, f := range startSpecs[command].flags {
			name, kind, _ := strings.Cut(strings.TrimSuffix(f, "!"), ":")
			if seen[name] {
				continue
			}
			seen[name] = true
			fs.Var(spoken{name, &heard, kind == "b"}, name, "")
		}
	}
}

func runStartsVerb(c *cli.Call) int {
	command := c.Lead
	words := append(append([]string{}, heard...), c.Args()...)
	heard = nil
	if (command == "message" || command == "box") && len(c.Args()) > 0 {
		command = command + " " + c.Args()[0]
		words = append(append([]string{}, words[:len(words)-len(c.Args())]...), c.Args()[1:]...)
	}
	if _, ok := startSpecs[command]; !ok {
		fmt.Fprintf(c.Stderr, "%s starts: the commands are %s; not %q\n", c.Name, strings.Join(StartCommands, ", "), command)
		return 2
	}
	se, rest := seFlag(words)
	return RunStart(context.Background(), Env{SE: se, Stdout: c.Stdout, Stderr: c.Stderr}, command, rest)
}

// getenv is a variable of the command's environment.
func (env Env) getenv(name string) string {
	if env.Getenv != nil {
		return env.Getenv(name)
	}
	return os.Getenv(name)
}

// cores is how many cores the device has.
func (env Env) cores() int {
	if env.Cores != nil {
		return env.Cores()
	}
	return runtime.NumCPU()
}

// memoryMiB is the device's memory in MiB, false where it is not read.
func (env Env) memoryMiB() (int, bool) {
	if env.Memory != nil {
		return env.Memory()
	}
	return physicalMemoryMiB()
}

// reading announces a call to what (GitHub, the remote) before it is made, as feedback.py
// `reading` does: its words without the options that only shape its output, at most ten.
func (env Env) reading(what string, words []string) {
	if env.Stderr == nil {
		return
	}
	hidden := map[string]bool{"--json": true, "--jq": true, "--body-file": true, "--limit": true, "--template": true, "-q": true}
	var shown []string
	hide := false
	for _, w := range words {
		if hide || hidden[w] {
			hide = !hide
			continue
		}
		shown = append(shown, w)
	}
	more := ""
	if len(shown) > 10 {
		shown, more = shown[:10], " ..."
	}
	announcing.Lock()
	defer announcing.Unlock()
	fmt.Fprintf(env.Stderr, "Reading %s: %s%s\n", what, strings.Join(shown, " "), more)
}

// announcing serializes the announcements of reads, which concurrent reads (readyAndClaimed) make
// into one writer.
var announcing sync.Mutex

// ran is one git command's answer: its stdout, its stderr and its exit code.
type ran struct {
	out, errs string
	code      int
}

// detail is what a failed command said on stderr, or its exit code where it said nothing
// (work_tickets.py failure_detail).
func (r ran) detail() string {
	if text := strings.TrimSpace(r.errs); text != "" {
		return text
	}
	return "exit code " + itoa(r.code)
}

// ownGitEnvironment removes the variables that point git at another repository, so git reads the
// one its folder names (work_tickets.py own_git_environment).
var ownGitEnvironment = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR"}

// git runs one git command in dir through kern's git door, announcing those that read a remote.
func (env Env) git(ctx context.Context, dir string, args ...string) ran {
	return env.gitIn(ctx, dir, nil, args...)
}

// gitIn is git with variables laid over the environment, each NAME=value, a bare NAME removed.
func (env Env) gitIn(ctx context.Context, dir string, vars []string, args ...string) ran {
	switch args[0] {
	case "fetch", "ls-remote", "pull":
		env.reading("the remote", append([]string{"git"}, args...))
	}
	out, err := git.RunEnv(ctx, dir, vars, args...)
	if err == nil {
		return ran{out: out}
	}
	var failed *git.Error
	if errors.As(err, &failed) {
		return ran{out: out, errs: failed.Stderr, code: failed.Code}
	}
	return ran{out: out, errs: err.Error(), code: -1}
}

// checkedGit is git's stdout, refused where it fails (work_tickets.py checked_git).
func (env Env) checkedGit(ctx context.Context, dir string, args ...string) (string, error) {
	r := env.git(ctx, dir, args...)
	if r.code != 0 {
		text := strings.TrimSpace(r.errs)
		if text == "" {
			text = strings.TrimSpace(r.out)
		}
		if text == "" {
			text = "exit code " + itoa(r.code)
		}
		return "", refuse("git %s failed in %s: %s", strings.Join(args, " "), dir, text)
	}
	return r.out, nil
}

// sameRepo is whether found (`host/owner/name`) is the repository repo (`[host/]owner/name`) names:
// owner and name alike in any case, and the host where repo names one.
func sameRepo(found string, repo Repo) bool {
	a, b := strings.Split(strings.ToLower(found), "/"), strings.Split(strings.ToLower(string(repo)), "/")
	if len(a) < 2 || len(b) < 2 {
		return false
	}
	if a[len(a)-2] != b[len(b)-2] || a[len(a)-1] != b[len(b)-1] {
		return false
	}
	return len(b) < 3 || a[0] == b[0]
}

// namedRemoteRepo is `host/owner/name` of the checkout's remote name, "" without one.
func (env Env) namedRemoteRepo(ctx context.Context, name string) string {
	r := env.git(ctx, env.Root, "remote", "get-url", name)
	if r.code != 0 {
		return ""
	}
	return URLRepo(strings.TrimSpace(r.out))
}

// issueRemote is the remote that hosts the work issue's repository: the checkout's remote whose URL
// names it, origin first; where none does, that repository's URL on its host.
func (env Env) issueRemote(ctx context.Context, repo Repo) string {
	if origin := env.namedRemoteRepo(ctx, "origin"); origin != "" && sameRepo(origin, repo) {
		return "origin"
	}
	if listed := env.git(ctx, env.Root, "remote"); listed.code == 0 {
		for _, name := range strings.Fields(listed.out) {
			if name == "origin" {
				continue
			}
			if found := env.namedRemoteRepo(ctx, name); found != "" && sameRepo(found, repo) {
				return name
			}
		}
	}
	host := repo.Host()
	if host == "" {
		host = "github.com"
	}
	return "https://" + host + "/" + repo.Slug() + ".git"
}

// integrationBranch is se.toml's project.integration_branch, main without one.
func integrationBranch(root string) (string, error) {
	table, err := SeTable(root, "project")
	if err != nil {
		return "", err
	}
	v, ok := table["integration_branch"]
	if !ok {
		return "main", nil
	}
	s, isText := v.(string)
	if !isText || strings.TrimSpace(s) == "" {
		return "", refuse("project.integration_branch in %s must be a non-empty branch name; fix it or remove it to use main", seToml(root))
	}
	return strings.TrimSpace(s), nil
}

func seToml(root string) string { return filepath.Join(root, "se.toml") }

// mergedInto is whether commit ancestor is an ancestor of descendant and not that commit itself:
// asked of this checkout, and where it lacks either, after fetching both from remote by their ids.
func (env Env) mergedInto(ctx context.Context, remote, ancestor, descendant string) bool {
	if ancestor == descendant {
		return false
	}
	held := env.git(ctx, env.Root, "merge-base", "--is-ancestor", ancestor, descendant)
	if held.code != 0 && held.code != 1 {
		if env.git(ctx, env.Root, "fetch", "--no-write-fetch-head", remote, ancestor, descendant).code != 0 {
			return false
		}
		held = env.git(ctx, env.Root, "merge-base", "--is-ancestor", ancestor, descendant)
	}
	return held.code == 0
}

// claimTips is the issue's remote, and there the tips of branch and of the integration branch, ""
// where it is not there; refused where the remote cannot be read.
func (env Env) claimTips(ctx context.Context, repo Repo, branch string) (remote, tip, newest string, err error) {
	remote = env.issueRemote(ctx, repo)
	base, err := integrationBranch(env.Root)
	if err != nil {
		return "", "", "", err
	}
	listed := env.git(ctx, env.Root, "ls-remote", remote, "refs/heads/"+branch, "refs/heads/"+base)
	if listed.code != 0 {
		return "", "", "", refuse("Cannot read branch %s on %s: %s", branch, remote, listed.detail())
	}
	tips := map[string]string{}
	for _, line := range strings.Split(listed.out, "\n") {
		sha, name, _ := strings.Cut(line, "\t")
		if line != "" {
			tips[strings.TrimSpace(name)] = strings.TrimSpace(sha)
		}
	}
	return remote, tips["refs/heads/"+branch], tips["refs/heads/"+base], nil
}

// unusedClaim is the tip of branch on the issue's remote where it is an unused claim: no commit
// beyond the integration branch there and behind it; "" otherwise or where either cannot be read.
func (env Env) unusedClaim(ctx context.Context, repo Repo, branch string) string {
	remote, tip, newest, err := env.claimTips(ctx, repo, branch)
	if err != nil || tip == "" || newest == "" || !env.mergedInto(ctx, remote, tip, newest) {
		return ""
	}
	return tip
}

// localBranch is whether this checkout has a branch named branch.
func (env Env) localBranch(ctx context.Context, branch string) bool {
	return env.git(ctx, env.Root, "show-ref", "--verify", "--quiet", "refs/heads/"+branch).code == 0
}

// branchExists is whether branch exists here or on the remote that hosts the issue's repository.
func (env Env) branchExists(ctx context.Context, branch string, repo Repo) (bool, error) {
	if env.localBranch(ctx, branch) {
		return true, nil
	}
	if env.git(ctx, env.Root, "remote", "get-url", "origin").code != 0 {
		return false, nil
	}
	remote := env.git(ctx, env.Root, "ls-remote", env.issueRemote(ctx, repo), "refs/heads/"+branch)
	if remote.code != 0 {
		return false, refuse("Cannot check whether branch %s exists", branch)
	}
	return strings.TrimSpace(remote.out) != "", nil
}
