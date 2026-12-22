package checks

import (
	"reflect"
	"testing"

	"se/internal/io/files"
	"se/internal/resolve"
	"se/internal/state"
)

// C30: an item names itself and what it traces to in its front matter; a decision names its gate. A file with no
// id in its front matter, and a file that is no Markdown, is no item. A missing folder holds no item.
func TestItems(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("ch3/F11.md", []byte("---\nid: F11\nkind: requirement\ntraces: [S3.1, S3.2]\n---\n\n# F11\n"))
	_ = tree.Seed("ch3/sub/DEC3.md", []byte("---\nid: DEC3\nkind: decision\ngate: G3\ntraces: []\n---\n"))
	_ = tree.Seed("ch3/notes.md", []byte("# no front matter\n"))
	_ = tree.Seed("ch3/plain.md", []byte("---\nkind: note\n---\n"))
	_ = tree.Seed("ch3/F12.txt", []byte("---\nid: F12\n---\n"))
	got, err := Items(tree, []string{"ch3/", "ch9/"})
	if err != nil {
		t.Fatal(err)
	}
	want := []state.Item{
		{ID: "F11", Kind: "requirement", Path: "ch3/F11.md", Traces: []string{"S3.1", "S3.2"}},
		{ID: "DEC3", Kind: "decision", Gate: "G3", Path: "ch3/sub/DEC3.md", Traces: []string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}
