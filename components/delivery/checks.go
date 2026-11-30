// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The check runs of a pull request's head, waited for as one background operation (`checks`): one
// line per poll, then each run's verdict with its URL.

// CheckPolls and CheckPollSeconds are how often and how long `checks` waits by default: an hour,
// as the suite's limit is minutes and a queued runner may add some.
const (
	CheckPolls       = 120
	CheckPollSeconds = 30
)

// passingConclusions are the conclusions of a check run that passed.
var passingConclusions = map[string]bool{"success": true, "skipped": true, "neutral": true}

// wait is how a poll waits; a test answers it at once.
var wait = func(d time.Duration) { time.Sleep(d) }

// checkoutKeys are the names a checkout is configured by: origin's URL, its folder and its
// repository's name.
func checkoutKeys(ctx context.Context, root string) []string {
	name := filepath.Base(root)
	repository := name
	if repo := RemoteRepo(ctx, root, "origin"); repo != "" {
		repository = repo[strings.LastIndex(repo, "/")+1:]
	}
	keys := []string{name, repository}
	if url := originURL(ctx, root); url != "" {
		keys = append([]string{url}, keys...)
	}
	return keys
}

// ResolveRepo is the explicit repository, else the tracker the machine-local config names for the
// checkout (`[trackers]`), else origin's.
func ResolveRepo(ctx context.Context, root, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	config, err := localConfig()
	if err != nil {
		return "", err
	}
	if trackers, ok := config["trackers"].(map[string]any); ok {
		for _, key := range checkoutKeys(ctx, root) {
			if value, ok := trackers[key].(string); ok && value != "" {
				return value, nil
			}
		}
	}
	if repo := RemoteRepo(ctx, root, "origin"); repo != "" {
		return repo, nil
	}
	return "", refuse("No repository: pass --repo [HOST/]OWNER/REPO, configure a tracker, or add a git remote origin")
}

// CheckRuns are the check runs on sha, the newest of each name, sorted by name.
func (g GitHub) CheckRuns(ctx context.Context, out *Feedback, sha string) ([]map[string]any, error) {
	v, err := g.API(ctx, out, "GET", "commits/"+sha+"/check-runs?per_page=100", nil)
	if err != nil {
		return nil, err
	}
	answer, _ := v.(map[string]any)
	list, _ := answer["check_runs"].([]any)
	newest := map[string]map[string]any{}
	for _, item := range list {
		run, _ := item.(map[string]any)
		name := text(run["name"])
		if old, ok := newest[name]; !ok || number(run["id"]) > number(old["id"]) {
			newest[name] = run
		}
	}
	names := make([]string, 0, len(newest))
	for name := range newest {
		names = append(names, name)
	}
	sort.Strings(names)
	runs := make([]map[string]any, len(names))
	for i, name := range names {
		runs[i] = newest[name]
	}
	return runs, nil
}

func number(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}

// WaitForChecks waits for the check runs on sha whose names start with one of prefixes (every run
// where none is given), one progress line per poll: 0 once every one passed, 1 at the first that
// concludes otherwise or where they do not finish within polls polls.
func WaitForChecks(ctx context.Context, door GitHub, sha string, prefixes []string, polls int, c *call) (int, error) {
	out := NewFeedback(c.stderr)
	for poll := 1; poll <= polls; poll++ {
		all, err := door.CheckRuns(ctx, out, sha)
		if err != nil {
			return 1, err
		}
		var runs, done, failed []map[string]any
		for _, run := range all {
			if len(prefixes) == 0 || hasPrefix(text(run["name"]), prefixes) {
				runs = append(runs, run)
			}
		}
		for _, run := range runs {
			if run["status"] == "completed" {
				done = append(done, run)
				if !passingConclusions[text(run["conclusion"])] {
					failed = append(failed, run)
				}
			}
		}
		if len(failed) > 0 {
			for _, run := range failed {
				fmt.Fprintf(c.stdout, "checks: %s concluded %s (%s)\n", pyStr(run["name"]), pyStr(run["conclusion"]), pyStr(run["html_url"]))
			}
			fmt.Fprintf(c.stdout, "checks: failed on %s\n", short(sha))
			return 1, nil
		}
		if len(runs) > 0 && len(done) == len(runs) {
			for _, run := range runs {
				fmt.Fprintf(c.stdout, "checks: %s %s (%s)\n", pyStr(run["name"]), pyStr(run["conclusion"]), pyStr(run["html_url"]))
			}
			fmt.Fprintf(c.stdout, "checks: passed on %s, %d check run(s)\n", short(sha), len(runs))
			return 0, nil
		}
		var waiting []string
		for _, run := range runs {
			if run["status"] != "completed" {
				waiting = append(waiting, pyStr(run["name"]))
			}
		}
		named := strings.Join(waiting, ", ")
		if named == "" {
			named = "none started"
		}
		fmt.Fprintf(c.stdout, "checks: %d of %d done on %s (poll %d/%d); waiting %d s for %s\n", len(done), len(runs), short(sha), poll, polls, CheckPollSeconds, named)
		wait(CheckPollSeconds * time.Second)
	}
	fmt.Fprintf(c.stdout, "checks: not finished on %s within %d polls\n", short(sha), polls)
	return 1, nil
}

func hasPrefix(name string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// pyStr is a JSON value as Python's f-string writes it: None for null.
func pyStr(v any) string {
	if v == nil {
		return "None"
	}
	return text(v)
}

// many is a repeatable flag.
type many []string

func (m *many) String() string     { return strings.Join(*m, ",") }
func (m *many) Set(v string) error { *m = append(*m, v); return nil }

// errExit is a command's exit code of its own, said already.
type errExit int

func (e errExit) Error() string { return fmt.Sprintf("exit code %d", int(e)) }

func init() {
	add("checks", command{
		usage: "--worktree WORKTREE [--name PREFIX] [--polls POLLS] [--repo REPO] pull_request",
		doc:   "wait for a pull request's check runs as one background operation: one line per poll, then each run's verdict with its URL; exit code 0 once every run passed, 1 at the first that failed or when they do not finish in time",
		flags: func(fs *flag.FlagSet) {
			worktreeFlag(fs, true)
			fs.Var(&many{}, "name", "only the check runs whose names start with it, repeatable (default: every run)")
			fs.Int("polls", CheckPolls, fmt.Sprintf("the polls to wait, %d s apart (default %d)", CheckPollSeconds, CheckPolls))
			fs.String("repo", "", "[HOST/]OWNER/REPO; default: argument, [trackers], then origin")
		},
		run: func(ctx context.Context, c *call) error {
			root, err := c.root("checks")
			if err != nil {
				return err
			}
			if c.fs.NArg() != 1 {
				return usage(c, "checks: the argument pull_request is required")
			}
			pull, err := strconv.Atoi(c.fs.Arg(0))
			if err != nil || pull < 1 {
				return usage(c, "checks: argument pull_request: invalid int value: %q", c.fs.Arg(0))
			}
			polls := c.fs.Lookup("polls").Value.(flag.Getter).Get().(int)
			if polls < 1 {
				return usage(c, "checks: argument --polls: %d is not a positive integer", polls)
			}
			repo, err := ResolveRepo(ctx, root, c.str("repo"))
			if err != nil {
				return err
			}
			door := GitHub{Root: root, Repo: repo}
			v, err := door.API(ctx, NewFeedback(c.stderr), "GET", fmt.Sprintf("pulls/%d", pull), nil)
			if err != nil {
				return err
			}
			read, _ := v.(map[string]any)
			head, _ := read["head"].(map[string]any)
			sha := text(head["sha"])
			if sha == "" {
				return refuse("checks: pull request #%d names no head commit", pull)
			}
			code, err := WaitForChecks(ctx, door, sha, []string(*c.fs.Lookup("name").Value.(*many)), polls, c)
			if err != nil {
				return err
			}
			if code != 0 {
				return errExit(code)
			}
			return nil
		},
	})
}
