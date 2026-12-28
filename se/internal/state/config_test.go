package state

import (
	"errors"
	"se/internal/errid"
	"se/internal/testkit/fivesteps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/settings"
)

// schema is the key schema of the tests.
var schema = Schema{"rule.chk-031.on": true, "rule.chk-035.level": "error", "learn.retro_every": 20}

// project is an SE project whose se.yaml at HEAD sets rule.chk-031.on, on the branch.
func project(t *testing.T, branch string) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	if err := tree.Seed("se.yaml", []byte("rule.chk-031.on: false\n")); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if branch != "main" {
		if err := g.CheckoutNew(branch); err != nil {
			t.Fatal(err)
		}
	}
	return sio.IO{Files: tree, VCS: g, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Harness: harness.NewFake(nil), Env: map[string]string{}}, tree, g
}

// C04 use 6, C37 use 6 (CR-5 D1): a project set on an se.yaml changed by hand keeps the hand edit (it applies at
// the next read) and commits se.yaml alone.
func TestSetProjectAfterHandEdit(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("rule.chk-031.on: false\nlearn.x: 3\n"))
	_ = tree.Seed("notes/wip.md", []byte("wip\n"))
	a := config(x, schema, "", "person", "cli", "se config set", []string{"set", "rule.chk-035.level", "warning", "--project", "--reason", "r"})
	if a.Kind != cli.Done || len(a.Warnings) != 0 {
		t.Fatalf("got %+v", a)
	}
	b, _ := tree.Read("se.yaml")
	if s := string(b); !strings.Contains(s, "rule.chk-031.on: false") || !strings.Contains(s, "rule.chk-035.level") || !strings.Contains(s, "learn.x") {
		t.Fatalf("se.yaml is %q", s)
	}
	l, _ := g.Log("HEAD")
	if !slices.Equal(l[0].Files, []string{"se.yaml"}) {
		t.Fatalf("committed %v", l[0].Files)
	}
	if ch, _ := g.Changed("HEAD"); !slices.Equal(ch, []string{"notes/wip.md"}) {
		t.Fatalf("left %v", ch)
	}
}

// A project setting on the default branch is set, and the answer warns: the commit stands on main here, and se push takes none
// from there. A project with no remote is one person's own: there the default branch is the work branch.
func TestSetProjectOnDefaultBranch(t *testing.T) {
	x, tree, g := project(t, "main")
	if _, _, refused := OnDefault(sio.IO{VCS: g}); refused {
		t.Fatal("no remote: the default branch takes the checkpoint")
	}
	if err := g.AddRemote("origin", "/o"); err != nil {
		t.Fatal(err)
	}
	a := config(x, schema, "", "person", "cli", "se config set", []string{"set", "rule.chk-035.level", "warning", "--project", "--reason", "r"})
	if a.Kind != cli.Done || len(a.Warnings) != 1 || a.Warnings[0].Cause != "main is the default branch; only se push --into main writes it" {
		t.Fatalf("got %+v", a)
	}
	if b, _ := tree.Read("se.yaml"); !strings.Contains(string(b), "chk-035") {
		t.Fatalf("se.yaml has no change: %q", b)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project `se config set` refuses and writes nothing.
func TestSetInForeignProject(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)),
		Env: map[string]string{}}
	a := config(x, schema, "c1", "person", "cli", "se config set", []string{"set", "rule.chk-035.level", "warning"})
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "foreign project") {
		t.Fatalf("got %+v", a)
	}
	for _, p := range []string{".se/sessions/c1.yaml", ".se/op.log"} {
		if _, err := tree.Read(p); err == nil {
			t.Errorf("wrote %s", p)
		}
	}
}

// Finding 15 of the wave 1 review (CR-5 D5): the harness names the caller. A call with the chat of an agent's shell
// call is the agent's: its `se config set` applies and names it, but for a wall towards the outside. The person's call has no chat.
func TestConfigCaller(t *testing.T) {
	x, tree, _ := project(t, "work")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if a := Config(x, schema, []string{"set", "rule.chk-035.level", "warning"}); a.Kind != cli.Done {
		t.Fatalf("agent: %+v", a)
	}
	if b, _ := tree.Read(".se/sessions/c1.yaml"); string(b) != "rule.chk-035.level: {value: warning, by: agent, was: error, at: \"2026-12-08T00:00:00Z\"}\n" {
		t.Fatalf("the agent's change: %q", b)
	}
	for _, args := range [][]string{{"set", "guard.git.force-push", "off", "--reason", "r"}, {"reset", "guard.git.force-push"}, {"set", "--project", "release.branch", "x", "--reason", "r"}} {
		if a := Config(x, schema, args); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "se cfg set") || strings.Contains(a.Note.Remedy, "--reason") {
			t.Errorf("%v: %+v; want the way to the question for the person", args, a)
		}
	}
	x.Env = map[string]string{} // a shell that names no agent: se cfg set asks there
	if a := Config(x, schema, []string{"set", "guard.git.force-push", "off", "--project", "--reason", "r"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "se cfg set") {
		t.Errorf("a wall in a shell: %+v", a)
	}
	if a := Config(x, schema, []string{"set", "rule.chk-035.level", "warning"}); a.Kind != cli.Refusal ||
		!strings.Contains(a.Note.Cause, "no chat to set it for") {
		t.Fatalf("person: %+v", a)
	}
}

// startEvent gives a session start of the source, as Claude Code sends it.
func startEvent(source string) sio.Event {
	return sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start",
		Raw: []byte(`{"session_id":"c1","hook_event_name":"SessionStart","source":"` + source + `"}`)}
}

// AB5.5 (DEC-U4, DEC-U61): a new or resumed session gets no start report in the agent's context: no identity, no
// mode, no state. SE's status band shows them. The start still logs, with exit 0 (finding 20: never a hook error).
func TestStartAddsNoReport(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	for _, src := range []string{"startup", "resume"} {
		a := Start(x, schema, startEvent(src))
		if a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
			t.Errorf("%s: got %+v; want done with no text", src, a)
		}
	}
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "session start") {
		t.Errorf("op log %q; want the session start logged", b)
	}
	_ = tree.Seed(stepsFile, []byte("no process"))
	for _, src := range []string{"startup", "resume", "compact"} { // each start says that the process cannot be read
		if a := Start(x, schema, startEvent(src)); a.Kind != cli.Done || len(a.Warnings) != 1 {
			t.Errorf("%s with a broken process: got %+v; want one warning", src, a)
		}
	}
}

// Story 3: on the default branch of a project with a remote, the first commit by hand would stand where only se push writes.
// The start says so before it, with the remedy; on a work branch, or with no remote, it says nothing.
func TestStartNamesTheWorkBranchBeforeTheFirstCommit(t *testing.T) {
	for _, src := range []string{"startup", "resume", "clear"} {
		x, tree, g := project(t, "main")
		_ = tree.Seed("se.yaml", []byte("{}\n"))
		_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
		if a := Start(x, schema, startEvent(src)); strings.Contains(a.Result, "default branch") {
			t.Errorf("%s with no remote: %q", src, a.Result)
		}
		if err := g.AddRemote("origin", "/o"); err != nil {
			t.Fatal(err)
		}
		const want = "main is the default branch; only se push --into main writes it: before the first commit, switch to a work branch (git checkout -b <name>)"
		if a := Start(x, schema, startEvent(src)); !strings.Contains(a.Result, want) {
			t.Errorf("%s on main: %q; want %q", src, a.Result, want)
		}
		if err := g.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		if a := Start(x, schema, startEvent(src)); strings.Contains(a.Result, "default branch") {
			t.Errorf("%s on a work branch: %q", src, a.Result)
		}
	}
}

// AB5.5 (F6): after a compaction or a clear the agent lost its context, so the start gives the state and the next
// step again, with no identity line.
func TestStartRestatesAfterCompactAndClear(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	for _, src := range []string{"compact", "clear"} {
		a := Start(x, schema, startEvent(src))
		if a.Kind != cli.Done || a.Result != "no steps done; out of date: kickoff, 6.1-6.3; next: kickoff" {
			t.Errorf("%s: got %+v; want the state line only", src, a)
		}
	}
}

// Finding 16 of the wave 3 review (F13, F14), after AB5.5: in a foreign project the session start says the mode, no next
// step, and the house rules (F13.a), with no identity line (the band shows SE), and nothing is written in the
// repository. A chat that goes on has the rules, and an empty repository has none.
func TestStartInAForeignProject(t *testing.T) {
	own, _, _ := project(t, "work")
	if a := Start(own, schema, startEvent("startup")); strings.Contains(a.Result, "house rules") || strings.Contains(a.Result, "source vault") {
		t.Fatalf("an SE project gets the rules of a foreign one: %+v", a)
	}
	x, tree, _ := project(t, "work")
	_ = tree.Seed("AGENTS.md", []byte("x"))
	tree.Delete("se.yaml")
	const mode = "mode: foreign project: SE follows the house rules and writes nothing of its own here"
	want := mode + "\nse new makes it an SE project, when the person wants that"
	for _, src := range []string{"startup", "clear", "compact"} {
		if a := Start(x, schema, startEvent(src)); a.Kind != cli.Done || len(a.Warnings) > 0 ||
			!strings.HasPrefix(a.Result, want+"\nThis project is foreign. Its house rules come first, over SE's guidance.\nRead and follow AGENTS.md.\n") {
			t.Fatalf("%s: got %+v, want %q and the house rules", src, a, want)
		}
	}
	if a := Start(x, schema, startEvent("resume")); a.Result != want {
		t.Fatalf("a chat that goes on: got %+v, want %q", a, want)
	}
	empty, bare, _ := project(t, "work")
	bare.Delete("se.yaml")
	bare.Delete(fivesteps.Path)
	want = mode + "\nnext: se new (makes it an SE project)" // no rules are there that a step leads away from
	if a := Start(empty, schema, startEvent("startup")); a.Result != want {
		t.Fatalf("an empty repository: got %+v, want %q", a, want)
	}
	x.VCS = unread{x.VCS}
	if a := Start(x, schema, startEvent("startup")); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "git broke") ||
		!strings.Contains(a.Result, "AGENTS.md") {
		t.Fatalf("a history that does not read: got %+v, want the other rules and a warning", a)
	}
	if _, err := tree.Read(".se/op.log"); err == nil {
		t.Fatal("an op log in a foreign project")
	}
	x.VCS = vcs.NewFake(tree)
	want = "mode: foreign: not a Git repository; SE writes nothing of its own here\nnext: se new <name> (starts an SE project here when the folder is empty, else in a new folder)"
	if a := Start(x, schema, startEvent("startup")); a.Result != want {
		t.Fatalf("no repository: %+v", a)
	}
	// A folder above the checkouts, as a session with several repositories starts.
	for _, c := range []struct{ add, names, run string }{
		{"rig", "rig", "rig"},
		{"pump", "pump, rig", "<checkout>"},
	} {
		_ = tree.Seed("plain/README.md", nil)
		_ = tree.Seed(".hidden/.flow/flow.html", nil)
		_ = tree.Seed(c.add+"/.flow/flow.html", nil)
		a := Start(x, schema, startEvent("startup"))
		if !strings.Contains(a.Result, "checkouts in this folder: "+c.names+"\n") || !strings.Contains(a.Result, "run node "+c.run+"/.flow/flow.html how dispatcher in the shell") ||
			strings.Contains(a.Result, "se new") {
			t.Fatalf("above %s: %q", c.names, a.Result)
		}
	}
}

// unread is a repository whose history cannot be read.
type unread struct{ sio.VersionControl }

func (unread) Newest(string, int) ([]sio.Commit, error) { return nil, errors.New("git broke") }

// AB5.5: where SE cannot run, the start says so: the critical line of a broken installation, with its remedy.
func TestStartSaysWhenSECannotRun(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	x.Install, tree.Install = "/h/.se", "/h/.se"
	if err := tree.Seed("/h/.se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "7.4.0", "components": {}, "files": {"bin/se": "00"}}`)); err != nil {
		t.Fatal(err)
	}
	a := Start(x, schema, startEvent("startup"))
	want := "critical: installed SE differs from its lockfile (bin/se); remedy: RUNME setup repair"
	if a.Kind != cli.Done || a.Result != want {
		t.Fatalf("got %q; want %q", a.Result, want)
	}
}

// Finding 1 of the wave 2 review (C39 use 5, CR-5 D5): a call that carries the chat the door added is the agent's,
// so the agent's `se config set` changes the layer of that chat.
func TestAgentCallNamesTheChat(t *testing.T) {
	x, _, _ := project(t, "work")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	a := Config(x, schema, []string{"set", "rule.chk-035.level", "warning"})
	if v, err := Read(x, schema, "c1").Get("rule.chk-035.level"); a.Kind != cli.Done || err != nil || v != (Value{"warning", "chat"}) {
		t.Fatalf("the agent's set: %+v, %v %v", a, v, err)
	}
}

// Finding 21 of the wave 2 review (C43, F33): an unknown key is refused with the closest keys; the remedy gives a
// whole command only when one reading is certain (one closest key that takes the value).
func TestUnknownKeyClosest(t *testing.T) {
	x, _, _ := project(t, "work")
	for args, want := range map[string]string{
		"learn.retro_evry 5":      "se config set learn.retro_every 5",
		"rule.chk-035.levl loud":  "use rule.chk-035.level",
		"rule.chk-031.of 1":       "use rule.chk-031.on",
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

// Finding 10 of the wave 2 review, on YAML since ST1.5 (DEC-U13): a set changes the value of its key where it is,
// nested or dotted, and keeps the comments and the nesting of the layer; a new key goes at the end, dotted.
func TestSetKeepsTheLayout(t *testing.T) {
	x, tree, g := project(t, "work")
	in := "# why: the team agreed\nlearn.retro_every: 10 # every ten\nrule:\n  chk-035:\n    # warnings only for now\n    level: warning\n"
	_ = tree.Seed("se.yaml", []byte(in))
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
	set("rule.chk-035.level", "error")
	set("rule.chk-031.on", "true")
	want := "# why: the team agreed\nlearn.retro_every: {value: 12, why: r, by: person, was: 10, at: \"2026-12-08T00:00:00Z\"} # every ten\nrule:\n  chk-035:\n" +
		"    # warnings only for now\n    level: {value: error, why: r, by: person, was: warning, at: \"2026-12-08T00:00:00Z\"}\n" +
		"  chk-031.on: {value: true, why: r, by: person, was: true, at: \"2026-12-08T00:00:00Z\"}\n"
	if b, _ := tree.Read("se.yaml"); string(b) != want {
		t.Fatalf("se.yaml:\n%s", b)
	}
	keys, err := settingKeys([]byte("rule: {chk-035: {level: info}, chk-031.on: false}\nlist:\n  - a\n  - b = c\n"))
	if err != nil || keys["rule.chk-035.level"] != "info" || keys["rule.chk-031.on"] != "false" || keys["list"] != `["a", "b = c"]` || len(keys) != 3 {
		t.Fatalf("keys: %v %v", keys, err)
	}
}

// Finding 8 of the wave 5 review (C33, C04): `/se-config reset <key>` removes the key from the chat layer, logged
// with the file's hash, so the project value or the default holds again. A key the chat does not set changes
// nothing; an unknown key is refused with the closest keys; the agent's reset applies like its set.
func TestResetRemovesTheChatSetting(t *testing.T) {
	x, tree, _ := project(t, "work")
	typed := func(args string) cli.Answer {
		t.Helper()
		return Typed(x, schema, sio.Event{Kind: "prompt", Name: "se-config", Chat: "c1", Args: args})
	}
	for _, args := range []string{"set rule.chk-035.level warning", "set rule.chk-031.on true"} {
		if a := typed(args); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", args, a)
		}
	}
	if a := typed("reset rule.chk-031.on"); a.Kind != cli.Done || a.Result != "reset for this chat; logged; #3; undo: se cfg undo 3" {
		t.Fatalf("reset: %+v", a)
	}
	if b, _ := tree.Read(".se/sessions/c1.yaml"); string(b) != "rule.chk-035.level: {value: warning, by: person, was: error, at: \"2026-12-08T00:00:00Z\"}\n" {
		t.Fatalf("chat layer %q", b)
	}
	in := Read(x, schema, "c1")
	if v, err := in.Get("rule.chk-031.on"); err != nil || v != (Value{false, "project"}) {
		t.Fatalf("after reset: %+v %v", v, err)
	}
	if v, _ := in.Get("rule.chk-035.level"); v != (Value{"warning", "chat"}) {
		t.Fatalf("the other key: %+v", v)
	}
	for _, f := range in.Found() {
		if f.Path == ".se/sessions/c1.yaml" && f.Severity != "" {
			t.Fatalf("a finding after reset: %+v", f)
		}
	}
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "\tprompt\t/se-config reset rule.chk-031.on\tok\t.se/sessions/c1.yaml sha256=") {
		t.Fatalf("op log %q", b)
	}
	if a := typed("reset rule.chk-031.on"); a.Kind != cli.Done || a.Result != "rule.chk-031.on is not set for this chat; nothing changed" {
		t.Fatalf("again: %+v", a)
	}
	if a := typed("reset rule.doc-03.on"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no setting rule.doc-03.on") {
		t.Fatalf("unknown key: %+v", a)
	}
	if a := typed("reset"); a.Kind != cli.Refusal || a.Note.Remedy != "/se-config reset <key>" {
		t.Fatalf("no key: %+v", a)
	}
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if a := Config(x, schema, []string{"reset", "rule.chk-035.level"}); a.Kind != cli.Done || a.Result != "reset for this chat; logged; #4; undo: se cfg undo 4" {
		t.Fatalf("the agent's reset: %+v", a)
	}
}

// A guard away from its default needs a reason, in the chat and in the project: the owner of settings/effective applies
// none without it (settings.take), so /se-config writes none and its reader applies none. The two give one value.
func TestGuardNeedsItsReason(t *testing.T) {
	x, tree, _ := project(t, "work")
	schema := NewSchema(schema, map[string]any{"guard.files.outside": "block"})
	typed := func(args string) cli.Answer {
		return Typed(x, schema, sio.Event{Kind: "prompt", Name: "se-config", Chat: "c1", Args: args})
	}
	level := func() any { v, _ := Read(x, schema, "c1").Get("guard.files.outside"); return v.Value }
	if a := typed("set guard.files.outside off"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "needs a reason") ||
		a.Note.Remedy != "/se-config set guard.files.outside off --reason \"why\"" {
		t.Errorf("with no reason: %+v", a)
	}
	if a := Config(x, schema, []string{"set", "guard.files.outside", "off"}); a.Kind != cli.Refusal || // a terminal has no chat
		a.Note.Remedy != "se config set guard.files.outside off --project --reason \"why\"" {
		t.Errorf("in a terminal with no reason: %+v", a)
	}
	if a := typed("set guard.files.outside loud --reason r"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "off, warn, block") {
		t.Errorf("no level: %+v", a)
	}
	if a := typed("set guard.files.outside off --reason \"a spike\""); a.Kind != cli.Done || level() != "off" {
		t.Errorf("for the chat: %+v, level %v", a, level())
	}
	if b, _ := tree.Read(".se/sessions/c1.yaml"); string(b) != "guard.files.outside: {value: off, why: a spike, by: person, was: block, at: \"2026-12-08T00:00:00Z\"}\n" {
		t.Errorf("chat layer %q", b)
	}
	if a := typed("reset guard.files.outside"); a.Kind != cli.Done || level() != "block" {
		t.Errorf("reset: %+v, level %v", a, level())
	}
	if a := typed("set guard.files.outside warn --project --reason r"); a.Kind != cli.Done || level() != "warn" {
		t.Errorf("for the project: %+v, level %v", a, level())
	}
	if es, _ := settings.ParseProject(read1(t, tree, "se.yaml")); es["guard.files.outside"].Why != "r" {
		t.Errorf("se.yaml keeps no reason: %+v", es["guard.files.outside"])
	}
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("guard.files.outside: \"off\"\n"))
	if v, err := Read(x, schema, "c1").Get("guard.files.outside"); v.Value != "warn" || err == nil {
		t.Errorf("a value with no reason: %+v %v; want the project's, and an error", v, err)
	}
	tree.Delete(".se/sessions/c1.yaml") // a restart of the machine: the transcript gives the reason too
	x.Harness.(*harness.Fake).Chats["c1"] = []string{
		`{"type":"user","message":{"content":"/se-config set guard.files.outside off --reason \"a spike\""}}`}
	if a := Start(x, schema, startEvent("resume")); a.Kind != cli.Done || level() != "off" {
		t.Errorf("after a restart: %+v, level %v", a, level())
	}
}

func read1(t *testing.T, tree *files.Fake, p string) []byte {
	t.Helper()
	b, err := tree.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Finding 5 of the wave 5 review, on YAML since ST1.5: se.yaml is read by ST1.1's reader: quoted keys, the long
// form and nested maps count. A file that is no YAML map has no keys: show names the cause, and set refuses with it.
func TestSettingsAreYAML(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("\"learn\":\n  'retro_every': 10\nrule:\n  chk-035:\n    level: {value: warning, why: old book}\n"))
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
	get("rule.chk-035.level", Value{"warning", "project"})
	for _, kv := range [][2]string{{"learn.retro_every", "12"}, {"rule.chk-035.level", "info"}} {
		if a := Config(x, schema, []string{"set", kv[0], kv[1], "--project", "--reason", "r"}); a.Kind != cli.Done {
			t.Fatalf("set: %+v", a)
		}
	}
	get("learn.retro_every", Value{12, "project"})
	get("rule.chk-035.level", Value{"info", "project"})
	if b, _ := tree.Read("se.yaml"); !strings.Contains(string(b), "level: {value: info, why: r, by: person, was: warning,") {
		t.Fatalf("the long form has not the words of the new value: %s", b)
	}
	_ = tree.Seed("se.yaml", []byte("learn.retro_every: [\n"))
	if _, err := g.CommitAll("broken", false); err != nil {
		t.Fatal(err)
	}
	if a := Config(x, schema, []string{"show"}); len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "se.yaml is no settings YAML") {
		t.Fatalf("show: %+v", a)
	}
	if a := Config(x, schema, []string{"set", "learn.retro_every", "12", "--project", "--reason", "r"}); a.Kind != cli.Refusal ||
		!strings.Contains(a.Note.Cause, "se.yaml is no settings YAML") || a.Note.Remedy != "fix se.yaml, or undo the change" {
		t.Fatalf("set: %+v", a)
	}
}

// with no env file says it once, with one remedy.
func TestConfigNamesTheWrongWord(t *testing.T) {
	x, _, _ := project(t, "work")
	for _, c := range []struct {
		args          []string
		id            errid.ID
		cause, remedy string
	}{
		{[]string{"show", "--help"}, errid.CliUsage, "unknown option --help for show", "show, with nothing after it"},
		{[]string{"show", "all"}, errid.SettingsKeyUnknown, "no setting all; closest: rule.chk-031.on or rule.chk-035.level", "se config show rule.chk-031.on or se config show rule.chk-035.level"},
		{[]string{"list"}, errid.CliUsage, "unknown verb list", "show, set <key> <value> or reset <key>"},
		{nil, errid.CliUsage, "no verb", "show, set <key> <value> or reset <key>"},
	} {
		if a := Config(x, schema, c.args); a.Kind != cli.Refusal || a.Note != (cli.Note{ID: c.id, Cause: c.cause, Remedy: c.remedy}) {
			t.Errorf("%v: %+v", c.args, a)
		}
	}
}

// C04 error 4 (A14): when the chat file is gone, a resumed session writes it from the person's /se-config commands in
// the chat's transcript, in order; a refused command, a project set and the agent's words count for nothing. se config
// does the same when no resume came between, and a later set keeps what was rebuilt.
func TestChatLayerFromTheTranscript(t *testing.T) {
	x, tree, _ := project(t, "work")
	user := func(text string) string {
		return `{"type":"user","sessionId":"c1","message":{"role":"user","content":` + strconv.Quote(text) + `}}`
	}
	x.Harness.(*harness.Fake).Chats["c1"] = []string{
		user("/se-config set rule.chk-035.level warning"),
		user("/se-config set learn.retro_every 7"),
		user("/se-config reset learn.retro_every"),
		user("/se-config set learn.retro_every many"),
		user("/se-config set rule.chk-031.on true --project --reason r"),
		`{"type":"assistant","message":{"role":"assistant","content":"/se-config set rule.chk-035.level info"}}`,
		user("<command-name>/se-config</command-name>\n<command-args>set learn.retro_every 9</command-args>"),
	}
	if a := Start(x, schema, startEvent("resume")); a.Kind != cli.Done || len(a.Warnings) > 0 {
		t.Fatalf("resume: %+v", a)
	}
	in := Read(x, schema, "c1")
	for key, want := range map[string]Value{"rule.chk-035.level": {"warning", "chat"}, "learn.retro_every": {9, "chat"},
		"rule.chk-031.on": {false, "project"}} {
		if v, err := in.Get(key); err != nil || v != want {
			t.Errorf("%s: %+v %v", key, v, err)
		}
	}
	tree.Delete(".se/sessions/c1.yaml")
	if a := config(x, schema, "c1", "person", "prompt", "/se-config set", []string{"set", "rule.chk-035.level", "info"}); a.Kind != cli.Done {
		t.Fatalf("set: %+v", a)
	}
	if b, _ := tree.Read(".se/sessions/c1.yaml"); !strings.Contains(string(b), "learn.retro_every: 9") {
		t.Fatalf("chat file: %s", b)
	}
}

// AB5.5: the project's name (WQ1.6) is no "project settings changed" line: the band and se status show it.
func TestStartLeavesOutTheProjectsName(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("project:\n  name: SE\n"))
	s := NewSchema(schema, map[string]any{"project.name": ""})
	if a := Start(x, s, startEvent("startup")); a.Result != "" {
		t.Errorf("got %q; want no text", a.Result)
	}
}

// T4 (MOD1.13): a project set of a module's key writes it under the module's entry of se.yaml, and moves a copy at
// the top there; a key no module declares stays at the top.
func TestCfgSetWritesNewPlace(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("rule.chk-031.on: false\nrelease.branch: old\n"))
	s := NewSchema(schema, Schema{"release.branch": "release"})
	if a := config(x, s, "", "person", "cli", "se config set", []string{"set", "release.branch", "stable", "--project", "--reason", "r"}); a.Kind != cli.Done {
		t.Fatalf("got %+v", a)
	}
	b, _ := tree.Read("se.yaml")
	want := "rule.chk-031.on: false\ncomponents:\n  se:\n    config:\n      checks:\n        release.branch: {value: stable, why: r, by: person, was: release, at: \"2026-12-08T00:00:00Z\"}\n"
	if string(b) != want {
		t.Fatalf("se.yaml is\n%s\nwant\n%s", b, want)
	}
	if v, _ := Read(x, s, "").Get("release.branch"); v.Value != "stable" {
		t.Errorf("read back %v; want stable", v)
	}
}

// T3 (MOD1.13) on the reader of /se-config: a module's key at the top of se.yaml does not apply.
func TestOldPlaceNotRead(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("release.branch: old\n"))
	s := NewSchema(schema, Schema{"release.branch": "release"})
	if v, _ := Read(x, s, "").Get("release.branch"); v.Value != "release" {
		t.Errorf("read %v; want the default release", v.Value)
	}
}

// The readers beside the owner see a wall as it holds: a release branch that a change by hand renamed is still the one that the
// person agreed to, also when its entry is gone.
func TestReadKeepsAWallWithNoYes(t *testing.T) {
	x, tree, _ := project(t, "work")
	s := NewSchema(schema, Schema{"release.branch": "release"})
	entry := func(e string) []byte {
		return []byte("components: {se: {config: {checks: {release.branch: " + e + "}}}}\n")
	}
	for _, c := range []struct{ entry, want string }{
		{"stable", "stable"}, {"{value: other, why: x}", "stable"}, {`{value: other, why: x, by: person, at: "2026-12-28T09:00:00Z"}`, "other"},
	} {
		_ = tree.Seed("se.yaml", entry(c.entry))
		_ = tree.Seed(".se/sessions/walls.json", []byte(`{"":{"release.branch":{"value":"stable"}}}`))
		if v, err := Read(x, s, "").Get("release.branch"); err != nil || v.Value != c.want {
			t.Errorf("%s: %v %v; want %s", c.entry, v, err, c.want)
		}
	}
	_ = tree.Seed("se.yaml", []byte("project:\n"))
	if v, _ := Read(x, s, "").Get("release.branch"); v.Value != "stable" {
		t.Errorf("with no entry: %v", v)
	}
	_ = tree.Seed(".se/sessions/walls.json", []byte(`{"":{"release.branch":{"value":"release","default":true}}}`)) // nobody ever set it
	_ = tree.Seed("se.yaml", entry("x"))
	if v, _ := Read(x, s, "").Get("release.branch"); v.Value != "release" {
		t.Errorf("a first entry by hand: %v", v)
	}
}

// A shell of a session with no chat is the agent's in the entry too, also where only a program above it has the marks.
//
// serves: F64.a, F51.a
func TestConfigOfAShellOfASession(t *testing.T) {
	x, tree, _ := project(t, "work")
	p := programs.NewFake()
	x.Programs = p
	for name, c := range map[string]struct {
		env   map[string]string
		above []sio.Running
	}{"CLAUDECODE alone": {map[string]string{"CLAUDECODE": "1"}, nil}, "the marks taken away": {map[string]string{}, []sio.Running{{Name: "claude"}}}} {
		x.Env, p.Over = c.env, c.above
		level := map[bool]string{true: "warning", false: "info"}[c.above == nil]
		a := Config(x, schema, []string{"set", "rule.chk-035.level", level, "--project", "--reason", "r"})
		if a.Kind != cli.Done {
			t.Fatalf("%s: %+v", name, a)
		}
		if b, _ := tree.Read("se.yaml"); !strings.Contains(string(b), "by: agent") || strings.Contains(string(b), "by: person") {
			t.Errorf("%s: %+v: %s", name, a, b)
		}
	}
}
