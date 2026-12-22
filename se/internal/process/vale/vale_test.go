package vale

import (
	"encoding/json"
	"io/fs"
	"os"
	"se/internal/msg/kit"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// The in-memory tests of CK4.1. The real suite (real_test.go) runs Vale itself.

const tmp = "/tmp"

// recorded is Vale's JSON output for testdata/alerts.json's file, recorded from Vale v3.31.0 with SE's style.
func recorded(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/alerts.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// world gives a fake files module with the temp folder and the project files.
func world(t *testing.T, project map[string]string) *files.Fake {
	t.Helper()
	f := files.NewFake(files.Rules{Temp: tmp})
	for p, s := range project {
		f.Seed(p, []byte(s))
	}
	return f
}

// P-2: recorded JSON gives findings with every Q5 part and the level of the rule.
func TestAlertsMapToFindings(t *testing.T) {
	fs, err := Map(recorded(t), "/tmp/se-vale-rec/files/", Levels{"prose.guess": "error"})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, f := range fs {
		if err := kit.Check(t, &f); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		ids = append(ids, f.ID+" "+f.Severity)
		if f.Path != "docs/plan.md" || f.Link != "se help "+f.Rule || f.Expectation == "" {
			t.Errorf("finding %+v: want path docs/plan.md, link se help %s and an expectation", f, f.Rule)
		}
	}
	want := []string{"prose.guess@docs/plan.md:5 error", "prose.sentence@docs/plan.md:3 warning",
		"prose.words@docs/plan.md#5.21 warning", "prose.words@docs/plan.md#5.4 warning"}
	if !slices.Equal(ids, want) {
		t.Fatalf("findings %q; want %q", ids, want)
	}
	if !strings.Contains(fs[2].Remedy, "'to'") || !strings.Contains(fs[2].Cause, "in order to") {
		t.Errorf("the word finding: cause %q, remedy %q; want the match and the common word", fs[2].Cause, fs[2].Remedy)
	}
	off, _ := Map(recorded(t), "/tmp/se-vale-rec/files/", Levels{"prose.words": "off", "prose.sentence": "warn"})
	if len(off) != 2 || off[1].Severity != "warning" {
		t.Errorf("with words off and sentence warn: %+v; want 2 findings, the sentence a warning", off)
	}
}

// A Vale error (its JSON error object) is one critical finding, not silence.
func TestValeErrorIsCritical(t *testing.T) {
	fs, err := Map(`{"Line": 0, "Path": "", "Text": "path 'x.ini' does not exist", "Code": "E100", "Span": 0}`, "", nil)
	if err != nil || len(fs) != 1 || fs[0].Rule != ToolRule || fs[0].Severity != "critical" ||
		!strings.Contains(fs[0].Cause, "does not exist") {
		t.Errorf("%+v %v; want one critical %s finding with Vale's text", fs, err, ToolRule)
	}
	if _, err := Map("not json", "", nil); err == nil {
		t.Errorf("output that is no JSON: want an error")
	}
}

// P-3: a sentence of 12 or more words in two items is a finding in the second.
func TestRepeatedSentenceAcrossItems(t *testing.T) {
	long := "The hub keeps one copy of each value and gives it to every reader that asks."
	texts := map[string][]byte{
		"docs/a.md": []byte("# A\n\n" + long + " Then more.\n"),
		"docs/b.md": []byte("# B\n\nFirst line.\n\nIt starts here. the  hub keeps one copy of each value and\ngives it to EVERY reader that asks.\n"),
		"docs/c.md": []byte("# C\n\nNothing of it.\n"),
	}
	fs := Repeats(texts, nil)
	if len(fs) != 1 {
		t.Fatalf("findings %+v; want one", fs)
	}
	f := fs[0]
	if f.ID != "prose.once@docs/b.md:5" || f.Severity != "warning" || !strings.Contains(f.Cause, "docs/a.md:3") {
		t.Errorf("finding %+v; want prose.once@docs/b.md:5, a warning that names docs/a.md:3", f)
	}
	if err := kit.Check(t, &f); err != nil {
		t.Error(err)
	}
	if fs := Repeats(texts, Levels{OnceRule: "off"}); len(fs) != 0 {
		t.Errorf("with the rule off: %+v", fs)
	}
}

// P-3: a repeated sentence of fewer than 12 words, or one in code, is no finding.
func TestShortRepeatIgnored(t *testing.T) {
	short := "The hub keeps one copy of each value for readers."                             // 11 words
	code := "```\nThe hub keeps one copy of each value and gives it to every reader.\n```\n" // in code
	texts := map[string][]byte{
		"a.md": []byte(short + "\n\n" + code),
		"b.md": []byte(short + "\n\n" + code),
	}
	if fs := Repeats(texts, nil); len(fs) != 0 {
		t.Errorf("findings %+v; want none", fs)
	}
}

// P-4, the part in memory: front matter is emptied, a <br> in a table row ends a sentence; nothing else changes,
// and the lines stay (Vale's lines and columns stay right).
func TestPrepareSplitsBrCells(t *testing.T) {
	in := "---\ntitle: probably | a<br>b\n---\nA <br> in prose stays.\n| a<br>b | c<br/>d<br />e |\n"
	got := string(Prepare([]byte(in)))
	want := "---\n\n---\nA <br> in prose stays.\n| a.   b | c.    d.     e |\n"
	if got != want {
		t.Errorf("Prepare: %q; want %q", got, want)
	}
}

// The check calls programs/run with Vale on the prepared copies of the changed Markdown files, maps the answer,
// and runs the repeat check on all items.
func TestCheckRunsValeThroughPrograms(t *testing.T) {
	h := fakehub.New(t, "checks")
	text, _ := json.Marshal(strings.ReplaceAll(recorded(t), "/tmp/se-vale-rec/", "/tmp/se-vale-@/"))
	h.Script(fakehub.Call{Name: "programs/run", Ask: json.RawMessage(`{"args": {"program": "vale"}}`),
		Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": ` + string(text) + `, "needs_person": false}}`)})
	long := "The hub keeps one copy of each value and gives it to every reader that asks."
	fw := world(t, map[string]string{"docs/plan.md": "# Plan\n\n| a<br>b |\n", "docs/a.md": long, "docs/b.md": long,
		"src/x.go": "package x"})
	c := Check{Port: h.Port(), Files: fw, Temp: tmp, Session: "s-41", Folder: "se-vale-@"}
	fs, err := c.Run([]string{"docs/plan.md", "src/x.go"}, []string{"docs/plan.md", "docs/a.md", "docs/b.md"})
	if err != nil {
		t.Fatal(err)
	}
	made := h.Made()
	if len(made) != 1 {
		t.Fatalf("calls %+v; want one programs/run", made)
	}
	var ask struct {
		Args struct {
			Program string   `json:"program"`
			Args    []string `json:"args"`
		} `json:"args"`
	}
	_ = json.Unmarshal(made[0].Ask, &ask)
	a := ask.Args.Args
	dir := "/tmp/se-vale-@"
	if ask.Args.Program != "vale" || !slices.Equal(a, []string{"--config=" + dir + "/.vale.ini", "--output=JSON",
		dir + "/files/docs/plan.md"}) {
		t.Fatalf("ask %+v; want vale --config=<run>/.vale.ini --output=JSON <run>/files/docs/plan.md", ask.Args)
	}
	var ids []string
	for _, f := range fs {
		ids = append(ids, f.ID)
	}
	want := []string{"prose.guess@docs/plan.md:5", "prose.once@docs/b.md:1", "prose.sentence@docs/plan.md:3",
		"prose.words@docs/plan.md#5.21", "prose.words@docs/plan.md#5.4"}
	if !slices.Equal(ids, want) {
		t.Errorf("findings %q; want %q (sorted by id)", ids, want)
	}
	// What Vale read: the style, the settings file and the prepared copy; all removed after the run. The copy was
	// prepared: the fake hub saw the run, so the copy existed then; Prepare has its own test.
	for _, p := range []string{dir + "/.vale.ini", dir + "/styles/SE/Sentence.yml", dir + "/files/docs/plan.md"} {
		if _, err := fw.Read(p); err == nil {
			t.Errorf("%s is still there after the run", p)
		}
	}
}

// The files Vale reads: the settings file names the style, skips block quotes, and checks Markdown only.
func TestStyleFiles(t *testing.T) {
	st := Style()
	ini := string(st[".vale.ini"])
	for _, want := range []string{"StylesPath = styles", "blockquote", "[*.md]", "BasedOnStyles = SE"} {
		if !strings.Contains(ini, want) {
			t.Errorf(".vale.ini lacks %q:\n%s", want, ini)
		}
	}
	for _, r := range Rules() {
		if len(st["styles/SE/"+strings.TrimPrefix(r.Check, "SE.")+".yml"]) == 0 {
			t.Errorf("the rule %s has no style file", r.Check)
		}
	}
	if n := len(st) - 1; n != len(Rules()) || len(Rules()) != 6 {
		t.Errorf("%d style files, %d rules; want one file per rule, six rules", n, len(Rules()))
	}
}

// P-5: no Vale is one critical finding naming the Go install line, and the Go check still runs.
func TestMissingValeIsCritical(t *testing.T) {
	h := fakehub.New(t, "checks")
	h.Script(fakehub.Call{Name: "programs/run", Reply: json.RawMessage(`{"refused": {"type": "refusal", "v": 1, ` +
		`"cause": "programs/run could not run vale: vale is not installed", "expectation": "x", "remedy": "y"}}`)})
	long := "The hub keeps one copy of each value and gives it to every reader that asks."
	fw := world(t, map[string]string{"a.md": long, "b.md": long})
	fs, err := Check{Port: h.Port(), Files: fw, Temp: tmp}.Run([]string{"a.md"}, []string{"a.md", "b.md"})
	if err != nil {
		t.Fatal(err)
	}
	var tool, once int
	for _, f := range fs {
		switch f.Rule {
		case ToolRule:
			tool++
			if f.Severity != "critical" || !strings.Contains(f.Remedy, "go install "+Module+"@"+Version) ||
				!strings.Contains(f.Cause, "not installed") {
				t.Errorf("the tool finding %+v: want critical, the cause, and the go install line", f)
			}
		case OnceRule:
			once++
		}
	}
	if tool != 1 || once != 1 {
		t.Errorf("findings %+v; want one %s and one %s", fs, ToolRule, OnceRule)
	}
	if got := InstallLine(); got != "go install "+Module+"@"+Version {
		t.Errorf("InstallLine %q", got)
	}
}

// V6: each rule registers its level finding.<rule> in the Checks manifest, default warn, with a help entry that
// the finding's link names.
func TestManifestRegistersLevels(t *testing.T) {
	fsys, _ := resolve.Builtin()
	b, err := fs.ReadFile(fsys, "internal/checks/module.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m, err := resolve.Parse("checks.yaml", b)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{OnceRule, ToolRule}
	for _, r := range Rules() {
		names = append(names, r.Name)
	}
	for _, n := range names {
		i := slices.IndexFunc(m.Parameters, func(p resolve.Parameter) bool { return p.Key == "finding."+n })
		if i < 0 {
			t.Errorf("no parameter finding.%s in checks.yaml", n)
		} else if want := map[bool]string{true: "critical", false: "warn"}[n == ToolRule]; m.Parameters[i].Default() != want {
			t.Errorf("finding.%s defaults to %v; want %s", n, m.Parameters[i].Default(), want)
		}
		if !slices.ContainsFunc(m.Help, func(e resolve.Entry) bool { return e.Topic == n && e.Kind == "rule" }) {
			t.Errorf("no help entry of kind rule for %s in checks.yaml", n)
		}
	}
}

// LevelsOf reads the keys finding.prose.* of settings/effective.
func TestLevelsOf(t *testing.T) {
	v := sio.Value{Provided: true, Messages: []msg.Message{
		&msg.Settings{Key: "finding.prose.words", Value: "off"}, &msg.Settings{Key: "finding.no-example", Value: "warn"}}}
	l := LevelsOf(v)
	if l["prose.words"] != "off" || len(l) != 1 {
		t.Errorf("levels %v; want prose.words off only", l)
	}
}
