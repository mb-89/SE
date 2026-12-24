package app

import (
	"encoding/json"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/harness/chatwords"
	"se/internal/io/programs"
	"se/internal/learn"
	retrospect "se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/state"
	"se/std"
)

// F22.b: se retro in the shell writes the report into the local store and prints its bottom line and its place; it
// is no "not built yet".
func TestRetroCommandWritesTheReport(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	defer answering(t, x)()
	Passed(x, 2, "the sentinel was down")
	code, out, errs := run(x, "", "retro")
	if b, err := x.Files.Read(".se/retros/retro-1/rules.md"); err != nil || !strings.Contains(string(b), "passed with no check") || !strings.Contains(string(b), "the sentinel was down") {
		t.Errorf("the note on the rules does not name the calls that passed unchecked: %s %v", b, err)
	}
	if code != 0 || !strings.Contains(out, "Retro #1: ") || !strings.Contains(out, "report: .se/retros/retro-1/manifest.md") {
		t.Fatalf("se retro: %d %q %q", code, out, errs)
	}
	if b, err := x.Files.Read(".se/retros/retro-1/manifest.md"); err != nil || !strings.Contains(string(b), "SE: Retro #1") {
		t.Errorf("the report: %q %v", b, err)
	}
}

// The agent's se_retro writes the same report.
func TestRetroToolWritesTheReport(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	text, isErr := callTool(t, x, "se_retro", `{"overhaul": true}`)
	if isErr || !strings.Contains(text, "Overhaul #1: ") || !strings.Contains(text, ".se/retros/retro-1/manifest.md") {
		t.Errorf("se_retro: %v %q", isErr, text)
	}
}

// Outside an SE project the retro is refused, and nothing is written.
func TestRetroInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	if code, _, errs := run(x, "", "retro"); code != 2 || !strings.Contains(errs, "foreign project") || !strings.Contains(errs, "remedy: ") {
		t.Errorf("%d %q", code, errs)
	}
	if _, err := tree.List(".se/retros"); err == nil {
		t.Error("a foreign project has a retro")
	}
}

// oneLongCall is the log of a session with one step that took all its time: a retro finds it.
func oneLongCall(x sio.IO) {
	x.Harness.(*harness.Fake).Chats = map[string][]string{"c1": {
		`{"type":"assistant","uuid":"u1","timestamp":"2026-01-08T08:00:00Z","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"make all"}}]}}`,
		`{"type":"user","uuid":"u2","timestamp":"2026-01-08T08:09:00Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`}}
}

// serves: F22.e
// The document that a retro writes is one of its template, before and after the answers.
func TestRetroDocumentFitsItsTemplate(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	oneLongCall(x)
	x.Programs = p
	defer answering(t, x)()
	tp, err := sedoc.Load(std.FS, "retro")
	if err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		b, err := x.Files.Read(".se/retros/retro-1/retro.yaml")
		var raw, doc any
		if err == nil {
			err = yaml.Unmarshal(b, &raw)
		}
		if err == nil {
			b, err = json.Marshal(raw)
		}
		if err == nil {
			err = json.Unmarshal(b, &doc)
		}
		if err != nil {
			t.Fatal(err)
		}
		if errs := tp.Check(doc, sedoc.Complete); len(errs) > 0 {
			t.Errorf("%s: %+v\n%s", when, errs, b)
		}
	}
	if code, _, errs := run(x, "", "retro"); code != 0 {
		t.Fatal(errs)
	}
	if text, isErr := callTool(t, x, "se_retro", `{"findings": "- {class: New, what: a, evidence: b, decision: {today: t, criteria: [{key: k, label: K, weight: 1}], ways: [{name: A, action: a, marks: {k: 1}}, {name: B, action: b, marks: {k: 2}}]}}"}`); isErr || !strings.Contains(text, "1 finding is added to retro #1. ") {
		t.Errorf("a judged finding: %v %q", isErr, text)
	}
	for _, args := range [][]string{{"retro", "--findings", "x"}, {"retro", "--overhaul", "--findings", "x"}} {
		if code, _, errs := run(x, "", args...); code != 2 || !strings.Contains(errs, "remedy: ") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
	check("as written")
	_, ds, err := learn.Decisions(x.Files)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := learn.Decide(x, retrospect.ByPerson, retrospect.Rows(1, ds), []retrospect.Said{{URL: "https://github.com/acme/app/issues/41#issuecomment-1", Body: "yes to all, and thanks\n1 yes", At: x.Clock.Now()}})
	if err != nil || len(out) == 0 || out[0].Refusal != nil {
		t.Fatalf("%+v %v", out, err)
	}
	check("answered")
}

// serves: F22.e
// The agent gets the rows of the issue in which the person decides. It hands in the number of the issue alone: SE reads the
// answer of the person there, writes it into the report and gives the brief once. What an agent says is no answer.
func TestTheAnswerIsThePersonsOnTheIssue(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	x.Env = chatwords.WithChat(x.Env, "s-41")
	x.Env["FLOW_CACHE"] = "/tmp/copy"
	x.Files.(*files.Fake).Temp = "/tmp"
	managed(t, x)
	noted := notesOf(t, x)
	oneLongCall(x)
	text, isErr := callTool(t, x, "se_retro", `{}`)
	if isErr || !strings.Contains(text, "Show the report to the person") || !strings.Contains(text, ".se/retros/retro-1/manifest.md") {
		t.Fatalf("se_retro: %v %q", isErr, text)
	}
	text, isErr = judge(t, x)
	_, ds, err := learn.Decisions(x.Files)
	if err != nil || len(ds) < 2 {
		t.Fatalf("%+v %v", ds, err)
	}
	if isErr || !strings.Contains(text, "Show the report to the person") || !strings.Contains(text, ds[0].Ref(1)) || !strings.Contains(text, "call se_retro_answer with its number") {
		t.Fatalf("se_retro: %v %q", isErr, text)
	}
	before, _ := x.Files.Read(".se/retros/retro-1/retro.yaml")
	refused := func(name, args, cause, remedy string) {
		t.Helper()
		text, isErr := callTool(t, x, "se_retro_answer", args)
		after, _ := x.Files.Read(".se/retros/retro-1/retro.yaml")
		if !isErr || !strings.Contains(text, cause) || !strings.Contains(text, remedy) || string(after) != string(before) {
			t.Errorf("%s: %v %q", name, isErr, text)
		}
	}
	copied := func(app, comment string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{
			"repos/acme/app/issues?state=open": map[string]any{"data": []any{map[string]any{"number": 41, "body": retrospect.Rows(1, ds)}}},
			"repos/acme/app/issues/41/comments?per_page=100": map[string]any{"data": []any{map[string]any{"html_url": "https://github.com/acme/app/issues/41#issuecomment-5",
				"created_at": "2026-01-08T09:30:00Z", "author_association": "OWNER", "user": map[string]any{"type": "User"}, "performed_via_github_app": map[string]any{"claude": map[string]any{"slug": "claude"}}[app], "body": comment}}},
		})
		if err := x.Files.(*files.Fake).Seed("/tmp/copy/acme__app.json", b); err != nil {
			t.Fatal(err)
		}
	}
	refused("no copy", `{"issue": 41}`, "wrk-002", "node .flow/flow.html waiting")
	refused("an answer of the agent's own", `{"issue": 41, "answers": "[{\"decision\": \"1\", \"act\": \"bless\"}]"}`, "answers", "call se_retro_answer with the arguments its schema lists")
	refused("no issue", `{"answers": "bless all"}`, "se_retro_answer", "schema")
	refused("words of the agent", `{"words": "1 yes"}`, "an agent hands in no answer", "on the issue")
	copied("claude", "1 yes, the person said so in the chat")
	refused("a comment that an agent wrote", `{"issue": 41}`, "1 of its comments are of agents or tools", "answer")
	copied("", "The report is long.")
	for _, want := range []int{1, 1} { // read twice, it is one note
		text, isErr = callTool(t, x, "se_retro_answer", `{"issue": 41}`)
		if isErr || len(*noted) != want || (*noted)[0].Args["text"] != "The report is long." || (*noted)[0].Session != "s-41" || !strings.Contains(text, "Still open: 1. "+ds[0].Title) {
			t.Errorf("the words beside the decisions: %v %q %+v", isErr, text, *noted)
		}
	}
	copied("", "1 yes, with a short name")
	text, isErr = callTool(t, x, "se_retro_answer", `{"issue": 41}`)
	if isErr || !strings.Contains(text, ds[0].Title+": Blessed.") || strings.Count(text, "Write one issue for all of it") != 1 || !strings.Contains(text, "yes, with a short name") || !strings.Contains(text, "The report shows the answers: .se/retros/retro-1/manifest.md") {
		t.Errorf("the answer of the person: %v %q", isErr, text)
	}
	_, ds, _ = learn.Decisions(x.Files)
	if a := ds[0].Answer; a == nil || a.By != "person" || a.Source != "https://github.com/acme/app/issues/41#issuecomment-5" || a.At.Hour() != 9 {
		t.Errorf("the record: %+v", a)
	}
}

// judge adds a finding with a decision to the newest retro, as the session does.
func judge(t *testing.T, x sio.IO) (string, bool) {
	t.Helper()
	judged, _ := json.Marshal(map[string]string{"findings": "- {class: Slow checks, what: the texts, evidence: a note, decision: {today: all, criteria: [{key: k, label: K, weight: 1}], " +
		"ways: [{name: One, action: a, marks: {k: 1}}, {name: Two, action: b, marks: {k: 2}}]}}"})
	text, isErr := callTool(t, x, "se_retro", string(judged))
	if isErr {
		t.Fatalf("se_retro with findings: %q", text)
	}
	return text, isErr
}

// managed puts se-flow into the project, as its setup does.
func managed(t *testing.T, x sio.IO) {
	t.Helper()
	if err := x.Files.(*files.Fake).Seed(state.FlowTool, []byte("the tool")); err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.Commit("se-flow", nil, []string{state.FlowTool}); err != nil {
		t.Fatal(err)
	}
}

// notesOf answers notes/add on the hub and keeps what it was asked.
func notesOf(t *testing.T, x sio.IO) *[]*msg.Request {
	t.Helper()
	p, err := busOf(t, x).Port("learn")
	if err != nil {
		t.Fatal(err)
	}
	var noted []*msg.Request
	stop, err := p.Answer("notes/add", func(ask msg.Message) ([]msg.Message, error) {
		noted = append(noted, ask.(*msg.Request))
		return []msg.Message{&msg.Answer{Text: "noted"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return &noted
}

// serves: F22.e
// A project without se-flow has no issue that SE can read: the person answers in the chat, and the report says that the
// answers came through the session.
func TestAnswersInTheChatWithoutTheFlow(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs, x.Env = p, chatwords.WithChat(x.Env, "s-41")
	noted := notesOf(t, x)
	oneLongCall(x)
	if text, isErr := callTool(t, x, "se_retro", `{}`); isErr {
		t.Fatal(text)
	}
	text, isErr := judge(t, x)
	_, ds, err := learn.Decisions(x.Files)
	if err != nil || len(ds) < 2 {
		t.Fatalf("%+v %v", ds, err)
	}
	if isErr || strings.Contains(text, ".flow/") || !strings.Contains(text, "1. "+ds[0].Title+": ") || !strings.Contains(text, "se_retro_answer with their own words") {
		t.Fatalf("se_retro: %v %q", isErr, text)
	}
	for _, args := range []string{`{"issue": 41}`, `{}`, `{"words": " "}`} {
		if text, isErr = callTool(t, x, "se_retro_answer", args); !isErr || strings.Contains(text, ".flow/") || !strings.Contains(text, "words") {
			t.Errorf("%s: %v %q", args, isErr, text)
		}
	}
	text, isErr = callTool(t, x, "se_retro_answer", `{"words": "1 - yes, with a short name\nThe report is long."}`)
	if isErr || !strings.Contains(text, ds[0].Title+": Blessed.") || strings.Contains(text, ".flow/") || len(*noted) != 0 || !strings.Contains(text, "Do now what they ask for") {
		t.Errorf("%v %q %+v", isErr, text, *noted)
	}
	_, ds, _ = learn.Decisions(x.Files)
	if a := ds[0].Answer; a == nil || a.By != "session" || a.Source != "" || a.Text != "yes, with a short name" {
		t.Errorf("the record: %+v", a)
	}
	if b, _ := x.Files.Read(".se/retros/retro-1/decision-01.md"); !strings.Contains(string(b), "through the session") {
		t.Errorf("the report: %s", b)
	}
}

// The way that lrn-020 names can be walked to its end, also after a retro with nothing to decide: the agent is told what to ask, and
// each word of the person is taken as it is, marked as brought by the session.
func TestWordsAfterARetroWithNothingToDecide(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs, x.Env = p, chatwords.WithChat(x.Env, "s-41")
	noted := notesOf(t, x)
	text, isErr := callTool(t, x, "se_retro", `{}`)
	if _, ds, err := learn.Decisions(x.Files); err != nil || len(ds) != 1 {
		t.Fatalf("the retro has something to decide: %+v %v", ds, err)
	}
	if isErr || !strings.Contains(text, "Nothing waits for a decision") || !strings.Contains(text, "se_retro_answer") {
		t.Errorf("se_retro says nothing of the last question: %v %q", isErr, text)
	}
	if text, isErr = callTool(t, x, "se_retro_answer", `{"words": " "}`); !isErr {
		t.Errorf("no words: %q", text)
	}
	text, isErr = callTool(t, x, "se_retro_answer", `{"words": "yes, look at the tea time\nDrop coffee."}`)
	if isErr || len(*noted) != 0 { // a note of the answer would only come back in the next retro
		t.Fatalf("%v %q %+v", isErr, text, *noted)
	}
	_, ds, _ := learn.Decisions(x.Files)
	if a := ds[0].Answer; a == nil || a.By != "session" || a.Text != "yes, look at the tea time\nDrop coffee." {
		t.Errorf("the record: %+v", a)
	}
	for range 2 { // a word that comes later joins the first ones, once
		callTool(t, x, "se_retro_answer", `{"words": "And buy cups."}`)
	}
	_, ds, _ = learn.Decisions(x.Files)
	if a := ds[0].Answer; a == nil || a.Text != "yes, look at the tea time\nDrop coffee.\nAnd buy cups." || len(*noted) != 0 {
		t.Errorf("a second word: %+v and %d notes; want both words, and no note", a, len(*noted))
	}
}

// Nobody has a command for it in a shell: the answers come from the issue.
func TestRetroAnswerIsNoShellCommand(t *testing.T) {
	x := hubWorld(t)
	if code, _, errs := run(x, "", "retro", "answer"); code == 0 || errs == "" {
		t.Errorf("%d %q", code, errs)
	}
}

// serves: F22.g
// A project can drop the commands of the modules whose source it holds. The commands of the installed SE are not its to drop.
func TestAProjectDropsItsOwnCommandsOnly(t *testing.T) {
	x, tree := world(t, true)
	if got := droppable(x, theTests); len(got) != 0 {
		t.Errorf("a project that uses SE: %+v; want none", got)
	}
	_ = tree.Seed("se/internal/sentinel/module.yaml", []byte("template: manifest/1\n"))
	_ = tree.Seed("se/internal/work/module.yaml", []byte("template: manifest/1\n"))
	sent := map[string]bool{}
	for _, c := range droppable(x, theTests) {
		sent[c.Name] = c.Sent
	}
	if s, ok := sent["trace"]; !ok || s {
		t.Errorf("se trace: %v %v; want a command that this process answers", s, ok)
	}
	if s, ok := sent["status"]; !ok || !s {
		t.Errorf("se status: %v %v; want one that another part answers", s, ok)
	}
	if _, ok := sent["cfg get"]; ok {
		t.Error("se cfg get: its module has no source here")
	}
}

// serves: F22.g
// The tool file of a project is its own to drop.
func TestAProjectDropsItsToolFiles(t *testing.T) {
	x, _ := withSample(t)
	got := droppable(x, theTests)
	if len(got) == 0 {
		t.Fatal("no command of the tool file")
	}
	for _, c := range got {
		if _, err := x.Files.Read(c.Source); err != nil || !strings.HasPrefix(c.Name, "tool greeter") || !c.Sent {
			t.Errorf("%+v %v; want a command of the tool file, with its file", c, err)
		}
	}
}
