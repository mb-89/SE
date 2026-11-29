package workqueue

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kern/v4/git"
	"kern/v4/host"
	"kern/v4/mcp"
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
