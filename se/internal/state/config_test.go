package state

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
)

// schema is the key schema of the tests.
var schema = Schema{"rule.doc-003.on": true, "rule.tst-002.level": "error", "learn.retro_every": 20}

// project is an SE project whose se.toml at HEAD sets rule.doc-003.on, on the branch.
func project(t *testing.T, branch string) (sio.IO, *files.Fake, *git.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default})
	g := git.NewFake(tree)
	g.Init("main")
	if err := tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.doc-003.on = false\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if branch != "main" {
		if err := g.CheckoutNew(branch); err != nil {
			t.Fatal(err)
		}
	}
	return sio.IO{Files: tree, Git: g, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Harness: harness.NewFake(nil), Env: map[string]string{}}, tree, g
}

// C04 error 5 and C37 use 6 (CR-5 D1, D2): a project set on an se.toml changed by hand starts from HEAD's se.toml,
// names the dropped change, and commits se.toml alone.
func TestSetProjectAfterHandEdit(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.doc-003.on = false\nlearn.x = 3\n"))
	_ = tree.Seed("notes/wip.md", []byte("wip\n"))
	a := config(x, schema, "", "cli", "se config set", []string{"set", "rule.tst-002.level", "warning", "--project", "--reason", "r"})
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "learn.x = 3") {
		t.Fatalf("got %+v", a)
	}
	b, _ := tree.Read("se.toml")
	if s := string(b); !strings.Contains(s, "rule.doc-003.on = false") || !strings.Contains(s, "rule.tst-002.level") || strings.Contains(s, "learn.x") {
		t.Fatalf("se.toml is %q", s)
	}
	l, _ := g.Log("HEAD")
	if !slices.Equal(l[0].Files, []string{"se.toml"}) {
		t.Fatalf("committed %v", l[0].Files)
	}
	if ch, _ := g.Changed("HEAD"); !slices.Equal(ch, []string{"notes/wip.md"}) {
		t.Fatalf("left %v", ch)
	}
}

// C02 error 4 (CR-5 D16): a project setting on the default branch is refused, and nothing changes.
func TestSetProjectOnDefaultBranch(t *testing.T) {
	x, tree, _ := project(t, "main")
	a := config(x, schema, "", "cli", "se config set", []string{"set", "rule.tst-002.level", "warning", "--project", "--reason", "r"})
	if a.Kind != cli.Refusal || a.Note.Cause != "main is the default branch; only se land writes it" {
		t.Fatalf("got %+v", a)
	}
	if b, _ := tree.Read("se.toml"); strings.Contains(string(b), "tst-002") {
		t.Fatalf("se.toml changed: %q", b)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project `se config set` refuses and writes nothing.
func TestSetInForeignProject(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default})
	x := sio.IO{Files: tree, Git: git.NewFake(tree), Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)),
		Env: map[string]string{}}
	a := config(x, schema, "c1", "cli", "se config set", []string{"set", "rule.tst-002.level", "warning"})
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "foreign project") {
		t.Fatalf("got %+v", a)
	}
	for _, p := range []string{".se/sessions/c1.toml", ".se/op.log"} {
		if _, err := tree.Read(p); err == nil {
			t.Errorf("wrote %s", p)
		}
	}
}

// Finding 15 of the wave 1 review (CR-5 D5): the harness names the caller. A call with the chat of an agent's shell
// call is the agent's, and its `se config set` is refused; the person's call has no chat.
func TestConfigCaller(t *testing.T) {
	x, _, _ := project(t, "work")
	x.Env = map[string]string{"SE_CHAT_ID": "c1"}
	if a := Config(x, schema, []string{"set", "rule.tst-002.level", "warning"}); a.Kind != cli.Refusal ||
		!strings.Contains(a.Note.Cause, "only the person changes settings") {
		t.Fatalf("agent: %+v", a)
	}
	x.Env = map[string]string{}
	if a := Config(x, schema, []string{"set", "rule.tst-002.level", "warning"}); a.Kind != cli.Refusal ||
		!strings.Contains(a.Note.Cause, "no chat to set it for") {
		t.Fatalf("person: %+v", a)
	}
}

// C25 use 1: a session start answers the mode and the state, with exit 0 (finding 20: never a hook error).
func TestStartSaysModeAndState(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	api.Registry["E6.resolve_finding"] = func(sio.IO, json.RawMessage) (any, error) { return nil, nil }
	defer delete(api.Registry, "E6.resolve_finding")
	x.Env = map[string]string{"CLAUDE_ENV_FILE": "/harness/env/c1.sh"}
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if a.Kind != cli.Done || a.Result != "mode: SE\nno steps done; next: kickoff Kickoff" || len(a.Warnings) > 0 {
		t.Fatalf("got %+v", a)
	}
}

// Finding 1 of the wave 2 review (C39 use 5, CR-5 D5): the session start names the chat to every later shell call
// of the agent, through the harness's env file, so the agent's `se config set` is refused.
func TestStartNamesTheChat(t *testing.T) {
	x, _, _ := project(t, "work")
	h := harness.NewFake(nil)
	x.Harness = h
	x.Env = map[string]string{"CLAUDE_ENV_FILE": "/harness/env/c1.sh"}
	if a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if got := h.EnvFiles["/harness/env/c1.sh"]; got != "export SE_CHAT_ID=c1\n" {
		t.Fatalf("env file %q", got)
	}
	// with no env file the session start warns (C39 use 6, CR-6 E11)
	x.Env = map[string]string{}
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
	if !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, "CLAUDE_ENV_FILE") }) {
		t.Fatalf("no env file: %+v", a)
	}
	x.Env = map[string]string{"SE_CHAT_ID": "c1"}
	if a := Config(x, schema, []string{"set", "rule.tst-002.level", "warning"}); a.Kind != cli.Refusal {
		t.Fatalf("the agent's set: %+v", a)
	}
}
