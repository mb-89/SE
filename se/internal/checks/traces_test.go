package checks

import (
	"reflect"
	"testing"

	"se/internal/checks/itemlist"
	"se/internal/checks/trace"
	"se/internal/cli"
	"se/internal/state"
	"se/internal/state/change"
)

// C30: each node of the trace is an item, with what it rests on: also a row of a table, code and a test. A decision has the
// gate of its front matter. A link to nothing is no link.
func TestItems(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"ch2/S31.md":  "---\nid: S3.1\nkind: story\n---\n\nIt pumps.\n",
		"ch3/F.md":    "# Requirements\n\n| ID | Text | Serves |\n|---|---|---|\n| F11 | It does:<br>a. Pump: one.<br>b. Stop: two. | S3.1, S9.9 |\n",
		"g/DEC3.md":   "---\nid: DEC3\nkind: decision\ngate: G3\ntraces: [F11.b]\n---\n",
		"src/a.py":    "# serves: DEC3\n",
		"tests/a.py":  "# serves: F11\ndef test_a():\n    pass\n",
		"ch3/note.md": "# no front matter\n",
	})
	got, err := itemlist.Items(x)
	if err != nil {
		t.Fatal(err)
	}
	want := []state.Item{
		{ID: "S3.1", Kind: "story", Path: "ch2/S31.md"},
		{ID: "F11", Kind: "requirement", Path: "ch3/F.md", Traces: []string{"S3.1"}},
		{ID: "DEC3", Kind: "decision", Gate: "G3", Path: "g/DEC3.md", Traces: []string{"F11.b"}},
		{ID: "src/a.py", Kind: trace.KindCode, Path: "src/a.py", Traces: []string{"DEC3"}},
		{ID: "tests/a.py::test_a", Kind: trace.KindTest, Path: "tests/a.py", Traces: []string{"F11"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

// se change suspects reads the one trace: the table row, the code and the test are in it, and a chapter that the change does
// not reach is named (F37.c, F37.f).
func TestChangeReadsTheOneTrace(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"process/steps.cue": "package model\n\nuses: {\n\ts2: #Step & {name: \"Stories\", owns: [\"ch2/\"]}\n\ts3: #Step & {name: \"Needs\", inputs: [\"s2\"], owns: [\"ch3/\"]}\n" +
			"\ts7: #Step & {name: \"Code\", inputs: [\"s3\"], owns: [\"src/\"]}\n\ts8: #Step & {name: \"Tests\", inputs: [\"s7\"], owns: [\"tests/\"]}\n}\n",
		"ch2/S31.md":           "---\nid: S3.1\nkind: story\n---\n\nIt pumps.\n",
		"ch3/F.md":             "# Requirements\n\n| ID | Text | Serves |\n|---|---|---|\n| F11 | It pumps. | S3.1 |\n",
		"src/a.py":             "# serves: F11\n",
		"docs/changes/CR-1.md": "---\nformat: change/1\nid: CR-1\nenters: s2\nchanges: [S3.1]\nstate: open\n---\n\nAn idea.\n",
	})
	if a := change.Run(x, []string{"suspects", "CR-1"}, itemlist.Items); a.Kind != cli.Done || a.Result != "s3: F11 (rework); s7: src/a.py (check); not reached: s8" {
		t.Errorf("%+v", a)
	}
}
