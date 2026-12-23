package app

import (
	"bytes"
	"encoding/json"
	"maps"
	"se/internal/resolve"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/hubkit"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/help"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/data"
	"se/internal/process"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/itemindex"
	"se/internal/vc"
	"se/internal/work"
)

// world is a repository in memory; with se it is an SE project with a process of its own (fivesteps).
func world(t *testing.T, se bool) (sio.IO, *files.Fake) {
	t.Helper()
	return worldWith(t, se, true)
}

// worldWith is world; with old false the SE project has the installed process.
func worldWith(t *testing.T, se, old bool) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	if se {
		if err := tree.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n")); err != nil {
			t.Fatal(err)
		}
		if old {
			_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Programs: programs.NewFake(),
		Clock: c, Env: map[string]string{}, Hub: testHub(t, c)}, tree
}

// findingsOf gives the open findings of x in JSON; "" when there are none.
func findingsOf(x sio.IO) string {
	o, err := checks.Open(x)
	if err != nil || len(o.Findings) == 0 {
		return ""
	}
	b, _ := json.MarshalIndent(o.Findings, "", " ")
	return string(b)
}

// testHub gives a hub on a local machine. Each command closes it; the next port opens a new bus on the same machine,
// which keeps the values (HUB1.5), so findings outlive a command (CK1.5).
func testHub(t *testing.T, c *clock.Fake) sio.Hub {
	t.Helper()
	m := hubkit.Machine(t, c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hubkit.Open(t, m, c) })
	t.Cleanup(h.Close)
	machines.Store(h, machine{m, c})
	return h
}

// machine is the local machine of a test's hub, for the daemon's parts (daemon).
type machine struct {
	m *hub.Local
	c *clock.Fake
}

// machines maps each test hub to its local machine.
var machines sync.Map

// busOf gives the bus on which a test serves the daemon's parts: x's own hub when it stays open for the test, else, for a
// hub that each command closes, a bus of their own on the same machine.
func busOf(t *testing.T, x sio.IO) sio.Hub {
	t.Helper()
	v, ok := machines.Load(x.Hub)
	if !ok {
		return x.Hub
	}
	mc := v.(machine)
	own, err := mc.m.Own(mc.c, "test", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(own.Close)
	return own
}

// served holds the hubs over which the answers of this package run already.
var served sync.Map

// answering runs the answers of this package over x, as the daemon does, and gives their stop. They run once per hub.
func answering(t *testing.T, x sio.IO) (stop func()) {
	t.Helper()
	if _, on := served.LoadOrStore(x.Hub, true); on {
		return func() {}
	}
	x.Hub = busOf(t, x)
	var stops []func()
	for _, a := range append(Answerers(), // and those that the daemon adds
		On(pages.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return data.ServeCockpit(p, x.VCS) }),
		On(help.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return help.Serve(p, x.Files) })) {
		s, err := a.Serve(x)
		if err != nil {
			t.Fatalf("the answers of %s: %v", a.Module, err)
		}
		stops = append(stops, s)
	}
	return func() {
		for _, s := range stops {
			s()
		}
	}
}

// daemon stands in for the daemon's parts of PS1.5 on the machine of x's hub: steps/resolved from the project's
// process model, settings/effective, vc/read over x's Git, help/ask and pages/open, on a bus of their own that stays open for the test.
func daemon(t *testing.T, x sio.IO) {
	t.Helper()
	b := busOf(t, x)
	steps, _, fs := process.ProjectSteps(x.Files, x.VCS)
	if steps == nil {
		t.Fatalf("no steps: %v", fs)
	}
	ms := make([]msg.Message, len(steps))
	for i := range steps {
		ms[i] = &steps[i]
	}
	p, err := b.Port(process.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Write("steps/resolved", ms...); err != nil {
		t.Fatal(err)
	}
	sp, err := b.Port(settings.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := (&settings.Service{Port: sp, Files: x.Files, Elsewhere: OwnSettings()}).Serve(x.Clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner)
	vp, err := b.Port(vc.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	itemindex.Serve(t, b, x.Files, x.VCS)
	w := vc.Workspace{Files: x.Files, VCS: x.VCS, IDs: vc.NewIDs(), By: files.Owners(resolve.BuiltinTable().Owners).Owner("se.yaml"),
		Branches: vc.NewBranchIDs(),
		Used: func(prefix string, ids []string) ([]string, int, error) {
			return items.AskUsed(b, vc.ModuleName, prefix, ids)
		}}
	stopTake, err := vp.Answer("ids/take", func(ask msg.Message) ([]msg.Message, error) { return vc.TakeAsk(w, ask) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stopTake)
	t.Cleanup(work.Start(x.Dir, x.Files, b))
	t.Cleanup(answering(t, x))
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
		!strings.Contains(out, "chk-029") {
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
	ev := `{"session_id": "c1", "cwd": "/w/repo/ch6", "hook_event_name": "PostToolUse", "tool_name": "Bash", ` +
		`"tool_input": {"command": "python x.py"}}`
	if code, _, errs := run(x, ev, "hook", "PostToolUse"); code != 0 || len(asked) != 1 || asked[0] != "/w/repo/ch6" {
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
// raises no critical finding se-004; the chk-039 finding keeps the time of the first unwritten line.
func TestSetWhileTheOpLogFails(t *testing.T) {
	x, tree := world(t, true)
	if err := tree.Mkdir(".se/op.log"); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := typed(x, "set rule.chk-035.level warning"); code != 0 || !strings.Contains(out, "set for this chat") {
		t.Fatalf("set: %d %q %q", code, out, errs)
	}
	x.Clock = clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if _, out, errs := run(x, "", "config", "show"); !strings.Contains(out, "rule.chk-035.level = warning (chat") {
		t.Fatalf("show: %q %q", out, errs)
	}
	f := findingsOf(x)
	if strings.Contains(f, "se-004") || !strings.Contains(f, "op-log not written since 2026-12-08T00:00:00Z") {
		t.Fatalf("findings: %s", f)
	}
}

// Finding 5 of the wave 2 review, after the repair (CR-6 E7): the next written line closes the chk-039 finding; a
// settings layer is read as it is on disk.
func TestOpLogGapAfterRepair(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-035.level: \"warning\"\n"))
	if err := checks.Apply(x, []api.Finding{{Rule: "chk-039", Path: ".se/op.log", Severity: "critical",
		Cause: "op-log not written since 2026-12-01T10:00:00Z", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	run(x, "", "mode")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	_, out, errs := run(x, "", "config", "show")
	if f := findingsOf(x); !strings.Contains(out, "rule.chk-035.level = warning (chat") ||
		strings.Contains(f, "se-00") {
		t.Fatalf("show: %q %q; findings %s", out, errs, f)
	}
	// a hand edit applies at the next read, with no finding (C04 use 6)
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-035.level: \"info\"\n"))
	if _, out, _ := run(x, "", "config", "show"); !strings.Contains(out, "rule.chk-035.level = info (chat") ||
		strings.Contains(findingsOf(x), "se-00") {
		t.Fatalf("hand edit: %q", out)
	}
}

// A commit that changes se.yaml by hand: the value is used, with no finding (CR-11 K8 removed se-004).
func TestHandCommittedSettings(t *testing.T) {
	x, tree := world(t, true)
	g := x.VCS.(*vcs.Fake)
	_ = tree.Seed("se.yaml", []byte("learn.retro_every: 10\n"))
	if _, err := g.CommitAll("hand tweak", false); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := run(x, "", "config", "show"); !strings.Contains(out, "learn.retro_every = 10 (project") {
		t.Fatalf("show: %q", out)
	}
	if f := findingsOf(x); strings.Contains(f, "se-004") {
		t.Fatalf("findings: %s", f)
	}
}

// Finding 18 of the wave 2 review (C05, CR-6 E3): SE's own rules chk-037 to chk-040 have rule.<id>.on and
// rule.<id>.level settings. A break of the prose rules is a warning (CR-13 #829: SE checks them itself).
func TestOwnRules(t *testing.T) {
	s := schema()
	for _, id := range []string{"chk-037", "chk-038", "chk-039", "chk-040", "chk-041"} {
		if s["rule."+id+".on"] != true || s["rule."+id+".level"] == nil {
			t.Errorf("%s: no settings", id)
		}
	}
	for id, want := range map[string]string{"chk-037": "warning", "chk-038": "error", "chk-039": "warning", "chk-040": "warning", "chk-041": "warning"} {
		if got := s["rule."+id+".level"]; got != want {
			t.Errorf("%s: level %v", id, got)
		}
	}
	x, tree := world(t, true)
	_ = tree.Seed("docs/a.md", []byte("# A\n\nWe leverage it.\n"))
	if code, out, errs := run(x, "", "check", "docs/a.md"); code != 0 || !strings.Contains(out, "chk-011 warning") {
		t.Fatalf("prose: %d %q %q", code, out, errs)
	}
	if f := findingsOf(x); !strings.Contains(f, `"warning"`) || strings.Contains(f, "critical") {
		t.Fatalf("findings: %s", f)
	}
	// the person's settings: chk-037 off, chk-039 at error
	if err := x.VCS.(*vcs.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"rule.chk-037.on", "false"}, {"rule.chk-039.level", "error"}} {
		if code, _, errs := run(x, "", "config", "set", kv[0], kv[1], "--project", "--reason", "r"); code != 0 {
			t.Fatalf("set %s: %q", kv[0], errs)
		}
	}
	x.Hub = testHub(t, clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))) // no open findings
	tree.Delete(".se/op.log")
	_ = tree.Mkdir(".se/op.log")
	run(x, "", "check", "docs/a.md")
	if f := findingsOf(x); strings.Contains(f, "chk-037") || !strings.Contains(f, `"chk-039"`) ||
		!strings.Contains(f, `"error"`) {
		t.Fatalf("with settings: %s", f)
	}
}

// Finding 16 of the wave 2 review: reads stay reads. Reading a setting, reading the state and appending a log line
// keep and close no finding; the command reports what they found.
func TestReadsKeepNoFindings(t *testing.T) {
	x, tree := world(t, true)
	g := x.VCS.(*vcs.Fake)
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitEmpty("old step", sio.Trailers{{Key: "SE-Step", Value: "9.9"}}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.yaml", []byte("learn.retro_every: 10\n")) // a hand change
	state.Read(x, schema(), "")
	if _, err := state.ReadStatus(x); err != nil {
		t.Fatal(err)
	}
	if f := findingsOf(x); f != "" {
		t.Fatalf("a read kept findings: %s", f)
	}
	run(x, "", "state")
	run(x, "", "config", "show")
	if f := findingsOf(x); !strings.Contains(f, "chk-040") {
		t.Fatalf("the commands did not report them: %s", f)
	}
	tree.Delete(".se/op.log")
	if err := tree.Mkdir(".se/op.log"); err != nil {
		t.Fatal(err)
	}
	_, _ = learn.Log(x, "cli", "se mode", "ok")
	if f := findingsOf(x); strings.Contains(f, "chk-039") {
		t.Fatalf("a log line kept a finding: %s", f)
	}
	run(x, "", "mode")
	if f := findingsOf(x); !strings.Contains(f, "chk-039") {
		t.Fatalf("the command did not report it: %s", f)
	}
}

// Finding 22 of the wave 2 review (E4, C06): each command logs one line; se config set logs its line with the hash.
func TestOneLogLinePerCommand(t *testing.T) {
	x, tree := world(t, true)
	if err := x.VCS.(*vcs.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "config", "set", "learn.retro_every", "12", "--project", "--reason", "r"); code != 0 {
		t.Fatalf("set: %q", errs)
	}
	lines := strings.Split(strings.TrimSpace(read(tree, ".se/op.log")), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], "se.yaml sha256=") {
		t.Fatalf("op log: %q", lines)
	}
}

// Finding 14 of the wave 2 review (C43 use 4, F10): SE failed -> exit 1 and a warning chk-041 (CR-11 K8), which a
// release reads; the command that works again closes it. A folder where the register must be is such a failure; a model SE
// cannot read is the file's fault, a refusal (finding 11 of the wave 3 review).
func TestFailureKeepsAFinding(t *testing.T) {
	x, tree := world(t, true)
	_ = tree.Seed("docs/raid.md/x", nil)
	if code, _, errs := run(x, "", "raid", "add", "issue", "x"); code != 1 || !strings.Contains(errs, "se: critical: ") {
		t.Fatalf("%d %q", code, errs)
	}
	if f := findingsOf(x); !strings.Contains(f, `"chk-041"`) || !strings.Contains(f, "se raid") {
		t.Fatalf("findings: %s", f)
	}
	tree.Delete("docs/raid.md/x")
	if code, _, errs := run(x, "", "raid", "add", "issue", "x"); code != 0 || strings.Contains(findingsOf(x), "chk-041") {
		t.Fatalf("again: %d %q; findings %s", code, errs, findingsOf(x))
	}
	_ = tree.Seed("process/steps.cue", []byte("package model\n\nuses: {\n\t\"6.1\": #Step & {name: \"I\"}\n\tbad: \n}\n"))
	if code, _, errs := run(x, "", "state"); code != 2 || !strings.Contains(errs, "process/steps.cue cannot be read (line 6") {
		t.Fatalf("model: %d %q", code, errs)
	}
}

// Finding 11 of the wave 2 review (C41 use 2): a newer major is refused by every reader; an op log in op-log/2 is
// not appended to. A process in CUE has no format line (ST1.9): a fault in it is a refusal (exit 2), not SE's failure.
func TestNewerFormatsRefused(t *testing.T) {
	x, tree := world(t, true)
	if err := x.VCS.(*vcs.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("process/steps.cue", []byte("package model\n\nuses: kickoff: #Step & {colour: \"red\"}\n"))
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	for _, args := range [][]string{{"state"}} {
		if code, _, errs := run(x, "", args...); code != 2 || !strings.Contains(errs, "process/steps.cue cannot be read") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
	log := "# format: op-log/2\nnew\n"
	_ = tree.Seed(".se/op.log", []byte(log))
	if code, _, _ := run(x, "", "mode"); code != 0 || read(tree, ".se/op.log") != log {
		t.Fatalf("op log: %d %q", code, read(tree, ".se/op.log"))
	}
	if f := findingsOf(x); !strings.Contains(f, "op-log/2 is newer") || !strings.Contains(f, "RUNME --upgrade") {
		t.Fatalf("findings: %s", f)
	}
	if _, err := api.Call(WithCalls(x), "E9.logged", []byte(`{"path": "se.yaml"}`)); err == nil || !strings.Contains(err.Error(), "op-log/2") {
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

// An agent writes its files with shell commands too, which no hook sees: the end of a step checks what it commits, and
// its answer names what it found. A rule of the whole tree is for se push and se check.
func TestTheEndOfAStepChecksItsFiles(t *testing.T) {
	x, tree := world(t, true)
	if err := x.VCS.(*vcs.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n\nSee [the plan](missing.md).\n"))
	code, out, errs := run(x, "", "kickoff")
	if code != 0 || !strings.Contains(out, "committed") || !strings.Contains(out, "ch6/goals.md:3: ") || !strings.Contains(out, "(chk-030)") ||
		strings.Contains(out, "chk-028") {
		t.Errorf("se kickoff: %d %q %q; want the commit and the broken link", code, out, errs)
	}
	if got := findingsOf(x); !strings.Contains(got, "chk-030") {
		t.Errorf("the open findings: %s; want the broken link", got)
	}
}

// The end of a step tells nothing of a file that it did not commit: another agent works on it.
func TestTheEndOfAStepTellsNothingOfOtherFiles(t *testing.T) {
	x, tree := world(t, true)
	if err := x.VCS.(*vcs.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	_ = tree.Seed("notes/wip.md", []byte("See [the plan](missing.md).\n"))
	code, out, errs := run(x, "", "kickoff")
	if code != 0 || !strings.Contains(out, "committed") || strings.Contains(out, "notes/wip.md:") {
		t.Errorf("se kickoff: %d %q %q; want the commit and no finding of notes/wip.md", code, out, errs)
	}
}

// E4 behaviour 2, C42 uses 5 and 9 (CR-8 H1; finding 3 of the wave 4 review): a step target is up to date only
// when the step is green: its latest checkpoint carries SE-Inputs equal to the hash of its inputs now and its input
// steps are green. A step with no checkpoint is never up to date, however often it is asked. An input folder counts
// with every file below it. With its output written, the target ends the step with its checkpoint (F34). The hash
// is in no op-log line.
func TestStepTarget(t *testing.T) {
	x, tree := world(t, true)
	if err := x.VCS.(*vcs.Fake).CheckoutNew("work"); err != nil {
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
		if code, out, errs := run(x, "", step); code != 0 {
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
	model, _ := state.Model(x.Files, x.VCS)
	paths, hash, err := state.Inputs(x.Files, model, model[3])
	if l, _ := x.VCS.Log("HEAD"); err != nil || l[0].Trailers.Get("SE-Inputs") != hash || !slices.Equal(paths, []string{"ch6/designs/"}) {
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
// nothing: in a foreign one se.yaml and .gitignore. CR-13 #829: Vale went, so se new writes no Vale settings.
func TestNewWritesProjectFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Harness: harness.NewFake(nil), Programs: programs.NewFake(),
		Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}}
	if code, out, errs := run(x, "", "new", "demo"); code != 0 || !strings.Contains(out, "demo in this folder: se.yaml, .gitignore, first commit") ||
		!strings.Contains(out, "git remote add origin") {
		t.Fatalf("se new demo in an empty folder: %d %q %q", code, out, errs)
	}
	if got := read(tree, "se.yaml"); got != "project:\n  name: demo\n  se: "+releases.This()+"\n" {
		t.Fatalf("se.yaml %q", got)
	}
	if code, _, errs := run(x, "", "new", "other"); code != 2 || !strings.Contains(errs, "an SE project already") {
		t.Fatalf("se new in an SE project: %d %q", code, errs)
	}
	tree = files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("photos/a.jpg", []byte("x")) // a folder that holds something else: the project gets a folder of its own
	x.Files, x.VCS = tree, vcs.NewFake(tree)
	if code, out, errs := run(x, "", "new", "demo"); code != 0 || !strings.Contains(out, "in the new folder demo") ||
		!strings.Contains(out, "next: cd demo") {
		t.Fatalf("se new demo beside other files: %d %q %q", code, out, errs)
	}
	bare := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	y := x // stories 3.2 and 4, played: in an empty folder no name is needed
	y.Files, y.VCS, y.Dir = bare, vcs.NewFake(bare), "/work/pump"
	if code, out, errs := run(y, "", "new"); code != 0 || !strings.Contains(out, "pump in this folder: se.yaml") {
		t.Fatalf("se new with no name in an empty folder: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(x, "", "new"); code != 2 || !strings.Contains(errs, "not in a Git repository") {
		t.Fatalf("se new with no name and no repository: %d %q", code, errs)
	}
	for _, se := range []bool{true, false} {
		x, tree := world(t, se)
		ignore := "build/\n"
		if se {
			ignore += strings.Join(resolve.BuiltinTable().Local, "\n") + "\n"
		}
		_ = tree.Seed(".gitignore", []byte(ignore))
		head, _ := x.VCS.Log("HEAD")
		code, out, errs := run(x, "", "new")
		want := "nothing is missing"
		if !se {
			want = "wrote se.yaml, .gitignore; commit them"
		}
		if code != 0 || !strings.Contains(out, want) || strings.Contains(out, ".vale") {
			t.Fatalf("SE %v: %d %q %q", se, code, out, errs)
		}
		if g := read(tree, ".gitignore"); !strings.HasPrefix(g, ignore) || !strings.Contains(g, "\n.se/op.log\n") {
			t.Fatalf("SE %v: .gitignore %q", se, g)
		}
		if l, _ := x.VCS.Log("HEAD"); len(l) != len(head) {
			t.Fatalf("SE %v: se new committed", se)
		}
		if code, out, _ := run(x, "", "new"); code != 0 || !strings.Contains(out, "nothing is missing") {
			t.Fatalf("SE %v, again: %d %q", se, code, out)
		}
	}
}

// CR-9 K3 (Q3): the agent's se new in a foreign project is allowed from its shell (the chat's caller): it is the
// person's ask, passed on by the agent. It adds only SE's missing files. RG1.3: the half over se mcp went; the agent's
// tool se_new sends project/new, which the element that rebuilds se new answers.
func TestAgentNewInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if code, out, errs := run(x, "", "new", "demo"); code != 0 || !strings.Contains(out, "new SE project demo") {
		t.Fatalf("new demo: %d %q %q", code, out, errs)
	}
	for _, p := range []string{"demo/se.yaml"} {
		if _, err := tree.Read(p); err != nil {
			t.Fatalf("no %s", p)
		}
	}
}

// CR-9 K1 (C29 use 9, E6 b2 and b3; UC6, Q3): in a foreign project the hook after a tool call allows it
// and writes no file of SE's: no op log, no findings, nothing else.
func TestHooksInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C12": {"users": []}}}`))
	before := tree.Snapshot()
	for _, c := range []struct{ hook, tool, in string }{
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

// places are the four places a call can be made in: an SE project, a foreign repository, and a folder with no
// repository, with and without se.yaml. Nothing is committed in the folders with no repository.
func places(t *testing.T) map[string]func() (sio.IO, *files.Fake) {
	t.Helper()
	noRepo := func(marker bool) func() (sio.IO, *files.Fake) {
		return func() (sio.IO, *files.Fake) {
			tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
			if marker {
				_ = tree.Seed("se.yaml", []byte("project: {}\n"))
			}
			return sio.IO{Files: tree, VCS: vcs.NewFake(tree), Harness: harness.NewFake(nil), Programs: programs.NewFake(),
				Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}}, tree
		}
	}
	return map[string]func() (sio.IO, *files.Fake){
		"SE project":                  func() (sio.IO, *files.Fake) { return world(t, true) },
		"foreign repository":          func() (sio.IO, *files.Fake) { return world(t, false) },
		"no repository":               noRepo(false),
		"no repository, with se.yaml": noRepo(true),
	}
}

// Finding 1 of the CR-9 review (C13 error 1, CR-9 K1): the mode is SE only in a Git repository with se.yaml at its
// root. The guard's own tests show that it passes each call of a foreign project.
func TestNoRepositoryIsForeign(t *testing.T) {
	for name, make := range places(t) {
		x, _ := make()
		if _, out, _ := run(x, "", "mode"); (out == "SE\n") != (name == "SE project") {
			t.Errorf("%s: se mode %q", name, out)
		}
	}
}

// Finding 3 of the CR-9 review (CR-9 K1 to K3, C43): in a foreign repository SE's writers refuse and name se new
// with no name, which makes this repository an SE project; with no repository they name se new <name>.
func TestForeignWritersNameSeNew(t *testing.T) {
	calls := [][]string{
		{"step", "done", "kickoff", "--reason", "squashed"},
		{"push"},
		{"release"},
		{"retro"},
		{"raid", "add", "risk", "late", "--p", "1", "--i", "1"},
		{"bench"},
		{"config", "set", "rule.all.on", "false"},
		{"config", "reset", "rule.all.on"},
	}
	typed := []string{"set rule.all.on false", "reset rule.all.on"}
	for name, want := range map[string]string{
		"foreign repository":          "se new makes this repository an SE project",
		"no repository":               "se new <name> starts an SE project",
		"no repository, with se.yaml": "se new <name> starts an SE project",
	} {
		x, tree := places(t)[name]()
		before := tree.Snapshot()
		check := func(what string, code int, errs string) {
			if code != 2 || !strings.HasPrefix(errs, "se: refused: cfg-033: foreign project: ") || !strings.Contains(errs, "; remedy: ") ||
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
	for _, name := range []string{"foreign repository", "no repository", "no repository, with se.yaml"} {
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
	_ = tree.Seed(".se/sessions/c9.yaml", []byte("rule.chk-035.level: \"warning\"\n"))
	if code, out, errs := run(x, "", "--chat", "c9", "config", "show"); code != 0 ||
		!strings.Contains(out, "rule.chk-035.level = warning (chat") {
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

// C21 use 14, C38 use 6 (CR-13 #845): the showcase prints its folder, then hands the terminal to the agent; the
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
	if len(p.Interactives) != 1 || !strings.HasPrefix(p.Interactives[0], "claude --agent se:se The project: ") {
		t.Fatalf("interactive runs: %q", p.Interactives)
	}
	if code, out, errs := run(x, "", "showcase"); code != 5 || !strings.HasPrefix(out, "showcase project: se-showcase-20261208-000000-2\n") {
		t.Errorf("another one in the same second: %d %q %q", code, out, errs)
	}
}

// The live tests of an overhaul get a new SE project in the temp folder, with the file of the test in its first commit. With no
// temp folder they get none, for a project inside the person's would load that one's rules.
func TestLiveTestsGetAScratchProject(t *testing.T) {
	x, _ := world(t, true)
	if ask := liveAsk(x); ask.Scratch != nil || ask.Version != releases.This() || len(ask.Never) != 2 {
		t.Errorf("no temp folder: %+v", ask)
	}
	there, tree := world(t, false)
	x.Temp, x.OS = "/tmp", osdoor.NewFake("linux")
	x.At = func(dir string) sio.IO {
		if dir == "/tmp" {
			return there
		}
		y := there
		f, err := there.Files.In(strings.TrimPrefix(dir, "/tmp/"))
		if err != nil {
			t.Fatal(err)
		}
		y.Files = f
		return y
	}
	y, folder, err := liveAsk(x).Scratch("se-live-1", map[string]string{"settings.ini": "retries = 3\n"})
	if err != nil || folder != "/tmp/se-live-1" {
		t.Fatalf("%q %v", folder, err)
	}
	if b, err := y.Files.Read("settings.ini"); err != nil || string(b) != "retries = 3\n" || !sio.IsProject(y.Files) {
		t.Errorf("the project: %q %v", b, err)
	}
	if read(tree, "se-live-1/settings.ini") == "" {
		t.Error("the project is not in the temp folder")
	}
	if _, _, err := liveAsk(x).Scratch("se-live-1", nil); err == nil {
		t.Error("a folder that is there is taken again")
	}
}

// LN2.1 M-T5: the agent's end writes no .se/step.log. The step measures come from the log (learn/retro).
func TestNoStepLogWritten(t *testing.T) {
	x, tree := world(t, true)
	h := x.Harness.(*harness.Fake)
	h.Chats["c1"] = []string{`{"type":"assistant","timestamp":"2026-12-08T10:01:00Z","message":{"role":"assistant",` +
		`"usage":{"input_tokens":12,"output_tokens":3},"content":[{"type":"tool_use","name":"Bash",` +
		`"input":{"command":"go vet ./..."}}]}}`}
	answer(x, sio.Event{Kind: "agent-end", Chat: "c1"}, nil)
	if _, err := tree.Read(".se/step.log"); err == nil {
		t.Errorf("the agent's end wrote .se/step.log")
	}
}
