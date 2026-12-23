package app

import (
	"encoding/json"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/learn"
	retrospect "se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/sedoc"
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
	code, out, errs := run(x, "", "retro")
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

// serves: F22.e
// The document that a retro writes is one of its template, before and after the answers.
func TestRetroDocumentFitsItsTemplate(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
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
	var all []learn.Reply
	for _, d := range ds {
		a := retrospect.Answer{Act: retrospect.Bless, Text: "yes", Version: d.Version(1)}
		if d.ID == retrospect.AnythingElse {
			a.Act = ""
		}
		all = append(all, learn.Reply{ID: d.ID, Answer: a})
	}
	out, _, err := learn.Decide(x, "s-41", all)
	if err != nil || len(out) == 0 || out[0].Refusal != nil {
		t.Fatalf("%+v %v", out, err)
	}
	check("answered")
}

// serves: F22.e
// The agent gets the file of the report to show, and each decision with its number and version. It hands in what the person
// said in the chat; the answer holds the brief of the issue once, and the words for "Anything else?" become a note.
func TestBriefReachesTheSession(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	x.Env = harness.WithChat(x.Env, "s-41")
	x.Harness.(*harness.Fake).Chats = map[string][]string{"c1": {
		`{"type":"assistant","uuid":"u1","timestamp":"2026-01-08T08:00:00Z","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"make all"}}]}}`,
		`{"type":"user","uuid":"u2","timestamp":"2026-01-08T08:09:00Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`}}
	text, isErr := callTool(t, x, "se_retro", `{}`)
	if isErr || !strings.Contains(text, "Show the report to the person") || !strings.Contains(text, ".se/retros/retro-1/manifest.md") {
		t.Fatalf("se_retro: %v %q", isErr, text)
	}
	judged, _ := json.Marshal(map[string]string{"findings": "- {class: Slow checks, what: the texts, evidence: a note, decision: {today: all, criteria: [{key: k, label: K, weight: 1}], " +
		"ways: [{name: One, action: a, marks: {k: 1}}, {name: Two, action: b, marks: {k: 2}}]}}"})
	if text, isErr = callTool(t, x, "se_retro", string(judged)); isErr {
		t.Fatalf("se_retro with findings: %q", text)
	}
	_, ds, err := learn.Decisions(x.Files)
	if err != nil || len(ds) < 2 {
		t.Fatalf("%+v %v", ds, err)
	}
	last := ds[len(ds)-1]
	for _, want := range []string{"- 1. " + ds[0].Title + " (decision 1, version " + ds[0].Version(1) + ")", "- Anything else? (decision anything-else, version " + last.Version(1) + ")"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in %q", want, text)
		}
	}

	hp, err := busOf(t, x).Port("learn")
	if err != nil {
		t.Fatal(err)
	}
	var noted []*msg.Request
	stop, err := hp.Answer("notes/add", func(ask msg.Message) ([]msg.Message, error) {
		noted = append(noted, ask.(*msg.Request))
		return []msg.Message{&msg.Answer{Text: "noted"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	b, _ := json.Marshal([]map[string]string{
		{"decision": "1", "version": ds[0].Version(1), "act": "bless", "text": "yes, with a short name"},
		{"decision": "7", "version": "x", "act": "bless", "text": "yes"},
		{"decision": "anything-else", "version": last.Version(1), "text": "the report is long"}})
	args, _ := json.Marshal(map[string]string{"answers": string(b)})
	text, isErr = callTool(t, x, "se_retro_answer", string(args))
	if isErr || !strings.Contains(text, ds[0].Title+": Blessed.") || strings.Count(text, "Write one issue for all of it") != 1 || !strings.Contains(text, "yes, with a short name") ||
		!strings.Contains(text, "decision 7: ") || !strings.Contains(text, "The report shows the answers: .se/retros/retro-1/manifest.md") {
		t.Errorf("se_retro_answer: %v %q", isErr, text)
	}
	if len(noted) != 1 || noted[0].Args["text"] != "the report is long" || noted[0].Actor != "agent" || noted[0].Session != "s-41" || !strings.Contains(text, "It is a private note, too.") {
		t.Errorf("the note: %+v in %q", noted, text)
	}
	if text, isErr = callTool(t, x, "se_retro_answer", `{"answers": "yes"}`); !isErr || !strings.Contains(text, "a JSON list") {
		t.Errorf("no list: %v %q", isErr, text)
	}
}

// The person has no command for it in a shell: the answers come from the chat.
func TestRetroAnswerIsNoShellCommand(t *testing.T) {
	x := hubWorld(t)
	if code, _, errs := run(x, "", "retro", "answer"); code == 0 || errs == "" {
		t.Errorf("%d %q", code, errs)
	}
}
