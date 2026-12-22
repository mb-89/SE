package app

import (
	"encoding/json"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/io/programs"
	"se/internal/learn"
	retrospect "se/internal/learn/retro"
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
// The document that a retro writes is one of its template, before and after the answers of the person.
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
		all = append(all, learn.Reply{ID: d.ID, Answer: retrospect.Answer{Act: retrospect.Bless, Text: "yes", Version: d.Version(1)}})
	}
	out, err := learn.Decide(x, learn.Who{Actor: "person", Proof: "page button", Name: "Kim"}, all)
	if err != nil || len(out) != 2 || out[0].Refusal != nil {
		t.Fatalf("%+v %v", out, err)
	}
	check("answered")
}
