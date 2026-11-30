package workqueue

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kern/v4/cli"
	"kern/v4/components/github"
	"kern/v4/git"
	"kern/v4/host"
	"kern/v4/mcp"
	"se/components/snap"
)

func env(vars map[string]string) func() {
	old := Env
	Env = func(k string) string { return vars[k] }
	return func() { Env = old }
}

// `se work-queue answer` builds the queue from what a caller read: issues and pull requests as
// GitHub's JSON gives them, each with its repository.
func TestAnswerReadsWhatACallerRead(t *testing.T) {
	req := `{"now": "2026-11-29T12:00:00Z", "since": "2026-11-29T11:00:00Z", "complete": true,
		"repositories": ["alice/app"], "home": "alice/app", "base": "main",
		"issues": [{"repo": "alice/app", "number": 1, "title": "one", "state": "OPEN", "createdAt": "2026-11-01T00:00:00Z",
			"labels": {"nodes": [{"name": "work"}, {"name": "ready"}]}},
			{"repo": "alice/app", "number": 2, "title": "two", "state": "open", "labels": [{"name": "work"}, {"name": "ready"}],
			"assignees": [{"login": "alice"}]}],
		"pulls": []}`
	q, err := Answer(strings.NewReader(req))
	if err != nil {
		t.Fatal(err)
	}
	if head := Of(q, Worker)[0]; head.Number != 1 || q.Holds["alice/app#2"] != "assigned to alice" {
		t.Fatalf("head %+v, holds %v", head, q.Holds)
	}
	for _, bad := range []string{"{", `{"now": "yesterday", "repositories": ["a/b"]}`, `{"repositories": []}`} {
		if _, err := Answer(strings.NewReader(bad)); err == nil {
			t.Errorf("%s answers, and wants its refusal", bad)
		}
	}
}

// --json prints what the MCP door's tool work_queue answers for the same role and head, byte for
// byte: both are kern's mcp.Render of the one value.
func TestJSONIsTheToolsAnswer(t *testing.T) {
	q := Build(state(nil, nil))
	got, err := JSON(q, Worker, 1)
	if err != nil {
		t.Fatal(err)
	}
	var value any
	data, _ := json.Marshal(q)
	_ = json.Unmarshal(data, &value)
	tool, err := mcp.Render(mcp.Served{Name: Served, Instance: QueueName, Port: "queue", Wired: Wired},
		host.NameValue{Name: Wired, Value: value, Provided: true}, mcp.View{Head: 1, Role: Worker, JSON: true})
	if err != nil || got != tool {
		t.Fatalf("--json %s\nthe tool %s (%v)", got, tool, err)
	}
	if !strings.Contains(got, `"role": "worker"`) || strings.Contains(got, `"role": "se"`) {
		t.Fatalf("--json keeps another role: %s", got)
	}
}

// --head alone keeps the one next item, --head=N the first N; the text names a partial read.
func TestHeadAndText(t *testing.T) {
	var n int
	h := headFlag{&n}
	if err := h.Set("true"); err != nil || n != 1 {
		t.Fatalf("--head: %d %v", n, err)
	}
	if err := h.Set("3"); err != nil || n != 3 {
		t.Fatalf("--head=3: %d %v", n, err)
	}
	if err := h.Set("x"); err == nil {
		t.Fatal("--head=x answers")
	}
	s := state(nil, nil)
	s.Complete = false
	if text := Text(Build(s), Worker, 1); !strings.HasPrefix(text, "Partial: partial: 0 issues read, since") || strings.Contains(text, "nothing to do") {
		t.Fatalf("a partial read reads %q", text)
	}
	s.Complete = true
	if text := Text(Build(s), Worker, 1); text != "Nothing: nothing to do, since 2026-11-29T11:59:00Z" {
		t.Fatalf("an empty read reads %q", text)
	}
}

// The work root is what the host opened: the project and the added folders under Claude Code, the
// side-by-side sources in a cloud session, each by its origin; a clone outside them is no work;
// without a host root, se.toml [work] repositories; without either, a refusal that says why.
func TestTheWorkRootIsDerived(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"SE", "obs", "notes"} {
		if err := os.MkdirAll(filepath.Join(base, "work", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	origins := map[string]string{filepath.Join(base, "work", "SE"): "alice/SE", filepath.Join(base, "work", "obs"): "alice/obs",
		filepath.Join(base, "extra"): "alice/kern", filepath.Join(base, "read-only"): "bob/old"}
	old := Origin
	Origin = func(dir string) string { return origins[dir] }
	defer func() { Origin = old }()
	project := filepath.Join(base, "work", "SE")

	restore := env(map[string]string{"CLAUDECODE": "1", "CLAUDE_PROJECT_DIR": project,
		"CLAUDE_ADDITIONAL_DIRECTORIES": filepath.Join(base, "extra"), "CLAUDE_CODE_REMOTE": "true"})
	roots, err := Roots(project)
	restore()
	if err != nil || RootsText(roots) != "alice/SE (host, "+project+")\nalice/kern (host, "+filepath.Join(base, "extra")+
		")\nalice/obs (cloud, "+filepath.Join(base, "work", "obs")+")" {
		t.Fatalf("the host's roots: %q %v", RootsText(roots), err)
	}

	defer env(map[string]string{})()
	if _, err := Roots(project); err == nil || !strings.Contains(err.Error(), "names no [work] repositories") {
		t.Fatalf("no root: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "se.toml"), []byte("[work]\nrepositories = [\"SE\", \"carol/lib\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	roots, err = Roots(project)
	if err != nil || RootsText(roots) != "alice/SE (override)\ncarol/lib (override)" {
		t.Fatalf("the override: %q %v", RootsText(roots), err)
	}
}

type recorder struct{ commands []string }

func (r *recorder) Run(_ context.Context, c git.Command) (string, error) {
	r.commands = append(r.commands, strings.Join(c.Args, " "))
	return "worktree " + c.Dir + "\nHEAD abc\n", nil
}

// An ask reads and writes nothing: git is asked only to list the worktrees, and no file under the
// checkout changes; the queue is built from what was read.
func TestAnAskWritesNothing(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, ".se", "work", "notes")
	if err := os.MkdirAll(notes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(notes, "n.md"), []byte("# A note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := tree(t, dir)
	r := &recorder{}
	defer git.Use(r)()
	local, err := ReadLocal(dir)
	if err != nil || len(local) != 1 || len(local[0].Notes) != 1 || local[0].Notes[0].Title != "A note" {
		t.Fatalf("local %+v %v", local, err)
	}
	s := state(nil, nil)
	s.Worktrees = local
	if head := Of(Build(s), Worker)[0]; head.Place != OpenNotes {
		t.Fatalf("head %+v", head)
	}
	if strings.Join(r.commands, "|") != "worktree list --porcelain" {
		t.Fatalf("git was asked %q", r.commands)
	}
	if after := tree(t, dir); after != before {
		t.Fatalf("the ask changed the checkout:\n%s\n%s", before, after)
	}
}

func tree(t *testing.T, dir string) string {
	var b bytes.Buffer
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil {
			b.WriteString(p + " " + info.ModTime().Format(time.RFC3339Nano) + "\n")
		}
		return nil
	})
	return b.String()
}

// Without --role the role is SE_ROLE, the session's agent, se inside Claude Code, else the person.
func TestTheDefaultRole(t *testing.T) {
	for want, vars := range map[string]map[string]string{
		Worker: {"SE_ROLE": "worker", "CLAUDECODE": "1"},
		SE:     {"CLAUDECODE": "1"},
		Person: {},
	} {
		restore := env(vars)
		if got := DefaultRole(); got != want {
			t.Errorf("%v: %s, want %s", vars, got, want)
		}
		restore()
	}
}

// At a person's terminal the queue opens as one page; --text and --json write none, and an agent's
// role prints its text.
func TestThePageOpensOnlyForThePersonAtATerminal(t *testing.T) {
	q := Build(state([]snapIssue{issue(50, "decide", "", PersonLabel)}, nil))
	oldCore, oldPage, oldTerminal := FromCore, Page, Terminal
	defer func() { FromCore, Page, Terminal = oldCore, oldPage, oldTerminal }()
	FromCore = func(string, time.Duration) (Queue, error) { return q, nil }
	Terminal = func() bool { return true }
	pages := 0
	Page = func(got Queue, role string) (string, bool, error) {
		pages++
		return filepath.Join(os.TempDir(), "se-work-queue", "work-queue.html"), false, nil
	}
	ask := func(args ...string) string {
		var out, errs bytes.Buffer
		if code := cli.Run("se", append([]string{Served, "--root", t.TempDir()}, args...), &out, &errs); code != 0 {
			t.Fatalf("%v: exit %d: %s", args, code, errs.String())
		}
		return out.String()
	}
	defer env(map[string]string{})()
	cli.Add(Verb)
	if got := ask("--role", Person); pages != 1 || strings.TrimSpace(got) != filepath.Join(os.TempDir(), "se-work-queue", "work-queue.html") {
		t.Fatalf("the person's page: %d pages, %q", pages, got)
	}
	ask("--role", Person, "--text")
	ask("--role", Person, "--json")
	if got := ask("--role", Worker, "--head"); pages != 1 || !strings.HasPrefix(got, "Nothing: nothing to do") {
		t.Fatalf("%d pages; the worker reads %q", pages, got)
	}
}

// One state, every place a role's queue gives an issue is the lane the Timeline shows it in: the
// startable work is Next, a delivery Waiting, what needs the person Needs you, the backlog Backlog.
func TestThePlacesAgreeWithTheLanes(t *testing.T) {
	q := Build(state([]snapIssue{
		issue(60, "ready", "", WorkLabel, ReadyLabel), issue(61, "ask", "", PersonLabel),
		issue(62, "idea", "", Backlogged), issue(63, "delivered", "", WorkLabel, InProgress),
	}, []snapPull{{Number: 64, Repo: homeRepo, State: "open", Base: "main", Body: "Work issue: #63\n" + ReportMarker}}))
	lane := map[string]string{Next: "next", NeedsYou: "needs-you", ClarifyBacklog: "backlog"}
	for _, e := range q.Entries {
		if want, ok := lane[e.Place]; ok && q.Lanes[key(e.Repo, e.Number)] != want {
			t.Errorf("%s places #%d in %s, the Timeline in %q", e.Role, e.Number, e.Place, q.Lanes[key(e.Repo, e.Number)])
		}
	}
	if q.Lanes[key(homeRepo, 63)] != "waiting" || Of(q, Integrator)[0].Place != Waiting {
		t.Errorf("the delivery: lane %q, integrator %+v", q.Lanes[key(homeRepo, 63)], Of(q, Integrator)[0])
	}
}

type (
	snapIssue = snap.Issue
	snapPull  = snap.Pull
)

// The core's whole lists make the queue complete as its open list would: an open issue list asking
// no label and an open pull list of each repository; a labelled list leaves it partial.
func TestWholeListsMakeTheQueueComplete(t *testing.T) {
	read := time.Date(2026, 11, 29, 11, 0, 0, 0, time.UTC)
	in := In{Root: Read{Roots: []Root{{Repo: "alice/app", Source: FromOverride}}, Home: "alice/app", Limit: -1},
		IssueLists: map[string]github.List{"alice.app.open.ready": {Repo: "alice/app", State: "open", Labels: []string{"ready"}, Read: read}}}
	if q := Derive(in, now); q.Complete {
		t.Fatalf("a labelled list made the queue complete: %+v", q)
	}
	in.IssueLists["alice.app.open"] = github.List{Repo: "alice/app", State: "open", Read: read, Data: []any{
		map[string]any{"number": float64(1), "title": "one", "state": "open", "labels": []any{map[string]any{"name": "work"}, map[string]any{"name": "ready"}}},
		map[string]any{"number": float64(2), "title": "a pull", "state": "open", "pull_request": map[string]any{}}}}
	in.PullLists = map[string]github.List{"alice.app.open": {Repo: "alice/app", State: "open", Read: read, Data: []any{}}}
	q := Derive(in, now)
	if !q.Complete || q.Issues != 1 || !q.Since.Equal(read) || Of(q, Worker)[0].Number != 1 {
		t.Fatalf("whole lists: %+v", q)
	}
}

// The page's fields: the head with its step, link, templates and why, every later item one a line,
// and the read; each time is written as its day, as obs refuses a time of day in a page.
func TestThePageFieldsPutTheHeadFirst(t *testing.T) {
	q := Queue{Since: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC), Complete: true, Issues: 2, Repositories: []string{"alice/app"},
		Entries: []Item{
			{Role: SE, Place: Next, Repo: "alice/app", Number: 3, Title: "not the person's"},
			{Role: Person, Place: NeedsYou, Repo: "alice/app", Number: 12, Title: "decide the layout", Link: "https://example.com/12",
				Step: "decide it with SE", Templates: []string{"decision"}, Why: "created 2026-11-20T10:00:00Z"},
			{Role: Person, Place: OwnerSteps, Repo: "alice/app", Number: 14, Title: "rotate the token"}}}
	head, queue, read := PageFields(q, Person)
	if head != "Needs you: alice/app#12 decide the layout. Step: decide it with SE. Link: <https://example.com/12>. Templates: decision. Why: created 20 Nov 2026." ||
		strings.Join(queue, "|") != "Owner steps: alice/app#14 rotate the token" ||
		read != "Complete: 2 issues and 0 pull requests open in alice/app, since 29 Nov 2026." {
		t.Fatalf("head %q, queue %q, read %q", head, queue, read)
	}
}

// An ask may name the one part it reads: holds alone keeps the holds and drops the items, the
// lanes and their rules; a part the queue has not is refused, naming the parts.
func TestAnAskNamesThePartItReads(t *testing.T) {
	ask := `{"repositories": ["alice/app"], "complete": true, "only": "%s", "issues": [
		{"number": 1, "repo": "alice/app", "state": "open", "title": "a", "labels": [{"name": "work"}, {"name": "ready"}]},
		{"number": 2, "repo": "alice/app", "state": "open", "title": "b", "labels": [{"name": "work"}]}]}`
	q, err := Answer(strings.NewReader(fmt.Sprintf(ask, "holds")))
	if err != nil || len(q.Entries) != 0 || len(q.Lanes) != 0 || q.LaneRules != nil ||
		q.Holds["alice/app#2"] != "not labelled work and ready" {
		t.Fatalf("holds: %v, %+v", err, q)
	}
	if _, err := Answer(strings.NewReader(fmt.Sprintf(ask, "all"))); err == nil ||
		!strings.Contains(err.Error(), "lanes, rules, worker, holds, or none") {
		t.Fatalf("a part the queue has not: %v", err)
	}
}
