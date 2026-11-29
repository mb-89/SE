package start

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"kern/git"
	"se/components/template"
)

// ReadTimeout bounds each network read of the refresh at start: the tags and the tag's fetch.
const ReadTimeout = 15 * time.Second

// TrialTimeout bounds the trial start of the release a refresh moves to.
const TrialTimeout = 60 * time.Second

// TrackedBranch is the branch a checkout that is no development checkout may be on.
const TrackedBranch = "main"

// Version is MAJOR.MINOR.PATCH.
type Version [3]int

var versionText = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// ParseVersion reads MAJOR.MINOR.PATCH, as se_modules.py `parse_version`.
func ParseVersion(text string) (Version, bool) {
	m := versionText.FindStringSubmatch(text)
	if m == nil {
		return Version{}, false
	}
	var v Version
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

func (v Version) less(o Version) bool {
	for i := range v {
		if v[i] != o[i] {
			return v[i] < o[i]
		}
	}
	return false
}

// CheckoutVersion is `[project] version` of the se.toml in checkout: ok false where it sets none,
// an error where it cannot be read or is no MAJOR.MINOR.PATCH (se_modules.py `checkout_version`).
func CheckoutVersion(checkout string) (Version, bool, error) {
	manifest := filepath.Join(checkout, "se.toml")
	data, err := os.ReadFile(manifest)
	if errors.Is(err, os.ErrNotExist) {
		return Version{}, false, nil
	}
	if err != nil {
		return Version{}, false, err
	}
	var found struct {
		Project map[string]any `toml:"project"`
	}
	if err := toml.Unmarshal(data, &found); err != nil {
		return Version{}, false, fmt.Errorf("%s: %v", manifest, err)
	}
	value, has := found.Project["version"]
	if !has {
		return Version{}, false, nil
	}
	text, _ := value.(string)
	v, ok := ParseVersion(text)
	if !ok {
		return Version{}, false, fmt.Errorf(`%s: version %q is not MAJOR.MINOR.PATCH; set version = "MAJOR.MINOR.PATCH" under [project] (docs/settings.md "Project settings")`, manifest, fmt.Sprint(value))
	}
	return v, true, nil
}

// RemoteTags is the MAJOR.MINOR.PATCH tags (`v<version>`) of the repository at url, in one read
// that fetches nothing.
func RemoteTags(ctx context.Context, dir, url string) ([]Version, error) {
	ctx, cancel := context.WithTimeout(ctx, ReadTimeout)
	defer cancel()
	out, err := git.RunEnv(ctx, dir, noPrompt, "ls-remote", "--tags", "--refs", url)
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("cannot reach %s: it took over %s", url, ReadTimeout)
		}
		return nil, fmt.Errorf("cannot reach %s: %s", url, lastLine(err, "git ls-remote failed"))
	}
	var found []Version
	for _, line := range lines(out) {
		if _, tag, ok := strings.Cut(line, "refs/tags/v"); ok {
			if v, ok := ParseVersion(tag); ok {
				found = append(found, v)
			}
		}
	}
	return found, nil
}

// noPrompt keeps git from asking for a login: a read that needs one fails at once.
var noPrompt = []string{"GIT_TERMINAL_PROMPT=0"}

// lastLine is the last line git said on its standard error, else fallback.
func lastLine(err error, fallback string) string {
	var failed *git.Error
	if errors.As(err, &failed) {
		if said := lines(strings.TrimSpace(failed.Stderr)); len(said) > 0 {
			return said[len(said)-1]
		}
	}
	return fallback
}

// tail is what git said where a command failed, its last 300 characters.
func tail(err error) string {
	var failed *git.Error
	if errors.As(err, &failed) {
		said := strings.TrimSpace(failed.Stderr)
		if len(said) > 300 {
			said = said[len(said)-300:]
		}
		if said != "" {
			return said
		}
		return "exit code " + strconv.Itoa(failed.Code)
	}
	return err.Error()
}

func dirty(ctx context.Context, repo string) (bool, error) {
	out, err := git.Run(ctx, repo, "status", "--porcelain", "--untracked-files=no")
	return strings.TrimSpace(out) != "", err
}

// Development says whether seRoot is a checkout someone works in: local changes, a branch other
// than main, or commits that no remote branch and no tag holds. A clone a refresh moved to a tag
// is none of these.
func Development(ctx context.Context, seRoot string) bool {
	if changed, err := dirty(ctx, seRoot); err != nil || changed {
		return true
	}
	branch, err := git.Run(ctx, seRoot, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return true
	}
	if b := strings.TrimSpace(branch); b != "HEAD" && b != TrackedBranch {
		return true
	}
	own, err := git.Run(ctx, seRoot, "rev-list", "--count", "HEAD", "--not", "--remotes", "--tags")
	return err != nil || strings.TrimSpace(own) != "0"
}

// StartRefresh is the refresh at the session's start (docs/start.md "Start and refresh"): it
// moves an installed SE that is a git checkout (the cloud's setup-script clone) at seRoot to the
// latest release of its major, in one read of its origin's tags and one fetch, so the start runs
// the moved tree. It answers the line to show and whether SE moved; it fails open, every failure
// a line saying the session starts with the SE it has. It leaves alone what the start cannot move
// in place: a development checkout, the session's own working tree root, a local path, a copy
// without a git checkout or an origin (refresh updates it). Its trial start runs the moved
// release's start through run.
func StartRefresh(ctx context.Context, seRoot, root string, run Run) (string, bool) {
	version, ok, err := CheckoutVersion(seRoot)
	ok = ok && err == nil // a version SE cannot read is none: nothing to move from
	stays := "this session starts with SE none"
	if ok {
		stays = "this session starts with SE " + version.String()
	}
	paths, err := template.LocalPaths()
	if err != nil {
		return "SE: no refresh at start, " + stays + ": " + err.Error(), false
	}
	if !ok || (paths["se"] != "" && same(paths["se"], seRoot)) || !exists(filepath.Join(seRoot, ".git")) ||
		(root != "" && same(root, seRoot)) {
		return "", false
	}
	origin, err := git.Run(ctx, seRoot, "remote", "get-url", "origin")
	url := strings.TrimSpace(origin)
	if err != nil || url == "" || Development(ctx, seRoot) {
		return "", false
	}
	versions, err := RemoteTags(ctx, seRoot, url)
	if err != nil {
		return "SE: no refresh at start, " + stays + ": " + err.Error(), false
	}
	next := Version{version[0] + 1, 0, 0}
	var due *Version
	for _, v := range versions {
		if version.less(v) && v.less(next) && (due == nil || due.less(v)) {
			found := v
			due = &found
		}
	}
	if due == nil {
		return "", false
	}
	if err := RefreshSE(ctx, seRoot, root, *due, run, ReadTimeout); err != nil {
		return "SE: no refresh at start to " + due.String() + ", " + stays + ": " + err.Error(), false
	}
	return fmt.Sprintf("SE: %s -> %s, refreshed at this start (%s)", version, *due, filepath.ToSlash(seRoot)), true
}

// RefreshSE brings the se checkout at seRoot to the tag v<version>, after that release started
// in a trial worktree; a detached checkout moves to it, a branch only by fast-forward. fetch bounds
// the tag's fetch; 0 bounds it not.
func RefreshSE(ctx context.Context, seRoot, root string, version Version, run Run, fetch time.Duration) error {
	tag := "v" + version.String()
	if changed, err := dirty(ctx, seRoot); err != nil {
		return err
	} else if changed {
		return fmt.Errorf("the se checkout %s has local changes; commit or discard them", seRoot)
	}
	fetched, cancel := ctx, context.CancelFunc(func() {})
	if fetch > 0 {
		fetched, cancel = context.WithTimeout(ctx, fetch)
	}
	_, err := git.RunEnv(fetched, seRoot, noPrompt, "fetch", "--quiet", "origin", "refs/tags/"+tag+":refs/tags/"+tag)
	timedOut := fetched.Err() != nil
	cancel()
	if err != nil {
		if timedOut {
			return fmt.Errorf("fetching %s took over %g s", tag, fetch.Seconds())
		}
		return fmt.Errorf("fetching %s failed: %s", tag, tail(err))
	}
	sha, err := git.Run(ctx, seRoot, "rev-parse", "--verify", "refs/tags/"+tag+"^{commit}")
	if err != nil {
		return err
	}
	sha = strings.TrimSpace(sha)
	if err := trial(ctx, seRoot, root, sha, version, run); err != nil {
		return err
	}
	branch, err := git.Run(ctx, seRoot, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return err
	}
	if b := strings.TrimSpace(branch); b == "HEAD" {
		_, err = git.Run(ctx, seRoot, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", sha)
		return err
	} else if _, err := git.Run(ctx, seRoot, "merge", "--quiet", "--ff-only", sha); err != nil {
		return fmt.Errorf("the se checkout %s has commits on %s that %s lacks; it is a development checkout, so refresh leaves it", seRoot, b, tag)
	}
	return nil
}

// trial checks sha out into a new worktree of seRoot, holds it to version and starts it there,
// and removes the worktree again.
func trial(ctx context.Context, seRoot, root, sha string, version Version, run Run) error {
	return inTrial(ctx, seRoot, sha, func(at, scratch string) error {
		if err := expectVersion(at, version, "SE v"+version.String()); err != nil {
			return err
		}
		return starts(ctx, at, root, scratch, version, run)
	})
}

// inTrial checks sha out into a new worktree of repo, verifies it there (verify gets the worktree
// and a scratch folder beside it) and removes the worktree again.
func inTrial(ctx context.Context, repo, sha string, verify func(at, scratch string) error) error {
	parent, err := os.MkdirTemp("", "se-refresh-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(parent)
	at := filepath.Join(parent, "trial")
	if _, err := gitDo(ctx, repo, "worktree", "add", "--quiet", "--detach", at, sha); err != nil {
		return err
	}
	defer func() {
		git.Run(ctx, repo, "worktree", "remove", "--force", at)
		git.Run(ctx, repo, "worktree", "prune")
	}()
	return verify(at, parent)
}

// expectVersion holds the checkout at path to version: its se.toml sets it.
func expectVersion(path string, version Version, what string) error {
	found, ok, err := CheckoutVersion(path)
	if err != nil {
		return fmt.Errorf("%s: %v", what, err)
	}
	if !ok || found != version {
		sets := "none"
		if ok {
			sets = found.String()
		}
		return fmt.Errorf("%s: v%s sets version %s in its se.toml", what, version, sets)
	}
	return nil
}

// starts says whether SE at se starts: this binary's `start-status --offline` on it greets with
// version, its cache in scratch.
func starts(ctx context.Context, se, root, scratch string, version Version, run Run) error {
	argv := []string{Self(), "start-status", "--se", se, "--cache", filepath.Join(scratch, "cache.json")}
	if root != "" {
		argv = append(argv, "--root", root)
	}
	argv = append(argv, "--offline")
	started, cancel := context.WithTimeout(ctx, TrialTimeout)
	defer cancel()
	out, errs, code, err := run(started, se, argv)
	if err == nil && code == 0 && strings.Contains(out, "SE "+version.String()+" started") {
		return nil
	}
	said := strings.TrimSpace(errs)
	if said == "" {
		said = strings.TrimSpace(out)
	}
	if err != nil {
		said = err.Error()
	}
	if len(said) > 300 {
		said = said[len(said)-300:]
	}
	return fmt.Errorf("SE v%s does not start: %s", version, said)
}

// Self is the running se binary, whose start-status greets a trial's tree.
var Self = func() string {
	self, err := os.Executable()
	if err != nil {
		return "se"
	}
	return self
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
