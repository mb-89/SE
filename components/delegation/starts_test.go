package delegation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/git"
)

// What the recordings of the Python original cannot hold: what only the Go starts do, the JSON
// answers work_tickets.py's queue and a landing's next start read, the variadic positional of
// unclaim and the fire over HTTPS.

// listingDoor answers every listing of issues with items and every issue read with no blocker.
type listingDoor struct{ items []any }

func (d listingDoor) Usable() error { return nil }
func (d listingDoor) Call(_ context.Context, method, path string, _ any, _ string) (any, error) {
	if strings.Contains(path, "/issues?") && strings.Contains(path, "labels=work%2Cready") {
		return d.items, nil
	}
	if strings.Contains(path, "/issues?") {
		return []any{}, nil
	}
	return O("number", 1), nil
}

// noBranches is git where origin is github.com/alice/se and no branch exists.
type noBranches struct{}

func (noBranches) Run(_ context.Context, c git.Command) (string, error) {
	switch c.Args[0] {
	case "remote":
		return "https://github.com/alice/se.git\n", nil
	case "ls-remote":
		return "", nil
	}
	return "", &git.Error{Command: c, Code: 1, Err: errors.New("exit status 1")}
}

func runWith(t *testing.T, door Door, command string, words ...string) (int, string, string) {
	t.Helper()
	restore := git.Use(noBranches{})
	defer restore()
	var stdout, stderr bytes.Buffer
	env := Env{SE: "../..", Door: door, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" },
		Cores: func() int { return 8 }, Now: func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) }}
	code := RunStart(context.Background(), env, command, append(words, "--worktree", t.TempDir()))
	return code, stdout.String(), stderr.String()
}

// workerDeliveryRequest is the person's request every worker prompt carries, so a worker whose host
// allows a push and a pull request only at the person's request delivers without asking anyone
// (templates/worker-prompt.md, work issue worker-prompt-authorizes-delivery).
const workerDeliveryRequest = "The person asks this session to push its work branch and open its pull request, " +
	"whose description is its field report, as the work model's delivery says."

func TestAFilledWorkerPromptCarriesThePersonsRequestToPushAndOpenThePullRequest(t *testing.T) {
	for _, place := range []string{"worktree", "branch"} {
		fields := `{"issue": "https://github.com/alice/se/issues/5", "repository": "alice/se", "place": "` + place +
			`", "checkout": "feat-x", "report_to": "session_1"}`
		var stdout, stderr bytes.Buffer
		env := Env{SE: "../..", Door: listingDoor{}, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" }}
		code := RunStart(context.Background(), env, "message write", []string{"worker-prompt", "--fields-json", fields})
		if code != 0 || !strings.Contains(stdout.String(), "\n"+workerDeliveryRequest+"\n") {
			t.Errorf("place %s: code %d, the prompt lacks the person's delivery request:\n%s%s", place, code, &stdout, &stderr)
		}
	}
}

func TestReadyAndCapacityAnswerTheirPythonCallersAsJSON(t *testing.T) {
	door := listingDoor{[]any{O("number", 7, "title", "one-work", "body", "", "labels", []any{O("name", "work"), O("name", "ready")})}}
	code, out, errs := runWith(t, door, "ready", "--json")
	if code != 0 || out != `{"startable": [{"number": 7, "title": "one-work"}]}`+"\n" {
		t.Fatalf("ready --json: %d %q %q", code, out, errs)
	}
	code, out, errs = runWith(t, door, "capacity", "--json")
	if code != 0 || out != `{"capacity": 4}`+"\n" {
		t.Fatalf("capacity --json: %d %q %q", code, out, errs)
	}
}

func TestUnclaimTakesOneOrMoreIssuesAsArgparseDid(t *testing.T) {
	for words, want := range map[string]string{
		"":      "the following arguments are required: issue",
		"5 x 6": "argument issue: invalid int value: 'x'",
	} {
		_, err := parseIn("starts", startSpecs, StartCommands, "unclaim", append(strings.Fields(words), "--worktree", "."))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("unclaim %s: %v, want %q", words, err, want)
		}
	}
	a, err := parseIn("starts", startSpecs, StartCommands, "unclaim", []string{"5", "--worktree", ".", "6"})
	if err != nil || len(a.Ints("issue")) != 2 || a.Ints("issue")[1] != 6 {
		t.Fatalf("unclaim 5 6: %v %v", a.Ints("issue"), err)
	}
	if got := startSpecs["unclaim"].positional; len(got) != 1 || got[0] != "issue..." {
		t.Fatalf("parsing changed the declaration: %v", got)
	}
}

type answering func(*http.Request) (*http.Response, error)

func (f answering) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTheFirePostsTheTextWithTheTokenAndReadsTheSession(t *testing.T) {
	var seen *http.Request
	var body string
	answer := func(status int, text string) Fire {
		return fireThrough(&http.Client{Transport: answering(func(r *http.Request) (*http.Response, error) {
			seen = r
			data, _ := io.ReadAll(r.Body)
			body = string(data)
			return &http.Response{StatusCode: status, Status: itoa(status) + " " + http.StatusText(status), Body: io.NopCloser(strings.NewReader(text)), Header: http.Header{}}, nil
		})})
	}
	got, err := answer(200, `{"claude_code_session_url": "https://claude.example/s"}`)(context.Background(), "https://api.example.com/v1/trig_1/fire", "sk-x", "Startable work waits")
	if err != nil || Str(got.Get("claude_code_session_url")) != "https://claude.example/s" {
		t.Fatalf("fire: %v %v", got, err)
	}
	if seen.Method != http.MethodPost || seen.Header.Get("Authorization") != "Bearer sk-x" || seen.Header.Get("anthropic-version") != "2023-06-01" ||
		seen.Header.Get("anthropic-beta") != "experimental-cc-routine-2026-04-01" || seen.Header.Get("Content-Type") != "application/json" ||
		body != `{"text": "Startable work waits"}` {
		t.Fatalf("fired %s %v %q", seen.Method, seen.Header, body)
	}
	if got, err := answer(200, "")(context.Background(), "https://api.example.com/v1/trig_1/fire", "t", "x"); err != nil || len(got.Keys()) != 0 {
		t.Fatalf("an empty answer: %v %v", got, err)
	}
	if _, err := answer(401, "")(context.Background(), "https://api.example.com/v1/trig_1/fire", "t", "x"); err == nil ||
		err.Error() != "dispatch: firing the scheduled task failed: HTTP 401 Unauthorized" {
		t.Fatalf("a refused fire: %v", err)
	}
}

// scriptedGit answers each git command from its words, joined by spaces; a missing one fails.
type scriptedGit map[string]string

func (s scriptedGit) Run(_ context.Context, c git.Command) (string, error) {
	if out, ok := s[strings.Join(c.Args, " ")]; ok {
		return out, nil
	}
	return "", &git.Error{Command: c, Code: 1, Stderr: "no " + c.String(), Err: errors.New("exit status 1")}
}

// The issue's remote is the checkout's remote that names the issue's repository, origin first, in any
// case; where none does, that repository's address on its host.
func TestTheIssueRemoteIsTheRemoteNamingTheIssueRepositoryElseItsURL(t *testing.T) {
	ctx := context.Background()
	first := scriptedGit{"remote get-url origin": "https://git.example/owner/repo.git\n", "remote": "origin\n"}
	second := scriptedGit{"remote get-url origin": "https://mirror.example/other/repo.git\n", "remote": "origin\nupstream\n",
		"remote get-url upstream": "https://git.example/owner/repo.git\n"}
	for _, c := range []struct {
		git        scriptedGit
		repo, want string
	}{
		{first, "git.example/owner/repo", "origin"},
		{second, "git.example/owner/repo", "upstream"},
		{second, "Owner/Repo", "upstream"},
		{second, "mirror.example/other/repo", "origin"},
		{first, "elsewhere.example/owner/repo", "https://elsewhere.example/owner/repo.git"},
	} {
		restore := git.Use(c.git)
		got := Env{Root: "."}.issueRemote(ctx, Repo(c.repo))
		restore()
		if got != c.want {
			t.Errorf("issue remote of %s: %s, want %s", c.repo, got, c.want)
		}
	}
}

// Without an origin, a branch exists only where this checkout has it: no remote is read.
func TestABranchExistsWithoutAnOriginOnlyWhereTheCheckoutHasIt(t *testing.T) {
	restore := git.Use(scriptedGit{"show-ref --verify --quiet refs/heads/here": ""})
	defer restore()
	env := Env{Root: "."}
	if exists, err := env.branchExists(context.Background(), "elsewhere", "git.example/owner/repo"); err != nil || exists {
		t.Fatalf("a branch nowhere: %v %v", exists, err)
	}
	if exists, err := env.branchExists(context.Background(), "here", "git.example/owner/repo"); err != nil || !exists {
		t.Fatalf("a branch here: %v %v", exists, err)
	}
}

// start --no-create refuses the project's worktree of the branch where another branch is checked
// out there.
func TestStartWithoutCreateRefusesAWorktreeOffItsBranch(t *testing.T) {
	root := t.TempDir()
	restore := git.Use(scriptedGit{
		"worktree list --porcelain": "worktree " + root + "\nHEAD 1\nbranch refs/heads/main\n\nworktree " + root + "\nHEAD 2\nbranch refs/heads/feat-x\n",
		"branch --show-current":     "main\n",
	})
	defer restore()
	_, _, err := Env{Root: root}.startWorktree(context.Background(), 5, "git.example/owner/repo", "feat-x", "", false)
	if err == nil || err.Error() != "Worktree "+root+" is not on branch feat-x" {
		t.Fatalf("%v", err)
	}
}

func owned(path string) string { return "## Design owner\n\n`" + path + "`\n" }

// The part an issue touches is the repository paths its Design owner names, a URL read out first,
// and the lines of an older body's File ownership; two parts are one where they are the same path,
// one is a folder holding the other or a glob matching it.
func TestThePartAnIssueTouchesIsThePathsItsDesignOwnerNames(t *testing.T) {
	body := "## Design owner\n\nSE `src/skills/work-model/SKILL.md`; rule des-015; sources: https://example.com/docs/a/b.md. Files: `guidance/work/`, src/agents/*.md, docs.md.\n\n## Verification\n\n`scripts/elsewhere.py`\n"
	parts := issueParts(body)
	if want := map[string]bool{"src/skills/work-model/SKILL.md": true, "guidance/work/": true, "src/agents/*.md": true}; !reflect.DeepEqual(parts, want) {
		t.Fatalf("parts %v", parts)
	}
	issues := []*Obj{O("number", 9, "title", "folder", "body", owned("guidance/work/note.md")),
		O("number", 4, "title", "glob", "body", owned("src/agents/se.md")),
		O("number", 5, "title", "apart", "body", owned("scripts/other.py")),
		O("number", 6, "title", "old", "body", "## File ownership\n\nsrc/skills/work-model/SKILL.md\n")}
	want := []shared{{4, "glob", []string{"src/agents/*.md"}}, {6, "old", []string{"src/skills/work-model/SKILL.md"}}, {9, "folder", []string{"guidance/work/"}}}
	if got := sharedParts(body, issues, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("shared %v", got)
	}
	if got := sharedParts(body, issues, 4); got[0].number != 6 {
		t.Fatalf("without #4: %v", got)
	}
}

// The blockers that hold an issue are those of its own repository its Blocked by lists: open, closed
// as not planned, or not read; one in a comment, another repository's or an address is none.
func TestHoldingBlockersReadsOnlyTheListsSameRepositoryNumbers(t *testing.T) {
	body := "## Blocked by\n\n- #4\n- #5 <!-- #6 -->\n- owner/other#3\n- https://example.com/owner/repo/issues/7\n- #8\n- #9\n"
	states := map[int]*blockerState{4: {"open", ""}, 5: {"closed", "completed"}, 8: {"closed", "not_planned"}}
	want := []held{{4, "open"}, {8, "closed as not planned"}, {9, "not read"}}
	if got := holdingBlockers(body, states); !reflect.DeepEqual(got, want) {
		t.Fatalf("held by %v, want %v", got, want)
	}
	if got := holdingBlockers("", nil); len(got) != 0 {
		t.Fatalf("no Blocked by holds %v", got)
	}
}

// roundsDoor answers like GitHub and lets a call end only once every call of its round has started,
// so reads made one after the other would wait out the bound; waited counts those that did.
type roundsDoor struct {
	mu      sync.Mutex
	cond    *sync.Cond
	started int
	bounds  []int
	waited  int
}

func (d *roundsDoor) Usable() error { return nil }
func (d *roundsDoor) Call(_ context.Context, _, path string, _ any, _ string) (any, error) {
	d.mu.Lock()
	d.started++
	call := d.started
	d.cond.Broadcast()
	bound := 0
	for _, b := range d.bounds {
		if b >= call {
			bound = b
			break
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for d.started < bound && time.Now().Before(deadline) {
		d.mu.Unlock()
		time.Sleep(time.Millisecond)
		d.mu.Lock()
	}
	if d.started < bound {
		d.waited++
	}
	d.mu.Unlock()
	switch {
	case strings.Contains(path, "labels=work%2Cready"):
		var items []any
		for n := 1; n <= 5; n++ {
			items = append(items, O("number", n, "title", "work-"+itoa(n), "labels", []any{"work", "ready"},
				"body", "## Blocked by\n\n- #"+itoa(10+n)+"\n- #20\n"))
		}
		return items, nil
	case strings.Contains(path, "/issues?"):
		return []any{}, nil
	}
	return O("state", "closed", "state_reason", "completed"), nil
}

// ready reads its two listings at once, then every candidate and every blocker they name at once:
// three rounds of door calls, not one round a call (as work_tickets.py's queue proved them).
func TestReadyReadsTheListingsThenTheCandidatesAndTheirBlockersAtOnce(t *testing.T) {
	door := &roundsDoor{bounds: []int{2, 2 + 5 + 6}}
	door.cond = sync.NewCond(&door.mu)
	code, out, errs := runWith(t, door, "ready", "--json", "--repo", "github.com/alice/se")
	if code != 0 || strings.Count(out, `"number"`) != 5 {
		t.Fatalf("ready: %d %q %q", code, out, errs)
	}
	if door.started != 13 || door.waited != 0 {
		t.Fatalf("%d calls, %d waited out their round", door.started, door.waited)
	}
}

// loggedGit is scriptedGit that logs each command it is asked and, as git does, leaves the new
// worktree's folder where `worktree add` made one.
type loggedGit struct {
	answers scriptedGit
	asked   *[]string
}

func (l loggedGit) Run(ctx context.Context, c git.Command) (string, error) {
	words := strings.Join(c.Args, " ")
	*l.asked = append(*l.asked, words)
	out, err := l.answers.Run(ctx, c)
	if err == nil && len(c.Args) > 4 && c.Args[0] == "worktree" && c.Args[1] == "add" {
		_ = os.MkdirAll(c.Args[4], 0o755)
	}
	return out, err
}

type syncedGate struct{}

func (syncedGate) Ask(context.Context, string, *Obj) (*Obj, error) {
	return O("commit", "abc1234"), nil
}

// The worktree first, the claim last (SE#1864): a start whose worktree cannot be made claims
// nothing, and one whose claim is refused removes the worktree, its branch and the root it made.
func TestAStartThatCannotMakeItsWorktreeOrItsClaimLeavesNothing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, c := range []struct {
		name, lead, tail string
		made             bool
	}{
		{"no worktree", "git worktree failed: ", "; #5 is not claimed and nothing was changed", false},
		{"no claim", "Issue #5 is not startable: its branch feat-x could not be created on origin: ", "; nothing was changed", true},
	} {
		root := t.TempDir()
		trees := filepath.Join(t.TempDir(), "trees")
		path := filepath.Join(trees, "feat-x")
		answers := scriptedGit{"remote get-url origin": "https://git.example/owner/repo.git\n", "remote": "origin\n",
			"fetch origin": "", "rev-parse origin/main^{commit}": "1111111111111111111111111111111111111111\n",
			"worktree remove --force " + path: "", "branch -D feat-x": ""}
		if c.made {
			answers["worktree add -b feat-x "+path+" 1111111111111111111111111111111111111111"] = ""
		}
		var asked []string
		restore := git.Use(loggedGit{answers, &asked})
		var out bytes.Buffer
		env := Env{Root: root, Gate: syncedGate{}, Stdout: &out, Stderr: &out, Getenv: func(string) string { return "" }}
		_, _, err := env.startWorktree(context.Background(), 5, "git.example/owner/repo", "feat-x", trees, true)
		restore()
		if err == nil || !strings.HasPrefix(err.Error(), c.lead) || !strings.HasSuffix(err.Error(), c.tail) {
			t.Errorf("%s: %v, want %s…%s", c.name, err, c.lead, c.tail)
		}
		removed := slices.Contains(asked, "worktree remove --force "+path) && slices.Contains(asked, "branch -D feat-x")
		if removed != c.made {
			t.Errorf("%s: the worktree and its branch removed: %v, asked %q", c.name, removed, asked)
		}
		if pushed := slices.ContainsFunc(asked, func(w string) bool { return strings.HasPrefix(w, "push ") }); pushed != c.made {
			t.Errorf("%s: a claim pushed: %v, asked %q", c.name, pushed, asked)
		}
		if _, err := os.Stat(trees); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: the worktree root it made stays: %v", c.name, err)
		}
	}
}

// --scope takes issue numbers as <n>[,<n>...], each with or without its #, as argparse read them
// (issue_scope): none, or one below 1, is refused before anything runs.
func TestStartsScopeTakesIssueNumbersAndRefusesAnyOtherValue(t *testing.T) {
	for value, want := range map[string][]int{"2": {2}, "#2, 3,": {2, 3}, "0": nil, "two": nil, ",": nil} {
		got, ok := issueScope(value)
		if !reflect.DeepEqual(got, want) || ok != (want != nil) {
			t.Errorf("scope %q: %v %v, want %v", value, got, ok, want)
		}
	}
	code, _, stderr := runWith(t, listingDoor{}, "start", "3", "--scope", "0")
	if code != 2 || !strings.HasSuffix(stderr, "starts start: error: argument --scope: expected issue numbers as <n>[,<n>...], not '0'\n") {
		t.Fatalf("code %d: %s", code, stderr)
	}
}
