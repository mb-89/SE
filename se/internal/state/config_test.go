package state

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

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
	tree := files.NewFake(files.Rules{Owners: files.Default()})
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

// C04 use 6, C37 use 6 (CR-5 D1): a project set on an se.toml changed by hand keeps the hand edit (it applies at
// the next read) and commits se.toml alone.
func TestSetProjectAfterHandEdit(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.doc-003.on = false\nlearn.x = 3\n"))
	_ = tree.Seed("notes/wip.md", []byte("wip\n"))
	a := config(x, schema, "", "cli", "se config set", []string{"set", "rule.tst-002.level", "warning", "--project", "--reason", "r"})
	if a.Kind != cli.Done || len(a.Warnings) != 0 {
		t.Fatalf("got %+v", a)
	}
	b, _ := tree.Read("se.toml")
	if s := string(b); !strings.Contains(s, "rule.doc-003.on = false") || !strings.Contains(s, "rule.tst-002.level") || !strings.Contains(s, "learn.x") {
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
	if a.Kind != cli.Refusal || a.Note.Cause != "main is the default branch; only se push dev writes it" {
		t.Fatalf("got %+v", a)
	}
	if b, _ := tree.Read("se.toml"); strings.Contains(string(b), "tst-002") {
		t.Fatalf("se.toml changed: %q", b)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project `se config set` refuses and writes nothing.
func TestSetInForeignProject(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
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

// C25 use 1: a session start answers first the line that names SE and its documentation (F2), then the mode and
// the state, with exit 0 (finding 20: never a hook error).
func TestStartSaysModeAndState(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	x.Env = map[string]string{"CLAUDE_ENV_FILE": "/harness/env/c1.sh"}
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if Identity != "SE 7.2.0, a systematic engineering agent. Docs: "+Docs {
		t.Fatalf("identity %q", Identity)
	}
	if a.Kind != cli.Done || a.Result != Identity+"\nmode: SE\nno steps done; out of date: kickoff, 6.1-6.3; next: kickoff" || len(a.Warnings) > 0 {
		t.Fatalf("got %+v", a)
	}
}

// Finding 16 of the wave 3 review (F13, F14): in a foreign project the session start says only the mode: no state,
// no next step and no warning steer the agent to SE's process, and nothing is written in the repository.
func TestStartInAForeignProject(t *testing.T) {
	x, tree, _ := project(t, "work")
	tree.Delete("se.toml")
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if a.Kind != cli.Done || strings.Contains(a.Result, "next") || !strings.HasPrefix(a.Result, "mode: foreign") || len(a.Warnings) > 0 {
		t.Fatalf("got %+v", a)
	}
	if _, err := tree.Read(".se/op.log"); err == nil {
		t.Fatal("an op log in a foreign project")
	}
	// CR-9 K2 (C25 use 3; UC6, Q3): it says what SE does there; the guard does not fire there.
	if want := "mode: foreign project: SE follows the house rules and writes nothing of its own here; se new makes it an SE project"; a.Result != want {
		t.Fatalf("got %q, want %q", a.Result, want)
	}
	// With no repository the guard does not fire either; se new <name> makes a project in a new folder.
	x.Git = git.NewFake(tree)
	if a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"}); a.Result != "mode: foreign: not a Git repository; SE writes nothing of its own here; se new <name> starts an SE project" {
		t.Fatalf("no repository: %+v", a)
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

// Finding 21 of the wave 2 review (C43, F33): an unknown key is refused with the closest keys; the remedy gives a
// whole command only when one reading is certain (one closest key that takes the value).
func TestUnknownKeyClosest(t *testing.T) {
	x, _, _ := project(t, "work")
	for args, want := range map[string]string{
		"learn.retro_evry 5":      "/se-config set learn.retro_every 5",
		"rule.tst-002.levl loud":  "use rule.tst-002.level",
		"rule.doc-003.of 1":       "use rule.doc-003.on",
		"learn.retro_every.x yes": "use learn.retro_every",
	} {
		a := Config(x, schema, append([]string{"set"}, strings.Fields(args)...))
		if a.Kind != cli.Refusal || a.Note.Remedy != want {
			t.Errorf("%s: %+v", args, a)
		}
	}
}

// Finding 20 of the wave 2 review (C25 use 1): the session start logs the SE version and the harness name and
// version; the version comes from the chat's transcript (CR-7 G6), never from a variable.
func TestStartLogsTheHarnessVersion(t *testing.T) {
	x, tree, _ := project(t, "work")
	x.Env = map[string]string{"CLAUDE_CODE_VERSION": "9.9.9"}
	Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "harness=claude\tharness_version=unknown") {
		t.Fatalf("no transcript: op log %q", b)
	}
	x.Harness.(*harness.Fake).Chats["c1"] = []string{`{"type":"user","version":"2.1.3"}`}
	Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "harness=claude\tharness_version=2.1.3") {
		t.Fatalf("op log %q", b)
	}
}

// Finding 10 of the wave 2 review (C04: TOML 1.0): a set changes the one line of its key and keeps the comments,
// the blank lines and the tables of the layer; inline tables and arrays over several lines are read as TOML reads
// them.
func TestSetKeepsTheLayout(t *testing.T) {
	x, tree, g := project(t, "work")
	toml := "format = \"settings/1\"\n# why: the team agreed\nlearn.retro_every = 10 # every ten\n\n" +
		"[rule.tst-002]\n# warnings only for now\nlevel = \"warning\"\n"
	_ = tree.Seed("se.toml", []byte(toml))
	if _, err := g.CommitAll("hand\n\nSE-Setting: learn.retro_every=10", false); err != nil {
		t.Fatal(err)
	}
	set := func(k, v string) {
		t.Helper()
		if a := Config(x, schema, []string{"set", k, v, "--project", "--reason", "r"}); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Fatalf("set %s: %+v", k, a)
		}
	}
	set("learn.retro_every", "12")
	set("rule.tst-002.level", "error")
	set("rule.doc-003.on", "true")
	want := "format = \"settings/1\"\n# why: the team agreed\nlearn.retro_every = 12 # every ten\nrule.doc-003.on = true\n\n" +
		"[rule.tst-002]\n# warnings only for now\nlevel = \"error\"\n"
	if b, _ := tree.Read("se.toml"); string(b) != want {
		t.Fatalf("se.toml:\n%s", b)
	}
	keys, err := settings([]byte("rule = { tst-002 = { level = \"info\" }, doc-003.on = false }\nlist = [\n  \"a\",\n  \"b = c\",\n]\n"))
	if err != nil || keys["rule.tst-002.level"] != "info" || keys["rule.doc-003.on"] != "false" || keys["list"] != `["a", "b = c"]` || len(keys) != 3 {
		t.Fatalf("keys: %v %v", keys, err)
	}
}

// Finding 8 of the wave 5 review (C33, C04): `/se-config reset <key>` removes the key from the chat layer, logged
// with the file's hash, so the project value or the default holds again. A key the chat does not set changes
// nothing; an unknown key is refused with the closest keys; the agent's reset is refused like its set.
func TestResetRemovesTheChatSetting(t *testing.T) {
	x, tree, _ := project(t, "work")
	typed := func(args string) cli.Answer {
		t.Helper()
		return Typed(x, schema, sio.Event{Kind: "prompt", Name: "se-config", Chat: "c1", Args: args})
	}
	for _, args := range []string{"set rule.tst-002.level warning", "set rule.doc-003.on true"} {
		if a := typed(args); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", args, a)
		}
	}
	if a := typed("reset rule.doc-003.on"); a.Kind != cli.Done || a.Result != "reset for this chat; logged" {
		t.Fatalf("reset: %+v", a)
	}
	if b, _ := tree.Read(".se/sessions/c1.toml"); string(b) != "format = \"settings/1\"\nrule.tst-002.level = \"warning\"\n" {
		t.Fatalf("chat layer %q", b)
	}
	in := Read(x, schema, "c1")
	if v, err := in.Get("rule.doc-003.on"); err != nil || v != (Value{false, "project"}) {
		t.Fatalf("after reset: %+v %v", v, err)
	}
	if v, _ := in.Get("rule.tst-002.level"); v != (Value{"warning", "chat"}) {
		t.Fatalf("the other key: %+v", v)
	}
	for _, f := range in.Found() {
		if f.Path == ".se/sessions/c1.toml" && f.Severity != "" {
			t.Fatalf("a finding after reset: %+v", f)
		}
	}
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "\tprompt\t/se-config reset rule.doc-003.on\tok\t.se/sessions/c1.toml sha256=") {
		t.Fatalf("op log %q", b)
	}
	if a := typed("reset rule.doc-003.on"); a.Kind != cli.Done || a.Result != "rule.doc-003.on is not set for this chat; nothing changed" {
		t.Fatalf("again: %+v", a)
	}
	if a := typed("reset rule.doc-03.on"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no setting rule.doc-03.on") {
		t.Fatalf("unknown key: %+v", a)
	}
	if a := typed("reset"); a.Kind != cli.Refusal || a.Note.Remedy != "/se-config reset <key>" {
		t.Fatalf("no key: %+v", a)
	}
	x.Env = map[string]string{"SE_CHAT_ID": "c1"}
	if a := Config(x, schema, []string{"reset", "rule.tst-002.level"}); a.Kind != cli.Refusal ||
		a.Note.Cause != "only the person changes settings: type /se-config reset rule.tst-002.level" {
		t.Fatalf("the agent's reset: %+v", a)
	}
}

// Finding 5 of the wave 5 review (C04: TOML 1.0): se.toml is read by a TOML 1.0 library: quoted keys, literal
// strings and tables count. A set on such a file keeps it TOML with the value set. A file that is no TOML has no
// keys: show names the cause, and set refuses with it.
func TestSettingsAreTOML(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.toml", []byte("\"format\" = 'settings/1'\n[\"learn\"]\n\"retro_every\" = 10\n[rule.'tst-002']\nlevel = '''warning'''\n"))
	if _, err := g.CommitAll("hand\n\nSE-Setting: learn.retro_every=10", false); err != nil {
		t.Fatal(err)
	}
	get := func(key string, want Value) {
		t.Helper()
		if v, err := Read(x, schema, "").Get(key); err != nil || v != want {
			t.Fatalf("%s: %+v %v, want %+v", key, v, err, want)
		}
	}
	get("learn.retro_every", Value{10, "project"})
	get("rule.tst-002.level", Value{"warning", "project"})
	if a := Config(x, schema, []string{"set", "learn.retro_every", "12", "--project", "--reason", "r"}); a.Kind != cli.Done {
		t.Fatalf("set: %+v", a)
	}
	get("learn.retro_every", Value{12, "project"})
	get("rule.tst-002.level", Value{"warning", "project"})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nlearn.retro_every = \n"))
	if _, err := g.CommitAll("broken", false); err != nil {
		t.Fatal(err)
	}
	if a := Config(x, schema, []string{"show"}); len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "se.toml is no TOML 1.0") {
		t.Fatalf("show: %+v", a)
	}
	if a := Config(x, schema, []string{"set", "learn.retro_every", "12", "--project", "--reason", "r"}); a.Kind != cli.Refusal ||
		!strings.Contains(a.Note.Cause, "se.toml is no TOML 1.0") || a.Note.Remedy != "fix se.toml, or undo the change" {
		t.Fatalf("set: %+v", a)
	}
}

// Findings 48 and 53 of the prose review: a refusal names the word that is wrong; the warning of a session start
// with no env file says it once, with one remedy.
func TestConfigNamesTheWrongWord(t *testing.T) {
	x, _, _ := project(t, "work")
	for _, c := range []struct {
		args          []string
		cause, remedy string
	}{
		{[]string{"show", "--help"}, "unknown option --help for show", "show, with nothing after it"},
		{[]string{"show", "all"}, "unknown word all after show", "show, with nothing after it"},
		{[]string{"list"}, "unknown verb list", "show, set <key> <value> or reset <key>"},
		{nil, "no verb", "show, set <key> <value> or reset <key>"},
	} {
		if a := Config(x, schema, c.args); a.Kind != cli.Refusal || a.Note != (cli.Note{Cause: c.cause, Remedy: c.remedy}) {
			t.Errorf("%v: %+v", c.args, a)
		}
	}
	x.Env = map[string]string{}
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if len(a.Warnings) != 1 || a.Warnings[0] != (cli.Note{Cause: "CLAUDE_ENV_FILE is not set, so SE counts the agent's shell calls as the person's", Remedy: "start the chat again"}) {
		t.Errorf("no env file: %+v", a.Warnings)
	}
}

// C04 error 4 (A14): with no chat file the chat layer is rebuilt from the person's /se-config commands in the chat's
// transcript, in order; a refused command, a project set and the agent's words count for nothing. A later set
// keeps what was rebuilt.
func TestChatLayerFromTheTranscript(t *testing.T) {
	x, tree, _ := project(t, "work")
	user := func(text string) string {
		return `{"type":"user","sessionId":"c1","message":{"role":"user","content":` + strconv.Quote(text) + `}}`
	}
	x.Harness.(*harness.Fake).Chats["c1"] = []string{
		user("/se-config set rule.tst-002.level warning"),
		user("/se-config set learn.retro_every 7"),
		user("/se-config reset learn.retro_every"),
		user("/se-config set learn.retro_every many"),
		user("/se-config set rule.doc-003.on true --project --reason r"),
		`{"type":"assistant","message":{"role":"assistant","content":"/se-config set rule.tst-002.level info"}}`,
		user("<command-name>/se-config</command-name>\n<command-args>set learn.retro_every 9</command-args>"),
	}
	in := Read(x, schema, "c1")
	for key, want := range map[string]Value{"rule.tst-002.level": {"warning", "chat"}, "learn.retro_every": {9, "chat"},
		"rule.doc-003.on": {false, "project"}} {
		if v, err := in.Get(key); err != nil || v != want {
			t.Errorf("%s: %+v %v", key, v, err)
		}
	}
	if a := config(x, schema, "c1", "prompt", "/se-config set", []string{"set", "rule.tst-002.level", "info"}); a.Kind != cli.Done {
		t.Fatalf("set: %+v", a)
	}
	if b, _ := tree.Read(".se/sessions/c1.toml"); !strings.Contains(string(b), "learn.retro_every = 9") {
		t.Fatalf("chat file: %s", b)
	}
}
