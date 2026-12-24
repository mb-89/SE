package learn

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/learn/oplog"
	"se/internal/learn/principles"
	"se/internal/learn/retro"
	"se/internal/resolve"
)

var nine = time.Date(2026, 1, 8, 9, 0, 0, 0, time.UTC)

// retroWorld is a project in memory with one commit, at nine o'clock.
func retroWorld(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake, *harness.Fake, *clock.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Home: "/root"})
	g := vcs.NewFake(tree)
	g.Init("main")
	c := clock.NewFake(nine)
	g.Clock = c
	_ = tree.Seed("a.md", []byte("a\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	h, p := harness.NewFake(nil), programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	return sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{}, Programs: p, Clock: c}, tree, g, h, c
}

func mustRetro(t *testing.T, x sio.IO, ask Ask) Retro {
	t.Helper()
	r, err := RunRetro(x, ask)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// says whether one entry of ms holds every word.
func names(ms []retro.Missing, words ...string) bool {
	return slices.ContainsFunc(ms, func(m retro.Missing) bool {
		for _, w := range words {
			if !strings.Contains(m.What+" "+m.Why+" "+m.Remedy, w) {
				return false
			}
		}
		return true
	})
}

// F57.h, F22.e: a retro writes only its report in the local store: no tracked file changes, no commit is made and no
// branch goes.
// serves: F57.h
func TestRetroChangesNothing(t *testing.T) {
	x, tree, g, h, _ := retroWorld(t)
	_ = g.CheckoutNew("done")
	_ = g.Checkout("main")
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-01-08T08:00:00Z"}`}
	before, _ := g.Head("HEAD")
	r := mustRetro(t, x, Ask{Overhaul: true})
	if r.Dir != ".se/retros/retro-1" || r.Page != "" || !strings.Contains(r.Text, "obs-document is not installed here") {
		t.Errorf("%+v", r)
	}
	if b, err := tree.Read(r.Dir + "/manifest.md"); err != nil || !strings.Contains(string(b), "SE: Overhaul #1") {
		t.Errorf("the report: %q %v", b, err)
	}
	if ps, err := g.Changed("HEAD"); err != nil || len(ps) != 0 {
		t.Errorf("Git sees changes: %v %v", ps, err)
	}
	after, _ := g.Head("HEAD")
	if bs, _ := g.Branches(); after.ID != before.ID || !slices.Equal(bs, []string{"done", "main"}) {
		t.Errorf("the head went from %s to %s, the branches are %v", before.ID, after.ID, bs)
	}
	if !slices.Equal(r.Report.Leftover, []string{"done"}) {
		t.Errorf("the leftover branch is not named: %v", r.Report.Leftover)
	}
}

// F22.b: the retro says how large the repository is and which new file made it grow most. A file that is gone does not count.
func TestRetroSaysHowLargeTheRepositoryIs(t *testing.T) {
	x, tree, g, h, _ := retroWorld(t)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-01-08T08:00:00Z"}`}
	for p, size := range map[string]int{"big.bin": 3 << 20, "small.md": 10, "gone.bin": 9 << 20} {
		_ = tree.Seed(p, make([]byte, size))
	}
	if _, err := g.CommitAll("add files", false); err != nil {
		t.Fatal(err)
	}
	tree.Delete("gone.bin")
	_ = tree.Seed(".git/objects/pack/a.pack", make([]byte, 2<<20))
	_ = tree.Seed(".git/objects/pack/a.idx", make([]byte, 5<<20))
	r := mustRetro(t, x, Ask{})
	b, _ := tree.Read(r.Dir + "/sessions.md")
	if got := r.Report.Repo; got.Packed != 2<<20 || got.Largest != "big.bin" || got.Size != 3<<20 || got.Grown < 3<<20+10 || got.Grown > 4<<20 ||
		!strings.Contains(string(b), "Git holds 2.0 MB packed.") || !strings.Contains(string(b), "the largest `big.bin` with 3.0 MB") {
		t.Errorf("%+v in %s", got, b)
	}
}

// F22.f: a branch that was merged by squash is a leftover, though main lacks its commits; one with its own content is not.
func TestRetroListsABranchMergedBySquash(t *testing.T) {
	x, tree, g, _, _ := retroWorld(t)
	commit := func(path, text string) {
		t.Helper()
		_ = tree.Seed(path, []byte(text))
		if _, err := g.CommitAll("write "+path, false); err != nil {
			t.Fatal(err)
		}
	}
	_ = g.CheckoutNew("squashed")
	commit("b.md", "one\n")
	commit("b.md", "two\n")
	_ = g.Checkout("main")
	_ = g.CheckoutNew("own")
	commit("own.md", "own\n")
	_ = g.Checkout("main")
	commit("b.md", "two\n")
	r := mustRetro(t, x, Ask{}).Report
	if !slices.Equal(r.Squashed, []string{"squashed"}) || len(r.Leftover) != 0 {
		t.Errorf("merged by squash: %v, with every commit on main: %v; want squashed alone", r.Squashed, r.Leftover)
	}
}

// F22.b, F22.h: the second retro finds the first one in the store and reads only what came after it. A log that is
// gone is named.
func TestRetroReadsFromTheLastOne(t *testing.T) {
	x, _, _, h, c := retroWorld(t)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-01-08T08:00:00Z"}`}
	mustRetro(t, x, Ask{})
	c.Advance(2 * time.Hour)
	if _, err := oplog.Log(x, "hook", "session start", "ok", "transcript=/h/projects/p/gone.jsonl"); err != nil {
		t.Fatal(err)
	}
	h.Chats["c2"] = []string{`{"type":"user","timestamp":"2026-01-08T10:00:00Z"}`}
	r := mustRetro(t, x, Ask{}).Report
	if r.Number != 2 || !r.Since.Equal(nine) || len(r.Chats) != 1 || r.Chats[0].ID != "c2" {
		t.Errorf("number %d, since %s, chats %+v", r.Number, r.Since, r.Chats)
	}
	if !names(r.Missing, "the log of session gone") {
		t.Errorf("the missing log is not named: %+v", r.Missing)
	}
	h.Chats = map[string][]string{}
	if r := mustRetro(t, x, Ask{}).Report; !names(r.Missing, "a session log since the last retro", "no session log") {
		t.Errorf("no log at all: %+v", r.Missing)
	}
}

// F22.g, F25, F15: every third retro is an overhaul, and the count starts again after one; so is a retro that is asked
// for one, and the first after a failed suite-only test.
func TestOverhaulIsDue(t *testing.T) {
	x, _, _, _, c := retroWorld(t)
	var got []bool
	for range 7 {
		got = append(got, mustRetro(t, x, Ask{}).Report.Overhaul != nil)
		c.Advance(time.Hour)
	}
	if want := []bool{false, false, true, false, false, true, false}; !slices.Equal(got, want) {
		t.Errorf("overhauls %v; want %v", got, want)
	}
	if o := mustRetro(t, x, Ask{Overhaul: true}).Report.Overhaul; o == nil || o.Why != "it was asked for" {
		t.Errorf("asked for: %+v", o)
	}
	c.Advance(time.Hour)
	if _, err := oplog.Log(x, "cli", "se release", "refused", "suite-only=calc.TestEndToEnd"); err != nil {
		t.Fatal(err)
	}
	if o := mustRetro(t, x, Ask{}).Report.Overhaul; o == nil || !strings.Contains(o.Why, "full suite failed") {
		t.Errorf("after the failed test: %+v", o)
	}
}

// A record that cannot be read is named, its number stays taken, and the retro works from the rest.
func TestRetroRecordUnreadable(t *testing.T) {
	x, tree, _, _, _ := retroWorld(t)
	mustRetro(t, x, Ask{})
	_ = tree.Seed(".se/retros/retro-7/retro.yaml", []byte("at: [\n"))
	r := mustRetro(t, x, Ask{}).Report
	if r.Number != 8 || !r.Since.Equal(nine) || !names(r.Missing, "retro-7/retro.yaml") {
		t.Errorf("number %d, since %s, missing %+v", r.Number, r.Since, r.Missing)
	}
}

// E9 behaviour 6: a retro is due when learn.retro_every pushes to dev came after the last retro.
func TestRetroDue(t *testing.T) {
	x, tree, g, _, c := retroWorld(t)
	push := func(n string) {
		c.Advance(time.Hour)
		_ = tree.Seed("notes/"+n+".md", []byte("x\n"))
		if _, err := g.CommitAll("push "+n+"\n\nSE-Push-Dev: "+n, false); err != nil {
			t.Fatal(err)
		}
	}
	push("1")
	push("2")
	for every, want := range map[int]bool{2: true, 1: true, 3: false, 0: false} {
		if due, err := (&Pushes{}).RetroDue(x, every); due != want || err != nil {
			t.Errorf("every %d: %v %v", every, due, err)
		}
	}
	mustRetro(t, x, Ask{})
	if due, _ := (&Pushes{}).RetroDue(x, 1); due {
		t.Error("due right after a retro")
	}
	b, _ := tree.Read(".se/retros/retro-1/retro.yaml")
	_ = tree.Seed(".se/retros/retro-2/retro.yaml", b)
	reads := &readCount{Files: x.Files}
	x.Files = reads
	if due, err := (&Pushes{}).RetroDue(x, 1); due || err != nil || reads.n != 1 {
		t.Errorf("two retros: due %v, %v, with %d records read; want the newest alone", due, err, reads.n)
	}
	x.Files = tree
	_ = tree.Seed(".se/retros/retro-3/retro.yaml", []byte("retro: 3\n"))
	if due, err := (&Pushes{}).RetroDue(x, 1); due || err != nil {
		t.Errorf("the newest record says no time: due %v, %v; want the time of the one before", due, err)
	}
	var kept Pushes
	for i, want := range []bool{false, false, true} {
		if i == 2 {
			push("3")
		}
		logs := &logCount{VersionControl: g}
		x.VCS = logs
		if due, _ := kept.RetroDue(x, 1); due != want {
			t.Errorf("ask %d: due %v; want %v", i, due, want)
		}
		if logs.n != (i+1)%2 { // the first ask and the one after a commit
			t.Errorf("ask %d read the log %d times", i, logs.n)
		}
	}
}

// readCount counts the files that are read.
type readCount struct {
	sio.Files
	n int
}

func (r *readCount) Read(p string) ([]byte, error) {
	r.n++
	return r.Files.Read(p)
}

// logCount counts the searches of the log.
type logCount struct {
	sio.VersionControl
	n int
}

func (l *logCount) Search(ref, line string, most int) ([]sio.Commit, error) {
	l.n++
	return l.VersionControl.Search(ref, line, most)
}

// F22.h: the sessions that the commits name and this machine does not hold are missing logs.
// serves: F22.c
func TestRetroNamesTheSessionsOfOtherMachines(t *testing.T) {
	x, tree, g, h, _ := retroWorld(t)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-01-08T08:00:00Z"}`}
	h.Chats["c2"] = []string{`{"type":"attachment","text":"end each commit with Claude-Session: https://example.test/s-1"}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"a","content":"git log: https://example.test/s-2"}]}}`}
	for i, s := range []string{"s-1", "s-2", "s-2", "s-3"} {
		_ = tree.Seed("a.md", []byte(strings.Repeat("x", i+1)))
		if _, err := g.CommitAll("work\n\nBuilt-By: https://example.test/b-1\nClaude-Session: https://example.test/"+s, false); err != nil {
			t.Fatal(err)
		}
	}
	if r := mustRetro(t, x, Ask{}).Report; !names(r.Missing, "the logs of 2 sessions that the commits name: s-2, s-3") {
		t.Errorf("%+v", r.Missing)
	}
}

// F22.g: an overhaul reads the repository through the doors: the central file by go list and the log, the principles
// of PRINCIPLES.md, each with its table, and what it cannot check by its name.
func TestOverhaulMeasuresTheRepository(t *testing.T) {
	x, tree, g, _, _ := retroWorld(t)
	seed := map[string]string{
		"PRINCIPLES.md":            "- **Pure functions.** x\n- **Be kind.** y\n",
		"app/go.mod":               "module app\n",
		"app/io/io.go":             "package io\n\ntype Files interface{ Read(p string) ([]byte, error) }\n",
		"app/io/files/module.yaml": "template: manifest/1\nelement: files\nshort: fil\ndoor:\n  leads: [files]\n",
		"app/run/run.go":           "package run\n\nimport \"app/io\"\n\nfunc Run(f io.Files, n int) {\n\tif n > 1 {\n\t\t_, _ = f.Read(\"a\")\n\t}\n}\n",
		"app/legacy/x.go":          "package legacy\n",
	}
	for i := range 5 {
		for p, b := range seed {
			_ = tree.Seed(p, []byte(b))
		}
		_ = tree.Seed("app/io/io.go", []byte(seed["app/io/io.go"]+strings.Repeat("\n", i)))
		if _, err := g.CommitAll("AB"+string(rune('1'+i))+" change", false); err != nil {
			t.Fatal(err)
		}
	}
	x.Programs.(*programs.Fake).TeachProgram("go", func(args []string, _ string) sio.Result {
		if !slices.Equal(args[:3], []string{"-C", "app", "list"}) {
			return sio.Result{Exit: 1, Stderr: "wrong call " + strings.Join(args, " ")}
		}
		dir := func(d string) string { return "/repo/app/" + d }
		return sio.Result{Stdout: `{"ImportPath":"fmt","Dir":"/usr/fmt","Standard":true}
{"ImportPath":"app/io","Dir":"` + dir("io") + `","GoFiles":["io.go"]}
{"ImportPath":"app/run","Dir":"` + dir("run") + `","GoFiles":["run.go"],"Deps":["app/io","fmt"]}`}
	})
	x.Files = relFiles{tree}
	r := mustRetro(t, x, Ask{Overhaul: true}).Report
	o := r.Overhaul
	if i := slices.IndexFunc(o.Hotspots, func(h retro.Hotspot) bool { return h.Kind == retro.Central }); i < 0 || o.Hotspots[i].File != "app/io/io.go" || o.Hotspots[i].Reach != 1 {
		t.Errorf("the hotspots: %+v; not checked: %+v", o.Hotspots, r.NotChecked)
	}
	if !slices.ContainsFunc(o.Hotspots, func(h retro.Hotspot) bool { return h.Kind == retro.Old && h.File == "app/legacy/x.go" }) {
		t.Errorf("the old name is not found: %+v", o.Hotspots)
	}
	if len(o.Principles) != 2 || len(o.Principles[0].Rows) != 1 || o.Principles[0].Rows[0].Place != "app/run/run.go:5" || o.Principles[1].Unchecked == "" {
		t.Errorf("the principles: %+v", o.Principles)
	}
	if !names(r.NotChecked, "the full test suite") {
		t.Errorf("not checked: %+v", r.NotChecked)
	}
}

// relFiles gives the absolute paths of the fake Go tool as paths of the repository, as the real files door does.
type relFiles struct{ sio.Files }

func (f relFiles) Rel(p string) (string, error) {
	if r, ok := strings.CutPrefix(p, "/repo/"); ok {
		return r, nil
	}
	return "", errors.New("outside")
}

// A shallow clone holds a part of the history, so the churn is not whole: the version control door says it, also in a
// linked worktree.
func TestOverhaulInAShallowClone(t *testing.T) {
	x, _, g, _, _ := retroWorld(t)
	for _, on := range []bool{false, true} {
		g.SetCut(map[bool]string{true: "shallow"}[on])
		if r := mustRetro(t, x, Ask{Overhaul: true}).Report; names(r.NotChecked, "the whole churn") != on {
			t.Errorf("shallow %v: not checked: %+v", on, r.NotChecked)
		}
	}
}

// F22.g: a project with no Go code gets no word on the Go tool: its files have no packages, and nothing is missing.
//
// serves: F22.g
func TestOverhaulOfAProjectWithoutGo(t *testing.T) {
	x, tree, g, _, _ := retroWorld(t)
	_ = tree.Seed("src/tide.py", []byte("print(1)\n"))
	if _, err := g.CommitAll("tide", false); err != nil {
		t.Fatal(err)
	}
	if r := mustRetro(t, x, Ask{Overhaul: true}).Report; names(r.NotChecked, "the reach of the files") {
		t.Errorf("%+v", r.NotChecked)
	}
}

// When the Go tool fails, the overhaul names the reach as not checked and still finds the rest.
func TestOverhaulWithoutTheGoTool(t *testing.T) {
	x, tree, g, _, _ := retroWorld(t)
	_ = tree.Seed("app/go.mod", []byte("module app\n"))
	_ = tree.Seed("app/old.go", []byte("package app\n"))
	if _, err := g.CommitAll("two", false); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).TeachProgram("go", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stderr: "no network\nmore"} })
	r := mustRetro(t, x, Ask{Overhaul: true}).Report
	if !names(r.NotChecked, "the reach of the files", "go list in app: no network") {
		t.Errorf("not checked: %+v", r.NotChecked)
	}
	var by []string // the project names no principles of its own, so those of SE hold
	for _, p := range r.Overhaul.Principles {
		by = append(by, p.Name)
	}
	if !slices.Equal(by, principles.Names(principles.Own)) {
		t.Errorf("a project with no PRINCIPLES.md is measured by %q", by)
	}
	if len(r.Overhaul.Hotspots) != 1 || r.Overhaul.Hotspots[0].Reach != -1 {
		t.Errorf("%+v", r.Overhaul.Hotspots)
	}
}

// Where obs is installed, it builds the page; a failure is told with the way to do it by hand.
func TestRetroBuildsThePage(t *testing.T) {
	x, _, _, _, _ := retroWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	var ran []string
	exit := 0
	for _, name := range []string{"obs-document", "obs-html"} {
		p.TeachProgram(name, func(args []string, _ string) sio.Result {
			ran = append(ran, name+" "+strings.Join(args, " "))
			return sio.Result{Exit: exit, Stderr: "usage: x\nbroken vault\n"}
		})
	}
	x.Programs = p
	r := mustRetro(t, x, Ask{})
	want := []string{"obs-document --source .se/retros/retro-1/manifest.md --document .se/retros/retro-1/document.json",
		"obs-html .se/retros/retro-1/document.json .se/retros/retro-1/report.html --style /.se/obs/style"}
	if r.Page != ".se/retros/retro-1/report.html" || !slices.Equal(ran, want) {
		t.Errorf("page %q, ran %q", r.Page, ran)
	}
	exit = 1
	if r := mustRetro(t, x, Ask{}); r.Page != "" || !strings.Contains(r.Text, "obs-document failed: broken vault") {
		t.Errorf("a failure: %+v", r)
	}
}

// The report names no home folder and no private term: obs refuses a page with the first, and the page may be sent on.
func TestRetroHidesTheHomeFolder(t *testing.T) {
	x, tree, _, h, _ := retroWorld(t)
	x.Home = "/root"
	_ = tree.Seed("/root/.se/private.local", []byte("secretproject\n"))
	call := func(id, cmd, at string) string {
		return `{"type":"assistant","timestamp":"2026-01-08T08:0` + at + `:00Z","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"Bash","input":{"command":"` + cmd + `"}}]}}`
	}
	h.Chats["c1"] = []string{call("a", "make /root/x secretproject", "0"),
		`{"type":"user","timestamp":"2026-01-08T08:01:00Z","message":{"content":[{"type":"tool_result","tool_use_id":"a","is_error":true,"content":"PreToolUse:Bash hook error: a.b: /root/.config is outside, /rooted is not"}]}}`}
	r := mustRetro(t, x, Ask{})
	names, err := tree.List(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		b, _ := tree.Read(r.Dir + "/" + n)
		if s := strings.ReplaceAll(string(b), "/rooted", ""); strings.Contains(s, "/root") || strings.Contains(s, "secretproject") {
			t.Errorf("%s holds the home folder or a private term:\n%s", n, b)
		}
	}
	if b, _ := tree.Read(r.Dir + "/rules.md"); !strings.Contains(string(b), "~/.config is outside, /rooted is not") {
		t.Errorf("the words of the rules:\n%s", b)
	}
	// The setting private.list names another list.
	_ = tree.Seed("/root/mine", []byte("rooted\n"))
	x.Calls = sio.Calls{"E2.setting": func(_ sio.IO, args json.RawMessage) (any, error) {
		if strings.Contains(string(args), `"private.list"`) {
			return map[string]any{"value": "~/mine", "scope": "person"}, nil
		}
		return map[string]any{}, nil
	}}
	for i, l := range h.Chats["c1"] { // work after the first retro
		h.Chats["c1"][i] = strings.Replace(l, "T08:", "T10:", 1)
	}
	r = mustRetro(t, x, Ask{})
	if b, _ := tree.Read(r.Dir + "/rules.md"); !strings.Contains(string(b), "/<private-term> is not") {
		t.Errorf("the person's list of the setting is not read:\n%s", b)
	}
}

// Q8: no secret and no name of a person reaches the report from a shell line or from what a rule said, also where the
// report cuts the text.
// serves: Q8
func TestRetroHidesSecretsBeforeItCuts(t *testing.T) {
	x, tree, _, h, _ := retroWorld(t)
	x.Home = "/root"
	tail := []string{" https://code.test -H 'Authorization: Bearer ghp_" + strings.Repeat("a1", 18) + "'", " alice.smithson@mailbox.test",
		" /mnt/c/Users/alice.smithson/x", " ~/.claude/projects/-home-jroe-rig/x.jsonl", " /home/jroe/x", " ~/.claude/projects/-root-rig/x.jsonl"}
	var lines []string
	n := 0
	for _, end := range tail {
		for pad := 40; pad < 125; pad += 3 { // the cuts fall at every place of the tail
			cmd := "curl " + strings.Repeat("x", pad) + end
			for range 3 {
				n++
				at := fmt.Sprintf(`"timestamp":"2026-01-08T08:%02d:%02d.%03dZ"`, n/60%60, n%60, n%1000)
				lines = append(lines, fmt.Sprintf(`{"type":"assistant",%s,"message":{"content":[{"type":"tool_use","id":"i%d","name":"Bash","input":{"command":%q}}]}}`, at, n, cmd),
					fmt.Sprintf(`{"type":"user",%s,"message":{"content":[{"type":"tool_result","tool_use_id":"i%d","is_error":true,"content":%q}]}}`, at, n,
						map[bool]string{true: "exit 1", false: "PreToolUse:Bash hook error: " + cmd}[n%3 != 0]))
			}
		}
	}
	h.Chats["c1"] = lines
	if _, err := oplog.Log(x, "cli", "se "+strings.Repeat("y", 45)+" alice.smithson@mailbox.test", "refused"); err != nil {
		t.Fatal(err)
	}
	r := mustRetro(t, x, Ask{})
	names, err := tree.List(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := tree.List(r.Dir + "/rows")
	for i := range rows {
		rows[i] = "rows/" + rows[i]
	}
	if len(rows) == 0 {
		t.Error("no table was cut")
	}
	for _, n := range append(names, rows...) {
		b, _ := tree.Read(r.Dir + "/" + n)
		for _, l := range strings.Split(string(b)+r.Text, "\n") {
			if m := regexp.MustCompile(`ghp_|a1a1|alice|smiths|jroe|root`).FindString(l); m != "" {
				t.Errorf("%s holds %q: %.200s", n, m, l)
				break
			}
		}
	}
}

// F22.a: the work of a session's subagents is read, and it is named apart. The call that waited for it owns no time.
func TestRetroReadsSubagents(t *testing.T) {
	x, tree, _, h, _ := retroWorld(t)
	use := func(id, name string, from, to string) []string {
		return []string{`{"type":"assistant","timestamp":"2026-01-08T08:` + from + `Z","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"` + name + `","input":{"command":"make all"}}]}}`,
			`{"type":"user","timestamp":"2026-01-08T08:` + to + `Z","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"ok"}]}}`}
	}
	h.Chats["c1"] = use("a", "Agent", "00:00", "10:00")
	h.Chats["c1/agent-7"] = use("b", "Bash", "01:00", "09:00")
	r := mustRetro(t, x, Ask{}).Report
	shares, _ := retro.Shares(r.Chats)
	if len(r.Chats) != 2 || len(shares) == 0 || shares[0].What != "make all" || shares[0].Part < 0.99 {
		t.Errorf("%d chats, shares %+v", len(r.Chats), shares)
	}
	if b, _ := tree.Read(".se/retros/retro-1/sessions.md"); !strings.Contains(string(b), "1 session log, 1 log of a subagent") {
		t.Errorf("%s", b)
	}
}

// F22.a: a forked session holds the entries of the first one, too. They count once, for the first one.
func TestRetroCountsACopiedEntryOnce(t *testing.T) {
	x, _, _, h, _ := retroWorld(t)
	entry := func(uuid, tool, at, more string) string {
		return `{"type":"assistant","uuid":"` + uuid + `","timestamp":"2026-01-08T08:0` + at + `:00Z"` + more + `,"message":{"content":[{"type":"tool_use","id":"` + tool + `","name":"Bash","input":{"command":"make all"}}]}}`
	}
	from := `,"forkedFrom":{"sessionId":"z1","messageUuid":"u1"}`
	h.Chats["z1"] = []string{entry("u1", "t1", "0", ""), entry("u2", "t2", "1", "")}
	h.Chats["a1"] = []string{entry("u1", "t1", "0", from), entry("u8", "t2", "1", ""), entry("u3", "t3", "2", "")}
	h.Chats["b1"] = []string{entry("u9", "t9", "0", from)}
	got := map[string]int{}
	for _, c := range mustRetro(t, x, Ask{}).Report.Chats {
		got[c.ID] = len(c.Calls)
	}
	if want := map[string]int{"z1": 2, "a1": 1}; !maps.Equal(got, want) {
		t.Errorf("calls %v; want %v", got, want)
	}
}

// serves: F22.d, F22.e
// Judged findings join the newest retro: no other retro starts, and no file outside its folder changes.
// What the person said on the issue stands in the document of the newest retro and in its report, with their words, the time and
// the address of their comment. The next retro names what is blessed and
// not built, until a commit names it in its trailer.
func TestAnAnswerFromTheIssue(t *testing.T) {
	x, tree, g, h, c := retroWorld(t)
	x.Home = "/root"
	if _, _, err := Decisions(x.Files); err == nil || !strings.Contains(err.Error(), "there is no retro") {
		t.Errorf("no retro: %v", err)
	}
	if _, err := AddFindings(x, "- {class: a, what: b, evidence: c, action: d}"); err == nil || !strings.Contains(err.Error(), "there is no retro") {
		t.Errorf("findings with no retro: %v", err)
	}
	_ = tree.Seed(".se/corrections.yaml", []byte("format: corrections/1\ncorrection:\n  - {id: c-1, words: no slang, check: ''}\n  - {id: c-2, words: held, check: prose.ste}\n"))
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-01-08T08:00:00Z"}`}
	before, _ := g.Changed("HEAD")
	r := mustRetro(t, x, Ask{})
	if !slices.Equal(r.Report.Corrections, []string{"no slang"}) {
		t.Errorf("the corrections: %v", r.Report.Corrections)
	}
	read := func(p string) string { b, _ := tree.Read(r.Dir + "/" + p); return string(b) }
	doc := read("retro.yaml")
	if _, err := AddFindings(x, "- {class: a, what: b, action: d}"); err == nil || !strings.Contains(err.Error(), "no evidence") || read("retro.yaml") != doc {
		t.Errorf("a finding with a fault: %v", err)
	}
	added, err := AddFindings(x, `
- {class: Corrections without a rule, what: say it once, evidence: note n-1, action: make it a rule}
- class: Slow checks
  what: the texts
  evidence: note n-2 of /root/a
  decision: {today: all, criteria: [{key: speed, label: Speed, weight: 3}], ways: [{name: One, action: some, marks: {speed: 1}}, {name: Two, action: none, marks: {speed: 2}}]}
`)
	if err != nil || added.Dir != r.Dir || !strings.Contains(added.Text, "2 findings are added to retro #1. ") || !strings.Contains(added.Text, "1 is a decision of yours.") {
		t.Fatalf("%+v %v", added, err)
	}
	change := read("what-we-change.md")
	if !strings.Contains(change, "say it once") || !strings.Contains(change, "no slang") || !strings.Contains(change, `[[decision-01\|your decision]]`) ||
		!strings.Contains(change, retro.Facts(r.Report)) || !strings.Contains(read("decision-01.md"), "```pugh") || strings.Contains(read("decision-01.md"), "/root/a") ||
		!strings.Contains(read("manifest.md"), "\n  - [[decision-01|1. the texts]]\n  - [[anything-else|") {
		t.Errorf("the report:\n%s\n%s\n%s", change, read("manifest.md"), read("decision-01.md"))
	}
	n, ds, err := Decisions(x.Files)
	if err != nil || n != 1 || len(ds) != 2 || ds[0].Suggest != "B" {
		t.Fatalf("%d %+v %v", n, ds, err)
	}
	body, said := retro.Rows(1, ds), []retro.Said{{URL: "https://x/1", Body: "1 yes, in " + "/root/a", At: c.Now()}}
	if out, page, err := Decide(x, retro.ByPerson, body, nil); err == nil || !strings.Contains(err.Error(), "no answer of the person") || page != "" || len(out) != 0 {
		t.Errorf("nobody answered: %+v %q %v", out, page, err)
	}
	out, page, err := Decide(x, retro.ByPerson, body, said)
	if err != nil || len(out) != 1 || out[0].Text != "Blessed." || out[0].Refusal != nil || page == "" {
		t.Fatalf("an answer: %+v %v", out, err)
	}
	if _, ds, _ = Decisions(x.Files); ds[0].Answer == nil || ds[0].Answer.Source != "https://x/1" || !ds[0].Answer.At.Equal(c.Now()) || ds[0].Answer.Text != "yes, in ~/a" {
		t.Errorf("the document: %+v", ds[0].Answer)
	}
	if b, _ := tree.Read(r.Dir + "/" + ds[0].ID + ".md"); !strings.Contains(string(b), "**Blessed.** “yes, in ~/a” ([on the issue](https://x/1))") {
		t.Errorf("the chapter:\n%s", b)
	}
	if after, _ := g.Changed("HEAD"); !slices.Equal(before, after) {
		t.Errorf("Git sees changes: %v, before %v", after, before)
	}
	c.Advance(time.Hour)
	if r := mustRetro(t, x, Ask{}); r.Report.Number != 2 || !strings.Contains(r.Text, "blessed: retro-1/decision-01, the texts\nthe chosen option: Two: none") {
		t.Errorf("the next retro: %d %q", r.Report.Number, r.Text)
	}
	if out, _, err := Decide(x, retro.ByPerson, body, said); err == nil {
		t.Errorf("an answer to the older retro: %+v %v", out, err)
	}
	if _, err := g.CommitEmpty("build it", sio.Trailers{{Key: retro.Trailer, Value: "retro-1/decision-01"}}); err != nil {
		t.Fatal(err)
	}
	if bs := Blessed(x); len(bs) != 0 {
		t.Errorf("it is built: %v", bs)
	}
}

// serves: F22.b
// The retro names what it could not read, and the rest still shows: a log that is gone, and the field reports, which stand in
// the issues.
func TestReportNamesItsGaps(t *testing.T) {
	x, tree, _, h, _ := retroWorld(t)
	h.Chats["c1"] = []string{`{"type":"assistant","uuid":"u1","timestamp":"2026-01-08T08:00:00Z","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"make all"}}]}}`}
	if _, err := oplog.Log(x, "hook", "session start", "ok", "transcript=/h/projects/p/gone.jsonl"); err != nil {
		t.Fatal(err)
	}
	r := mustRetro(t, x, Ask{})
	var all string
	for p := range retro.Vault(r.Report) {
		b, _ := tree.Read(r.Dir + "/" + p)
		all += string(b)
	}
	for _, want := range []string{"the log of session gone", "the field reports", "stands in the issue of its work", "# Where the time went", "make all"} {
		if !strings.Contains(all, want) {
			t.Errorf("the report lacks %q", want)
		}
	}
}

// F22.i: the scripts that were committed since the last retro stand in its report, each with one disposition: what two pieces
// of work ran becomes a tool, what has its output stays, and what kept none goes. An old script and one that is gone are not
// there, and the retro changes none.
// serves: F22.i
func TestRetroGivesEachScriptADisposition(t *testing.T) {
	x, tree, g, _, clk := retroWorld(t)
	commit := func(m string, fs map[string]string) {
		t.Helper()
		clk.Advance(time.Hour)
		for p, text := range fs {
			if err := tree.Seed("docs/scripts/"+p, []byte(text)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := g.CommitAll(m, false); err != nil {
			t.Fatal(err)
		}
	}
	commit("before the first retro", map[string]string{"work-A-1/old.py": "o\n", "work-A-1/count.py": "c\n"})
	clk.Advance(time.Hour)
	mustRetro(t, x, Ask{})
	commit("since then", map[string]string{"work-A-2/count.py": "c2\n", "work-A-2/sum.py": "s\n", "work-A-2/sum.txt": "3\n", "work-A-2/look.sh": "ls\n", "work-A-2/gone.py": "g\n"})
	tree.Delete("docs/scripts/work-A-2/gone.py")
	commit("one goes", nil)
	clk.Advance(time.Hour)
	var got []string
	for _, d := range retro.Dispositions(mustRetro(t, x, Ask{}).Report.Scripts) {
		got = append(got, d.Path+" "+string(d.Disposition))
	}
	want := []string{"docs/scripts/work-A-1/count.py promote", "docs/scripts/work-A-2/look.sh drop", "docs/scripts/work-A-2/sum.py freeze"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	_, ds, err := Decisions(x.Files)
	if err != nil || len(ds) != 2 || ds[0].ID != "decision-01" || ds[0].Title != "Ad hoc scripts" || len(ds[0].Findings) != 2 {
		t.Errorf("the scripts that go wait for the yes of the person: %+v %v", ds, err)
	}
	if b, _ := tree.Read(".se/retros/retro-2/manifest.md"); strings.Contains(string(b), "no issue yet") {
		t.Errorf("the agent files what waits for the person: %s", b)
	}
	if _, err := tree.Read("docs/scripts/work-A-2/look.sh"); err != nil {
		t.Error("the retro removed a script")
	}
	clk.Advance(time.Hour)
	if r := mustRetro(t, x, Ask{}); len(r.Report.Scripts) != 0 {
		t.Errorf("a script comes twice: %v", r.Report.Scripts)
	}
}

// serves: F22.d
// A retro names what came back to an earlier text, and asks the person once it cost a second piece of work. A file that is
// gone, or that a program writes, asks nobody.
func TestRetroNamesWhatWasDoneAgain(t *testing.T) {
	x, tree, g, _, _ := retroWorld(t)
	head := "// Code generated by make. DO NOT EDIT.\n"
	for _, c := range []struct{ subject, a, made, gone string }{
		{"A1 the first", "one\n", head + "1\n", "1\n"},
		{"A2 another way", "two\n", head + "2\n", "2\n"},
		{"A3 as it was", "one\n", head + "1\n", "1\n"},
	} {
		for p, text := range map[string]string{"a.md": c.a, "made.go": c.made, "gone.md": c.gone} {
			_ = tree.Seed(p, []byte(text))
		}
		if _, err := g.CommitAll(c.subject, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := tree.Remove("gone.md", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitAll("A4 it goes", false); err != nil {
		t.Fatal(err)
	}
	r := mustRetro(t, x, Ask{})
	if len(r.Report.Redone) != 1 || r.Report.Redone[0].File != "a.md" || r.Report.Redone[0].Returns != 1 {
		t.Errorf("%+v", r.Report.Redone)
	}
	b, _ := tree.Read(r.Dir + "/decision-01.md")
	if !strings.Contains(string(b), "back to an earlier text 1 time; 2 pieces of work") || !strings.Contains(string(b), "A3 as it was") {
		t.Errorf("the decision: %s", b)
	}
}

// serves: F22.h
// In a shallow clone the retro brings the commits that it lacks, as a push does. With no way to them, it says from which day on it
// counts.
func TestRetroInAShallowClone(t *testing.T) {
	for _, reach := range []bool{true, false} {
		x, tree, g, _, _ := retroWorld(t)
		for i, text := range []string{"two\n", "a\n", "two\n"} {
			_ = tree.Seed("a.md", []byte(text))
			if _, err := g.CommitAll(fmt.Sprintf("A%d a change", i+1), false); err != nil {
				t.Fatal(err)
			}
		}
		if reach {
			if err := g.AddRemote("origin", "/far.git"); err != nil {
				t.Fatal(err)
			}
		}
		log, err := g.LogSince("HEAD", time.Time{})
		if err != nil || len(log) != 4 {
			t.Fatal(log, err)
		}
		g.SetCut(log[1].ID) // the clone holds the newest two
		r := mustRetro(t, x, Ask{}).Report
		if said := names(r.Missing, "commits before 2026-01-08", "only from that day on", "git fetch --unshallow"); said == reach {
			t.Errorf("with a remote %v: %+v", reach, r.Missing)
		}
		if want := map[bool]int{true: 4, false: 2}[reach]; r.Commits != want || (len(r.Redone) == 1) != reach {
			t.Errorf("with a remote %v: %d commits, done again %+v; want %d commits", reach, r.Commits, r.Redone, want)
		}
	}
}

// F22.g: a link is no second home of the text that it leads to, and a text outside the project is not read.
// serves: F22.g
func TestALinkIsNoSecondHome(t *testing.T) {
	x, tree, g, _, _ := retroWorld(t)
	const fact = "The pump never runs above 80 percent of its full speed.\n"
	_ = tree.Seed("AGENTS.md", []byte(fact))
	_ = tree.Seed("CLAUDE.md", []byte(fact))
	_ = tree.Seed("notes.md", []byte("None.\n"))
	if _, err := g.CommitAll("texts", true); err != nil {
		t.Fatal(err)
	}
	if two := mustRetro(t, x, Ask{Overhaul: true}).Report.Overhaul.Prose.Twice; len(two) != 1 {
		t.Fatalf("two files with one text: %+v", two)
	}
	tree.Link("CLAUDE.md", "AGENTS.md")
	if two := mustRetro(t, x, Ask{Overhaul: true}).Report.Overhaul.Prose.Twice; len(two) != 0 {
		t.Errorf("a link counts as a second home: %+v", two)
	}
}
