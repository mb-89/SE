package learn

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/learn/live"
	"se/internal/learn/retro"
)

// liveWorld gives x an agent that answers with recorded streams, and scratch projects in memory. land is what the agent does in
// the second one. runs are the command lines of the agent.
func liveWorld(t *testing.T, x *doorset.IO, land func(y doorset.IO, c *clock.Fake)) (ask LiveAsk, runs func() []string) {
	t.Helper()
	b, err := os.ReadFile("live/testdata/start.jsonl") // unbatched: one recording
	if err != nil {
		t.Fatal(err)
	}
	c := x.Clock.(*clock.Fake)
	p := x.Programs.(*programs.Fake)
	var lines []string
	var last doorset.IO
	p.TeachProgram("claude", func(args []string, _ string) sio.Result {
		lines = append(lines, strings.Join(args, " "))
		if args[1] == startPrompt {
			return sio.Result{Stdout: string(b)}
		}
		if land != nil {
			land(last, c)
		}
		return sio.Result{Stdout: `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t","name":"Edit"}]}}` + "\n" +
			`{"type":"result","is_error":false,"result":"Pushed.","duration_api_ms":30000}` + "\n"}
	})
	return LiveAsk{Version: "1.2.3", Never: []string{"SE does not answer yet"}, Scratch: func(name string, fs map[string]string) (doorset.IO, string, error) {
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
		g := vcs.NewFake(tree)
		g.Init("main")
		for p, text := range fs {
			if err := tree.Seed(p, []byte(text)); err != nil {
				t.Fatal(err)
			}
		}
		_ = tree.Seed("se.yaml", []byte("project:\n  name: "+name+"\n"))
		_, err := g.CommitAll("start", false)
		last = doorset.IO{Files: tree, VCS: g, Programs: p, Clock: c}
		return last, "/tmp/" + name, err
	}}, func() []string { return lines }
}

// pushes is an agent that does the small change: it takes took, and its commit is on main with the trailer of se push.
func pushes(took time.Duration) func(doorset.IO, *clock.Fake) {
	return func(y doorset.IO, c *clock.Fake) {
		_ = y.Files.(*fakefiles.Fake).Seed(liveFile, []byte("retries = 5\n"))
		_, _ = y.VCS.Commit("retries is 5", sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}}, []string{liveFile})
		if head, err := y.VCS.Head("HEAD"); err == nil {
			_ = y.VCS.FastForward("main", head.ID)
		}
		c.Advance(took)
	}
}

// The third retro is an overhaul: it runs both live tests, each in a scratch project of its own, and its report has both with
// what they measured and their limits. The rules that never fired are the ones to end, and nothing says that no rule names its end.
// serves: F22.g
func TestOverhaulRunsTheLiveTests(t *testing.T) {
	x, tree, _, _, c := retroWorld(t)
	ask, runs := liveWorld(t, &x, pushes(90*time.Second))
	for range 2 {
		if r := mustRetro(t, x, Ask{Live: ask}).Report; r.Live != nil || len(runs()) != 0 {
			t.Fatalf("an ordinary retro runs an agent: %v %v", r.Live, runs())
		}
		c.Advance(time.Hour)
	}
	out := mustRetro(t, x, Ask{Live: ask})
	r := out.Report
	if len(r.Live) != 2 || r.Live[0].Result != live.Pass || r.Live[1].Result != live.Pass || !strings.HasPrefix(r.Live[1].Measured, "1 min 0 s counted (1 min 30 s in all") {
		t.Fatalf("%+v", r.Live)
	}
	if ls := runs(); len(ls) != 2 || !strings.Contains(ls[0], "--agent se:se --output-format stream-json --verbose --include-hook-events --max-turns 6 --allowedTools ToolSearch,mcp__plugin_se_se__se_help") ||
		!strings.Contains(ls[1], "--max-turns 30") {
		t.Errorf("runs: %q", ls)
	}
	b, err := tree.Read(out.Dir + "/live-tests.md")
	for _, want := range []string{"Of 2 live tests 2 passed.", "| Clean start | pass | slowest hook 0.", "| Small change | pass | 1 min 0 s counted", "each hook answers within 1 s", "5 min without the time of the model"} {
		if err != nil || !strings.Contains(string(b), want) {
			t.Errorf("no %q in the chapter: %v\n%s", want, err, b)
		}
	}
	if names(r.NotChecked, "sunset") || names(r.NotChecked, "a retro runs no tests") || !names(r.NotChecked, "an overhaul runs only the live tests") {
		t.Errorf("not checked: %+v", r.NotChecked)
	}
	kept, _ := tree.List(".se/bench")
	if len(kept) != 3 || !slices.ContainsFunc(kept, func(n string) bool {
		b, _ := tree.Read(".se/bench/" + n)
		return strings.HasPrefix(string(b), "{\n \"format\": \"live/1\"")
	}) {
		t.Errorf("kept: %v", kept)
	}
}

// A live test that failed is a finding, and its project stays for a look.
// serves: F22.g
func TestAFailedLiveTestIsAFinding(t *testing.T) {
	x, _, _, _, _ := retroWorld(t)
	ask, _ := liveWorld(t, &x, pushes(6*time.Minute))
	out := mustRetro(t, x, Ask{Overhaul: true, Live: ask})
	cs := retro.Classes(out.Report)
	if cs[0].Name != "Live tests that failed" || len(cs[0].Findings) != 1 || !strings.Contains(cs[0].Findings[0].What, "Small change: it took longer than 5 min") ||
		!strings.Contains(cs[0].Findings[0].What, "its project is still in /tmp/se-live-") || !strings.Contains(cs[0].Findings[0].Evidence, "-change.jsonl") {
		t.Errorf("%+v", cs[0])
	}
	if !strings.Contains(out.Text, "The live test Small change failed.") {
		t.Errorf("the answer: %s", out.Text)
	}
}

// A live test that could not run stands under "Not checked", with its cause and the command that runs it. It never counts as passed.
// serves: F22.g
func TestLiveTestThatCannotRunIsNotChecked(t *testing.T) {
	x, _, _, _, _ := retroWorld(t)
	ask, _ := liveWorld(t, &x, nil)
	p := x.Programs.(*programs.Fake)
	check := func(ask LiveAsk, cause string) {
		t.Helper()
		r := mustRetro(t, x, Ask{Overhaul: true, Live: ask}).Report
		if !names(r.NotChecked, "the live test Clean start", cause, "se bench --live") || !names(r.NotChecked, "the live test Small change", cause) {
			t.Errorf("%s: %+v", cause, r.NotChecked)
		}
		if slices.ContainsFunc(r.Live, func(t live.Test) bool { return t.Result != live.NotRun }) {
			t.Errorf("%+v", r.Live)
		}
	}
	check(LiveAsk{}, "there is no temp folder")
	check(LiveAsk{Scratch: func(string, map[string]string) (doorset.IO, string, error) {
		return doorset.IO{}, "", errors.New("Git does not know who you are")
	}}, "Git does not know who you are")
	p.TeachProgram("claude", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stderr: "error: unknown option\n"} })
	check(ask, "the harness wrote no event (error: unknown option)")
	p.Missing("claude")
	check(ask, "claude is not on this machine")
}

// se bench --live runs the same two tests whenever the person wants, and warns for each that did not pass.
func TestBenchLive(t *testing.T) {
	x, _, _, _, _ := retroWorld(t)
	ask, _ := liveWorld(t, &x, pushes(time.Minute))
	a := Bench(x, []string{"--live"}, "", nil, ask)
	if a.Kind != cli.Done || len(a.Warnings) != 0 || !strings.HasPrefix(a.Result, "Clean start: pass, slowest hook 0.") || !strings.Contains(a.Result, "\nSmall change: pass, 30 s counted") {
		t.Errorf("%+v", a)
	}
	ask, _ = liveWorld(t, &x, nil) // the agent pushes nothing
	a = Bench(x, []string{"--live"}, "", nil, ask)
	if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "Small change failed: the change is not on the default branch: Pushed.") {
		t.Errorf("%+v", a.Warnings)
	}
	x.Programs.(*programs.Fake).Missing("claude")
	if a := Bench(x, []string{"--live"}, "", nil, ask); len(a.Warnings) != 2 || !strings.Contains(a.Warnings[0].Cause, "Clean start did not run: claude is not on this machine") {
		t.Errorf("%+v", a.Warnings)
	}
	if a := Bench(x, []string{"--live"}, "se new", nil, ask); a.Kind != cli.Refusal {
		t.Errorf("outside an SE project: %+v", a)
	}
}
