package deck

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/components/render/obs"
	"se/components/render/pyjson"
	"se/components/template"
)

// se is SE's checkout, whose templates and host table the deck reads.
var se, _ = filepath.Abs(filepath.Join("..", "..", ".."))

const note = "---\nobs: {bless: pending}\n---\n# %s\n\n## Current situation\n\nToday %s is set in a settings file.\n" +
	"\n## The problem\n\nIt is chosen by hand.\n\n## What others do\n\nOthers pick it by a rule.\n"

const pugh = "\n```pugh\ncriteria:\n  - {key: cost, label: Cost, weight: 1, better: higher, kind: judged}\n" +
	"datum: {prefer: [b]}\ncandidates:\n" +
	"  - {key: a, label: A, what: One way., marks: {cost: 1}, wins: Cheap., losses: New.}\n" +
	"  - {key: b, label: B, what: The other., marks: {cost: 0}, wins: Known., losses: Dear.}\n```\n"

// decisionNodes is a decision note as obs's Document holds it: the decision template's sections,
// then its `pugh` fence.
func decisionNodes() []any {
	var nodes []any
	for _, heading := range []string{"Current situation", "The problem", "What others do"} {
		nodes = append(nodes, pyjson.Object{{Key: "type", Value: "section"}, {Key: "attrs", Value: pyjson.Object{{Key: "level", Value: json.Number("2")}}},
			{Key: "children", Value: []any{pyjson.Object{{Key: "type", Value: "text"}, {Key: "text", Value: heading}, {Key: "children", Value: []any{}}}}}})
	}
	return append(nodes, pyjson.Object{{Key: "type", Value: "pugh"}, {Key: "attrs", Value: pyjson.Object{{Key: "matrix", Value: pyjson.Object{{Key: "candidates", Value: []any{}}}}}},
		{Key: "children", Value: []any{}}})
}

func folder(t *testing.T, notes map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "decisions")
	manifest := "---\ntitle: Decisions\n---\n\n"
	for name, text := range notes {
		manifest += "- [[" + name + "|" + strings.ToUpper(name[:1]) + name[1:] + "]]\n"
		write(t, filepath.Join(dir, name+".md"), text)
	}
	write(t, filepath.Join(dir, "manifest.md"), manifest)
	return dir
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeObs is a builder whose obs is a fake answering obsDocument for each obs-document call, its
// adapter installed in a machine folder of its own.
func fakeObs(t *testing.T, obsDocument func(args []string) obs.Result) (*Builder, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	machine, lock := t.TempDir(), t.TempDir()
	write(t, filepath.Join(machine, "components.json"), `{"components": [{"name": "obs-html", "kind": "adapter", "version": "0.6.1", "commit": "0"},`+
		`{"name": "obs-html-style-generic", "kind": "style", "version": "1.0.0", "commit": "0"}]}`)
	write(t, filepath.Join(machine, "components", "obs-html", "adapter.json"), `{"name": "obs-html"}`)
	write(t, filepath.Join(lock, "se.lock"), "[components.obs-html]\nversion = \"0.6.1\"\nref = \""+strings.Repeat("a", 40)+"\"\n")
	out, errs := &bytes.Buffer{}, &bytes.Buffer{}
	door := &obs.Door{SE: lock, Env: []string{obs.Variable + "=/obs", "OBS_LOCAL_FOLDER=" + machine}, Stderr: errs,
		Sleep: func(time.Duration) {},
		Run: func(_ context.Context, c obs.Call) obs.Result {
			if c.Argv[0] == "uv" {
				return obs.Result{Stdout: "obs-python\n"}
			}
			if c.Argv[0] != "obs-python" {
				t.Fatalf("started %v", c.Argv)
			}
			return obsDocument(c.Argv[3:])
		}}
	return &Builder{SE: se, Door: door, Lookup: func(string) (string, bool) { return "", false }, Stdout: out, Stderr: errs}, out, errs
}

func flag(args []string, name string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func TestBuildRefusesOnAnObsWarning(t *testing.T) {
	b, _, errs := fakeObs(t, func(args []string) obs.Result {
		if d := flag(args, "--destination"); d != "" {
			os.WriteFile(d, []byte("<html>"), 0o644)
		}
		return obs.Result{Stderr: "obs-document: warning: one: long paragraph\n"}
	})
	dir := folder(t, map[string]string{"one": strings.Replace(note, "%s", "One", 1) + pugh})
	if code := b.Build(context.Background(), Options{Folder: dir, Destination: filepath.Join(t.TempDir(), "deck.html"), Asks: true}); code != 1 {
		t.Fatalf("code %d", code)
	}
	if said := errs.String(); !strings.Contains(said, "long paragraph") || !strings.Contains(said, "deck: 1 obs warning(s)") {
		t.Fatalf("said %q", said)
	}
}

// documentOf answers a build with document as obs's Document, and writes a page holding the vault's
// bundle where it is asked for one.
func documentOf(t *testing.T, document string) func([]string) obs.Result {
	return func(args []string) obs.Result {
		write(t, flag(args, "--document"), document)
		if d := flag(args, "--destination"); d != "" {
			bundle, err := os.ReadFile(filepath.Join(flag(args, "--source"), BundleFile))
			if err != nil {
				t.Fatal(err)
			}
			write(t, d, "<html><script>"+string(bundle)+"</script></html>")
		}
		return obs.Result{}
	}
}

func pickDocument() string {
	chapter := pyjson.Object{{Key: "id", Value: "pick"}, {Key: "content", Value: decisionNodes()},
		{Key: "bless", Value: pyjson.Object{{Key: "version", Value: "v1"}}}}
	return pyjson.Compact(pyjson.Object{{Key: "manifest", Value: pyjson.Object{{Key: "title", Value: "Decisions"}}}, {Key: "chapters", Value: []any{chapter}}})
}

func TestBuildEmbedsTheHostInAStandaloneDeckAndWritesItsDocumentBeside(t *testing.T) {
	for _, host := range []string{"copilot", "claude-code"} {
		b, out, errs := fakeObs(t, documentOf(t, pickDocument()))
		destination := filepath.Join(t.TempDir(), "deck.html")
		dir := folder(t, map[string]string{"pick": strings.Replace(note, "%s", "Pick", 1) + pugh})
		if code := b.Build(context.Background(), Options{Folder: dir, Destination: destination, Host: host, Asks: true}); code != 0 {
			t.Fatalf("%s: code %d: %s", host, code, errs)
		}
		page, _ := os.ReadFile(destination)
		data := strings.SplitN(strings.SplitN(string(page), "Object.freeze(", 2)[1], ");\n", 2)[0]
		var decoded map[string]any
		if err := json.Unmarshal([]byte(data), &decoded); err != nil || decoded["host"] != host {
			t.Fatalf("%s: data %s", host, data)
		}
		if !strings.Contains(string(page), Bundle) {
			t.Fatal("the bundle is not in the page")
		}
		written := DocumentPath(destination)
		if written != filepath.Join(filepath.Dir(destination), "deck.document.json") || !strings.Contains(out.String(), "its Document "+written) {
			t.Fatalf("document %s, said %q", written, out)
		}
		if saved, _ := os.ReadFile(written); string(saved) != pickDocument() {
			t.Fatalf("document %s", saved)
		}
	}
}

func TestARefusedDeckLeavesNoDocumentAndNoPage(t *testing.T) {
	chapter := pyjson.Object{{Key: "id", Value: "done"}, {Key: "content", Value: []any{}}}
	document := pyjson.Compact(pyjson.Object{{Key: "manifest", Value: pyjson.Object{{Key: "title", Value: "D"}}}, {Key: "chapters", Value: []any{chapter}}})
	b, _, errs := fakeObs(t, documentOf(t, document))
	destination := filepath.Join(t.TempDir(), "deck.html")
	write(t, destination, "old")
	write(t, DocumentPath(destination), "old")
	dir := folder(t, map[string]string{"done": "# Done\n\nThis was decided without the person.\n"})
	if code := b.Build(context.Background(), Options{Folder: dir, Destination: destination, Asks: true}); code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(errs.String(), "no chapter asks for a bless") || !strings.Contains(errs.String(), "`obs: {bless: pending}`") {
		t.Fatalf("said %q", errs)
	}
	for _, path := range []string{destination, DocumentPath(destination)} {
		if _, err := os.Stat(path); err == nil {
			t.Fatalf("%s stands", path)
		}
	}
}

func TestAHostOrStateTheDeckDoesNotKnowIsRefusedBeforeObsRuns(t *testing.T) {
	b, _, errs := fakeObs(t, func([]string) obs.Result { t.Fatal("obs ran"); return obs.Result{} })
	dir := folder(t, map[string]string{"one": note + pugh})
	if code := b.Build(context.Background(), Options{Folder: dir, Destination: "deck.html", Host: "vscode"}); code != 2 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(errs.String(), "--host vscode is none of claude-app, claude-code, copilot, local") {
		t.Fatalf("said %q", errs)
	}
	errs.Reset()
	if code := b.Build(context.Background(), Options{Folder: dir, Destination: "deck.html", State: "ajar"}); code != 2 || !strings.Contains(errs.String(), "--state ajar is none of open, closed") {
		t.Fatalf("code %d said %q", code, errs)
	}
	errs.Reset()
	if code := b.Build(context.Background(), Options{Folder: filepath.Join(dir, "none"), Destination: "deck.html"}); code != 2 || !strings.Contains(errs.String(), "is no folder of decision notes") {
		t.Fatalf("code %d said %q", code, errs)
	}
	write(t, filepath.Join(dir, BundleFile), "x")
	errs.Reset()
	if code := b.Build(context.Background(), Options{Folder: dir, Destination: "deck.html"}); code != 1 || !strings.Contains(errs.String(), "is se's bundle name; rename that file") {
		t.Fatalf("code %d said %q", code, errs)
	}
}

func TestTheDefaultHostIsTheOneTheBuildRunsUnder(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		host string
	}{
		{map[string]string{"SE_HOOK_HOST": "copilot", "CLAUDECODE": "1"}, "copilot"},
		{map[string]string{"CLAUDECODE": "1", "CLAUDE_CODE_REMOTE": "true"}, "claude-app"},
		{map[string]string{"CLAUDECODE": "1"}, "claude-code"},
		{map[string]string{}, "local"},
		{map[string]string{"SE_HOOK_HOST": "claude"}, "local"},
	} {
		lookup := func(name string) (string, bool) { v, ok := c.env[name]; return v, ok }
		if got := DefaultHost(se, lookup); got != c.host {
			t.Errorf("%v: %s, want %s", c.env, got, c.host)
		}
	}
}

func TestTheBundleDataIsTheDecksTitleAndDecisionsAndCannotEndItsScript(t *testing.T) {
	document, _ := pyjson.Decode(`{"manifest": {"title": "A \u003c/script>\u003c!-- deck"}, "chapters": [
		{"id": "pick", "content": [{"type": "pugh", "children": []}], "children": []},
		{"id": "done", "content": [{"type": "paragraph", "children": []}], "children": []}]}`)
	text := BundleText(document.(pyjson.Object), "claude-app", "open")
	head, rest, _ := strings.Cut(text, "\n")
	if rest != Bundle || strings.Contains(head, "<") {
		t.Fatalf("head %q", head)
	}
	if head != `globalThis.seDeck = Object.freeze({"title": "A \u003c/script>\u003c!-- deck", "decisions": ["pick"], "host": "claude-app", "state": "open"});` {
		t.Fatalf("head %q", head)
	}
}

func TestCrossNamesMatchAKeyOrShortNameAsAWordInAnyCaseNeverTheOptionsOwn(t *testing.T) {
	candidates, _ := pyjson.Decode(`[
		{"key": "pooled", "short": "Pooled", "label": "Pooled by name", "what": "One pool, unlike the pact.",
		 "marks": {"cost": {"mark": 1, "because": "cheaper than AS-TODAY"}}},
		{"key": "pact", "short": "Pact", "label": "Pact", "what": "A pooled-free pact.", "wins": "Impact."},
		{"key": "as-today", "short": "As today", "label": "As today", "what": "Unpooled, as today."}]`)
	want := []string{
		"note, option A: it names option B (`pact`); an option says only what it is, the matrix compares them",
		"note, option A: it names option C (`as-today`); an option says only what it is, the matrix compares them",
		"note, option B: it names option A (`pooled`); an option says only what it is, the matrix compares them",
	}
	if got := CrossNames("note", candidates.([]any)); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestWarningsNameAnOptionWithoutSuccessAndAMarkWithoutItsReasonButNotTheDatums(t *testing.T) {
	chapters, _ := pyjson.Decode(`[{"id": "bare", "content": [{"type": "pugh", "attrs": {"matrix": {"datum": {"prefer": ["b"]}, "candidates": [
		{"key": "a", "label": "A", "what": "One way.", "marks": {"cost": 1}},
		{"key": "b", "label": "B", "what": "The other.", "marks": {"cost": 0}, "success": "Kept."}]}}, "children": []}]}]`)
	want := []string{"bare, option A: no `success`, its success criterion", "bare, option A: the mark on `cost` has no `because`, its reason"}
	if got := Warnings(chapters.([]any)); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func sections(t *testing.T) []string {
	t.Helper()
	found, err := Sections(se)
	if err != nil || !reflect.DeepEqual(found, []string{"Current situation", "The problem", "What others do"}) {
		t.Fatalf("%v %v", found, err)
	}
	return found
}

func chapter(id string, bless bool, content []any) pyjson.Object {
	c := pyjson.Object{{Key: "id", Value: id}, {Key: "content", Value: content}}
	if bless {
		c = append(c, pyjson.Pair{Key: "bless", Value: pyjson.Object{{Key: "state", Value: "pending"}}})
	}
	return c
}

func TestAChapterThatAsksWithoutADecisionNoteIsRefused(t *testing.T) {
	headings := sections(t)
	for _, content := range [][]any{{}, decisionNodes()[:3]} {
		refusal := Refusal([]any{chapter("store", true, content)}, headings, false, true)
		if !strings.HasPrefix(refusal, "chapter(s) store ask for a bless without a decision note") ||
			!strings.Contains(refusal, "`## Current situation`, `## The problem` and `## What others do`") || !strings.Contains(refusal, "`pugh`") {
			t.Fatalf("%q", refusal)
		}
		if got := Refusal([]any{chapter("store", true, decisionNodes()), chapter("done", false, content)}, headings, false, true); got != "" {
			t.Fatalf("%q", got)
		}
	}
}

func TestADecisionThatAsksNoBlessOrDoesNotExplainItsProblemIsRefused(t *testing.T) {
	headings := sections(t)
	silent := Refusal([]any{chapter("one", true, decisionNodes()), chapter("silent", false, decisionNodes())}, headings, false, true)
	if !strings.Contains(silent, "decision(s) silent ask for no bless") || !strings.Contains(silent, "`obs: {bless: pending}`") {
		t.Fatalf("%q", silent)
	}
	if got := Refusal([]any{chapter("one", true, decisionNodes()), chapter("silent", false, decisionNodes())}, headings, true, true); got != "" {
		t.Fatalf("a record refuses: %q", got)
	}
	nodes := decisionNodes()
	for name, content := range map[string][]any{
		"no-situation": nodes[1:], "no-problem": {nodes[0], nodes[2], nodes[3]}, "no-others": {nodes[0], nodes[1], nodes[3]},
		"after-the-fence": {nodes[3], nodes[0], nodes[1], nodes[2]},
	} {
		got := Refusal([]any{chapter("bare", true, content)}, headings, false, true)
		if !strings.Contains(got, "decision(s) bare do not explain") ||
			!strings.Contains(got, "`## Current situation`, `## The problem` and `## What others do` before the `pugh` fence") {
			t.Fatalf("%s: %q", name, got)
		}
	}
	if got := Refusal([]any{chapter("done", false, nil)}, headings, false, false); got != "" {
		t.Fatalf("a deck that need not ask refuses: %q", got)
	}
}

func TestAChapterThatAsksAndOpensWithAStockPhraseIsRefused(t *testing.T) {
	headings := sections(t)
	text := func(words string) []any {
		nodes := decisionNodes()
		paragraph := pyjson.Object{{Key: "type", Value: "paragraph"}, {Key: "children", Value: []any{
			pyjson.Object{{Key: "type", Value: "text"}, {Key: "text", Value: words}, {Key: "children", Value: []any{}}}}}}
		return append([]any{nodes[0], paragraph}, nodes[1:]...)
	}
	for _, opening := range []string{"This is one case of how storage is chosen.", "this is a case of storage."} {
		got := Refusal([]any{chapter("store", true, text(opening))}, headings, false, true)
		if !strings.HasPrefix(got, `chapter(s) store open with a stock phrase such as "This is one case of"`) {
			t.Fatalf("%q", got)
		}
	}
	if got := Refusal([]any{chapter("store", true, text("Storage is chosen by hand. This is one case of many."))}, headings, false, true); got != "" {
		t.Fatalf("%q", got)
	}
}

func TestThePassingLineMergesIntoTheFoldersSettingsAndItsOwnValueWins(t *testing.T) {
	other := `{"input": {"manifestFilename": "index.md"}, "artifact": {"reading": {"other": 1}}}`
	off := `{"artifact": {"reading": {"briefNoticeMilliseconds": 0}}, "x": true}`
	for _, c := range []struct {
		text *string
		want string
	}{
		{nil, "{\n  \"artifact\": {\n    \"reading\": {\n      \"briefNoticeMilliseconds\": 4000\n    }\n  }\n}\n"},
		{&other, "{\n  \"input\": {\n    \"manifestFilename\": \"index.md\"\n  },\n  \"artifact\": {\n    \"reading\": {\n      \"other\": 1,\n      \"briefNoticeMilliseconds\": 4000\n    }\n  }\n}\n"},
		{&off, "{\n  \"artifact\": {\n    \"reading\": {\n      \"briefNoticeMilliseconds\": 0\n    }\n  },\n  \"x\": true\n}\n"},
	} {
		if got := BriefNotice(c.text); *got != c.want {
			t.Errorf("%q", *got)
		}
	}
}

func TestSettingsObsWouldRefuseAreLeftForObsToName(t *testing.T) {
	for _, text := range []string{"{not json", "[]", `{"artifact": 1}`, `{"artifact": {"reading": []}}`} {
		text := text
		if got := BriefNotice(&text); got != &text {
			t.Errorf("%q became %q", text, *got)
		}
	}
}

func TestADeckOpensInScreensUnlessItsManifestSetsALayout(t *testing.T) {
	for manifest, want := range map[string]string{
		"- [[a]]\n":                                          "---\nobsHtml: {layout: screens}\n---\n- [[a]]\n",
		"---\ntitle: Decisions\n---\n\n":                     "---\ntitle: Decisions\nobsHtml: {layout: screens}\n---\n\n",
		"---\nobsHtml: {heading: compact}\n---\n\n":          "---\nobsHtml: {layout: screens, heading: compact}\n---\n\n",
		"---\nobsHtml: {}\n---\n":                            "---\nobsHtml: {layout: screens}\n---\n",
		"---\ntitle: D\nobsHtml:\n  heading: compact\n---\n": "---\ntitle: D\nobsHtml:\n  layout: screens\n  heading: compact\n---\n",
		"---\nobsHtml:\n  layout: scrolling\n---\n":          "---\nobsHtml:\n  layout: scrolling\n---\n",
		"---\nobsHtml: {layout: paged}\n---\n":               "---\nobsHtml: {layout: paged}\n---\n",
	} {
		if got := Screens(manifest); got != want {
			t.Errorf("%q: %q", manifest, got)
		}
	}
}

var payload = `{"verdicts": [
    {"chapter": "record", "version": "0", "verdict": "pick", "comment": "C needs no second place.",
     "pick": {"figure": "record--figure-1", "option": "C"},
     "figures": {"record--figure-1": {"weights": {"places": 1}, "marks": {"B": {"places": -1}},
                                      "rulings": {"A": {"ruling": "could", "tripwire": "a second place"}},
                                      "winner": "B"}}},
    {"chapter": "swipe", "version": "1", "verdict": "bless"},
    {"chapter": "keep", "version": "2", "verdict": "bless", "comment": "Fine as it is."},
    {"chapter": "later", "version": "3", "comment": "Only a thought."}]}`

func summary(t *testing.T, text string) (string, error) {
	t.Helper()
	value, err := pyjson.Decode(text)
	if err != nil {
		t.Fatal(err)
	}
	return Summary(value)
}

func TestAnswersParseIntoTheSummary(t *testing.T) {
	got, err := summary(t, payload)
	want := "record: pick C (figure record--figure-1)\n" +
		"  comment: C needs no second place.\n" +
		"  record--figure-1 weights: places 1\n" +
		"  record--figure-1 marks of B: places -1\n" +
		"  record--figure-1 ruling on A: could, tripwire: a second place\n" +
		"  record--figure-1 winner with these changes: B\n" +
		"swipe: bless\nkeep: bless\n  comment: Fine as it is.\nlater: comment\n  comment: Only a thought."
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := summary(t, `{"answers": []}`); err == nil || !strings.Contains(err.Error(), "verdicts list") {
		t.Fatalf("%v", err)
	}
}

func TestAVetoALiftAndADatumTheOwnerChangedPrintBesideTheOldFields(t *testing.T) {
	got, err := summary(t, `{"verdicts": [{"chapter": "record", "version": "0", "verdict": "decline",
		"comment": "A and C break the budget.", "figures": {"record--figure-1": {"weights": {"places": 1},
		"vetoes": ["C", "A"], "lifts": {"B": ["given", "gate1"]}, "datum": "B", "winner": "B"}}}]}`)
	want := "record: decline\n  comment: A and C break the budget.\n  record--figure-1 weights: places 1\n" +
		"  record--figure-1 vetoes: A, C\n  record--figure-1 lifted vetoes of B: given, gate1\n" +
		"  record--figure-1 datum: B\n  record--figure-1 winner with these changes: B"
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	if got, _ := summary(t, `{"verdicts": [{"chapter": "w", "verdict": "pick", "figures": {"f": {"weights": {"a": 0.5, "b": 2.0}}}}]}`); got != "w: pick\n  f weights: a 0.5, b 2" {
		t.Fatalf("%q", got)
	}
	if got, _ := summary(t, `{"verdicts": []}`); got != "no verdicts" {
		t.Fatalf("%q", got)
	}
}

func TestAnEntryWithoutAChapterOrWithoutBothAVerdictAndACommentIsMalformed(t *testing.T) {
	for _, entry := range []string{`{"version": "0", "verdict": "bless"}`, `{"chapter": "one", "version": "0"}`, `{"chapter": "one", "comment": " "}`} {
		if _, err := summary(t, `{"verdicts": [`+entry+`]}`); err == nil || err.Error() != "verdict 1 has no chapter, or neither a verdict nor a comment" {
			t.Errorf("%s: %v", entry, err)
		}
	}
}

func TestAnswersPrintTheSummaryAndAMalformedFileFails(t *testing.T) {
	b, out, errs := fakeObs(t, nil)
	path := filepath.Join(t.TempDir(), "answers.json")
	write(t, path, payload)
	if code := b.Answers(context.Background(), path, "", "", ""); code != 0 || !strings.HasPrefix(out.String(), "record: pick C") {
		t.Fatalf("%d %q", code, out)
	}
	write(t, path, "{not json")
	if code := b.Answers(context.Background(), path, "", "", ""); code != 1 || !strings.HasPrefix(errs.String(), "deck: "+path+": ") {
		t.Fatalf("%d %q", code, errs)
	}
}

func TestPughProblemsAsksCriteriaAndTwoOptionsOfTheFence(t *testing.T) {
	checker := template.Checkers["deck:pugh_problems"]
	for text, want := range map[string][]string{
		"## Options\n\nprose\n": {"no `pugh` fence: write the options as obs's ```pugh fence"},
		pugh:                    nil,
		"```pugh\ncandidates:\n  - {key: a}\n```\n": {"the `pugh` fence has no `criteria:`; write its criteria, as the decision skill's fence says",
			"the `pugh` fence's `candidates` lists 1; write at least 2"},
		"```pugh\ncriteria: [{key: c}]\ncandidates: [{key: a}, {key: b}]\n```\n": nil,
	} {
		got, err := checker(text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if found, _ := got.([]string); !reflect.DeepEqual(found, want) {
			t.Errorf("%q: %q", text, found)
		}
	}
}
