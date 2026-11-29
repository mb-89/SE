package start_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kern/v4/git"
	"se/components/start"
)

// script is a git backend that answers the refresh's commands from the state a test sets: the
// tags origin offers, the checkout's branch, changes and own commits, and which command fails. A
// trial worktree is written to disk with the se.toml of the tag's release. It starts no process.
type script struct {
	t        *testing.T
	tags     string // ls-remote's answer
	branch   string
	changed  bool
	own      string
	releases map[string]string // tag -> version its se.toml sets
	fail     map[string]string // command (its first argument) -> git's message
	calls    []string
}

const sha = "1111111111111111111111111111111111111111"

func (s *script) Run(_ context.Context, c git.Command) (string, error) {
	args := c.Args
	if len(args) >= 2 && args[0] == "-c" {
		args = args[2:]
	}
	s.calls = append(s.calls, strings.Join(args, " "))
	if said, ok := s.fail[args[0]]; ok {
		return "", &git.Error{Command: c, Code: 128, Stderr: said, Err: errors.New("exit status 128")}
	}
	switch {
	case args[0] == "remote":
		return "https://example.com/alice/se.git\n", nil
	case args[0] == "status":
		if s.changed {
			return " M notes.md\n", nil
		}
		return "", nil
	case args[0] == "rev-parse" && args[1] == "--abbrev-ref":
		return s.branch + "\n", nil
	case args[0] == "rev-parse":
		return sha + "\n", nil
	case args[0] == "rev-list":
		return s.own + "\n", nil
	case args[0] == "ls-remote":
		return s.tags, nil
	case args[0] == "worktree" && args[1] == "add":
		tag := ""
		for _, call := range s.calls {
			if strings.HasPrefix(call, "fetch ") {
				tag = strings.TrimPrefix(strings.Fields(call)[3], "refs/tags/")
				tag = tag[:strings.Index(tag, ":")]
			}
		}
		write(s.t, filepath.Join(args[4], "se.toml"), "[project]\nversion = \""+s.releases[tag]+"\"\n")
		return "", nil
	}
	return "", nil
}

func tags(versions ...string) string {
	out := ""
	for _, v := range versions {
		out += sha + "\trefs/tags/v" + v + "\n"
	}
	return out
}

// installed is an installed SE at 1.0.0, a clone detached at its tag, its origin offering 1.1.0
// and 2.0.0 (and a pre-release), each release's se.toml at its version; the machine's home has no
// local.toml.
func installed(t *testing.T) (seRoot, project string, s *script) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("HOME", filepath.Join(base, "home"))
	t.Setenv("USERPROFILE", filepath.Join(base, "home"))
	seRoot = filepath.Join(base, "se")
	write(t, filepath.Join(seRoot, "se.toml"), "[project]\nversion = \"1.0.0\"\n")
	write(t, filepath.Join(seRoot, ".git", "HEAD"), sha+"\n")
	project = filepath.Join(base, "project")
	s = &script{t: t, tags: tags("1.0.0", "1.1.0", "1.2.0-rc1", "2.0.0"), branch: "HEAD", own: "0",
		releases: map[string]string{"v1.1.0": "1.1.0", "v2.0.0": "2.0.0"}, fail: map[string]string{}}
	t.Cleanup(git.Use(s))
	return seRoot, project, s
}

// trialStart answers as the release's start: it greets with greets.
type trialStart struct {
	greets string
	code   int
	argv   [][]string
}

func (r *trialStart) run(_ context.Context, _ string, argv []string) (string, string, int, error) {
	r.argv = append(r.argv, argv)
	return "SE " + r.greets + " started\n", "", r.code, nil
}

func has(calls []string, prefix string) bool {
	for _, call := range calls {
		if strings.HasPrefix(call, prefix) {
			return true
		}
	}
	return false
}

func TestStartRefreshMovesSEToTheLatestReleaseOfItsMajorAfterItsTrialStart(t *testing.T) {
	seRoot, project, s := installed(t)
	r := &trialStart{greets: "1.1.0"}

	line, moved := start.StartRefresh(ctx, seRoot, project, r.run)

	if !moved || line != "SE: 1.0.0 -> 1.1.0, refreshed at this start ("+filepath.ToSlash(seRoot)+")" {
		t.Fatalf("got %q, moved %v", line, moved)
	}
	for _, want := range []string{"ls-remote --tags --refs https://example.com/alice/se.git",
		"fetch --quiet origin refs/tags/v1.1.0:refs/tags/v1.1.0", "worktree add --quiet --detach ",
		"worktree remove --force ", "checkout --quiet --detach " + sha} {
		if !has(s.calls, want) {
			t.Errorf("no %q in %q", want, s.calls)
		}
	}
	argv := r.argv[0]
	if len(r.argv) != 1 || argv[0] != start.Self() || argv[1] != "start-status" || argv[2] != "--se" ||
		!strings.HasSuffix(filepath.ToSlash(argv[3]), "/trial") ||
		!reflect.DeepEqual(argv[len(argv)-3:], []string{"--root", project, "--offline"}) {
		t.Fatalf("the trial ran %q", r.argv)
	}
}

func TestStartRefreshOnMainMovesByFastForwardAndABranchThatCannotIsLeft(t *testing.T) {
	seRoot, project, s := installed(t)
	s.branch = "main"
	if _, moved := start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.1.0"}).run); !moved ||
		!has(s.calls, "merge --quiet --ff-only "+sha) {
		t.Fatalf("not moved: %q", s.calls)
	}
	s.fail["merge"] = "fatal: Not possible to fast-forward, aborting."
	line, moved := start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.1.0"}).run)
	want := "SE: no refresh at start to 1.1.0, this session starts with SE 1.0.0: the se checkout " + seRoot +
		" has commits on main that v1.1.0 lacks; it is a development checkout, so refresh leaves it"
	if moved || line != want {
		t.Fatalf("got %q", line)
	}
}

func TestStartRefreshFailsOpenWithOneLine(t *testing.T) {
	seRoot, project, s := installed(t)
	s.fail["ls-remote"] = "fatal: unable to access 'https://example.com/alice/se.git/': Could not resolve host\n"
	line, moved := start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.1.0"}).run)
	if moved || line != "SE: no refresh at start, this session starts with SE 1.0.0: cannot reach "+
		"https://example.com/alice/se.git: fatal: unable to access 'https://example.com/alice/se.git/': Could not resolve host" {
		t.Fatalf("got %q", line)
	}
	delete(s.fail, "ls-remote")

	s.releases["v1.1.0"] = "1.0.9" // a tag whose se.toml names another version: no start
	line, moved = start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.1.0"}).run)
	if moved || line != "SE: no refresh at start to 1.1.0, this session starts with SE 1.0.0: SE v1.1.0: "+
		"v1.1.0 sets version 1.0.9 in its se.toml" {
		t.Fatalf("got %q", line)
	}
	s.releases["v1.1.0"] = "1.1.0"

	line, moved = start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.0.0", code: 1}).run)
	if moved || !strings.HasPrefix(line, "SE: no refresh at start to 1.1.0, this session starts with SE 1.0.0: "+
		"SE v1.1.0 does not start: SE 1.0.0 started") {
		t.Fatalf("got %q", line)
	}
	if has(s.calls, "checkout ") || strings.Count(strings.Join(s.calls, "\n"), "worktree remove") != 2 {
		t.Fatalf("moved, or a trial left: %q", s.calls)
	}

	s.fail["fetch"] = "fatal: couldn't find remote ref refs/tags/v1.1.0"
	line, _ = start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.1.0"}).run)
	if line != "SE: no refresh at start to 1.1.0, this session starts with SE 1.0.0: fetching v1.1.0 failed: "+
		"fatal: couldn't find remote ref refs/tags/v1.1.0" {
		t.Fatalf("got %q", line)
	}
}

func TestStartRefreshLeavesADevelopmentCheckoutTheSessionsOwnTreeAndALocalPath(t *testing.T) {
	cases := map[string]func(seRoot string, project *string, s *script){
		"the session's own tree": func(seRoot string, project *string, _ *script) { *project = seRoot },
		"local changes":          func(_ string, _ *string, s *script) { s.changed = true },
		"its own commit":         func(_ string, _ *string, s *script) { s.own = "1" },
		"its branch":             func(_ string, _ *string, s *script) { s.branch = "feature" },
		"no release due":         func(_ string, _ *string, s *script) { s.tags = tags("1.0.0", "2.0.0") },
		"a local path": func(seRoot string, _ *string, _ *script) {
			home, _ := filepath.Abs(filepath.Join(seRoot, "..", "home"))
			write(t, filepath.Join(home, ".se", "local.toml"), "[paths]\nse = \""+filepath.ToSlash(seRoot)+"\"\n")
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			seRoot, project, s := installed(t)
			change(seRoot, &project, s)
			if line, moved := start.StartRefresh(ctx, seRoot, project, (&trialStart{greets: "1.1.0"}).run); line != "" || moved {
				t.Fatalf("got %q, moved %v", line, moved)
			}
			if has(s.calls, "fetch") || has(s.calls, "checkout") {
				t.Fatalf("moved: %q", s.calls)
			}
		})
	}
}

func TestACopyWithoutAGitCheckoutIsNotRefreshedAtStart(t *testing.T) {
	seRoot, project, s := installed(t)
	if err := removeAll(filepath.Join(seRoot, ".git")); err != nil {
		t.Fatal(err)
	}
	if line, moved := start.StartRefresh(ctx, seRoot, project, (&trialStart{}).run); line != "" || moved || len(s.calls) != 0 {
		t.Fatalf("got %q, moved %v, ran %q", line, moved, s.calls)
	}
}

func removeAll(path string) error { return os.RemoveAll(path) }
