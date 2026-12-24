package checks

import (
	"encoding/json"
	"reflect"
	"se/internal/errid/register"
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
	"se/internal/resolve"
)

// ruleWorld is an SE project with the files, committed.
func ruleWorld(t *testing.T, fs map[string]string) sio.IO {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	for p, s := range fs {
		_ = tree.Seed(p, []byte(s))
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	return withIndex(t, sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)),
		Calls: sio.Calls{"E7.io_stale": func(sio.IO, json.RawMessage) (any, error) { return false, nil }}})
}

// rulesOf runs the checks of p and gives its findings as "rule:line" words, chk-037 left out.
func rulesOf(t *testing.T, x sio.IO, p string) string {
	t.Helper()
	res, err := Paths(x, "", []string{p})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range res.Found {
		if f.Rule != toolRule {
			out = append(out, f.Rule+":"+f.Cause)
		}
	}
	return strings.Join(out, "; ")
}

// chk-028 (C30): a code file with no serves line; an item whose traces name no item; a story traces to nothing by
// design; a code file in a module folder of modules.yaml, or in a code folder of an element's manifest, traces to its
// module. Test data is read by no rule.
func TestTraces(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"reqs/R1.md":   "---\nid: R1\nkind: requirement\ntraces: [S1]\n---\n",
		"story/S1.md":  "---\nid: S1\nkind: story\ntraces: []\n---\n",
		"story/2.md":   "---\nid: Story 2\nkind: story\n---\n",
		"raid/A1.md":   "---\nid: A1\ntemplate: \"se-std/item/raid\"\ntype: assumption\nstate: open\n---\n\nIt holds.\n",
		"reqs/F7.md":   "---\nid: F7\ntemplate: requirement\nfacets:\n  - letter: a\n    state: backlogged\ntraces: [none]\n---\n",
		"docs/pump.md": "---\nse:\n  template: se-std/pugh@1.0.0\n  id: pump\n  state: draft\n---\n", // a document of SE has its fields below se:
		"docs/tank.md": "---\nse:\n  template: se-std/pugh@1.0.0\n  id: tank\n  state: backlogged\n---\n",
		"docs/hose.md": "---\nse:\n  template: se-std/pugh@1.0.0\n  id: hose\ntraces: [R1]\n---\n",
		"uc/U1.md":     "---\nid: U1\nkind: use-case\ntraces: [Story 2]\n---\n", // an id may hold a space
		"design/D1.md": "---\nid: D1\nkind: element\ntraces: [R1, R9]\n---\n",
		"design/D2.md": "---\nid: D2\nkind: element\ntraces: [R9]\n---\n",
		"design/D3.md": "---\nid: D3\nkind: port\nserves: [F31.a, F99.b]\n---\n", // a facet of a requirement in a table
		"design/D4.md": "---\nid: D4\nkind: port\nserves: [F99.b]\n---\n",
		"design/D5.md": "---\nid: D5\nkind: audit\nserves: [DEC-U81]\n---\n", // a record in a page of records
		"design/D6.md": "---\nid: D6\nkind: element\nstate: backlogged\n---\n",
		"records.md":   "# Records\n\n### DEC-U81 Every error has an ID\n",
		"reqs/all.md":  "| ID | Text |\n|---|---|\n| F31 | SE shall trace each requirement:<br>a. Design. |\n",
		"src/a.go":     "// traces: D1\npackage src\n", "src/b.go": "package src\n", "src/c.go": "// traces: D9\npackage src\n",
		"m/m.go":                        "package m\n",
		"app/internal/pump/module.yaml": "template: manifest/1\nelement: pump\nshort: pum\ntitle: \"Pump\"\ncode: [internal/pump, internal/valve]\n",
		"app/internal/pump/deep/p.go":   "package deep\n", "app/internal/valve/v.go": "package valve\n",
		"app/internal/tank/t.go": "package tank\n",
		"src/testdata/bad.go":    "package bad\n",
		"src/testdata/bad.md": "---\nid: D8\nkind: element\ntraces: []\n---\nThis sentence has far more than twenty-five words because " +
			"it is planted here to show that the checks do not read the test data of a project as prose of the project.\n",
		"modules.yaml": "format: modules/1\nmodule:\n  - {name: m, folder: m, io: false, suite: m/m_test.go, blocks: []}\n",
	})
	for p, want := range map[string]string{"src/a.go": "", "design/D1.md": "chk-028:design/D1.md: traces to R9, and no item has the ID R9", "design/D3.md": "chk-028:design/D3.md: traces to F99.b, and no item has the ID F99.b", "design/D5.md": "", "design/D6.md": "",
		"docs/pump.md": "chk-028:pump traces to nothing", "docs/tank.md": "", "docs/hose.md": "",
		"design/D4.md": "chk-028:D4 traces to nothing (no item F99.b)", "story/S1.md": "", "raid/A1.md": "", "reqs/F7.md": "chk-028:F7 traces to nothing (no item none)", "uc/U1.md": "", "m/m.go": "",
		"app/internal/pump/deep/p.go": "", "app/internal/valve/v.go": "", "src/testdata/bad.go": "", "src/testdata/bad.md": "",
		"app/internal/tank/t.go": "chk-028:app/internal/tank/t.go has no serves line",
		"src/b.go":               "chk-028:src/b.go has no serves line",
		"src/c.go":               "chk-028:src/c.go serves nothing (no item D9)",
		"design/D2.md":           "chk-028:D2 traces to nothing (no item R9)"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q", p, got)
		}
	}
}

// chk-028: a manifest of a newer SE has a key that this SE does not know. Its module still owns its code, and its errors
// are still registered: an installed SE is often older than the tree.
func TestANewerManifestStillOwnsItsCode(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"docs/S1.md": "---\nid: S1\nkind: story\n---\n",
		"app/internal/pump/module.yaml": "template: manifest/1\nelement: pump\ntitle: \"Pump\"\ncode: [internal/pump, internal/valve]\n" +
			"rules:\n  - {id: pmp-001, name: pump.dry, description: No water., remedy: fill it, later: yes}\nlater: [a key of tomorrow]\n",
		"app/internal/pump/p.go": "package pump\n", "app/internal/valve/v.go": "package valve\n",
		"app/internal/tank/t.go": "package tank\n",
	})
	for p, want := range map[string]string{"app/internal/pump/p.go": "", "app/internal/valve/v.go": "",
		"app/internal/tank/t.go": "chk-028:app/internal/tank/t.go has no serves line"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q, want %q", p, got, want)
		}
	}
	r := newRun(x)
	if r.elements(); !r.errs[register.Name("pump.dry")] {
		t.Error("the error of the newer manifest is not registered")
	}
}

// chk-028: the code of a project that holds no item and no module is one finding with a count, for all has one cause.
func TestNoItemNoTrace(t *testing.T) {
	const bare = "the project has no item, so nothing says what its code is for: 1 code file with no serves line, such as app.py"
	x := ruleWorld(t, map[string]string{"app.py": "x = 1\n", "b.py": "# serves: R9\nx = 1\n", "README.md": "# App\n"})
	for p, want := range map[string]string{"app.py": "chk-028:" + bare, "b.py": "chk-028:b.py serves nothing (no item R9)"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q, want %q", p, got, want)
		}
	}
	x = ruleWorld(t, map[string]string{"app.py": "x = 1\n", "docs/S1.md": "---\nid: S1\nkind: story\n---\n"})
	if got := rulesOf(t, x, "app.py"); got != "chk-028:app.py has no serves line" {
		t.Errorf("with an item: %q", got)
	}
}

// chk-028: a requirement of a small project is a line of docs/need.md, and no item of the index. A test that names one in
// its line serves: is traced; one that names another is not.
func TestServesNamesARequirementOfTheNeed(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"se.yaml":         "components: {se: {config: {process: {process.size: small}}}}\n",
		"docs/need.md":    "# Need\n\n- R1: It counts. Check: run it and see 3.\n",
		"tests/test_a.py": "# serves: R1\n", "tests/test_b.py": "# serves: R9\n",
	})
	if got := rulesOf(t, x, "tests/test_a.py"); got != "" {
		t.Errorf("a test of R1: %q", got)
	}
	if got := rulesOf(t, x, "tests/test_b.py"); got != "chk-028:tests/test_b.py serves nothing (no item R9)" {
		t.Errorf("a test of R9, which nobody wrote: %q", got)
	}
}

// chk-028: a text that only mentions an ID defines no item: a row of a list of removed items or of bugs, a heading that
// starts like an ID, an example in a code fence. A facet is known when the text of its item names it.
func TestMentionIsNoItem(t *testing.T) {
	seed := map[string]string{
		"reqs/all.md": "| ID | Text |\n|---|---|\n| US-1 | The tool runs:<br>a. Fast. |\n\n### DEC-8g 8g Contracts\n\na. Once.\n",
		"reqs/R1.md":  "---\nid: R1\nkind: story\n---\n# R1\n\n- b. Slow.\n",
		"changes.md":  "| Item | What |\n|---|---|\n| US-98 | removed |\n\n| Bug | Place |\n|---|---|\n| US-97 | |\n",
		"report.md":   "## Q4 2025 results\n\n## R2 bucket setup\n\n## V1.2 notes\n",
		"example.md":  "```\n| ID | Text |\n| US-93 | x |\n## DEC-92\n```\n",
	}
	known, unknown := []string{"US-1", "US-1.a", "US-1a", "DEC-8g", "DEC-8g.a", "R1.b"},
		[]string{"US-98", "US-97", "Q4", "R2", "V1.2", "US-93", "DEC-92", "US-1z", "US-1.b", "R1.z", "F99"}
	for _, id := range append(slices.Clone(known), unknown...) {
		seed["d/"+id+".md"] = "---\nid: D " + id + "\nkind: element\ntraces: [" + id + "]\n---\n"
	}
	x := ruleWorld(t, seed)
	for _, id := range known {
		if got := rulesOf(t, x, "d/"+id+".md"); got != "" {
			t.Errorf("%s is an item: %s", id, got)
		}
	}
	for _, id := range unknown {
		if got := rulesOf(t, x, "d/"+id+".md"); got != "chk-028:D "+id+" traces to nothing (no item "+id+")" {
			t.Errorf("%s is no item: %q", id, got)
		}
	}
}

// chk-032 (C05, F8): each heading of the step's template that the output lacks; none when the step has no template.
func TestTemplateHeadings(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"process/steps.cue": "package model\n\nuses: a: #Step & {name: \"A\", owns: [\"a.md\", \"n/\"], template: \"note\"}\n",
		"templates/note.md": "# Note\n\n## Goal\n\n## Result\n", "a.md": "# Note\n\n## Goal\n", "n/x.md": "# Note\n## Goal\n## Result\n",
		"other.md": "# Other\n",
	})
	for p, want := range map[string]string{"a.md": "chk-032:heading \"## Result\" of templates/note.md is missing",
		"n/x.md": "", "other.md": ""} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q", p, got)
		}
	}
}

// chk-033 (C17, F38): an entry of another module's block list is an error; the module's own folder may use it.
func TestBlockLists(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"modules.yaml": "format: modules/1\nmodule:\n  - name: gitio\n    folder: gitio\n    io: true\n" +
			"    suite: gitio/g_test.go\n    blocks: [\"exec.Command(\\\"git\\\"\", net/http]\n",
		"gitio/g.go": "package gitio\n// exec.Command(\"git\")\n",
		"s/s.go":     "// traces: gitio\npackage s\nimport \"net/http\"\n",
	})
	if got := rulesOf(t, x, "gitio/g.go"); got != "" {
		t.Errorf("own folder: %q", got)
	}
	if got := rulesOf(t, x, "s/s.go"); got != "chk-033:holds net/http of gitio's block list" {
		t.Errorf("other folder: %q", got)
	}
}

// chk-035 (C17, F39): each contract use and error that no test names in a serves line; a line may name several.
func TestContractLines(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"ch6/contracts.json": `{"contracts": {"C01": {"users": ["E2"], "uses": ["a", "b", "c"], "errors": ["e"]}}}`,
		"s/s_test.go":        "package s\n\n// serves: C01.u1, C01.u3\n",
	})
	if got := rulesOf(t, x, "ch6/contracts.json"); got != "chk-035:C01.u2 has no test; chk-035:C01.e1 has no test" {
		t.Fatal(got)
	}
}

// After a tool call the trace and contract checks do not run: they read the whole tree (Q1: hook 0.2 s).
func TestAfterSkipsTreeRules(t *testing.T) {
	x := ruleWorld(t, map[string]string{"src/b.go": "package src\n"})
	a := After(x, sio.Event{Name: "Write", Args: `{"file_path": "src/b.go"}`}, nil, nil)
	if strings.Contains(a.Result, "chk-028") {
		t.Fatal(a.Result)
	}
}

// chk-100 (F57.h): a retro report in the repository is an error, so a new one stops a push too. The code of the retro is none.
func TestARetroReportInTheRepository(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/retros/retro-1.md": "# Retro\n", "ch7/retro.md": "# Retro\n", "a/retro.txt": "x\n"})
	for p, want := range map[string]string{"docs/retros/retro-1.md": "chk-100:a retro report is in the repository",
		"ch7/retro.md": "chk-100:a retro report is in the repository", "a/retro.txt": ""} {
		if got := rulesOf(t, x, p); !strings.Contains(got, want) || want == "" && strings.Contains(got, "chk-100") {
			t.Errorf("%s: %s; want %q", p, got, want)
		}
	}
	if err := x.VCS.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = x.Files.(*files.Fake).Seed("ch8/retro.md", []byte("# Retro\n"))
	if _, err := x.VCS.(*vcs.Fake).CommitAll("a retro", true); err != nil {
		t.Fatal(err)
	}
	_ = x.Files.(*files.Fake).Seed("ch7/retro.md", []byte("# Retro\n\nOne line more.\n"))
	r, err := Blocking(x, []string{"ch7/retro.md", "ch8/retro.md"}) // the one of ch7 stood there before, also when it changes
	if err != nil || len(r.Blocking) != 1 || r.Blocking[0].Rule != "chk-100" || r.Blocking[0].Path != "ch8/retro.md" {
		t.Errorf("a push: %+v %v; want chk-100 for the new retro alone", r.Blocking, err)
	}
}

// A file with the line ends of Windows is read as the same file: the item with its traces, and the place of a finding.
func TestRulesTakeWindowsLineEnds(t *testing.T) {
	page := "---\nid: R1\nkind: requirement\nstate: done\nserves: [F1, F2]\n---\n# T\n"
	win := strings.ReplaceAll(page, "\n", "\r\n")
	was, ok := itemOf([]byte(page))
	if now, here := itemOf([]byte(win)); !ok || !here || !reflect.DeepEqual(now, was) {
		t.Errorf("the item is %+v %v; want %+v", now, here, was)
	}
	found := []Finding{{Cause: "old"}}
	if a, b := byFile(nil, "", []byte(page), found), byFile(nil, "", []byte(win), found); !slices.Equal(a, b) {
		t.Errorf("another checkout makes the finding a new one: %q and %q", a, b)
	}
}

// planted breaks at one path.
type planted struct{ sio.Files }

func (f planted) Read(p string) ([]byte, error) {
	if p == "docs/gone.md" {
		panic("planted")
	}
	return f.Files.Read(p)
}

// A rule that breaks at a file did not check it, says so, and ends no program: the other rules look at the file all the same.
func TestARuleThatBreaksEndsNoCheck(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n\nThis text leverages the tool. See [b](gone.md).\n")
	x.Files = planted{x.Files}
	a := Check(x, []string{"docs/a.md"})
	if !strings.Contains(a.Result, "1 finding, 1 rule not checked") || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "planted") {
		t.Errorf("%+v; want the finding of the prose, and that one rule broke", a)
	}
}

// A push and a release stop at once at a rule that counts and broke: it breaks again at the next try. One that stops nothing holds nothing.
func TestAGateStopsAtARuleThatBroke(t *testing.T) {
	const text = "# A\n\nSee [b](gone.md).\n"
	for level, stops := range map[string][2]bool{"error": {true, true}, "warning": {false, true}, "info": {false, false}} {
		x := ruleWorld(t, map[string]string{"docs/a.md": text, "se.yaml": "rule.chk-030.level: {value: " + level + ", why: a test}\n"})
		c := x.Clock.Now()
		x.Files = planted{x.Files}
		_, push := Blocking(x, []string{"docs/a.md"})
		_, release := Release(x)
		for i, err := range []error{push, release} {
			if (err != nil) != stops[i] || err != nil && (!strings.Contains(err.Error(), "chk-030") || !strings.Contains(err.Error(), "planted")) {
				t.Errorf("%s, gate %d: %v; want a stop: %v", level, i, err, stops[i])
			}
		}
		if took := x.Clock.Now().Sub(c); took > time.Second {
			t.Errorf("%s: the gates waited %v for a rule that breaks each time", level, took)
		}
	}
}
