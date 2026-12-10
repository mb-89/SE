package app

import (
	"bytes"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/learn"
	"se/internal/state"
)

// world is a repository in memory; with se it is an SE project.
func world(t *testing.T, se bool) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	if se {
		if err := tree.Seed("se.toml", []byte("format = \"settings/1\"\n")); err != nil {
			t.Fatal(err)
		}
	}
	g := git.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, Git: g, Harness: harness.NewFake(nil), Programs: programs.NewFake(),
		Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}}, tree
}

func run(x sio.IO, stdin string, args ...string) (int, string, string) {
	var out, errs strings.Builder
	code := Run(args, strings.NewReader(stdin), &out, &errs, x)
	return code, out.String(), errs.String()
}

// Finding 8 of the wave 1 review (C29 error 1, C39 error 1): an unknown hook payload is allowed and logged in an
// SE project; in a foreign project nothing is written (C13).
func TestUnknownHookPayload(t *testing.T) {
	for _, se := range []bool{true, false} {
		x, tree := world(t, se)
		code, out, errs := run(x, `{"dialect": "unknown", "payload": {"x": 1}}`, "hook", "PreToolUse")
		log, err := tree.Read(".se/op.log")
		if code != 0 || out != "" || errs != "" || se && !strings.Contains(string(log), "unknown hook payload") ||
			!se && err == nil {
			t.Errorf("SE project %v: %d %q %q; op log %q", se, code, out, errs, log)
		}
	}
}

// Finding 9 of the wave 1 review (C29 use 6, C43 use 5): the findings after a tool call reach the agent as
// additional context.
func TestFindingsToTheAgent(t *testing.T) {
	x, tree := world(t, true)
	contracts := `{"contracts": {"C12": {"users": []}}}`
	_ = tree.Seed("ch6/contracts.json", []byte(contracts))
	ev := `{"session_id": "c1", "hook_event_name": "PostToolUse", "tool_name": "Write", ` +
		`"tool_input": {"file_path": "ch6/contracts.json", "content": "x"}}`
	code, out, _ := run(x, ev, "hook", "PostToolUse")
	if code != 0 || !strings.HasPrefix(out, `{"hookSpecificOutput":`) || !strings.Contains(out, `"additionalContext":"1 finding\n`) ||
		!strings.Contains(out, "des-004") {
		t.Fatalf("%d %q", code, out)
	}
}

// Finding 4 of the wave 2 review (C13, C39 use 7): a hook event works on the repository of the event's working
// folder, which may be a subfolder.
func TestHookInTheEventsFolder(t *testing.T) {
	x, _ := world(t, false) // the process's folder: a foreign project
	project, _ := world(t, true)
	var asked []string
	x.At = func(dir string) sio.IO {
		asked = append(asked, dir)
		return project
	}
	ev := `{"session_id": "c1", "cwd": "/w/repo/ch6", "hook_event_name": "PreToolUse", "tool_name": "Bash", ` +
		`"tool_input": {"command": "python x.py"}}`
	if code, _, errs := run(x, ev, "hook", "PreToolUse"); code != 0 || len(asked) != 1 || asked[0] != "/w/repo/ch6" {
		t.Fatalf("%d %q; asked %v", code, errs, asked)
	}
}

// typed is the person's typed command /se-config <args> in the chat c1, as a hook event.
func typed(x sio.IO, args string) (int, string, string) {
	return run(x, `{"session_id": "c1", "hook_event_name": "UserPromptExpansion", "command_name": "se-config", `+
		`"command_args": "`+args+`"}`, "hook", "UserPromptExpansion")
}

// read gives the text of a file of the tree, "" for none.
func read(tree *files.Fake, p string) string {
	b, _ := tree.Read(p)
	return string(b)
}

// Finding 5 of the wave 2 review (C06 error 1, CR-6 E7): a setting set while the op log cannot be written is used and
// raises no critical finding se-004; the se-003 finding keeps the time of the first unwritten line.
func TestSetWhileTheOpLogFails(t *testing.T) {
	x, tree := world(t, true)
	if err := tree.Mkdir(".se/op.log"); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := typed(x, "set rule.tst-002.level warning"); code != 0 || !strings.Contains(out, "set for this chat") {
		t.Fatalf("set: %d %q %q", code, out, errs)
	}
	x.Clock = clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if _, out, errs := run(x, "", "config", "show"); !strings.Contains(out, "rule.tst-002.level = warning (chat") {
		t.Fatalf("show: %q %q", out, errs)
	}
	f := read(tree, ".se/findings.json")
	if strings.Contains(f, "se-004") || !strings.Contains(f, "op-log not written since 2026-12-08T00:00:00Z") {
		t.Fatalf("findings: %s", f)
	}
}

// Finding 5 of the wave 2 review, after the repair (CR-6 E7): the next written line closes the se-003 finding; a
// settings layer is read as it is on disk.
func TestOpLogGapAfterRepair(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed(".se/sessions/c1.toml", []byte("format = \"settings/1\"\nrule.tst-002.level = \"warning\"\n"))
	_ = tree.Seed(".se/findings.json", []byte(`{"format": "findings/1", "findings": [{"rule": "se-003", `+
		`"path": ".se/op.log", "severity": "critical", "cause": "op-log not written since 2026-12-01T10:00:00Z", "remedy": "r"}]}`))
	run(x, "", "mode")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	_, out, errs := run(x, "", "config", "show")
	if f := read(tree, ".se/findings.json"); !strings.Contains(out, "rule.tst-002.level = warning (chat") ||
		strings.Contains(f, "se-00") {
		t.Fatalf("show: %q %q; findings %s", out, errs, f)
	}
	// a hand edit applies at the next read, with no finding (C04 use 6)
	_ = tree.Seed(".se/sessions/c1.toml", []byte("format = \"settings/1\"\nrule.tst-002.level = \"info\"\n"))
	if _, out, _ := run(x, "", "config", "show"); !strings.Contains(out, "rule.tst-002.level = info (chat") ||
		strings.Contains(read(tree, ".se/findings.json"), "se-00") {
		t.Fatalf("hand edit: %q", out)
	}
}

// A commit that changes se.toml by hand: the value is used, with no finding (CR-11 K8 removed se-004).
func TestHandCommittedSettings(t *testing.T) {
	x, tree := world(t, true)
	g := x.Git.(*git.Fake)
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nlearn.retro_every = 10\n"))
	if _, err := g.CommitAll("hand tweak", false); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := run(x, "", "config", "show"); !strings.Contains(out, "learn.retro_every = 10 (project") {
		t.Fatalf("show: %q", out)
	}
	if f := read(tree, ".se/findings.json"); strings.Contains(f, "se-004") {
		t.Fatalf("findings: %s", f)
	}
}

// Finding 18 of the wave 2 review (C05, CR-6 E3): SE's own rules se-001 to se-005 have rule.<id>.on and
// rule.<id>.level settings. A break of the prose rules is a warning (CR-13 #829: SE checks them itself).
func TestOwnRules(t *testing.T) {
	s := schema()
	for _, id := range []string{"se-001", "se-002", "se-003", "se-005", "se-006"} {
		if s["rule."+id+".on"] != true || s["rule."+id+".level"] == nil {
			t.Errorf("%s: no settings", id)
		}
	}
	for id, want := range map[string]string{"se-001": "warning", "se-002": "error", "se-003": "warning", "se-005": "warning", "se-006": "warning"} {
		if got := s["rule."+id+".level"]; got != want {
			t.Errorf("%s: level %v", id, got)
		}
	}
	x, tree := world(t, true)
	_ = tree.Seed("docs/a.md", []byte("# A\n\nWe leverage it.\n"))
	if code, out, errs := run(x, "", "check", "docs/a.md"); code != 0 || !strings.Contains(out, "doc-003 warning") {
		t.Fatalf("prose: %d %q %q", code, out, errs)
	}
	if f := read(tree, ".se/findings.json"); !strings.Contains(f, `"warning"`) || strings.Contains(f, "critical") {
		t.Fatalf("findings: %s", f)
	}
	// the person's settings: se-001 off, se-003 at error
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"rule.se-001.on", "false"}, {"rule.se-003.level", "error"}} {
		if code, _, errs := run(x, "", "config", "set", kv[0], kv[1], "--project", "--reason", "r"); code != 0 {
			t.Fatalf("set %s: %q", kv[0], errs)
		}
	}
	tree.Delete(".se/findings.json")
	tree.Delete(".se/op.log")
	_ = tree.Mkdir(".se/op.log")
	run(x, "", "check", "docs/a.md")
	if f := read(tree, ".se/findings.json"); strings.Contains(f, "se-001") || !strings.Contains(f, `"se-003"`) ||
		!strings.Contains(f, `"error"`) {
		t.Fatalf("with settings: %s", f)
	}
}

// Finding 16 of the wave 2 review: reads stay reads. Reading a setting, reading the state and appending a log line
// keep and close no finding; the command reports what they found.
func TestReadsKeepNoFindings(t *testing.T) {
	x, tree := world(t, true)
	g := x.Git.(*git.Fake)
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitEmpty("old step", sio.Trailers{{Key: "SE-Step", Value: "9.9"}}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nlearn.retro_every = 10\n")) // a hand change
	state.Read(x, schema(), "")
	if _, err := state.ReadStatus(x); err != nil {
		t.Fatal(err)
	}
	if f := read(tree, ".se/findings.json"); f != "" {
		t.Fatalf("a read kept findings: %s", f)
	}
	run(x, "", "state")
	run(x, "", "config", "show")
	if f := read(tree, ".se/findings.json"); !strings.Contains(f, "se-005") {
		t.Fatalf("the commands did not report them: %s", f)
	}
	tree.Delete(".se/op.log")
	if err := tree.Mkdir(".se/op.log"); err != nil {
		t.Fatal(err)
	}
	_, _ = learn.Log(x, "cli", "se mode", "ok")
	if f := read(tree, ".se/findings.json"); strings.Contains(f, "se-003") {
		t.Fatalf("a log line kept a finding: %s", f)
	}
	run(x, "", "mode")
	if f := read(tree, ".se/findings.json"); !strings.Contains(f, "se-003") {
		t.Fatalf("the command did not report it: %s", f)
	}
}

// Finding 22 of the wave 2 review (E4, C06): each command logs one line; se config set logs its line with the hash.
func TestOneLogLinePerCommand(t *testing.T) {
	x, tree := world(t, true)
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "config", "set", "learn.retro_every", "12", "--project", "--reason", "r"); code != 0 {
		t.Fatalf("set: %q", errs)
	}
	lines := strings.Split(strings.TrimSpace(read(tree, ".se/op.log")), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], "se.toml sha256=") {
		t.Fatalf("op log: %q", lines)
	}
}

// Finding 14 of the wave 2 review (C43 use 4, F10): SE failed -> exit 1 and a warning se-006 (CR-11 K8), which a
// release reads; the command that works again closes it. A folder where the register must be is such a failure; a model SE
// cannot read is the file's fault, a refusal (finding 11 of the wave 3 review).
func TestFailureKeepsAFinding(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed("docs/raid.md/x", nil)
	if code, _, errs := run(x, "", "raid", "add", "issue", "x"); code != 1 || !strings.Contains(errs, "se: critical: ") {
		t.Fatalf("%d %q", code, errs)
	}
	if f := read(tree, ".se/findings.json"); !strings.Contains(f, `"se-006"`) || !strings.Contains(f, "se raid") {
		t.Fatalf("findings: %s", f)
	}
	tree.Delete("docs/raid.md/x")
	if code, _, errs := run(x, "", "raid", "add", "issue", "x"); code != 0 || strings.Contains(read(tree, ".se/findings.json"), "se-006") {
		t.Fatalf("again: %d %q; findings %s", code, errs, read(tree, ".se/findings.json"))
	}
	_ = tree.Seed("process/model.toml", []byte("format = \"process/1\"\n[[step]]\nid = \"6.1\"\nbad\n"))
	if code, _, errs := run(x, "", "state"); code != 2 || !strings.Contains(errs, "process/model.toml cannot be read (line 4") {
		t.Fatalf("model: %d %q", code, errs)
	}
}

// Finding 11 of the wave 2 review (C41 use 2): a newer major is refused by every reader. A process model in
// process/2 is a refusal (exit 2), not SE's failure; an op log in op-log/2 is not appended to.
func TestNewerFormatsRefused(t *testing.T) {
	x, tree := world(t, true)
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("process/model.toml", []byte("format = \"process/2\"\n"))
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	for _, args := range [][]string{{"state"}, {"--list"}, {"checkpoint", "--step", "kickoff"}} {
		if code, _, errs := run(x, "", args...); code != 2 || !strings.Contains(errs, "process/2 is newer than this SE reads") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
	log := "# format: op-log/2\nnew\n"
	_ = tree.Seed(".se/op.log", []byte(log))
	if code, _, _ := run(x, "", "mode"); code != 0 || read(tree, ".se/op.log") != log {
		t.Fatalf("op log: %d %q", code, read(tree, ".se/op.log"))
	}
	if f := read(tree, ".se/findings.json"); !strings.Contains(f, "op-log/2 is newer") || !strings.Contains(f, "RUNME --upgrade") {
		t.Fatalf("findings: %s", f)
	}
	if _, err := Call(x, "E9.logged", []byte(`{"path": "se.toml"}`)); err == nil || !strings.Contains(err.Error(), "op-log/2") {
		t.Fatalf("logged: %v", err)
	}
}

// Finding 10 of the wave 3 review (C40, C31 use 3): `se bench` times the reference task and every use by the clock
// port, so with the fake clock it takes the fake's reference time and does no work for the processor (before, it
// ran the task for real: about 2.5 s, and the fake clock said 0.00 s).
func TestBenchByTheClock(t *testing.T) {
	x, _ := world(t, true)
	code, out, errs := run(x, "", "bench")
	if code != 0 || !strings.Contains(out, "reference task 2.00 s") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

// Finding 15 of the wave 3 review (C28 use 2, E4, C41 component/1): the tools come from the component registry, one
// manifest each; app only gives each its function. A project's own component is listed next to the installed ones
// (and is not built in se); a manifest SE cannot read is left out with a warning.
func TestRegistry(t *testing.T) {
	x, tree := world(t, true)
	names, _ := fs.Glob(installedRegistry, "registry/*.toml")
	cmds := commands()
	var built []string
	for _, n := range names {
		b, _ := installedRegistry.ReadFile(n)
		c, err := parseComponent(n, b)
		if err != nil || c.Name+".toml" != path.Base(n) || c.Help == "" || c.Group == "" {
			t.Errorf("%s: %+v %v", n, c, err)
		}
		if _, ok := cmds[c.Name]; !ok {
			t.Errorf("%s: no entry in commands", c.Name)
		}
		built = append(built, c.Name)
	}
	for n := range cmds {
		if !slices.Contains(built, n) {
			t.Errorf("%s: a command with no manifest", n)
		}
	}
	_ = tree.Seed("registry/iface.toml", []byte("format = \"component/1\"\nname = \"iface\"\nkind = \"tool\"\n"+
		"group = \"project\"\nhelp = \"list the interfaces\"\ninputs = [\"ch6/contracts.json\"]\noutputs = []\nneeds = []\n"))
	_ = tree.Seed("registry/bad.toml", []byte("name = \"bad\"\n"))
	code, out, errs := run(x, "", "--list")
	if code != 0 || !regexp.MustCompile(`\n  iface +list the interfaces \(project\)\n`).MatchString(out) ||
		!regexp.MustCompile(`\n  checkpoint +commit a step's output\n`).MatchString(out) ||
		!strings.Contains(errs, "registry/bad.toml") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if code, _, _ := run(x, "", "iface"); code != 3 {
		t.Errorf("a project component: exit %d", code)
	}
	_, out, _ = run(x, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, "mcp")
	if strings.Contains(out, `"iface"`) || !strings.Contains(out, `"checkpoint"`) {
		t.Errorf("mcp tools: %s", out)
	}
}

// E4 behaviour 2, C42 uses 5 and 9 (CR-8 H1; finding 3 of the wave 4 review): a step target is up to date only
// when the step is green: its latest checkpoint carries SE-Inputs equal to the hash of its inputs now and its input
// steps are green. A step with no checkpoint is never up to date, however often it is asked. An input folder counts
// with every file below it. With its output written, the target ends the step with its checkpoint (F34). The hash
// is in no op-log line.
func TestStepTarget(t *testing.T) {
	x, tree := world(t, true)
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	want := func(step, word string) {
		t.Helper()
		if code, out, errs := run(x, "", step); code != 0 || !strings.Contains(out, word) {
			t.Fatalf("se %s: %d %q %q; want %q", step, code, out, errs, word)
		}
	}
	checkpoint := func(step, p, text string) {
		t.Helper()
		_ = tree.Seed(p, []byte(text))
		if code, out, errs := run(x, "", "checkpoint", "--step", step); code != 0 {
			t.Fatalf("checkpoint %s: %d %q %q", step, code, out, errs)
		}
	}
	want("6.2", ": run (inputs ch6/contracts.json; not green: 6.1)")
	want("6.2", ": run") // no checkpoint: never up to date
	want("kickoff", ": run (no inputs)")
	want("kickoff", ": run")
	checkpoint("kickoff", "ch6/goals.md", "# Goals\n")
	want("kickoff", "up to date")
	want("6.1", ": run (inputs ch6/goals.md)")
	checkpoint("6.1", "ch6/contracts.json", "{}")
	want("6.2", ": run (inputs ch6/contracts.json)") // 6.2 has no checkpoint yet
	checkpoint("6.2", "ch6/designs/E4.json", "{}")
	want("6.2", "up to date")
	_ = tree.Seed("ch6/contracts.json", []byte("{\"x\": 1}"))
	want("6.2", ": run")
	_ = tree.Seed("ch6/contracts.json", []byte("{}"))
	want("6.2", "up to date")
	_ = tree.Seed("ch6/designs/E5.json", []byte("{}")) // 6.2's output changed: the target checkpoints it
	want("6.2", "committed")
	want("6.2", "up to date")
	if code, _, errs := run(x, "", "6.3", "now"); code != 2 || !strings.Contains(errs, "takes no arguments") {
		t.Fatalf("%d %q", code, errs)
	}
	want("6.3", ": run (inputs ch6/designs/)")
	checkpoint("6.3", "ch6/chapter6.md", "# 6")
	want("6.3", "up to date")
	_ = tree.Seed("ch6/chapter6.md", []byte("# 6 again")) // 6.3's output: no input of 6.2
	want("6.2", "up to date")
	model, _ := state.Model(x.Files)
	paths, hash, err := state.Inputs(x.Files, model, model[3])
	if l, _ := x.Git.Log("HEAD"); err != nil || l[0].Trailers.Get("SE-Inputs") != hash || !slices.Equal(paths, []string{"ch6/designs/"}) {
		t.Fatalf("trailers %v; inputs %v %s %v", l[0].Trailers, paths, hash, err)
	}
	_ = tree.Seed("ch6/chapter6.md", []byte("# 6"))
	_ = tree.Seed("ch6/designs/sub/E9.json", []byte("{}"))
	want("6.3", ": run") // a new file in an input folder
	if strings.Contains(read(tree, ".se/op.log"), "inputs=") {
		t.Fatalf("the op log holds a hash: %s", read(tree, ".se/op.log"))
	}
}

// Finding 6 of the wave 4 review (C41, CR-8 H2): se new writes the files of an SE project into the new project's
// first commit. In a repository, se new with no name writes only what is missing of an SE project and commits
// nothing: in a foreign one se.toml and .gitignore. CR-13 #829: Vale went, so se new writes no Vale settings.
func TestNewWritesProjectFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	x := sio.IO{Files: tree, Git: git.NewFake(tree), Harness: harness.NewFake(nil), Programs: programs.NewFake(),
		Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}}
	if code, out, errs := run(x, "", "new", "demo"); code != 0 || !strings.Contains(out, "demo: se.toml, .gitignore, first commit") {
		t.Fatalf("se new demo: %d %q %q", code, out, errs)
	}
	if _, err := tree.Read("demo/.vale.ini"); err == nil {
		t.Fatal("se new wrote demo/.vale.ini")
	}
	if code, _, errs := run(x, "", "new"); code != 2 || !strings.Contains(errs, "not in a Git repository") {
		t.Fatalf("se new with no name and no repository: %d %q", code, errs)
	}
	for _, se := range []bool{true, false} {
		x, tree := world(t, se)
		ignore := "build/\n"
		if se {
			ignore += strings.Join(files.Local(), "\n") + "\n"
		}
		_ = tree.Seed(".gitignore", []byte(ignore))
		head, _ := x.Git.Log("HEAD")
		code, out, errs := run(x, "", "new")
		want := "nothing is missing"
		if !se {
			want = "wrote se.toml, .gitignore; commit them"
		}
		if code != 0 || !strings.Contains(out, want) || strings.Contains(out, ".vale") {
			t.Fatalf("SE %v: %d %q %q", se, code, out, errs)
		}
		if g := read(tree, ".gitignore"); !strings.HasPrefix(g, ignore) || !strings.Contains(g, "\n.se/op.log\n") {
			t.Fatalf("SE %v: .gitignore %q", se, g)
		}
		if l, _ := x.Git.Log("HEAD"); len(l) != len(head) {
			t.Fatalf("SE %v: se new committed", se)
		}
		if code, out, _ := run(x, "", "new"); code != 0 || !strings.Contains(out, "nothing is missing") {
			t.Fatalf("SE %v, again: %d %q", se, code, out)
		}
	}
}

// Finding 16 of the wave 4 review (C28 use 5, CR-8 H5): a component manifest is TOML 1.0, read by the reader of
// se.toml: comments after a value, literal strings and arrays over several lines.
func TestRegistryReadsTOML(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed("registry/fmt.toml", []byte("format = \"component/1\"  # a comment\nname = 'fmt' # literal\n"+
		"kind = \"tool\"\nhelp = \"format the files\"\ninputs = [\n  \"src/\", # the code\n  'docs/',\n]\n"))
	all, skipped := registry(x)
	i := slices.IndexFunc(all, func(c component) bool { return c.Name == "fmt" })
	if len(skipped) != 0 || i < 0 || all[i].Help != "format the files" || !slices.Equal(all[i].Inputs, []string{"src/", "docs/"}) {
		t.Fatalf("%+v %v", all, skipped)
	}
}

// CR-9 K3 (Q3): the agent's se new in a foreign project is allowed, from its shell (the chat's caller) and over
// se mcp: it is the person's ask, passed on by the agent. It adds only SE's missing files.
func TestAgentNewInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if code, out, errs := run(x, "", "new", "demo"); code != 0 || !strings.Contains(out, "new SE project demo") {
		t.Fatalf("new demo: %d %q %q", code, out, errs)
	}
	in := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"new","arguments":{"args":[]}}}`
	if _, out, _ := run(x, in, "mcp"); !strings.Contains(out, "wrote se.toml") || strings.Contains(out, `"isError":true`) {
		t.Fatalf("mcp: %s", out)
	}
	for _, p := range []string{"se.toml", ".gitignore", "demo/se.toml"} {
		if _, err := tree.Read(p); err != nil {
			t.Fatalf("no %s", p)
		}
	}
}

// CR-9 K1 (C29 use 9, E6 b2 and b3; UC6, Q3): in a foreign project the hooks before and after a tool call allow it
// and write no file of SE's: no op log, no findings, nothing else.
func TestHooksInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C12": {"users": []}}}`))
	before := tree.Snapshot()
	for _, c := range []struct{ hook, tool, in string }{
		{"PreToolUse", "Write", `{"file_path": "ch6/contracts.json", "content": "x"}`},
		{"PreToolUse", "Bash", `{"command": "python tools/gen.py > out.txt"}`},
		{"PreToolUse", "Bash", `{"command": "git push --no-verify"}`},
		{"PostToolUse", "Write", `{"file_path": "ch6/contracts.json", "content": "x"}`},
	} {
		ev := `{"session_id": "c1", "hook_event_name": "` + c.hook + `", "tool_name": "` + c.tool + `", "tool_input": ` + c.in + `}`
		if code, out, errs := run(x, ev, "hook", c.hook); code != 0 || out != "" || errs != "" {
			t.Errorf("%s %s: %d %q %q", c.hook, c.in, code, out, errs)
		}
	}
	if after := tree.Snapshot(); !maps.EqualFunc(before, after, bytes.Equal) {
		t.Errorf("the hooks wrote files: %v", slices.Sorted(maps.Keys(after)))
	}
}

// Finding 5 of the wave 5 review (C28 use 5, CR-8 H5): a manifest is read by a TOML 1.0 library, as se.toml is:
// quoted keys and multi-line strings count; a manifest that is no TOML is left out and named with the reason.
func TestRegistryReadsAnyTOML(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed("registry/q.toml", []byte("\"format\" = \"component/1\"\n\"name\" = \"q\"\n'kind' = \"tool\"\n"))
	_ = tree.Seed("registry/lint.toml", []byte("format = \"component/1\"\nname = \"lint\"\nkind = \"tool\"\nhelp = \"\"\"\ncheck the text\"\"\"\n"+
		"inputs = [ # the prose\n  'docs/',\n  \"\"\"ch8/\"\"\" ]\n"))
	_ = tree.Seed("registry/bad.toml", []byte("format = \"component/1\"\nname = \"bad\nkind = \"tool\"\n"))
	all, skipped := registry(x)
	byName := map[string]component{}
	for _, c := range all {
		byName[c.Name] = c
	}
	if _, ok := byName["q"]; !ok {
		t.Errorf("quoted keys: %+v", all)
	}
	if c := byName["lint"]; c.Help != "check the text" || !slices.Equal(c.Inputs, []string{"docs/", "ch8/"}) {
		t.Errorf("lint: %+v", c)
	}
	if len(skipped) != 1 || !strings.HasPrefix(skipped[0], "registry/bad.toml (") {
		t.Errorf("skipped %q", skipped)
	}
}

// places are the four places a call can be made in: an SE project, a foreign repository, and a folder with no
// repository, with and without se.toml. Nothing is committed in the folders with no repository.
func places(t *testing.T) map[string]func() (sio.IO, *files.Fake) {
	t.Helper()
	noRepo := func(marker bool) func() (sio.IO, *files.Fake) {
		return func() (sio.IO, *files.Fake) {
			tree := files.NewFake(files.Rules{Owners: files.Default()})
			if marker {
				_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
			}
			return sio.IO{Files: tree, Git: git.NewFake(tree), Harness: harness.NewFake(nil), Programs: programs.NewFake(),
				Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}}, tree
		}
	}
	return map[string]func() (sio.IO, *files.Fake){
		"SE project":                  func() (sio.IO, *files.Fake) { return world(t, true) },
		"foreign repository":          func() (sio.IO, *files.Fake) { return world(t, false) },
		"no repository":               noRepo(false),
		"no repository, with se.toml": noRepo(true),
	}
}

// Finding 1 of the CR-9 review (C13 error 1, C29 use 9, CR-9 K1): the mode is SE only in a Git repository with
// se.toml at its root. With no repository, se.toml or not, and in a foreign repository, the guard does not fire: a
// call an SE project refuses is allowed with no output, and SE writes no file.
func TestNoRepositoryIsForeign(t *testing.T) {
	for name, make := range places(t) {
		x, tree := make()
		if _, out, _ := run(x, "", "mode"); (out == "SE\n") != (name == "SE project") {
			t.Errorf("%s: se mode %q", name, out)
		}
		before := tree.Snapshot()
		for _, line := range []string{"echo x > /etc/x", "git push --no-verify"} {
			ev := `{"session_id": "c1", "hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": {"command": "` + line + `"}}`
			code, out, errs := run(x, ev, "hook", "PreToolUse")
			switch {
			case name == "SE project" && code != 2:
				t.Errorf("%s, %s: not refused: %d %q %q", name, line, code, out, errs)
			case name != "SE project" && (code != 0 || out != "" || errs != ""):
				t.Errorf("%s, %s: %d %q %q", name, line, code, out, errs)
			}
		}
		if after := tree.Snapshot(); name != "SE project" && !maps.EqualFunc(before, after, bytes.Equal) {
			t.Errorf("%s: SE wrote files: %v", name, slices.Sorted(maps.Keys(after)))
		}
	}
}

// Finding 3 of the CR-9 review (CR-9 K1 to K3, C43): in a foreign repository SE's writers refuse and name se new
// with no name, which makes this repository an SE project; with no repository they name se new <name>.
func TestForeignWritersNameSeNew(t *testing.T) {
	calls := [][]string{
		{"checkpoint", "--step", "kickoff"},
		{"step", "done", "kickoff", "--reason", "squashed"},
		{"push", "dev"},
		{"push", "release"},
		{"house-rules"},
		{"decide", "Store", "--option", "a", "--option", "b"},
		{"correct", "no tabs"},
		{"raid", "add", "risk", "late", "--p", "1", "--i", "1"},
		{"bench"},
		{"config", "set", "rule.all.on", "false"},
		{"config", "reset", "rule.all.on"},
	}
	typed := []string{"set rule.all.on false", "reset rule.all.on"}
	for name, want := range map[string]string{
		"foreign repository":          "se new makes this repository an SE project",
		"no repository":               "se new <name> starts an SE project",
		"no repository, with se.toml": "se new <name> starts an SE project",
	} {
		x, tree := places(t)[name]()
		before := tree.Snapshot()
		check := func(what string, code int, errs string) {
			if code != 2 || !strings.HasPrefix(errs, "se: refused: foreign project: ") || !strings.Contains(errs, "; remedy: ") ||
				!strings.HasSuffix(errs, want+"\n") {
				t.Errorf("%s, %s: %d %q", name, what, code, errs)
			}
		}
		for _, args := range calls {
			code, _, errs := run(x, "", args...)
			check("se "+strings.Join(args, " "), code, errs)
		}
		for _, args := range typed {
			ev := `{"session_id": "c1", "hook_event_name": "UserPromptExpansion", "command_name": "se-config", "command_args": "` + args + `"}`
			code, _, errs := run(x, ev, "hook", "UserPromptExpansion")
			check("/se-config "+args, code, errs)
		}
		if after := tree.Snapshot(); !maps.EqualFunc(before, after, bytes.Equal) {
			t.Errorf("%s: SE wrote files: %v", name, slices.Sorted(maps.Keys(after)))
		}
	}
}

// Finding 4 of the CR-9 review (UC6, Story 4, CR-9 K1): outside an SE project a hook event SE does not handle (a
// compaction, a prompt, a typed command that is not /se-config) answers exit 0 with no output, and SE writes no file.
func TestForeignUnhandledHooks(t *testing.T) {
	events := map[string]string{
		"PreCompact":          `{"session_id": "c1", "hook_event_name": "PreCompact", "trigger": "manual"}`,
		"UserPromptSubmit":    `{"session_id": "c1", "hook_event_name": "UserPromptSubmit", "prompt": "hello"}`,
		"UserPromptExpansion": `{"session_id": "c1", "hook_event_name": "UserPromptExpansion", "command_name": "review", "command_args": ""}`,
	}
	for _, name := range []string{"foreign repository", "no repository", "no repository, with se.toml"} {
		x, tree := places(t)[name]()
		before := tree.Snapshot()
		for hook, ev := range events {
			if code, out, errs := run(x, ev, "hook", hook); code != 0 || out != "" || errs != "" {
				t.Errorf("%s, %s: %d %q %q", name, hook, code, out, errs)
			}
		}
		if after := tree.Snapshot(); !maps.EqualFunc(before, after, bytes.Equal) {
			t.Errorf("%s: SE wrote files: %v", name, slices.Sorted(maps.Keys(after)))
		}
	}
}

// C43 use 9 (F33): a certain correction is said on stderr, then the answer of the corrected command on stdout; a
// name with two readings in another letter case is no correction.
func TestCorrection(t *testing.T) {
	x, _ := world(t, true)
	code, out, errs := run(x, "", "STATE")
	if code != 0 || errs != "se: corrected: STATE -> state\n" || strings.Contains(out, "corrected") || !strings.Contains(out, "next: ") {
		t.Errorf("STATE: exit %d, stdout %q, stderr %q", code, out, errs)
	}
	if _, ok := caseFix("ab", []string{"Ab", "aB"}); ok {
		t.Error("two readings corrected")
	}
}

// CR-13 #815: a leading `--chat <id>` names the agent's chat as SE_CHAT does; after the command it is refused.
func TestChatOption(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed(".se/sessions/c9.toml", []byte("format = \"settings/1\"\nrule.tst-002.level = \"warning\"\n"))
	if code, out, errs := run(x, "", "--chat", "c9", "config", "show"); code != 0 ||
		!strings.Contains(out, "rule.tst-002.level = warning (chat") {
		t.Fatalf("leading: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(x, "", "--chat", "c9", "config", "set", "rule.x.on", "false"); code != 2 ||
		!strings.Contains(errs, "only the person") {
		t.Fatalf("the agent's set: %d %q", code, errs)
	}
	if code, _, errs := run(x, "", "config", "show", "--chat", "c9"); code != 2 || !strings.Contains(errs, "se --chat c9 config") {
		t.Fatalf("after the command: %d %q", code, errs)
	}
}

// C21 use 14, C38 use 6 (CR-13 #844): the showcase prints its folder, then hands the terminal to the agent; the
// exit code of `se showcase` is the agent's.
func TestShowcaseHandsOverTheTerminal(t *testing.T) {
	x, _ := world(t, false)
	p := x.Programs.(*programs.Fake)
	p.TeachProgram("claude", func(args []string, stdin string) sio.Result {
		if len(args) == 1 && args[0] == "--version" {
			return sio.Result{}
		}
		return sio.Result{Exit: 5, Stdout: "agent: " + stdin + "\n"}
	})
	code, out, errs := run(x, "", "showcase")
	if code != 5 || out != "showcase project: se-showcase-20261208-000000\nagent: <terminal>\n" || errs != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
	if len(p.Interactives) != 1 || !strings.HasPrefix(p.Interactives[0], "claude --agent se The project: ") {
		t.Fatalf("interactive runs: %q", p.Interactives)
	}
}
