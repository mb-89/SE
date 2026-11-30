package delegation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/git"
)

// The boxes and their pulls on the stateful hub (hub_test.go): leases, batches, claims, titles and
// the sweep, the work model's "Atomic issues, batched boxes".

// hubGit is git whose origin is the hub: its refs are the hub's, a push holds its
// `--force-with-lease` (an empty one only while the ref does not exist) and deletes a ref with an
// empty source, and a commit, a part lease's in its scratch repository, is the hub's commit at its
// GIT_COMMITTER_DATE.
type hubGit struct{ hub *fakeHub }

func (h hubGit) Run(_ context.Context, c git.Command) (string, error) {
	fail := func(why string) (string, error) {
		return "", &git.Error{Command: c, Code: 1, Stderr: why + "\n", Err: errors.New("exit status 1")}
	}
	h.hub.mu.Lock()
	defer h.hub.mu.Unlock()
	args := c.Args
	for len(args) > 2 && args[0] == "-c" {
		args = args[2:]
	}
	switch args[0] {
	case "remote":
		if len(args) == 1 {
			return "origin\n", nil
		}
		return "https://github.com/alice/se.git\n", nil
	case "config":
		return map[string]string{"user.name": "alice", "user.email": "alice@example.com"}[args[len(args)-1]] + "\n", nil
	case "init", "fetch":
		return "", nil
	case "commit":
		message, at := "", h.hub.now()
		for i, a := range args {
			if a == "-m" {
				message = args[i+1]
			}
		}
		for _, v := range c.Env {
			if date, ok := strings.CutPrefix(v, "GIT_COMMITTER_DATE="); ok {
				at, _ = time.Parse(time.RFC3339, date)
			}
		}
		h.hub.commitN++
		sha := fmt.Sprintf("c%d", h.hub.commitN)
		h.hub.commits[sha] = hubCommit{message, at}
		h.hub.heads[c.Dir] = sha
		return "", nil
	case "rev-parse":
		if sha, ok := h.hub.heads[c.Dir]; ok {
			return sha + "\n", nil
		}
		return h.hub.refs["refs/heads/main"] + "\n", nil
	case "ls-remote":
		ref := args[len(args)-1]
		if sha, ok := h.hub.refs[ref]; ok {
			return sha + "\t" + ref + "\n", nil
		}
		return "", nil
	case "push":
		target := args[len(args)-1]
		sha, ref, _ := strings.Cut(target, ":")
		expect, leased := "", false
		for _, a := range args {
			if lease, ok := strings.CutPrefix(a, "--force-with-lease="+ref+":"); ok {
				expect, leased = lease, true
			}
		}
		if hook := h.hub.beforeRef; hook != nil {
			h.hub.beforeRef = nil
			h.hub.mu.Unlock()
			hook(ref)
			h.hub.mu.Lock()
		}
		old, exists := h.hub.refs[ref]
		if exists && (!leased || expect != old) || !exists && leased && expect != "" {
			return fail("! [rejected] " + target + " (stale info)")
		}
		if sha == "" {
			delete(h.hub.refs, ref)
			return "-\t" + target + "\t[deleted]\n", nil
		}
		h.hub.refs[ref] = sha
		return "*\t" + target + "\t[new branch]\n", nil
	}
	return fail("hubGit: no " + args[0])
}

// boxEnv is an Env on the hub at now, its git the hub's.
func boxEnv(t *testing.T, hub *fakeHub, now *time.Time) (Env, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	t.Cleanup(git.Use(hubGit{hub}))
	var stdout, stderr bytes.Buffer
	return Env{SE: "../..", Door: hub, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" },
		Cores: func() int { return 8 }, Now: func() time.Time { return *now }}, &stdout, &stderr
}

func runBox(t *testing.T, env Env, command string, words ...string) int {
	t.Helper()
	return RunStart(context.Background(), env, command, append(words, "--worktree", t.TempDir(), "--repo", "alice/se"))
}

// threeParts is the hub of the acceptance: parts queue, docs and model; on queue #3 (oldest) and
// #5 which #3 blocks natively, on docs #4, on model #6 and #7.
func threeParts(now *time.Time) *fakeHub {
	hub := newFakeHub(func() time.Time { return *now })
	hub.issue(3, "queue-pull", "queue", 1)
	hub.issue(4, "docs-pull", "docs", 2)
	hub.issue(5, "queue-sweep", "queue", 0).blockers = []int{3}
	hub.issue(6, "model-atomic", "model", 3)
	hub.issue(7, "model-boxes", "model", 4)
	return hub
}

func pulledNumbers(t *testing.T, env Env, box string) (pullAnswer, []int) {
	t.Helper()
	answer, err := env.pull(context.Background(), "alice/se", box)
	if err != nil {
		t.Fatalf("pull by %s: %v", box, err)
	}
	var numbers []int
	for _, p := range answer.issues {
		numbers = append(numbers, p.number())
	}
	return answer, numbers
}

func startedOn(i *hubIssue, branch string) bool {
	for _, c := range i.comments {
		if strings.HasPrefix(c, "Started: worker session on branch `"+branch+"`") {
			return true
		}
	}
	return false
}

// Requirements 3, 11 and 12: the first pull takes the oldest part and answers its issues blockers
// first; a fix filed on it comes back on the next pull; the second box never gets that part; an
// empty pull ends the box.
func TestAPullTakesTheOldestPartAndAnswersItsIssuesBlockersFirst(t *testing.T) {
	now := hubNow
	hub := threeParts(&now)
	env, _, _ := boxEnv(t, hub, &now)
	first, numbers := pulledNumbers(t, env, "queue-pull")
	if strings.Join(first.parts, ",") != "queue" || len(numbers) != 2 || numbers[0] != 3 || numbers[1] != 5 {
		t.Fatalf("the first pull took %v and answered %v", first.parts, numbers)
	}
	for _, n := range numbers {
		if i := hub.issues[n]; !i.has(InProgressLabel) || i.has("ready") || !startedOn(i, "queue-pull") || !strings.Contains(i.body, "se:beat") {
			t.Fatalf("#%d is not claimed for the box: %v %q", n, i.labels, i.comments)
		}
	}
	second, others := pulledNumbers(t, env, "docs-pull")
	if strings.Join(second.parts, ",") != "docs" || len(others) != 1 || others[0] != 4 {
		t.Fatalf("the second box took %v and %v", second.parts, others)
	}
	hub.issue(9, "queue-crash", "queue", 30, "ready", FixLabel)
	if _, again := pulledNumbers(t, env, "queue-pull"); len(again) != 1 || again[0] != 9 {
		t.Fatalf("the fix on the box's part came back as %v", again)
	}
	if _, again := pulledNumbers(t, env, "docs-pull"); len(again) != 0 {
		t.Fatalf("the docs box got %v", again)
	}
	if _, ok := hub.refs["refs/heads/claims/part/docs"]; ok {
		t.Fatalf("an empty pull kept the docs lease")
	}
	end, _ := pulledNumbers(t, env, "queue-pull")
	if !end.done || !strings.Contains(end.text(), "Box queue-pull is done") {
		t.Fatalf("an empty pull did not end the box: %+v", end)
	}
	if _, ok := hub.refs["refs/heads/claims/part/queue"]; ok {
		t.Fatalf("the ended box kept its lease")
	}
}

// Requirement 12: a fix starts a box only where no other ready work exists.
func TestAFixStartsABoxOnlyWhereNoOtherReadyWorkExists(t *testing.T) {
	now := hubNow
	hub := newFakeHub(func() time.Time { return now })
	env, _, _ := boxEnv(t, hub, &now)
	hub.issue(1, "old-crash", "queue", 0, "ready", FixLabel)
	hub.issue(2, "new-feature", "docs", 5)
	answer, numbers := pulledNumbers(t, env, "new-feature")
	if strings.Join(answer.parts, ",") != "docs" || len(numbers) != 1 || numbers[0] != 2 {
		t.Fatalf("the feature box took %v and %v", answer.parts, numbers)
	}
	answer, numbers = pulledNumbers(t, env, "old-crash")
	if strings.Join(answer.parts, ",") != "queue" || len(numbers) != 1 || numbers[0] != 1 {
		t.Fatalf("with no other work the fix box took %v and %v", answer.parts, numbers)
	}
}

// Acceptance: two boxes race for one part's lease, and exactly one holds it; a box holding two
// parts gets both parts' issues.
func TestTwoBoxesRacingForOneLeaseLeaveExactlyOneHoldingIt(t *testing.T) {
	now := hubNow
	hub := threeParts(&now)
	env, _, _ := boxEnv(t, hub, &now)
	ctx := context.Background()
	g := gitHub{hub, "alice/se", ctx}
	hub.issues[4].blockers = []int{6} // #4, outside the batch, waits on #6
	var wins sync.WaitGroup
	results := make([]bool, 2)
	// The second take reaches GitHub while the first's create is in flight: both read no lease.
	hub.beforeRef = func(string) {
		took, _, err := takeLease(ctx, env, g, "queue", "box-b")
		if err != nil {
			t.Error(err)
		}
		results[1] = took
	}
	wins.Add(1)
	go func() {
		defer wins.Done()
		took, holder, err := takeLease(ctx, env, g, "queue", "box-a")
		if err != nil {
			t.Error(err)
		}
		results[0] = took
		if took || holder != "box-b" {
			t.Errorf("box-a: took %v, holder %s", took, holder)
		}
	}()
	wins.Wait()
	if results[0] == results[1] {
		t.Fatalf("both or neither hold the lease: %v", results)
	}
	if l, _ := readLease(g, "queue"); l == nil || l.box != "box-b" {
		t.Fatalf("the lease stands for %+v", l)
	}
	if took, _, err := takeLease(ctx, env, g, "model", "box-b"); err != nil || !took {
		t.Fatalf("box-b's second part: %v %v", took, err)
	}
	answer, numbers := pulledNumbers(t, env, "box-b")
	if strings.Join(answer.parts, ",") != "model,queue" || len(numbers) != 4 {
		t.Fatalf("the box of two parts got %v from %v", numbers, answer.parts)
	}
	if want := []int{6, 3, 5, 7}; numbers[0] != want[0] || numbers[1] != want[1] || numbers[2] != want[2] || numbers[3] != want[3] {
		t.Fatalf("the order is %v, not %v: #6 first, as #4 outside the batch waits on it", numbers, want)
	}
}

// Acceptance: a lease past the limit is swept, so the part is free for the next box; a lease whose
// box's branch is gone past the grace is swept too.
func TestTheSweepFreesALeasePastTheLimitForTheNextBox(t *testing.T) {
	now := hubNow
	hub := newFakeHub(func() time.Time { return now })
	hub.issue(3, "queue-pull", "queue", 1)
	hub.issue(5, "queue-sweep", "queue", 0).blockers = []int{3}
	env, _, _ := boxEnv(t, hub, &now)
	if _, numbers := pulledNumbers(t, env, "queue-pull"); len(numbers) != 2 {
		t.Fatalf("the first box got %v", numbers)
	}
	hub.issue(8, "queue-more", "queue", 40)
	now = hubNow.Add(13 * time.Hour)
	answer, numbers := pulledNumbers(t, env, "other-box")
	if len(answer.freed) != 1 || !strings.HasPrefix(answer.freed[0], "queue (its last renewal is 13 h 00 min old, past the 12 h 00 min limit)") {
		t.Fatalf("the sweep freed %v", answer.freed)
	}
	if strings.Join(answer.parts, ",") != "queue" || len(numbers) != 1 || numbers[0] != 8 {
		t.Fatalf("the next box took %v and %v", answer.parts, numbers)
	}
	g := gitHub{hub, "alice/se", context.Background()}
	if took, _, _ := takeLease(context.Background(), env, g, "docs", "gone-box"); !took {
		t.Fatal("no lease of docs")
	}
	now = now.Add(leaseGrace + time.Minute)
	leases, _ := allLeases(g)
	freed, err := env.sweep(context.Background(), g, leases, 12*time.Hour)
	if err != nil || len(freed) != 1 || !strings.Contains(freed[0], "its box gone-box ended: its branch is gone") {
		t.Fatalf("the sweep of an ended box freed %v (%v)", freed, err)
	}
}

// Requirements 4, 5 and 6: a box start claims its whole batch for its one branch, its title lists
// every issue and its prompt names the rest as Scope rows and the box; a second start on a leased
// part is refused, naming the box that holds it.
func TestABoxStartClaimsItsBatchAndNoSecondBoxRunsOnItsPart(t *testing.T) {
	now := hubNow
	hub := threeParts(&now)
	hub.issue(10, "queue-docs", "queue", 9)
	env, stdout, stderr := boxEnv(t, hub, &now)
	if code := runBox(t, env, "box start", "--part", "queue", "--cloud-agent", "bot", "--report-to", "session_7"); code != 0 {
		t.Fatalf("box start: %d %s %s", code, stdout, stderr)
	}
	out := stdout.String()
	if !strings.Contains(out, "title=SE/se/worker/3+5+10/queue-pull\n") || !strings.Contains(out, "branch=queue-pull") {
		t.Fatalf("the launch line:\n%s", out)
	}
	for _, line := range []string{"\nScope: https://github.com/alice/se/issues/5\n", "\nScope: https://github.com/alice/se/issues/10\n",
		"Box: queue-pull, this session's one branch", "`se queue pull --box` with this branch", "Work issue: https://github.com/alice/se/issues/3\n", "Branch: queue-pull\n"} {
		if !strings.Contains(out, line) {
			t.Fatalf("the prompt lacks %q:\n%s", line, out)
		}
	}
	for _, n := range []int{3, 5, 10} {
		if i := hub.issues[n]; !i.has(InProgressLabel) || !startedOn(i, "queue-pull") {
			t.Fatalf("#%d is not claimed for the box's branch: %v %q", n, i.labels, i.comments)
		}
	}
	if _, ok := hub.refs["refs/heads/queue-pull"]; !ok {
		t.Fatal("the box's branch is not pushed")
	}
	hub.issue(11, "queue-late", "queue", 50)
	stdout.Reset()
	stderr.Reset()
	if code := runBox(t, env, "start", "11", "--cloud-agent", "bot"); code != 1 || !strings.Contains(stderr.String(), "its part queue is held by box queue-pull") {
		t.Fatalf("a second start on the part: %d %s %s", code, stdout, stderr)
	}
	stderr.Reset()
	if code := runBox(t, env, "box start", "--part", "queue", "--cloud-agent", "bot"); code != 1 || !strings.Contains(stderr.String(), "part queue by box queue-pull holds it") {
		t.Fatalf("a second box on the part: %d %s", code, stderr)
	}
	if hub.issues[11].has(InProgressLabel) {
		t.Fatal("the refused start claimed #11")
	}
}

func TestAWorkerTitleNamesEveryIssueOfItsBox(t *testing.T) {
	if title, err := workerTitle("se", "queue-pull", "3+5+10"); err != nil || title != "SE/se/worker/3+5+10/queue-pull" {
		t.Fatalf("%q %v", title, err)
	}
	for _, bad := range []string{"3+", "+3", "3+0", "3,5"} {
		if _, err := workerTitle("se", "queue-pull", bad); err == nil {
			t.Fatalf("%q passed", bad)
		}
	}
}

// Requirement 4: ready lists no issue on a part a box leases, as that box's next pull takes it.
func TestReadyListsNoIssueOnAPartABoxLeases(t *testing.T) {
	now := hubNow
	hub := threeParts(&now)
	env, stdout, stderr := boxEnv(t, hub, &now)
	if code := runBox(t, env, "ready", "--json"); code != 0 || !strings.Contains(stdout.String(), `"number": 6`) {
		t.Fatalf("ready before any lease: %d %s %s", code, stdout, stderr)
	}
	if took, _, err := takeLease(context.Background(), env, gitHub{hub, "alice/se", context.Background()}, "model", "model-atomic"); err != nil || !took {
		t.Fatalf("no lease: %v", err)
	}
	stdout.Reset()
	if code := runBox(t, env, "ready", "--json"); code != 0 || strings.Contains(stdout.String(), `"number": 6`) || strings.Contains(stdout.String(), `"number": 7`) || !strings.Contains(stdout.String(), `"number": 3`) {
		t.Fatalf("ready with model leased: %d %s %s", code, stdout, stderr)
	}
}
