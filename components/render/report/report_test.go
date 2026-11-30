package report

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"se/components/render/deck"
	"se/components/render/obs"
	"se/components/render/pyjson"
)

var se, _ = filepath.Abs(filepath.Join("..", "..", ".."))

var (
	retro    = Kind{Noun: "a retro", DocumentType: "Retro report", AnythingElse: true}
	overhaul = Kind{Noun: "an overhaul", DocumentType: "Overhaul report"}
	work     = Kind{Noun: "a work issue"}
)

var steps = []Part{{"2. Table of what happened", "| chapter | steps |\n|---|---|\n| 1 | #11 |"},
	{"3. The standing questions", "| question | 1 |\n|---|---|\n| Has the process gone stale? | #11 |\n\n" +
		"## Answers to the standing questions\n\n### Has the process gone stale?\n\nNo.\n\n```sh\n# not a heading\n```"}}

func engine(t *testing.T) *Engine {
	t.Helper()
	e, err := NewEngine(se)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func decode(t *testing.T, text string) []any {
	t.Helper()
	v, err := pyjson.Decode(text)
	if err != nil {
		t.Fatal(err)
	}
	return v.([]any)
}

func note(t *testing.T, e *Engine, situation, others string) string {
	t.Helper()
	candidates := decode(t, `[{"key": "a", "label": "Refuse it at the landing", "what": "integrate refuses it.",
		"wins": "No lost report.", "losses": "One more check.", "success": "No landing lacks one.",
		"marks": {"cause": {"mark": 1, "because": "it removes the cause"}}},
		{"key": "b", "label": "Keep what we have", "what": "Nothing changes.", "wins": "No work.",
		"losses": "Reports stay lost.", "success": "Nothing to check.", "marks": {"cause": 0}}]`)
	criteria := decode(t, `[{"key": "cause", "label": "Removes the cause", "weight": 1, "better": "higher", "kind": "judged"}]`)
	body, err := e.DecisionNote(situation, "Reports get lost.", others, criteria, candidates, "b")
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func decisions(t *testing.T, e *Engine) []Part {
	others := "Gerrit and GitHub both gate merges on checks."
	return []Part{{"1. Refuse a landing without a field report", note(t, e, "#14 closed without a field report.", others)},
		{"2. Make the field report a rule", note(t, e, "The field report is a habit, not a rule.", others)}}
}

func text(t *testing.T, e *Engine, kind Kind, title, subtitle string, s, d []Part) string {
	t.Helper()
	written, err := e.Text(kind, title, subtitle, s, d)
	if err != nil {
		t.Fatal(err)
	}
	return written
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func front(t *testing.T, folder string) string {
	return strings.Split(read(t, filepath.Join(folder, "manifest.md")), "---")[1]
}

func TestTheCoverNamesTheDocumentTypeOnceAndASubtitleThatRepeatsIsLeftOut(t *testing.T) {
	e := engine(t)
	for _, subtitle := range []string{"", "Retro report", " example:  Retro #30 ", "retro REPORT"} {
		folder := t.TempDir()
		if _, err := e.Vault(retro, text(t, e, retro, "example: Retro #30", subtitle, steps, decisions(t, e)), folder, "/nowhere"); err != nil {
			t.Fatal(err)
		}
		got := front(t, folder)
		if strings.Count(got, "Retro report") != 1 || strings.Contains(got, "subtitle") || !strings.Contains(got, `document type: "Retro report"`) {
			t.Fatalf("%q: %q", subtitle, got)
		}
	}
}

func TestTheRunKindGivesTheCoverAndTheClosingChapter(t *testing.T) {
	e := engine(t)
	for _, kind := range []Kind{retro, overhaul} {
		folder := t.TempDir()
		asked, err := e.Vault(kind, text(t, e, kind, "Run #31", "", steps, decisions(t, e)), folder, "/nowhere")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(front(t, folder), `document type: "`+kind.DocumentType+`"`) {
			t.Fatal(front(t, folder))
		}
		last := read(t, filepath.Join(folder, asked[len(asked)-1]+".md"))
		if strings.Contains(last, "# Anything else?\n") != kind.AnythingElse || len(asked) != 2+map[bool]int{true: 1}[kind.AnythingElse] {
			t.Fatalf("%v: %v", kind, asked)
		}
	}
}

func TestAWorkIssueHasNoDeck(t *testing.T) {
	if _, err := engine(t).Text(work, "Work #3", "", steps, nil); err == nil || !strings.Contains(err.Error(), "a work issue has no deck") {
		t.Fatal(err)
	}
}

func TestASubtitleThatAddsSomethingStays(t *testing.T) {
	e := engine(t)
	folder := t.TempDir()
	e.Vault(overhaul, text(t, e, overhaul, "Overhaul #31", "rule gen-002, 3 findings", steps, decisions(t, e)), folder, "/nowhere")
	if !strings.Contains(read(t, filepath.Join(folder, "manifest.md")), `subtitle: "rule gen-002, 3 findings"`) {
		t.Fatal(read(t, filepath.Join(folder, "manifest.md")))
	}
}

func TestAFreeFormDecisionChapterIsRefusedNamingIt(t *testing.T) {
	e := engine(t)
	_, err := e.Text(retro, "example: Retro #30", "", steps, []Part{{"1. Refuse it", "**Work, for your go**: Bless sends it to SE."}})
	if err == nil || !regexp.MustCompile(`decision "1\. Refuse it".*Current situation is missing`).MatchString(err.Error()) {
		t.Fatal(err)
	}
	_, err = e.Text(retro, "example: Retro #30", "", steps, []Part{{"2. Bare", note(t, e, "A.", "")}})
	if err == nil || !regexp.MustCompile(`decision "2. Bare".*What others do is empty`).MatchString(err.Error()) {
		t.Fatal(err)
	}
}

func TestEveryDecisionPageHasTheSameSectionsAndThePughBlock(t *testing.T) {
	e := engine(t)
	folder := t.TempDir()
	asked, _ := e.Vault(retro, text(t, e, retro, "example: Retro #30", "", steps, decisions(t, e)), folder, "/nowhere")
	for _, name := range asked {
		page := read(t, filepath.Join(folder, name+".md"))
		before, fence, _ := strings.Cut(page, "```pugh\n")
		var headings []string
		for _, m := range regexp.MustCompile(`(?m)^## (.+)$`).FindAllStringSubmatch(before, -1) {
			headings = append(headings, m[1])
		}
		if !reflect.DeepEqual(headings, []string{"Current situation", "The problem", "What others do"}) ||
			!strings.Contains(fence, "\ncandidates:\n") || !strings.Contains(fence, "\ndatum: ") {
			t.Fatalf("%s: %q", name, page)
		}
	}
}

func TestTheDeckIsADocumentOfTheTemplateStepsFirstDecisionsLast(t *testing.T) {
	e := engine(t)
	written := text(t, e, retro, "example: Retro #30", "", steps, decisions(t, e))
	if !strings.HasPrefix(written, "<!-- se:fleet -->\n<!-- se:template se/retro-deck ") {
		t.Fatalf("%q", written[:80])
	}
	fields, err := e.Parse(TemplateName, written)
	if err != nil || field(fields, "title") != "example: Retro #30" || field(fields, "subtitle") != "" {
		t.Fatalf("%v %v", fields, err)
	}
	at := -1
	for _, part := range []string{"\n## Steps\n", "\n### 2. Table of what happened\n", "\n#### Answers to the standing questions\n",
		"\n## Decisions\n", "\n### 1. Refuse a landing without a field report\n", "\n### Anything else?\n"} {
		next := strings.Index(written, part)
		if next <= at {
			t.Fatalf("%q out of order", part)
		}
		at = next
	}
	if !strings.Contains(written, "\n# not a heading\n") {
		t.Fatal("a fence's line became a heading")
	}
	last, _ := e.AnythingElse()
	if got := Chapters(field(fields, "steps")); !reflect.DeepEqual(got, steps) {
		t.Fatalf("%q", got)
	}
	if got := Chapters(field(fields, "decisions")); !reflect.DeepEqual(got, append(decisions(t, e), last)) {
		t.Fatalf("%q", got)
	}
}

func TestARunWithoutAStepOrWithAnEmptyHeadingIsRefused(t *testing.T) {
	e := engine(t)
	for _, c := range []struct {
		title string
		steps []Part
		want  string
	}{{"Retro #30", nil, "the deck has no step"}, {"Retro #30", []Part{{" ", "Body."}}, "has no heading"}, {" ", steps, "Title"}} {
		if _, err := e.Text(overhaul, c.title, "x", c.steps, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v", c.steps, err)
		}
	}
}

func TestTheVaultHasTheTitlePageEveryStepAndEachDecisionLastAskingABless(t *testing.T) {
	e := engine(t)
	folder := t.TempDir()
	asked, err := e.Vault(retro, text(t, e, retro, "example: Retro #30", "", steps, decisions(t, e)), folder, "/nowhere")
	if err != nil || !reflect.DeepEqual(asked, []string{"decision-01", "decision-02", "decision-03"}) {
		t.Fatalf("%v %v", asked, err)
	}
	manifest := read(t, filepath.Join(folder, "manifest.md"))
	for _, want := range []string{`title: "example: Retro #30"`, `document type: "Retro report"`, "obsHtml: {layout: paged, pages: [{page: cover}]}"} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("no %q in %q", want, manifest)
		}
	}
	var linked []string
	for _, m := range regexp.MustCompile(`(?m)^- \[\[([\w-]+)\|`).FindAllStringSubmatch(manifest, -1) {
		linked = append(linked, m[1])
	}
	if !reflect.DeepEqual(linked, []string{"step-01", "step-02", "decision-01", "decision-02", "decision-03"}) {
		t.Fatal(linked)
	}
	step := read(t, filepath.Join(folder, "step-02.md"))
	if !strings.HasPrefix(step, "# 3. The standing questions\n\n| question | 1 |") ||
		!strings.Contains(step, "\n## Answers to the standing questions\n\n### Has the process gone stale?\n") || strings.Contains(step, "bless") {
		t.Fatalf("%q", step)
	}
	if got := read(t, filepath.Join(folder, "decision-02.md")); !strings.HasPrefix(got, "---\nobs: {bless: pending}\n---\n# 2. Make the field report a rule\n") {
		t.Fatalf("%q", got)
	}
	last := read(t, filepath.Join(folder, "decision-03.md"))
	if !strings.HasPrefix(last, "---\nobs: {bless: pending}\n---\n# Anything else?\n\n## Current situation\n") ||
		!strings.Contains(last, `"label": "Nothing else"`) || !strings.Contains(last, `"fits": false`) {
		t.Fatalf("%q", last)
	}
}

func TestARunWithoutFindingsHasNoDecisionChapter(t *testing.T) {
	e := engine(t)
	written := text(t, e, overhaul, "Overhaul #31", "", steps, nil)
	fields, _ := e.Parse(TemplateName, written)
	folder := t.TempDir()
	asked, _ := e.Vault(overhaul, written, folder, "/nowhere")
	matches, _ := filepath.Glob(filepath.Join(folder, "decision-*.md"))
	if field(fields, "decisions") != None || len(asked) != 0 || len(matches) != 0 {
		t.Fatalf("%q %v %v", field(fields, "decisions"), asked, matches)
	}
}

func TestTheBuildMachinesHomeIsWrittenAsATilde(t *testing.T) {
	for _, c := range [][3]string{
		{"in `/srv/box/.config/obs` and /srv/box, not /srv/boxes or x/srv/box/y", "/srv/box", "in `~/.config/obs` and ~, not /srv/boxes or x/srv/box/y"},
		{`D:\Data\box\SE and D:\Data\boxes`, `D:\Data\box`, `~\SE and D:\Data\boxes`},
		{"/ stays", "/", "/ stays"},
	} {
		if got := Homeless(c[0], c[1]); got != c[2] {
			t.Errorf("%q: %q", c[0], got)
		}
	}
	e := engine(t)
	folder := t.TempDir()
	e.Vault(retro, text(t, e, overhaul, "Retro #30", "x", []Part{{"1. Collect", "It read /srv/box/.cache."}}, nil), folder, "/srv/box")
	if !strings.Contains(read(t, filepath.Join(folder, "step-01.md")), "It read ~/.cache.") {
		t.Fatal(read(t, filepath.Join(folder, "step-01.md")))
	}
}

func TestISOTimesAreWrittenAsTheTemplateStatesThem(t *testing.T) {
	for in, want := range map[string]string{
		"from 2026-11-22T20:16:05Z to 2026-11-23 08:05":                  "from 22 Nov 20:16 to 23 Nov 08:05",
		"at 2026-11-22T21:16:00+01:00.":                                  "at 22 Nov 20:16.",
		"on 2026-11-22 only, version 2026-11-22T20":                      "on 2026-11-22 only, version 2026-11-22T20",
		"| 1 | 2026-11-02T10:00:00Z | #11 | 2026-11-02T10:00:00.25+0100": "| 1 | 2 Nov 10:00 | #11 | 2 Nov 09:00",
	} {
		if got := Times(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestAFindingWithoutOthersIsRefusedAndOneWithThemIsADecisionNote(t *testing.T) {
	e := engine(t)
	if _, err := e.FindingNote(Finding{Finding: 3, Title: " A  title ", Body: "It broke."}, "the cause", "fix it", "work"); err == nil ||
		err.Error() != `finding 3 ("A title") has no `+"`others`"+`: write in its block how at least two outside tools, products or conventions solve the same problem, as the decision template's What others do asks` {
		t.Fatal(err)
	}
	body, err := e.FindingNote(Finding{Finding: 3, Title: "A title", Body: "It broke.", Others: "Tools do it."}, "the cause", "fix it", "work")
	if err != nil {
		t.Fatal(err)
	}
	if problems, _ := e.DecisionProblems(body); len(problems) != 0 || !strings.Contains(body, "\n```pugh\ncriteria:\n") {
		t.Fatalf("%q %v", body, problems)
	}
}

func TestDemotedShiftsHeadingsOutsideFences(t *testing.T) {
	if got := Demoted("# A\n```\n# b\n```\n###### C\n#d", 2); got != "### A\n```\n# b\n```\n###### C\n#d" {
		t.Fatalf("%q", got)
	}
	if got := Demoted("## A\n# B", -1); got != "# A\n# B" {
		t.Fatalf("%q", got)
	}
}

// The research report.

const recommendation = "### Current situation\n\nSessions send free text.\n\n### The problem\n\nNo tool reads " +
	"it.\n\n### What others do\n\nQueues pass typed records.\n\n```pugh\ncriteria:\n  - {key: " +
	"read, label: A tool reads it, weight: 1, better: higher, kind: judged}\ndatum: {prefer: " +
	"[free]}\ncandidates:\n  - {key: typed, label: Typed messages, what: One template per " +
	"message., marks: {read: {mark: 1, because: a tool parses it}}, wins: Read., losses: " +
	"Kept., success: Read by fields.}\n  - {key: free, label: Free text, what: As today., " +
	"marks: {read: 0}, wins: No work., losses: Read by hand., success: Nothing.}\n```"

func researchFields() pyjson.Object {
	return pyjson.Object{{Key: "title", Value: "Hand-offs between agent sessions"},
		{Key: "question", Value: "How do other fleets hand work between agent sessions?"},
		{Key: "sources", Value: []any{"https://example.com/handoffs: one queue per role", "docs/fleet.md: free text today"}},
		{Key: "findings", Value: "Every fleet read passes typed records."},
		{Key: "recommendation", Value: recommendation}, {Key: "work_issue", Value: "None"}}
}

func TestTheReportIsFilledByTheEngineAndLaidOutOneChapterASection(t *testing.T) {
	e := engine(t)
	document, err := e.ResearchDocument(researchFields())
	if err != nil || !strings.Contains(document, "## Recommendation\n\n### Current situation") {
		t.Fatalf("%v %q", err, document)
	}
	folder := filepath.Join(t.TempDir(), "vault")
	if err := ResearchVault(researchFields(), folder, "~"); err != nil {
		t.Fatal(err)
	}
	manifest := read(t, filepath.Join(folder, "manifest.md"))
	if !strings.Contains(manifest, `document type: "Research report"`) {
		t.Fatal(manifest)
	}
	var linked []string
	for _, line := range strings.Split(manifest, "\n") {
		if strings.HasPrefix(line, "- [[") {
			linked = append(linked, strings.TrimRight(strings.SplitN(line, "|", 2)[1], "]"))
		}
	}
	if !reflect.DeepEqual(linked, []string{"Question", "Sources", "Findings", "Recommendation", "Work issue"}) {
		t.Fatal(linked)
	}
	recommendation := read(t, filepath.Join(folder, "chapter-04.md"))
	if !strings.HasPrefix(recommendation, "---\nobs: {bless: pending}") || !strings.Contains(recommendation, "## Current situation") {
		t.Fatalf("%q", recommendation)
	}
	if strings.HasPrefix(read(t, filepath.Join(folder, "chapter-01.md")), "---") || strings.Count(read(t, filepath.Join(folder, "chapter-02.md")), "\n- ") != 2 {
		t.Fatal("chapters")
	}
}

func TestARecommendationThatIsNoDecisionNoteIsRefusedNamingItsSections(t *testing.T) {
	fields := researchFields()
	fields.Set("recommendation", "Use typed messages.")
	if _, err := engine(t).ResearchDocument(fields); err == nil || !regexp.MustCompile(`no note of the decision template.*Current situation`).MatchString(err.Error()) {
		t.Fatal(err)
	}
}

// fakeDeck is a deck builder whose obs writes the page and reads back the vault it built.
func fakeDeck(t *testing.T, built *[]string) *deck.Builder {
	machine, lock := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(machine, "components.json"), []byte(`{"components": [{"name": "obs-html", "kind": "adapter", "version": "0.6.1"}]}`), 0o644)
	os.MkdirAll(filepath.Join(machine, "components", "obs-html"), 0o755)
	os.WriteFile(filepath.Join(machine, "components", "obs-html", "adapter.json"), []byte(`{"name": "obs-html"}`), 0o644)
	os.WriteFile(filepath.Join(lock, "se.lock"), []byte("[components.obs-html]\nversion = \"0.6.1\"\nref = \""+strings.Repeat("a", 40)+"\"\n"), 0o644)
	errs := &bytes.Buffer{}
	door := &obs.Door{SE: lock, Env: []string{obs.Variable + "=/obs", "OBS_LOCAL_FOLDER=" + machine}, Stderr: errs, Sleep: func(time.Duration) {},
		Run: func(_ context.Context, c obs.Call) obs.Result {
			if c.Argv[0] == "uv" {
				return obs.Result{Stdout: "py\n"}
			}
			args := c.Argv[3:]
			value := func(name string) string {
				for i, a := range args {
					if a == name {
						return args[i+1]
					}
				}
				return ""
			}
			chapter := `{"id": "chapter-04", "bless": {}, "content": [` +
				`{"type": "section", "attrs": {"level": 2}, "children": [{"type": "text", "text": "Current situation"}]},` +
				`{"type": "section", "attrs": {"level": 2}, "children": [{"type": "text", "text": "The problem"}]},` +
				`{"type": "section", "attrs": {"level": 2}, "children": [{"type": "text", "text": "What others do"}]},` +
				`{"type": "pugh", "attrs": {"matrix": {"candidates": []}}, "children": []}]}`
			os.WriteFile(value("--document"), []byte(`{"manifest": {"title": "T"}, "chapters": [`+chapter+`]}`), 0o644)
			if d := value("--destination"); d != "" {
				entries, _ := os.ReadDir(value("--source"))
				for _, entry := range entries {
					*built = append(*built, entry.Name())
				}
				os.WriteFile(d, []byte("<html></html>"), 0o644)
			}
			return obs.Result{}
		}}
	return &deck.Builder{SE: se, Door: door, Lookup: func(string) (string, bool) { return "", false }, Stdout: &bytes.Buffer{}, Stderr: errs}
}

func TestTheCommandRefusesFieldsItLacksAndBuildsThroughTheDeck(t *testing.T) {
	e := engine(t)
	given := filepath.Join(t.TempDir(), "fields.json")
	os.WriteFile(given, []byte(`{"title": "x"}`), 0o644)
	out := &bytes.Buffer{}
	var built []string
	b := fakeDeck(t, &built)
	if code := e.Research(context.Background(), b, given, filepath.Join(t.TempDir(), "r.html"), "", "~", out); code != 1 ||
		!strings.Contains(out.String(), "the fields lack question, sources, findings, recommendation, work_issue") {
		t.Fatalf("%d %q", code, out)
	}
	os.WriteFile(given, []byte(pyjson.Compact(researchFields())), 0o644)
	destination := filepath.Join(t.TempDir(), "out", "report.html")
	out.Reset()
	if code := e.Research(context.Background(), b, given, destination, "local", "~", out); code != 0 {
		t.Fatalf("%d %q %s", code, out, b.Stderr)
	}
	if read(t, destination) != "<html></html>" || out.String() != "built "+destination+"\n" {
		t.Fatalf("%q", out)
	}
	if entries, _ := os.ReadDir(filepath.Dir(destination)); len(entries) != 1 {
		t.Fatalf("beside it: %v", entries)
	}
	want := []string{"chapter-01.md", "chapter-02.md", "chapter-03.md", "chapter-04.md", "chapter-05.md", "manifest.md", "se-answers.js"}
	for _, name := range want {
		found := false
		for _, b := range built {
			found = found || b == name
		}
		if !found {
			t.Fatalf("%s not built: %v", name, built)
		}
	}
	if page := read(t, destination); page == "" {
		t.Fatal("no page")
	}
}
