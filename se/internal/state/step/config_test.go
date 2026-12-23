package step

import (
	"errors"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// schema is the key schema of the tests.
var schema = state.Schema{"rule.chk-031.on": true, "rule.chk-035.level": "error", "learn.retro_every": 20}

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

// startEvent gives a session start of the source, as Claude Code sends it.
func startEvent(source string) sio.Event {
	return sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start",
		Raw: []byte(`{"session_id":"c1","hook_event_name":"SessionStart","source":"` + source + `"}`)}
}

// AB5.5 (DEC-U4, DEC-U61): a new or resumed session gets no start report in the agent's context: no identity, no
// mode, no state. SE's status band shows them. The start still logs, with exit 0 (finding 20: never a hook error).
func TestStartAddsNoReport(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	for _, src := range []string{"startup", "resume"} {
		a := Start(x, startEvent(src))
		if a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
			t.Errorf("%s: got %+v; want done with no text", src, a)
		}
	}
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "session start") {
		t.Errorf("op log %q; want the session start logged", b)
	}
	_ = tree.Seed(stepsFile, []byte("no process"))
	for _, src := range []string{"startup", "resume", "compact"} { // each start says that the process cannot be read
		if a := Start(x, startEvent(src)); a.Kind != cli.Done || len(a.Warnings) != 1 {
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
		if a := Start(x, startEvent(src)); strings.Contains(a.Result, "default branch") {
			t.Errorf("%s with no remote: %q", src, a.Result)
		}
		if err := g.AddRemote("origin", "/o"); err != nil {
			t.Fatal(err)
		}
		const want = "main is the default branch; only se push writes it: before the first commit, switch to a work branch (git checkout -b <name>)"
		if a := Start(x, startEvent(src)); !strings.Contains(a.Result, want) {
			t.Errorf("%s on main: %q; want %q", src, a.Result, want)
		}
		if err := g.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		if a := Start(x, startEvent(src)); strings.Contains(a.Result, "default branch") {
			t.Errorf("%s on a work branch: %q", src, a.Result)
		}
	}
}

// AB5.5 (F6): after a compaction or a clear the agent lost its context, so the start gives the state and the next
// step again, with no identity line.
func TestStartRestatesAfterCompactAndClear(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	for _, src := range []string{"compact", "clear"} {
		a := Start(x, startEvent(src))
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
	if a := Start(own, startEvent("startup")); strings.Contains(a.Result, "house rules") || strings.Contains(a.Result, "source vault") {
		t.Fatalf("an SE project gets the rules of a foreign one: %+v", a)
	}
	x, tree, _ := project(t, "work")
	_ = tree.Seed("AGENTS.md", []byte("x"))
	tree.Delete("se.yaml")
	const mode = "mode: foreign project: SE follows the house rules and writes nothing of its own here"
	want := mode + "\nse new makes it an SE project, when the person wants that"
	for _, src := range []string{"startup", "clear", "compact"} {
		if a := Start(x, startEvent(src)); a.Kind != cli.Done || len(a.Warnings) > 0 ||
			!strings.HasPrefix(a.Result, want+"\nThis project is foreign. Its house rules come first, over SE's guidance.\nRead and follow AGENTS.md.\n") {
			t.Fatalf("%s: got %+v, want %q and the house rules", src, a, want)
		}
	}
	if a := Start(x, startEvent("resume")); a.Result != want {
		t.Fatalf("a chat that goes on: got %+v, want %q", a, want)
	}
	empty, bare, _ := project(t, "work")
	bare.Delete("se.yaml")
	bare.Delete(fivesteps.Path)
	want = mode + "\nnext: se new (makes it an SE project)" // no rules are there that a step leads away from
	if a := Start(empty, startEvent("startup")); a.Result != want {
		t.Fatalf("an empty repository: got %+v, want %q", a, want)
	}
	x.VCS = unread{x.VCS}
	if a := Start(x, startEvent("startup")); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "git broke") ||
		!strings.Contains(a.Result, "AGENTS.md") {
		t.Fatalf("a history that does not read: got %+v, want the other rules and a warning", a)
	}
	if _, err := tree.Read(".se/op.log"); err == nil {
		t.Fatal("an op log in a foreign project")
	}
	x.VCS = vcs.NewFake(tree)
	want = "mode: no project here yet: not a Git repository. What the person wants to build is a new project: SE's process counts, and it begins with your questions\nnext: se new <name> (starts an SE project here when the folder is empty, else in a new folder)"
	if a := Start(x, startEvent("startup")); a.Result != want {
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
		a := Start(x, startEvent("startup"))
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
	_ = tree.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	x.Install, tree.Install = "/h/.se", "/h/.se"
	if err := tree.Seed("/h/.se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "1.2.3", "components": {}, "files": {"bin/se": "00"}}`)); err != nil {
		t.Fatal(err)
	}
	a := Start(x, startEvent("startup"))
	want := "critical: installed SE differs from its lockfile (bin/se); remedy: RUNME setup repair"
	if a.Kind != cli.Done || a.Result != want {
		t.Fatalf("got %q; want %q", a.Result, want)
	}
}

// Finding 20 of the wave 2 review (C25 use 1): the session start logs the SE version and the harness name and
// version; the version comes from the chat's transcript (CR-7 G6), never from a variable.
func TestStartLogsTheHarnessVersion(t *testing.T) {
	x, tree, _ := project(t, "work")
	x.Env = map[string]string{"CLAUDE_CODE_VERSION": "9.9.9"}
	Start(x, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "harness=claude\tharness_version=unknown") {
		t.Fatalf("no transcript: op log %q", b)
	}
	x.Harness.(*harness.Fake).Chats["c1"] = []string{`{"type":"user","version":"2.1.3"}`}
	Start(x, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "harness=claude\tharness_version=2.1.3") {
		t.Fatalf("op log %q", b)
	}
}

// T3 (MOD1.13): a module's key at the top of se.yaml does not apply.
func TestOldPlaceNotRead(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("release.branch: old\n"))
	s := state.NewSchema(schema, state.Schema{"release.branch": "release"})
	if v, _ := state.Read(x, s, "").Get("release.branch"); v.Value != "release" {
		t.Errorf("read %v; want the default release", v.Value)
	}
}

// C02 error 4 (CR-5 D16): a project with no remote is one person's own: there the default branch is the work branch.
func TestTheDefaultBranch(t *testing.T) {
	_, _, g := project(t, "main")
	if _, _, refused := state.OnDefault(g); refused {
		t.Fatal("no remote: the default branch takes the checkpoint")
	}
	if err := g.AddRemote("origin", "/o"); err != nil {
		t.Fatal(err)
	}
	if cause, _, _ := state.OnDefault(g); cause != "main is the default branch; only se push writes it" {
		t.Fatalf("got %q", cause)
	}
}

// se.yaml is read by ST1.1's reader: quoted keys, the long form, lists and nested maps count. A value that is not of its key
// gives way to the layer below, with an error, and so does a guard away from its default with no reason. A file that is no YAML
// map has no keys.
func TestSettingsAreYAML(t *testing.T) {
	x, tree, _ := project(t, "work")
	schema := state.NewSchema(schema, map[string]any{"guard.files.outside": "block", "list": ""})
	get := func(key, chat string, want state.Value, whole bool) {
		t.Helper()
		if v, err := state.Read(x, schema, chat).Get(key); (err == nil) != whole || v != want {
			t.Errorf("%s: %+v %v, want %+v", key, v, err, want)
		}
	}
	_ = tree.Seed("se.yaml", []byte("\"learn\":\n  'retro_every': 10\nrule:\n  chk-035:\n    level: {value: warning, why: old book}\nlist:\n  - a\n  - b = c\ncomponents: {se: {config: {checks: {guard.files.outside: {value: warn, why: r}}}}}\n"))
	get("learn.retro_every", "", state.Value{Value: 10, Scope: "project"}, true)
	get("rule.chk-035.level", "", state.Value{Value: "warning", Scope: "project"}, true)
	get("list", "", state.Value{Value: `["a", "b = c"]`, Scope: "project"}, true)
	get("rule.chk-031.on", "", state.Value{Value: true, Scope: "default"}, true)
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("learn.retro_every: often\nrule.chk-031.on: 1\nrule.chk-035.level: loud\nguard.files.outside: \"off\"\n"))
	get("learn.retro_every", "c1", state.Value{Value: 10, Scope: "project"}, false)
	get("rule.chk-031.on", "c1", state.Value{Value: true, Scope: "default"}, false)
	get("rule.chk-035.level", "c1", state.Value{Value: "warning", Scope: "project"}, false)
	get("guard.files.outside", "c1", state.Value{Value: "warn", Scope: "project"}, false)
	get("learn.retro_evry", "", state.Value{}, false)
	if got, want := state.OffDefault(x, state.NewSchema(schema, map[string]any{"list": `["a", "b = c"]`})), []string{"guard.files.outside = warn (by the person: reason r)",
		"learn.retro_every = 10 (default 20)", "rule.chk-035.level = warning (by the person: reason old book)"}; !slices.Equal(got, want) {
		t.Errorf("off their default: %q", got)
	}
	_ = tree.Seed("se.yaml", []byte("learn.retro_every: [\n"))
	get("learn.retro_every", "", state.Value{Value: 20, Scope: "default"}, false)
}
