package checks

import (
	"reflect"
	"testing"

	"se/internal/checks/itemlist"
	"se/internal/checks/trace"
	"se/internal/state"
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
